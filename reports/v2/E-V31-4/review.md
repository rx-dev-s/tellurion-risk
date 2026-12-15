# E-V31-4 · 复核流程（V-31.P6 / I-V31.P6）

> 类别：**T**（设计 §3 验收矩阵）——产物就是用例本身：
> `go test ./internal/httpapi -run TestBlacklistReview -v`。
> 本文件只把口径写成人可读的形式，不代替 `mutation.log`（R-E 四要素在那里）。

## 1. 交付内容

| 层 | 落点 | 说明 |
|---|---|---|
| 领域 | `internal/rule/blacklist_review.go`（新增） | `BlacklistEntry` 入库（`UpsertEntry`）+ 申诉 / 审批 / 移除 / 历史 + `BlacklistStore` 端口与 Memory 实现 |
| 领域 | `internal/rule/blacklist.go` | `Validate` 增「公告时间必填」——没有公告时间无法做 PIT，入库即拒 |
| 持久化 | `internal/rule/ddl.go` | 新增 `risk.blacklist_entries` / `risk.blacklist_reviews` + 索引（15 条 DDL） |
| 持久化 | `internal/pgstore/blacklist.go`（新增） | `rule.BlacklistStore` 的 PG 实现（事务 + `FOR UPDATE` 行锁） |
| 传输 | `internal/httpapi/{api,policy,blacklist}.go` | 4 个端点 + 策略表（申诉 trader / 审批·移除 admin / 历史 viewer）+ 3 个错误码 |
| 装配 | `cmd/riskservice/main.go` | Memory / PG 两种模式都装配；未装配则四条路由不注册（不存在假面） |

## 2. 判据（实际执行的命令与结果，2026-12-01）

```
go test ./internal/httpapi -run TestBlacklistReview -v          → exit 0，PASS
go test ./internal/rule -run 'TestBlacklistReviewDomain|TestMemoryBlacklistStoreDirect' -v → exit 0
RISK_TEST_DSN=postgres://postgres:postgres@127.0.0.1:55432/tellurion_risk_test?sslmode=disable \
  go test ./internal/pgstore -count=1 -v                        → exit 0（TestBlacklistReviewOnRealPG PASS，
                                                                  TestMigrationReplay_Integration PASS：新表可重放）
go build ./... && go vet ./...                                  → exit 0
go test ./... -count=1 -coverprofile=coverage.out               → exit 0；total 77.4%
  internal/rule 88.5%（改前 87.6%）· internal/httpapi 90.3%（改前 88.8%）· internal/pgstore 52.0%
```

用例覆盖的行为（缺一条都红）：

1. 缺理由的申诉 → 400 `invalid_params`，历史为空（没落库）；
2. 未审批就移除 → 409 `blacklist_review_conflict`，条目仍 `active`、历史不多一条；
3. 自批（审批人 = 申诉人）→ 409；
4. 缺理由的移除（审批齐备）→ 400，且不落库；
5. 移除成功 → 条目 `removed`，申诉（`approved`）+ 移除（`applied`）两条历史都在、按 `seq` 升序；
6. 同一审批二次消费 → 409；
7. 未知标的申诉 → 404 `blacklist_entry_not_found`；非法 `seq` / 未知字段 → 400；
8. ingest 不得复活已 `removed` 条目（领域 + PG 两条腿都断言）。

## 3. 与 E-V31 另一个子项的分工

| E-ID | 落点 | 本仓状态 |
|---|---|---|
| `E-V31-1` | data 事件源 + risk 名单模型 + 盘前扫描 | risk 侧名单模型已交（`list-model.md`）；事件源 / 盘前扫描仍归各仓任务 |
| `E-V31-2` | **core** `pkg/risk/checkorder.go` 订单闸门 | 不在本仓；归属与重开条件见 `docs/TASKS.md` §三 |
| `E-V31-3` | **core** `pkg/backtest` 按公告时间生效 | 不在本仓；同上 |
| `E-V31-4` | **risk** `internal/httpapi` 复核（本文件） | ✅ 本条 |

> 本仓对 PIT 的口径：`BlacklistEntry.ActiveAt` 以 `[effective_from, expires_at)` 判定，
> `UpsertEntry` 拒收「公告时间为未来」的条目——**入库 ≠ 生效**；core 的回测腿必须复用同一语义
> （按 `announce_time` / `effective_from` 而不是「抓取时间」生效）。

## 4. JWT 全闸复验实测（2026-12-15T17:28Z，§3.2）

环境：复用 QA 的 core JWT 全闸栈（`qa` namespace）。同一栈上 risk 原为第 3 态（开放姿态），
经 `tellurion:k8s-gitops` PR 注入 `qa-app-secrets/JWT_SECRET` 并移除 `AUTH_INSECURE_EXPOSURE` 后切到
第 1 态（启动日志 `auth=true open-access=false`），analysis-service / worker 同批注入
`RISK_SERVICE_RESOLVE_TOKEN`（`QA_PEER_SERVICE_TOKEN`）以通过 risk 的 service 档 resolve。
用 `mint_qa_tokens.py --mint` 临时签出 trader-a / admin-b / admin-self / viewer 真 HS256 token；
证据日志（主机侧，未含 token 明文）：`/home/ruoxi/qa-evidence/2026-12-16/03-risk-3.2-jwt-foureyes.log`。

| # | 用例（§3.2） | 实测 | 说明 |
|---|---|---|---|
| 1 | trader A 申诉 | `201` `pending` `actor=trader-a` | 标的 `QA3232.SH` |
| 2 | admin B 重复申诉同标的 | `409 blacklist_review_conflict` | 同标的只许一条待决 |
| 3 | trader A 审批自己的申诉 | **`403`** | 契约实测：`policy.go` 审批只开 admin 档，角色策略先于四眼判定；原文写 `409`，以契约为准并登记差异 |
| 4 | admin B 审批 | `200` `approved` `decided_by=admin-b` `decided_at≠空` | |
| 5 | trader A 执行移除 | **`403`** | 同上：移除只开 admin 档，未到达四眼判定；原文写 `409` |
| 6 | admin B 移除 | `200` `applied`；`GET …/reviews` 两条按 `seq` 升序；库内 `status=removed` + 2 条留痕 | |
| 7 | 无 token / viewer | 无 token→`401`；viewer 调 1/3/5→`403`；viewer `GET reviews`→`200` | |
| 补 | 四眼正证（`QA3233.SH`，admin-self） | 自批 `409`、自移 `409`；换 admin B 审批/移除各 `200`；库内 `removed` + 2 条留痕 | 用具备 admin 角色的同一 actor 真正触达四眼领域判定 |

结论：第 1 态下复核面 7 条主路径与四眼正证全部实测通过；第 3 态（开放姿态）的四眼取舍维持原裁决，
若主任要求第 3 态也能复核须先裁决豁免口径。
