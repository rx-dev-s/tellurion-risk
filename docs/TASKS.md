---
status: active
last-verified: 2026-12-16
verified-by: 2026-12-16 台账收口核验（docs-governance，只改文档）：`RISK-EVENTS-COVERAGE` 归档完整性独立核验通过（归档 §三 索引行 / `<a id>` 锚 / 六字段原文 / 收口记录齐全，活跃层只剩 `RISK-V35-COOLDOWN-UNWIRED`），QA 宿主日志 `~/qa-evidence/2026-12-16/05-risk-events-coverage.log` 不在本沙箱、**仅文档自述未独立核验**；同批按事实订正 §3.1 的 `E-V32-3`（core 已落 service-only 入口 + 真栈验到 200/applied/replay/403，由 ⏸ 改判 🔶 已交付可判；端到端 `degraded` 仍被本仓 `overnight_budget` 未校准阻塞，本小节挂起计数 1→0），未改任何验收条件。此前：2026-12-16 `RISK-EVENTS-COVERAGE` 收口（QA 隔离栈一次性验证，只改文档）：`qa-ops` 建隔离库 `env_risk_events_1216` + 隔离 core（`events_enabled=true`）/ 隔离 risk（真 QA `JWT_SECRET` 全闸 + `RISK_EVENTS_EXPECTED=true`）/ 隔离 broker；真实告警 `position_concentration` 经 core outbox（pending→sent 1s）→ `risk.risk_events` 1 行、`/api/risk/monitor/alerts` 返回 `configured:true`；401（无/坏 token 均 401）、超限（body >1 MiB ⇒ 400 invalid_params；限流 300 并发 ⇒ 74×429 `rate_limited` + `Retry-After:1`）、重投（`accepted:0 duplicates:1`，行数 1→1）；关开关（`RISK_EVENTS_EXPECTED=false`）⇒ `/monitor` 报 `configured:false`；原文与收口记录移入 `docs/archive/tasks-archive-2026-12.md`，活跃层只剩 `RISK-V35-COOLDOWN-UNWIRED`（⛔）一条；`events_enabled` 出厂仍 false、不构成生产启用。证据 `~/qa-evidence/2026-12-16/05-risk-events-coverage.log`（QA 宿主）。此前：2026-12-16 台账瘦身（docs-governance，只改文档）：四条已收口单（`RISK-V36-SINGLE-EQUITY-GUARD` / `RISK-V2-W1-RULE-CONTRACT-EXT` / `RISK-V2-W2-BLACKLIST-REVIEW` / `RISK-V2-W2-BLACKLIST-READ`）原文逐字移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) 并补检索索引行，原「## 二、v2.0 W1/W2 已收口（待并入归档）」整节清空删除；`RISK-V3-M1-RISK-EVENTS-DECISION-ID` 的活跃层 ✅ 指针行删除（原文与裁决早在归档）；「2026-11-30 v2.0 门禁」小节改标题为「常设口径（非待办）」；活跃层只剩 `RISK-V35-COOLDOWN-UNWIRED`（⛔）与 `RISK-EVENTS-COVERAGE`（⏸）两条。分区编号保留 一 / 三（不重编 §3.1 / §3.2，`reports/v2/E-V31-4/review.md` 等证据引用该编号）。此前：2026-12-16 主任终局收口（10 项评审 1–8 条，docs-only，零业务代码）：`RISK-V3-M1-RISK-EVENTS-DECISION-ID` 关闭为边界（M1 审计闭环已由 `quant.decision_ledger` + `RebalanceDecision.rejected[]` 覆盖；`risk.risk_events` 不加列，重开条件见归档）；`RISK-EVENTS-COVERAGE` 继续挂起、挂起时间更新至 2026-12-16（当前无启用计划、默认关闭，仅隔离栈一次性验证时可重开）。此前：2026-12-16 §3.1 销项（`E-V31-2` / `E-V31-3` 改判 **🔶 已交付可判**：core HTTP reader PR #30 / merge `128319d` + risk service-only 读取面 PR #5 / merge `536cc1e`；`E-V32-3` 仍挂起等 orchestration `I-V32.P3`；父节不标 ✅，可判 ≠ 通过）。此前：2026-12-16 `RISK-V2-W2-BLACKLIST-READ` 收口（新增 `POST /api/risk/blacklist/resolve` service-only 只读端点，按内容哈希返回名单）。此前：2026-12-15 §3.1 挂起表三行现状回写（`E-V31-2` / `E-V31-3` / `E-V32-3`：重开条件「core 立单」已由 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE`（2026-12-15，🔶）满足，但生产装配未完成 ⇒ 保持挂起 🔶、不标 ✅）；此前：2026-12-15 `RISK-V3-M1-RISK-EVENTS-DECISION-ID` 立单（只登记 `risk.risk_events` 的 `decision_id` / `gate` 写入面：三问 / 当前证据 / 暂不加列 / 重开条件；零代码零 DDL；M1 审计闭环已钉在 `quant.decision_ledger` + `RebalanceDecision.rejected[]`）。此前：2026-12-01 `E-V35-3` core 接线落地并真跑对拍（回测侧 + `trading.LiveEngine` 路径，观察点 + 写死期望 + 五刀破坏验证；证据 `tellurion:reports/v2/E-V35-3/`），`RISK-V35-COOLDOWN-UNWIRED` 缺口缩小但未收口（`LiveEngine` 仍无生产构造点）；`RISK-V36-SINGLE-EQUITY-GUARD` 销单（core `c63c7ed` 已落 `TestSingleEquitySource`）；此前：2026-12-01 `RISK-V35-COOLDOWN-UNWIRED`（P0 缺陷登记：`NewFirewall`/`NewCooldownState`/`NewTurnoverBudget` 无生产构造点）与 `RISK-V36-SINGLE-EQUITY-GUARD`（跨仓依赖，文稿 `docs/requests/`）立单；同批落 `I-V35.P6` risk 侧审计腿（`internal/event` 增 `cooldown_freeze`/`cooldown_release`/`turnover_budget` 受校验载荷 + `TestCooldownAudit`，破坏验证=摘掉校验 ⇒ 红）；此前：2026-12-01 `RISK-V2-W2-BLACKLIST-REVIEW` 收口（risk 侧名单复核面：条目入库 + 申诉/审批/移除/历史 + `E-V31-4` 证据，`eee0e2f`，六字段见「## 二」；同批 core 三条腿挂起见「## 三 §3.1」）；此前：2026-12-01 `RISK-V2-W1-RULE-CONTRACT-EXT` 收口（risk 侧两族可选规则 `governance_blacklist` / `overnight_budget` + `E-V31-1`/`E-V32-1` 证据，`27fbc02`，六字段见「## 二」）；此前：2026-11-30 `RISK-EVENTS-COVERAGE` 重开条件复核（不成立：`tellurion:config/analysis-service.yaml:213` 仍 `events_enabled: false`，仓内无任何部署默认开的覆盖）；此前：2026-11-13 `RISK-CI-GATES` 施工收口（CI 起 `postgres:16` + 迁移步 + 覆盖率门 69，实测 total 74.6%；见 `completed-2026-11-13`）；此前：2026-11-13 五角审查档 4 立单（只立单不施工）——新立 `RISK-CI-GATES`；此前：2026-11-12 挂起任务处置批次（主任指令）——`RISK-RULE-SEED` ✅ 完成（启动时 seed 4 条出厂 `global` 规则；幂等 / 不覆盖人工改动 / 删除单条重启补回；空库真 PG + 真二进制 resolve 复现 `84a95d7d…`，见归档 §五）、`RISK-CREDENTIAL-PATH` ✅ 收口（与 core 侧同一证据批次，200/401/403，证据落 core 归档 `a916a51`）；`RISK-EVENTS-COVERAGE` 维持 ⏸（events_enabled 出厂 false）。此前： 2026-11-12 `X-DEP-BUMP-CONSUMERS` 回补 `govulncheck` 门（首轮 `c19634a` 只升 pin 未加门；本次补 CI 步并真做降版破坏验证，归档条目状态由「部分完成」改回 ✅）；W7 四单收口（`RISK-GRACEFUL-SHUTDOWN` / `RISK-PGDOWN-503` / `RISK-TEST-DSN-UNIFY` / `RISK-GOMOD-DIRECT`：代码 + 文档 + 破坏验证 + 真栈演练，原文与施工记录移入 archive）——此前 2026-11-11 全面审查 W7 台账立单（A5 授权）——新立 4 条六字段单（`RISK-GRACEFUL-SHUTDOWN` / `RISK-PGDOWN-503` / `RISK-TEST-DSN-UNIFY` / `RISK-GOMOD-DIRECT`），证据坐标引 ODR-069 / ODR-072（`tellurion-docs:docs/archive/odr/`）；本轮只立单不修复。此前 2026-11-11 新增 `RISK-CONTRACTS-SNAPSHOT-MIGRATION`（跨仓 ADR-040：`contracts/risk` 为形状唯一真相，本仓改别名引用，`Bundle`/`ParseBundle` 留本仓）；`QT-42` ✅ 订正（2026-11-10：正文「收口记录」早已判 ✅，标题漏改；四条未落项均在 ⑥ 边界外且由 CT-03 / SVC-CORE-RISK-RETIRE / 数值口径裁决 / `risk.limits` 遗留空表裁决关闭，本仓零代码改动）；`SVC-RISK-G3` 收口（2026-11-10：core `risk_manager.*` 读点 14→0、core 新增新旧限额逐字段对拍测试、真 PG + 真 risk 进程的告警回传跑出 `risk.risk_events` 真实行与 `monitor/alerts count:1`、停服后 outbox `failed/attempts=3` 不静默丢；本仓零代码改动）；`SVC-RISK-G4` 收口（2026-11-10：core 侧停服前后各一次真退出码，补齐 ⑤③）；`QT-74` 收口（2026-11-10：迁 contracts 由 CT-03、core 消费由 SVC-CORE-RISK-RETIRE 关掉，数值口径 1:1 零换算，`risk.limits` 遗留空表）；`SVC-RISK-G1` 收口（2026-11-10：Docker 引擎 29.8.0 起来后 `docker compose up --wait` EXIT=0、pg/risk 双 healthy，`/healthz` 200、`/readyz` 200，PG 停→503、恢复→200，翻 ✅）；QT-42 补丁 —— PG Store 审批跃迁修复（`updateRule` 先覆盖后插入）+ 首条真 PG 回归腿 `internal/pgstore/approve_pg_test.go`（2026-11-07，破坏验证真做真还原）；QT-80 施工 —— risk_events.actor 留痕（claims 取值 + 两条用例 + 破坏验证 + 真 PG 两条集成腿，2026-11-07 补齐后 ✅）；SVC-RISK-G4 施工（2026-11-07）—— 失败语义五类 / 超时重试口径 / monitor `configured` 判别位 / runbook / 本仓侧停服演练；此前 SVC-RISK-G0 完成（Dockerfile + deploy/compose + 默认 8089 与 TCP 探针）；**2026-11-10**：本机 PostgreSQL 16.15 @ `127.0.0.1:5432` 上补齐真 PG 腿（`internal/pgstore` 全量用例全 PASS、`go test ./...` 6 包 ok、runbook 的 psql 审计/熔断/表存在三条腿）；Docker/compose 腿随后（同日）补跑通过，见 `SVC-RISK-G1`
completed-2026-12-01: `RISK-V36-SINGLE-EQUITY-GUARD` ✅（core `c63c7ed`：`TestSingleEquitySource` 17 个生产文件 / 白名单 9 条 / 产出类与反向依赖恒红，同批修 `TestV2Evidence` R-F 误报；本仓只留结论，原文已随 2026-12-16 瘦身移入 `docs/archive/tasks-archive-2026-12.md`）
completed-2026-12-16: `RISK-V2-W2-BLACKLIST-READ` ✅（`POST /api/risk/blacklist/resolve` service-only 名单内容读取；六字段原文已移入 `docs/archive/tasks-archive-2026-12.md`；`E-V31-2` / `E-V31-3` 的 risk 侧读面就绪，core 装配另单）
completed-2026-12-16: `RISK-EVENTS-COVERAGE` ✅（隔离栈一次性验证收口：隔离 PG + 隔离 core/risk + 真 service JWT；core outbox→`risk.risk_events` 1 行、`/monitor` `configured:true`、401/超限/重投边界、关开关 `configured:false`；证据 `~/qa-evidence/2026-12-16/05-risk-events-coverage.log`；原文已移入 `docs/archive/tasks-archive-2026-12.md`；出厂 `events_enabled` 仍 false，不构成生产启用）
completed-2026-12-01: `RISK-V2-W2-BLACKLIST-REVIEW` ✅（`eee0e2f`；V-31.P6 复核面：名单条目入库 + 申诉/审批/移除/历史 + 两表落库 + `E-V31-4` 证据，六字段原文已移入 `docs/archive/tasks-archive-2026-12.md`；同批三条 core 腿挂起，见「## 三」§3.1）
completed-2026-12-01: `RISK-V2-W1-RULE-CONTRACT-EXT` ✅（`27fbc02`；risk 侧两族可选规则解析 + 参数词典 + `E-V31-1`/`E-V32-1` 证据，六字段原文已移入 `docs/archive/tasks-archive-2026-12.md`；三条未覆盖重开条件随条目登记）
completed-2026-11-13: `RISK-CI-GATES` ✅（提交见 `git log --grep RISK-CI-GATES`；实测库侧 4 条 SKIP→PASS、覆盖率 74.6% → 门 69%），原文与施工记录在 `docs/archive/tasks-archive-2026-11.md`
completed-2026-11-12: `RISK-RULE-SEED`（`feat(risk): RISK-RULE-SEED 出厂规则集 seed`）/ `RISK-GRACEFUL-SHUTDOWN`（`b547110`）/ `RISK-PGDOWN-503`（`d94358e`）/ `RISK-TEST-DSN-UNIFY`（`27a3e48`）/ `RISK-GOMOD-DIRECT`（`4a14b9c`）✅，原文与施工记录在 `docs/archive/tasks-archive-2026-11.md`
completed-2026-11-11: `RISK-CONTRACTS-SNAPSHOT-MIGRATION` ✅（快照形状 / 冻结词表 / `DomainSnapshotHash` / 四个跨仓哨兵改 `contracts/risk` 别名 + `SnapshotHash` 委托；`go.mod` pin `v0.10.0`；对拍腿 `TestSnapshotHash_DelegatesToContracts`；原文与施工记录在 `docs/archive/tasks-archive-2026-11.md`）
---

