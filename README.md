# tellurion-risk

> 5 分钟了解本服务：[SERVICE.md](SERVICE.md)

> module: `tellurion-risk` ｜ 状态：**✅ 首批实装已收口（QT-42 + G0–G4）——规则 / 快照 / 审计读 / 事件 / 熔断 / 监控 3 端点已落地；鉴权已接（kit 适配 + 全端点策略表）；core 侧消费接线已接（`SVC-CORE-RISK-RETIRE`，2026-11-09，走 `contracts/risk` + `risk.PolicyFromSnapshot`，不经本仓 `ParseBundle`）；活跃台账 1 项 ⛔（`RISK-V35-COOLDOWN-UNWIRED`）+ §3.1 三条 🔶 已交付可判，见 `docs/TASKS.md`**

风控规则的**真相源**：规则定义、限额表、聚合监控与熔断。**同步裁决（`RiskPolicy`）留在 core 进程内**。

## 目录

| 路径 | 内容 |
|---|---|
| `cmd/riskservice/` | HTTP 服务入口（默认 `127.0.0.1:8089`；DSN 非空用 PG，否则 Memory） |
| `internal/rule/` | 规则领域：冻结枚举、`version_hash`、Store 端口 + `Memory`、DDL、`Service`（状态机 + 审计 + 快照） |
| `internal/event/` | 事件回传 + 去重落库；监控聚合读取（exposure / alerts / evaluate 投影） |
| `internal/breaker/` | 熔断指令 + 幂等键 |
| `internal/pgstore/` | PG 实现（rule / event / breaker + 监控读取）与启动迁移 |
| `internal/httpapi/` | 13 个端点 + 严格解码 + 错误码映射 + 全端点鉴权闸（标准库 `net/http`；`auth.go` 是 kit 适配，`policy.go` 是策略表） |
| `docs/` | 本仓文档：台账 / 边界 / 决策 / 归档 —— 从这里进：`docs/README.md` |
| `AGENTS.md` | 本仓入口（构建、边界、禁止、依赖版本） |
| `doc.go` | 仓级文档锚点（无实现代码） |

## 快速开始

```bash
go build ./...
go vet ./...
go test ./...
```

起服务（单仓，默认 `127.0.0.1:8089`）。**裸本地联调必须有 secret，或显式声明第 3 态**，
否则写端点会按第 2 态返回 `503 auth_unavailable`（这是 2026-11-12 起的有意行为）：

```bash
# 第 1 态（推荐）：有 secret ⇒ 全闸
JWT_SECRET='<与 core 共享的 secret>' go run ./cmd/riskservice -addr 127.0.0.1:8089

# 第 3 态（仅本地/排障）：无 secret + 显式声明回环发布 ⇒ 写面开放 + 启动 WARN
AUTH_INSECURE_EXPOSURE=loopback-published go run ./cmd/riskservice -addr 127.0.0.1:8089

# 第 2 态（默认，无 secret 也无声明）：进程能起，读端点公开，写端点一律 503
go run ./cmd/riskservice -addr 127.0.0.1:8089
```

容器（ADR-036 G0）：

```bash
docker build -t tellurion-risk:dev .
docker compose -f deploy/compose.yaml up --build
```

| 环境变量 | 作用 | 缺省 |
|---|---|---|
| `RISK_DATABASE_URL` | PostgreSQL DSN；空 = 进程内 Memory（重启即丢，仅本地开发） | 空 |
| `JWT_SECRET` / `AUTH_JWT_SECRET` | 鉴权 secret。有 = 第 1 态（全闸）；空 = 第 2 态（写端点 503，读公开）或第 3 态（见下一行） | 空 |
| `AUTH_INSECURE_EXPOSURE` | 显式开放声明；只接受 `loopback-published`（无 secret 时第 3 态：写面开放 + 启动 WARN 点名） | 空 |
| `AUTH_INSECURE` | 是否允许「无 secret 启动」；`false` + 无 secret = 一律拒绝启动 | `true` |
| `RISK_EVENTS_EXPECTED` | 部署是否声明已接入事件回传（`monitor/*` 的 `configured` 判别位） | `false` |
| `RISK_OVERNIGHT_BUDGET_ENABLED` | 是否启用隔夜缺数据降级阈值族；开启后启动时 seed `global-overnight-budget-v1`（active）进快照 | `false` |
| `RISK_OVERNIGHT_BUDGET_THRESHOLD_SET_VERSION` | 阈值集登记键；必须与登记表一致（首版 `ts-2026-12-policy-v1`） | 空（启用时必填） |
| `RISK_OVERNIGHT_BUDGET_EXPOSURE_CAP_MULTIPLIER` | 降级后仓位上限乘数，`(0,1]`；登记值 `0.5` | 空（启用时必填） |
| `RISK_OVERNIGHT_BUDGET_LEVERAGE_CAP` | 降级后总杠杆上限，`(0,1.0]`（不放大）；登记值 `1.0` | 空（启用时必填） |
| `RISK_OVERNIGHT_BUDGET_CONSERVATIVE_DEFAULT` | 缺数据姿态 `halt` / `degrade`；缺省 `halt`（最保守） | `halt` |

隔夜预算的五个变量必须**整体一致**：未启用却配了阈值集、已启用却缺字段、数值越界或与登记值不符
都在装配期拒绝启动（不静默回退）。口径与校准依据见 `reports/v2/E-V32-1/thresholds.md`。

健康检查用 **HTTP 探针**：`GET /healthz`（进程存活）/ `GET /readyz`（PG 可连 + 迁移已执行；内存档标 `store:"memory"`），两条公开、不鉴权、不限流（G1，2026-11-07）。

`POST /api/risk/rules` → `PUT /api/risk/rules/{id}` → `POST /api/risk/rules/{id}/approve` → `GET /api/risk/rules?scope=&active=`。

所有端点都必须过鉴权闸；`Authorizer` 未装配时一律 `503 auth_unavailable`（fail-closed，不是匿名可读）。
鉴权三态（六仓统一口径，2026-11-12）：

| 态 | 条件 | 行为 |
|---|---|---|
| 1 | 有 `JWT_SECRET` | 全闸：读 viewer / 写 trader / 审批 admin；服务间 `service` 只开 resolve + events |
| 2 | 无 secret + 回环 + **无显式声明** | 进程能起；**写端点一律 `503 auth_unavailable`**，读端点公开 |
| 3 | 无 secret + 显式 `AUTH_INSECURE_EXPOSURE=loopback-published` | 写面开放（**任意绑定**都允许起）；启动 WARN 写出「写面无鉴权」+ 绑定地址，非回环额外标「已对外暴露」 |

「没配 secret」**不再**等于「已通过」——第 2 态就是为此存在的。
服务间调用（core 代机器）用 `service` 角色，只开 `POST /api/risk/resolve` 与 `POST /api/risk/events` 两条（ADR-0006）。

本仓**单独 checkout 就能跑通**上面三条。需要别的仓源码才过 → 边界错了，不是加 `replace` 能解决的问题。

## 边界

**可以**：持有 `risk` schema 的 DDL 与规则版本；下发限额快照给 core 的进程内裁决层；聚合监控与熔断（跨 run 维度）

**不可以**：把逐笔 / 逐 bar 裁决做成远程调用（硬否决）；import core 的实现包；持有订单/持仓真相（那是 core）

## 文档

- 文档导航：`docs/README.md`
- 本仓台账：`docs/TASKS.md`（唯一；跨仓任务只留指针）
- 边界与依赖方向：`docs/ARCHITECTURE.md`
- 决策记录：`docs/adr/`

## 许可

MIT（见 `LICENSE`）。