# TASKS — tellurion-risk 未完成项

> **归档说明（2026-11-11；2026-12-16 续）**：本文件已瘦身为「只装未做的事」。2026-11-10 及以前已收口（✅）的任务原文、施工记录、验收输出与破坏验证，已逐字移入 [`docs/archive/tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)；2026-12 收口的六条（`RISK-V3-M1-RISK-EVENTS-DECISION-ID` 边界关闭、`RISK-V36-SINGLE-EQUITY-GUARD` 销单、`RISK-V2-W1-RULE-CONTRACT-EXT` / `RISK-V2-W2-BLACKLIST-REVIEW` / `RISK-V2-W2-BLACKLIST-READ` / `RISK-EVENTS-COVERAGE` 隔离栈一次性验证收口）在 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)。两个归档文件顶部各有「检索索引」表（ID / 标题 / 收口日期 / 最终落点 / 证据）。检索：`grep -n "<任务ID或commit>" docs/archive/tasks-archive-2026-*.md`。
>
> 状态：`⬜ 待做` / `🔶 进行中` / `⛔ 阻塞（有未解除前置）` / `⏸ 挂起（外部依赖或已裁决暂不实施；**不计入开放项**，重开须另立单并满足该条「重开条件」）` / `✅ 完成（附日期，随即移入归档）`

## 一、未做 / 挂起 / 外部依赖

> 本节 = 本轮（2026-11-11）台账重整时登记的遗留边界。此前已收口单的正文与施工记录全部在归档文件里。

### RISK-V35-COOLDOWN-UNWIRED · 冷静期 / 防火墙 / 换手预算在生产代码中无构造点（V-35 承诺当前不生效）[P0] ⛔

- **① 目标**：让 V-35 的冷静期、防火墙与换手预算在**生产代码**里真的被装配、真的参与裁决；在此之前，不得以「库可用 / 用例通过」表述为「已生效」。
- **② 上下文（发现于 2026-12-01，E-V35-3 落点核）**：原本以为只是「回测绕过冷静期」，实测是**两条路都没接**——`CooldownState` / `Firewall` / `TurnoverBudget` 只在定义处出现，没有任何装配点；`pkg/risk/manager.go` 无冷静期触发。这不是「未测试」，是「不存在」。
- **判定口径（可复现，在 `tellurion` 仓根执行；输出只列定义处，无调用点）**：

  ```
  $ git grep -n -E "NewFirewall|NewCooldownState|CooldownConfig\{" -- '*.go' ':!*_test.go'
  pkg/risk/cooldown.go:55:// NewCooldownState 构造状态机；配置不可用即失败。
  pkg/risk/cooldown.go:56:func NewCooldownState(cfg CooldownConfig) (*CooldownState, error) {
  pkg/risk/firewall.go:14://  1. `NewFirewall` 缺任何一道闸门的配置 ⇒ 装配失败（少一道门 ≠ 这道门放行）；
  pkg/risk/firewall.go:52:// NewFirewall 装配防火墙；任何一道闸门配置不可用即失败。
  pkg/risk/firewall.go:53:func NewFirewall(cfg FirewallConfig) (*Firewall, error) {
  pkg/risk/firewall.go:57:	cooldown, err := NewCooldownState(cfg.Cooldown)   ← 定义内部调用
  （此外无任何装配点）

  $ git grep -n -E "Cooldown|Firewall" -- 'pkg/backtest/*.go'
  （仅命中 qt30_state_machine_test.go / qt31_symbol_scope_test.go 里同名的 wasm i32 全局变量，与冷静期无关）

  $ git grep -n -E "[Cc]ooldown|ConsecutiveLoss|Trigger" -- pkg/risk/manager.go
  （无匹配）

  $ git grep -n -E "NewTurnoverBudget|TurnoverBudget\{" -- '*.go' ':!*_test.go'
  pkg/risk/turnover_budget.go:38:// NewTurnoverBudget 构造预算；`dailyFraction` 是日度换手上限（权益比例，(0,1]）。
  pkg/risk/turnover_budget.go:39:func NewTurnoverBudget(dailyFraction float64) (*TurnoverBudget, error) {
  （此外无任何装配点）
  ```

- **影响（哪些承诺落空）**：
  - 冷静期（`I-V35.P1/P2`）：无构造点 ⇒ 连续止损后不会冻结，`CheckOpen` 永不执行；
  - 回测同规则（`I-V35.P5`）：`pkg/backtest` 未接这两个类型，回测连「绕过」都谈不上——它从未走过这道闸；
  - 换手预算（`I-V35.P3`）：无构造点 ⇒ 日度预算不约束任何下单；
  - 因而 `E-V35-1`（`TestCooldown`）只证明库自洽、`E-V35-2` 只证明预算算法对，**均不代表线上生效**；`E-V35-3` 的对拍在当前状态下无意义（两侧同库、同进程）。
- **③ 要求**：① 实盘装配：在 `tellurion` 的 live wiring 里构造 `Firewall` / `CooldownState` / `TurnoverBudget` 并接入 `CheckOrder` / 开仓路径；② 回测装配：`pkg/backtest/engine.go` 用**同一构造**接入（禁回测自建）；③ 对拍：`e2e/v2` 新增 `TestCooldownParity`（逐 tick 期望表；不一致须点名触发类型与发生在哪一侧）；④ 审计：本仓 `internal/event` 记冻结 / 解除 / 预算（`I-V35.P6`，2026-12-01 已落，见下条）。
- **④ 约束与非目标**：不在本仓造「生效」证据；不改报文形状与状态词表；不引入墙钟（`Advance` 逻辑 tick 口径）。
- **⑤ 验收**：构造点与触发点的 grep 由「零」变为「有且只在装配层」；`TestCooldownParity` 真跑（含到期边界同一答案）；破证：摘掉任一引擎的装配 ⇒ 该侧对拍红。
- **⑥ 边界**：①②③归 `tellurion`（core）；④归本仓。
- **重开条件**：`pkg/backtest` 释放后由主任通知，按 ①②③ 施工；在此之前本条保持 ⛔，任何「冷静期 / 预算已生效」的说法须以本条否定。
- **2026-12-01 进展（E-V35-3 接线后，缺口缩小，仍未收口）**：core 侧已按 `I-V35.P5` 完成接线并真跑对拍
  （`tellurion:e2e/v2/cooldown_parity_test.go`，证据 `tellurion:reports/v2/E-V35-3/{parity.md,mutation.log}`，
  登记 `reports/v2/COVERAGE.d/w2-cooldown-parity.md`）：
  - 回测侧**已接**：`pkg/backtest/engine.go` 日循环推进时钟 + 止损成交触发、`engine_daily.go` 开仓前唯一闸门
    `cooldownAdmitOpen` → `risk.CooldownState.CheckOpen`；装配点在 `pkg/bootstrap.BuildBacktestEngine`
    （symbol / 3 交易日，配置不可用即装配失败）。实测构造点：
    `git grep -n "risk.NewCooldownState(" -- "*.go" ":!*_test.go"` → `pkg/backtest/engine.go`、`pkg/backtest/run_context.go` 两处。
  - 实盘路径**已接**：`pkg/trading/engine.go` 的 `SubmitOrder`（开仓方向）过 `CheckOpen`、保护性止损/跟踪止损
    成交后 `Trigger`；`AdvanceCooldown` 由会话按交易日推进。
  - 对拍证据口径：两侧各装同一个 `risk.CooldownObserver`（事件长在状态机内部，一侧自抄逻辑 ⇒ 无事件 ⇒ 红）；
    期望序列为写死字面量（改 `pkg/risk` 边界一处，两侧同时移位 ⇒ 同时撞红）；五刀破坏验证各自红、还原复绿、
    前后 SHA256 逐字节一致。
  - **仍缺（本条保持 ⛔ 的理由）**：① `trading.LiveEngine` **依然没有生产构造点**
    （`git grep -n "NewLiveEngine(" -- "*.go" | grep -v _test.go` 只有定义），「实盘路径已接线」≠「生产已生效」；
    ② 冷静期参数（范围 / 窗口）尚未进 run spec / provenance（参数版本化未做），今天只有内置默认值；
    ③ `Firewall` 四闸门与 `TurnoverBudget` 仍无生产构造点（本条 ①② 只覆盖了冷静期）。
- **收口判据（更新）**：`NewLiveEngine` 出现且只在生产装配层构造；`TurnoverBudget` / `Firewall` 同；
  冷静期窗口进 provenance 且能被 run spec 覆写；届时本条移入归档。
- **2026-12-01 收口（能力已建、生产未生效；本条保持 ⛔）**：
  - **已建（core `tellurion`）**：`pkg/trading.NewWiredLiveEngine` 是 `LiveEngine` 的**唯一生产构造入口**——
    缺 `CooldownStore` / `CooldownTriggerPolicy` / 权益口径 / 持久化 `Scope` / 交易时钟任一即**构造失败**
    （不返回半接线引擎）；内部固定走 `risk.NewPersistentCooldownController`（落库）并在构造时
    `pc.Restore(ctx, asOf)`（读不到库里的冷却行就不许开市）；权益改为 `func() (float64, error)`，
    取不到即上报「判据未执行，冷却未生效」并**不观测**（不用 0 / 上次值 / 初始资金顶替）。
    守卫 `internal/repoguard.TestLiveEngineOnlyBuiltThroughWiredConstructor`：生产代码直接调
    `NewLiveEngine(` 即红（唯一豁免是那个入口自己）。
  - **口径写死**：`Broker.GetAccountBalance` 的契约改为「**账户总权益**（现金 + 持仓市值）的点值」，
    判据分母取「处理该笔止损成交那一刻」的读数，不是曲线、不是可用资金、不是初始资金
    （与回测侧 `pkg/backtest` 的分母同源）。
  - **仍未满足（为何不标 ✅）**：① `LiveEngine` 在 core 全仓**零生产构造点**，真实实盘链是
    `trading.LiveTrader` + `cmd/analysis.ExecutionHandler`；② 那条链**没有成交回报流**，所以
    「止损成交 → 已实现盈亏」在真实路径上不产生 —— 冷静期、熔断、换手预算三道门在真实链上**不可达**
    （不是没接线，是缺数据面）；③ `Firewall` / `TurnoverBudget` 仍无生产构造点。
    ①②已单独立账：core `docs/TASKS.md` 的 `CORE-V2-W5-LIVE-FILL-FEED`（**明确写了本条不得以
    「LiveEngine 已接冷却」为由关闭**）。
  - **重开条件（本条）**：CORE-V2-W5-LIVE-FILL-FEED 的成交回报流落地，且真实栈能读到
    `quant.risk_cooldown_state` 的生产写入行（active / 已解除）；届时再把 `Firewall` / `TurnoverBudget`
    与冷却一起接在同一个成交回报点上。

#### 常设口径（非待办）：2026-11-30 v2.0 门禁 —— 本仓不新立单（附理由）

> 来源：v2 目标 §4/§6。本仓增量 = **仅当 V2 触发时**扩展选包保持 / 防抖、切换预算与防守回退的规则真相；**逐笔同步裁决仍留 core**。

- **选包规则（P2b 相关）**：未触发（需 P2a 通过 + 动态选包 ADR Accepted），今天立单只能造空规则类型；不立。
- **逐笔裁决**：不在本仓。目标 §2/§5.4 与 core `AGENTS.md:29` 都把同步裁决放在 core 的 `risk.RiskEngine.CheckOrder`；该边界**已裁定接线**（ODR-075 D1），施工在 core，见 `tellurion:CORE-V2-P1A-CHECKORDER-ZERO-BROKER`（✅ 2026-11-30，`862e657`）。本仓只提供规则真相与快照。
- **`RISK-EVENTS-COVERAGE`**：2026-12-16 已按隔离栈一次性验证口径收口（✅，原文与收口记录在 `docs/archive/tasks-archive-2026-12.md`）；**出厂 `events_enabled` 仍为 `false`、不构成生产启用**，若将来要生产默认开启须另立单。

> **编号说明（2026-12-16）**：原「## 二、v2.0 W1/W2 已收口」整节已移入归档，本节保留编号「三」不重排——`reports/v2/E-V31-4/review.md` 与既有证据按 §3.2 / §3.1 引用，重编会断链。

## 三、跨仓指针（不在本仓，勿双写）

| 事项 | 去哪 |
|---|---|
| core 侧风控快照消费、热更新与凭证路径 | `tellurion:docs/TASKS.md` → `CORE-RISK-SNAPSHOT-RELOAD` / `CORE-RISK-CREDENTIAL-PATH` |
| 快照形状与冻结词表 | `tellurion-contracts:docs/TASKS.md` |

### 3.1 core 侧黑名单 / 隔夜腿（2026-12-01 登记；2026-12-16 回写：三条均改判「已交付可判」，端到端通过仍未达）

> 依据：`tellurion-docs:docs/design/v2-0-implementation-design.md` §3 矩阵第 681 / 682 / 697 行。
> 三条的落点都是 core 订单路径与回测，属 `tellurion` 仓；risk 仓**只**提供名单真相、规则参数与复核留痕，
> 不替 core 建桩、不在 core 仓外改其代码（越界改会绕过真实门禁，等于假绿）。

| E-ID | 设计点 | 归属仓 / 落点 | 设计判据（建成后照此验） | 现状 | 重开条件 |
|---|---|---|---|---|---|
| `E-V31-2` | `I-V31.P4` 订单闸门 | `tellurion:pkg/risk/checkorder.go` | 命中黑名单的**买单被拒**；名单缺失或 `list_version_hash` 不符 → fail-closed | 🔶 **已交付可判（2026-12-16；core HTTP reader PR #30 `128319d` + risk service-only 读取面 PR #5 `536cc1e`）**：core PR #30 / merge `128319d` 已落 `HTTPBlacklistReader` + `ResolveGovernanceSourceFromConfig`，订单闸门经 `RiskGateOptions()` 注入真实 reader；本仓读面为 `POST /api/risk/blacklist/resolve`（`Roles=["service"]`，按内容哈希返回名单） | core 用该端点实现 `HTTPBlacklistReader` 并接进 `ResolveGovernanceSource`，加 `go test ./pkg/risk -run TestBlacklistGate -v`（已满足；后续若改名单语义仍按此复验） |
| `E-V31-3` | `I-V31.P5` 回测 PIT | `tellurion:pkg/backtest` | **按公告时间生效**：事后名单回灌历史 → 测试红 | 🔶 **已交付可判（同上，2026-12-16；core PR #30 `128319d` + risk PR #5 `536cc1e`）**：core 三个引擎构造点（analysis 主引擎 / walk-forward 窗口 / worker）共用同一 `GovernanceSource`，HTTP 读取器 + PIT 装配由 `TestAttachBlacklistPIT` 的 httptest 腿自证；本仓返回 `resolved_at` + 条目 `announce_time` / 有效期，PIT 判定在 core | core 立单实现 `I-V31.P5` 并加 `go test ./pkg/backtest -run TestBlacklistPIT -v`（已满足）；本仓 `BlacklistEntry.ActiveAt` 已按 `[effective_from, expires_at)` 判定，core 不得改用「抓取/入库时间」 |
| `E-V32-3` | `I-V32.P5` 缺数据降级 | `tellurion:pkg/risk` | 盘前作业缺数据 → 执行 `conservative_default` **降仓而非放行**，且降级原因可审计 | 🔶 **已交付可判（2026-12-16 二次回写）**：core 已落 service-only 入口 `POST /api/risk/overnight_degrade`（`tellurion:cmd/analysis/handlers_governance_overnight.go`，core PR #43），真栈验到 `200 applied` / 幂等 `replayed=true` / trader 403；orchestration `ORCH-V32-P3-PREMARKET-JOB` 已接盘前作业（真栈 4/5）。**端到端仍未达**：缺数据 ⇒ `degraded` 证据行真栈不可达（真 core `503 overnight_degrade_disabled`；隔离 core `409 overnight_not_configured` —— 本仓快照无 `overnight_budget` 族、该族未校准不可 active） | 本仓 `overnight_budget` 阈值集校准并允许启用 + core 打开 `governance.overnight_degrade.enabled` 后补跑一条 `degraded` 证据行；本仓 `ConservativeCapMultiplier`（缺数据 → `halt` → 乘数 0）已提供降级参数，结构性不可表达「缺数据即放行」 |

> **2026-12-15 现状回写（不关闭）**：重开条件「core 立单」已成立 —— core 台账 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE`（2026-12-15，🔶）已立：三条的裁决面与单测已在 core `main`（`pkg/risk/blacklist.go` / `checkorder.go` / `overnight.go`、`pkg/backtest/blacklist_pit.go`），缺的是**生产装配**（`WithBlacklistReader` / `SetBlacklistPIT` / `ApplyOvernightDegrade` 零生产调用点；`E-V32-3` 另缺 orchestration 盘前作业挂点）。core 自述 `E-V31-2` / `E-V31-3` / `E-V32-3` 装配面均为 `not_evaluated`。三条保持挂起（🔶），不得标 ✅。

> **2026-12-16 进展（risk 侧阻塞已解，仍不关闭）**：本仓已交付 `POST /api/risk/blacklist/resolve`
> （service-only、内容寻址只读面，见 `RISK-V2-W2-BLACKLIST-READ`），`E-V31-2` / `E-V31-3` 不再缺「按 hash 取名单」
> 的服务端。
>
> **2026-12-16 现状回写（第二次）**：core 侧装配已通（core **HTTP reader PR #30 / merge `128319d`**；本仓 **service-only 读取面 PR #5 / merge `536cc1e`**：`HTTPBlacklistReader`
> + `ResolveGovernanceSourceFromConfig` + 三个引擎构造点共用同一来源）⇒ `E-V31-2` / `E-V31-3` 由上表改为
> **🔶 已交付可判**（2026-12-16；重开/验收条件保留，见各行末列）。`E-V32-3` 于同日**二次回写**由挂起改判
> 「已交付可判」（core 入口 + orchestration 作业均已落；端到端 `degraded` 仍被本仓 `overnight_budget` 未校准阻塞）。
> **本小节挂起项计数 = 0**；`E-V31-2` / `E-V31-3` / `E-V32-3` 均为 🔶 已交付可判，不计挂起、不标 ✅。
> **可判 ≠ 通过**：三条在验收矩阵里仍不得标 ✅，本父节不标 ✅；core 台账 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE`
> 亦保持 🔶。

> risk 侧已交付且**不重复施工**的相关内容：名单真相与审批面（`RISK-V2-W2-BLACKLIST-REVIEW`，`eee0e2f`）、
> 两族规则参数与「未校准拒绝启用」闸门（`RISK-V2-W1-RULE-CONTRACT-EXT`，`27fbc02`）。
> 三条验收通过前，`E-V31-2` / `E-V31-3` / `E-V32-3` 在任何仓都**不得声称通过**。

### 3.2 JWT 复验必测项：黑名单复核面的四眼（与 core「配 `JWT_SECRET` 后全闸复验」联动）✅ 2026-12-16

**状态：✅ 已实测完成（2026-12-16 回填；结果见下方「实测」、`reports/v2/E-V31-4/review.md` §4；原「复核面重开条件 3」已随 `RISK-V2-W2-BLACKLIST-REVIEW` 归档，见 [`archive/tasks-archive-2026-12.md#task-RISK-V2-W2-BLACKLIST-REVIEW`](archive/tasks-archive-2026-12.md#task-RISK-V2-W2-BLACKLIST-REVIEW) 的重开条件 3）。**

> 背景：core 台账挂着「开放姿态（第 3 态）下验过无人干预、配 `JWT_SECRET` 后必须复验」那一条；
> 本条是它在 risk 仓的**具体实例**，不能让结论只停在 `docs/api-schema.md` 的注释与「复核面重开条件 3」里（该条随 `RISK-V2-W2-BLACKLIST-REVIEW` 归档）。
> 建议挂到 core 复验单的「必测项」清单下（跨仓引用写 `tellurion-risk:path`，不双写正文）。

**登记时现状（2026-12-01；实测结论见下方 2026-12-16 节）**：risk 侧复核面只在两种环境下验过——
① 单测（`internal/httpapi/blacklist_review_test.go`，用 `X-Actor` 头注入身份，非真 JWT）；
② 第 3 态（`AUTH_INSECURE_EXPOSURE=loopback-published`）下**所有**调用方 actor 恒为 `open-access`，
四眼原则使审批/移除恒 `409 blacklist_review_conflict`。即：**「开放姿态下验过无人干预」不覆盖复核面，
真鉴权下的四眼行为未经验过**。

**必测项（第 1 态，`JWT_SECRET` 已配，真服务实跑）**：

1. `POST /api/risk/blacklist/{symbol}/appeals`（trader A 的 token）→ `201`，`status=pending`；
2. 同端点换 admin B → 新建一条被拒（同标的只许一条待决申诉）→ `409`；
3. `POST …/appeals/{seq}/approve` 用 **A 的 token** → `409`（自批，四眼）；
4. 同端点用 **B 的 token** → `200`，`status=approved`、`decided_by=B`、`decided_at` 非空；
5. `POST …/removals` 用 **A 的 token** → `409`（申诉人不得自己执行移除）；
6. 同端点用 **B 的 token** → `200`，`status=applied`；`GET …/reviews` 返回申诉 + 移除两条、`seq` 升序；
7. 无 token → `401`；`viewer` 的 token 调 1/3/5 → `403`；`GET …/reviews` 用 `viewer` → `200`。

**通过判据**：7 条全绿且库内 `risk.blacklist_entries.status='removed'`、`risk.blacklist_reviews` 两条留痕都在。
**重开条件**：core 起「`JWT_SECRET` 全闸复验」隔离栈时同批执行；本仓不单独起栈（避免写窗口）。
验收后把结果回填本节与 `reports/v2/E-V31-4/review.md`，并把归档条目 `RISK-V2-W2-BLACKLIST-REVIEW` 的重开条件 3 从「未验证」改为实测结论（2026-12-16 已回填）。
**执行情况（2026-12-16）**：已在复用的 core JWT 全闸栈执行完毕（未单独起栈），回填见下。

**实测（2026-12-15T17:28Z / 2026-12-16 Asia/Shanghai，已完成）**：复用 QA 的 core JWT 全闸栈
（`qa` namespace；通过 `tellurion:k8s-gitops` PR 给 risk 注入 `qa-app-secrets/JWT_SECRET` 并移除
`AUTH_INSECURE_EXPOSURE`，risk 启动日志 `auth=true open-access=false`；同批给 analysis-service /
worker 注入 `RISK_SERVICE_RESOLVE_TOKEN`，analysis 启动 resolve 正常）。真服务实跑（真 HS256 token：
trader-a / admin-b / admin-self / viewer）：

1. trader A 申诉 → `201`、`status=pending`、`actor=trader-a`（标的 `QA3232.SH`）；
2. admin B 重复申诉同标的 → `409 blacklist_review_conflict`；
3. **契约校正**：trader A 的 token 调 approve 实际 `403`（`policy.go` 审批端点只开 `admin` 档，角色策略
   先于 handler 执行，四眼判定未到达），**不是**本条原文写的 `409`；按用户口径「契约与指令不一致以契约
   实测为准」登记，未改策略去迁就文本；
4. admin B 审批 → `200`、`status=approved`、`decided_by=admin-b`、`decided_at` 非空；
5. **契约校正**：trader A 的 token 调 removals 实际 `403`（同上，移除端点只开 `admin` 档），不是 `409`；
6. admin B 移除 → `200`、`status=applied`；viewer `GET …/reviews` → `200`、两条（appeal+removal）、
   `seq` 升序；库内 `risk.blacklist_entries.status='removed'`、`risk.blacklist_reviews` 2 条；
7. 无 token → `401`；viewer 调申诉/审批/移除 → 全部 `403`；viewer 读 reviews → `200`。

补充四眼正证（因 3/5 被角色策略提前拒绝，用具备 `admin` 身份的同一 actor 补测 `QA3233.SH`）：
admin-self 申诉 → `201`；admin-self 自批 → `409 blacklist_review_conflict`（四眼生效）；admin B 审批 →
`200`；admin-self 自己移除 → `409 blacklist_review_conflict`（四眼生效）；admin B 移除 → `200 applied`；
库内 `status='removed'` + 2 条留痕。证据日志在 QA 主机
`/home/ruoxi/qa-evidence/2026-12-16/03-risk-3.2-jwt-foureyes.log`（未打印任何 token 值）。

## 维护本文件

- **新增单**：写全六字段；六字段里必须显式引用**冻结契约的路径与节号**（契约仓的包路径、设计文档的节号），不许写"参考相关实现"。
- **派工前先证伪前提**：读码核对工单写的前提；不符就停下回报 + 给拆法，不硬做、不扩范围。
- **跨仓引用写 `repo:path`**（如 `tellurion:docs/TASKS.md`），不做可点击相对链接。
- **顺序纪律**：同一波次内撞同一批文件的单按单号串行，一单一 commit。