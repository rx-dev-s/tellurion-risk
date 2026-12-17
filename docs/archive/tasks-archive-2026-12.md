# TASKS 归档 — tellurion-risk（2026-12）

> 本文件是 `docs/TASKS.md` 的月度历史归档，进 git、不删除。归档规则见
> [`README.md`](README.md)：完成 / 关闭项整条移入本目录，`TASKS.md` 只留未完成项；
> 归档文件不参与 CI 校验（链接检查除外），不作为当前依据引用。
>
> 检索：`grep -n "<任务ID>" docs/archive/tasks-archive-2026-12.md`。

## 检索索引

| ID | 标题 | 收口/关闭日期 | 最终落点 | 证据 / 原文 |
|---|---|---|---|---|
| RISK-V3-M1-RISK-EVENTS-DECISION-ID | `risk.risk_events` 的 `decision_id` / `gate` 写入面未定 | 2026-12-16 | 关闭为边界（不加列） | [原文](#task-RISK-V3-M1-RISK-EVENTS-DECISION-ID) |
| `RISK-V36-SINGLE-EQUITY-GUARD` | `E-V36-4` 单权益来源守卫（core 已落 `TestSingleEquitySource`，本仓销单） | 2026-12-01 | 归 core `internal/repoguard`（`c63c7ed`）；本仓只留结论 | [原文](#task-RISK-V36-SINGLE-EQUITY-GUARD) |
| `RISK-V2-W1-RULE-CONTRACT-EXT` | v2 两族可选规则 risk 侧（`governance_blacklist` / `overnight_budget`）+ `E-V31-1`/`E-V32-1` | 2026-12-01 | `27fbc02` | [原文](#task-RISK-V2-W1-RULE-CONTRACT-EXT) |
| `RISK-V2-W2-BLACKLIST-REVIEW` | 治理黑名单复核面（申诉/审批/移除/历史）+ `E-V31-4` | 2026-12-01 | `eee0e2f` | [原文](#task-RISK-V2-W2-BLACKLIST-REVIEW) |
| `RISK-V2-W2-BLACKLIST-READ` | `POST /api/risk/blacklist/resolve`（service-only 内容寻址只读面） | 2026-12-16 | PR #5 / merge `536cc1e` | [原文](#task-RISK-V2-W2-BLACKLIST-READ) |
| `RISK-EVENTS-COVERAGE` | 事件回传链路（`risk_service.events_enabled`）隔离栈一次性验证 | 2026-12-16 | ✅ 隔离栈一次性验证（验完即拆） | [原文](#task-RISK-EVENTS-COVERAGE) |
| §3.2 黑名单复核面四眼 | JWT 复验必测项（第 1 态真服务 7 条 + 补充四眼正证） | 2026-12-16 | ✅ 实测完成（复用 core JWT 全闸栈） | [原文](#task-SECTION-3.2-BLACKLIST-FOUREYES) |
| `E-V31-2` | `I-V31.P4` 订单闸门：黑名单命中买单被拒 | 2026-12-16 | ✅ QA 真栈验收（`422` + `gate`/`rule` + 对照 `201`） | [原文](#task-E-V31-2) |
| `E-V32-3` | `I-V32.P5` 缺数据降级：`conservative_default` 降仓而非放行 | 2026-12-16 | ✅ QA 真栈验收（`200 applied=true` / `posture=halt` / `cap_multiplier=0`） | [原文](#task-E-V32-3) |
| `E-V31-3` | `I-V31.P5` 回测 PIT：按公告时间生效、事后名单回灌即失败 | 2026-12-17 | ✅ B-1 真栈复验（四条判据全过） | [原文](#task-E-V31-3) |

---

## 一、2026-12-16 主任终局收口（10 项评审 1–8 条，risk 腿）

> 来源：主任 2026-12-16 决定。本批只改台账与文档，零业务代码、零 DDL、不改 contracts。
> 原则：关闭项保留重开条件；不把「边界关闭」写成「施工完成」；不把挂起写成通过。

<a id="task-RISK-V3-M1-RISK-EVENTS-DECISION-ID"></a>

### RISK-V3-M1-RISK-EVENTS-DECISION-ID · `risk.risk_events` 的 `decision_id` / `gate` 写入面未定（M1 审计闭环已改走 core 自有表）[P1] ✅ 2026-12-16 边界关闭

> 原登记日期 2026-12-15；来源：core `tellurion:docs/TASKS.md` §七同名条目（2026-12-07 登记，⛔）；
> M1 审计闭环设计 `tellurion-docs:docs/design/v3-0-m1-implementation-design.md` §3.5 相邻节；
> `risk.risk_events` 的 schema owner = 本仓。

- **① 目标（原）**：只登记 `risk.risk_events` 的 `decision_id` / `gate` 两个写入面的裁决待办——三问未决前不加列、不写行、不接生产投递。M1 的「订单 → 决策」身份链由 core 自有表承载，与本仓解耦；本条不进 M1 出口。
- **② 上下文（原，2026-12-15）**：
  - **core 侧已定**：M1 审计闭环改走 `RebalanceDecision.rejected[]`（响应体）+ `quant.decision_ledger`（core 自有表），两处均可复核；`risk.risk_events` 的两列**不进 M1 出口**。core 全仓无 `INSERT INTO risk.*` 先例，对该 schema 只有只读消费。
  - **本仓表现状**：`risk.risk_events` 只有 `run_id / order_id / event_seq / symbol / verdict / reason / payload / event_ts / raw / received_at / actor`，**无 `decision_id`、无 `gate`**（`internal/rule/ddl.go:78-91`）；主键 / 去重键 = `(run_id, order_id, event_seq)`（`docs/db-schema.md:47`）。
  - **本仓接口现状**：`POST /api/risk/events` 的 wire 形状只有 `run_id / order_id / event_seq / symbol? / verdict? / reason? / payload? / ts`（`internal/event/event.go:24-33`、`docs/api-schema.md:286-291`）；未知字段落 `raw`，`actor` 取自鉴权 claims、不由请求体自报；今天**没有** `decision_id` / `gate` 的字段位。
  - **生产者现状**：只有 core 的告警 relay（`verdict:"alert"`，`tellurion:cmd/analysis/wiring/risk_events.go`），装配开关 `risk_service.events_enabled` **出厂 false**（`tellurion:config/analysis-service.yaml`）。即今天没有任何 M1 决策事件流向本表；`monitor/exposure` / `alerts` / `evaluate` 三个只读端点也不消费 `decision_id` / `gate`。
- **③ 最终落点（2026-12-16 主任决定）**：**关闭为边界**。M1 审计闭环已由 core 自有 `quant.decision_ledger` + `RebalanceDecision.rejected[]` 覆盖；**`risk.risk_events` 不加列**（`decision_id` / `gate` 两列不落），本仓零 DDL、零代码。
- **④ 为什么是边界而非施工**：
  - **无写者**：core 已明确不写 `risk.*`；本仓不在同步裁决路径（逐笔裁决留 core，ODR-075 D1；`AGENTS.md` 禁止把逐笔 / 逐 bar 裁决做成远程调用），拿不到 `decision_id` 的生成上下文。
  - **无读者**：`monitor/*` 只读 `verdict='alert'` 的事件投影，不依赖 `decision_id` / `gate`；M1 出口也不读本表。
  - **语义先于列**：取值域 / NULL 语义 / payload 契约未定就加列，等于让非 owner 替本仓定义表语义，或造一张「有列无数据」的死表（先例：`risk.limits` 遗留空表）。
  - **流量为零**：`events_enabled` 出厂 false，加列后没有任何合法写入路径会产生非 NULL 值；先加列只会被误读成「M1 审计已接入本仓」。
- **⑤ 不做什么（原约束）**：不改 `internal/rule/ddl.go`、不加迁移、不改 endpoint / 鉴权策略、不回填历史行、不新增跨 schema 写权限。
- **⑥ 边界**：本条只占本仓 `docs/TASKS.md`；表 / API / 鉴权策略面归本仓，core 侧接线归 `tellurion`；事件总线（若选）须另立跨仓单裁决归属，本单不预设。本仓不改 core 台账、不替 core 建桩。
- **重开条件**：risk 仓就「谁写 / 写哪列 / payload 契约」三问落档成 ADR（含 NULL 与幂等语义），并出现真实写入方与非空读方，迁移与真库用例可复核；或 M1 出口 / 部署明确要求 `risk.risk_events` 承载 `decision_id`。满足后**另立单**施工，本条保持关闭、不自行扩大范围。

> **关闭记录（2026-12-16）**：本条从 `docs/TASKS.md` §一 移入本归档，活跃层只留一行指针。
> core 侧同名登记条目同步关闭并保留重开条件（见 `tellurion:docs/archive/tasks-archive-2026-12.md#task-RISK-V3-M1-RISK-EVENTS-DECISION-ID`）。
> **本条关闭不等于 M1 审计闭环「在 risk 仓完成」**：M1 的可复核面在 core 的 `quant.decision_ledger` 与 `RebalanceDecision.rejected[]`，本仓只声明不承载 `decision_id` / `gate`。

---

## 二、2026-12-16 台账瘦身归档（v2.0 W1/W2 三条 + `E-V36-4` 销单）

> 来源：2026-12-16 台账瘦身（docs-governance）。本批只改台账与文档，零业务代码、零 DDL、不改 contracts；
> 原文逐字搬运，未改写、未重算证据。

<a id="task-RISK-V36-SINGLE-EQUITY-GUARD"></a>

### RISK-V36-SINGLE-EQUITY-GUARD · E-V36-4「risk 内不得重算净值 / 回撤」守卫须落 core 门禁 [P1] ✅ 2026-12-01

- **实测结论（2026-12-01 销单，core `c63c7ed`）**：core 侧已落地 `TestSingleEquitySource`
  （`go test ./internal/repoguard -run TestSingleEquitySource -v`）：扫 `pkg/risk` 17 个生产文件，
  白名单 9 条（「文件 + 行内形态」双限定），产出侧（报告/证据目录）与反向依赖（risk → core 取数）
  恒红。同批修掉本单 `③` 附带的 `TestV2Evidence` R-F 误报（`v2ParseCoverage` 改为只认行首登记条目，
  正文里的 `reports/v2/<E-ID>/…` 证据路径不再被数成第二次登记），反判据已随门禁用例落地。
  本仓侧不再需要跟踪；若将来 core 守卫被移除或白名单被放宽，另立单重开。

- **① 目标**：`E-V36-4`（`I-V36.P1`，ADR-048 D1/D2）建立可红的 `TestSingleEquitySource` 守卫：`pkg/risk/**` 出现「自行派生权益 / 回撤」即红。
- **② 上下文**：判据归口在 core `internal/repoguard`（`go test ./internal/repoguard -run TestSingleEquitySource -v`，设计 §3 原文）；本仓 `internal/repoguard` 只有证据台账（`evidence_test.go`）与 `no_future_access_test.go`，无架构守卫族，且门禁文件归门禁维护者。**本仓不改 core 的 `internal/repoguard/**` 与 `docs/TASKS.md`**。
- **③ 要求**：门禁维护者按 [`docs/requests/core-repoguard-single-equity-source.md`](requests/core-repoguard-single-equity-source.md) 施工（判什么 / 白名单与理由 / 行为侧用例已写全）；**同文稿第二条**附带 `TestV2Evidence` 的 R-F 误报：`v2ParseCoverage` 按整行收 E-ID，正文里写 `reports/v2/<E-ID>/…` 证据路径会被数成二次登记（门禁在惩罚正确写法），需改为只认行首登记条目，附正负反判据；行为侧用例（注入 `Portfolio` 假实现返回 `Equity=0` ⇒ 必须拒绝）随该单在 core `pkg/risk` 落。
- **④ 约束与非目标**：不新增 contracts 规则族；不得把 `ParameterBounds.MaxDrawdownLimit`（阈值）误判为实测回撤；白名单须「文件 + 行内形态」双限定。
- **⑤ 验收**：`TestSingleEquitySource` 真实存在且能红（在 `pkg/risk/checkorder.go` 里把 `view.Equity` 换成本地累加 ⇒ 守卫红）；白名单内只读位形不得误报。
- **⑥ 边界**：守卫与行为用例归 `tellurion`（core）；本仓只登记并提供消费侧事实（本仓不持有权益 / 回撤数据源）。
- **重开条件**：门禁维护者接单并给出守卫文件路径；或 `E-V36-4` 在 core 台账被重新指派。

<a id="task-RISK-V2-W1-RULE-CONTRACT-EXT"></a>

### RISK-V2-W1-RULE-CONTRACT-EXT · v2 两族可选规则（`governance_blacklist` / `overnight_budget`）risk 侧 [P0] ✅ 2026-12-01（`27fbc02`）

> 档 5（v2 门禁）· 来源：`tellurion-docs:docs/design/v2-0-implementation-design.md` §2.2 W1 ⑧⑨（`I-V31.P2` + `I-V32.P2`）、§3 `E-V31-1`/`E-V32-1`；派单：`tellurion:reports/v2-0-w1-dispatch-prep-2026-12-01.md` §8 R-01 step2（B6）；裁决：ADR-046 D1/D2/D4（Accepted 2026-12-01）；前置：W1-01 契约 `v0.11.0` 已发版（本仓 pin 升版 `ee83fc4`）

- **① 目标**：风控快照在冻结四类之外新增两族**可选**规则——`governance_blacklist`（名单真相与审批面在本仓）与 `overnight_budget`（含 `conservative_default`）——本仓能解析、能校验，且该拒的都拒：缺内容寻址字段、未知键、`as_of` 为未来、名单缺原因/缺有效期、阈值未校准，一律 fail-closed。
- **② 上下文（实测 2026-12-01）**：契约半边已随 `contracts v0.11.0` 发版（`risk/snapshot.go` 的 `RuleTypeGovernanceBlacklist`/`RuleTypeOvernightBudget` 与 `ruleTypes`）；本仓改动前 `internal/rule/model.go:26` 的 `ruleTypes` 只有四类、`params.go:43` 的 `paramsByType` 只有旧四类 14 个标量（`ParamKind` 仅 `float`/`int`），无 `blacklist.go`/`overnight.go`；`internal/repoguard` 证据门禁与 `reports/v2/` 骨架由 W1-00 落地（`E-V32-1` 当时登记为未覆盖）。
- **③ 要求**（逐条落地）：① `model.go` 补两族的 `RuleType` 别名与 `ruleTypes` 词条；② `params.go` 新增第三种 `ParamKind=string`（MINOR）与 `Allowed`/`Format` 约束，落两族 8 个词条（`list_id`/`list_version_hash`/`as_of`/`source_policy`；`threshold_set_version`/`exposure_cap_multiplier`/`leverage_cap`/`conservative_default`），**旧四类 14 个标量一字未改**；③ 新增 `blacklist.go`：`BlacklistEntry`（缺原因/缺有效期拒绝入库，`ActiveAt` 以 `[effective_from, expires_at)` 做 PIT 判定）+ `ParseGovernanceListParams`（未知键 fail-closed、`as_of` 不得为未来，时钟显式传入以保持词典纯判定）；④ 新增 `overnight.go`：`OvernightBudgetParams` + `ValidateForActivation`（校准白名单派生「未校准拒绝启用」）+ `ConservativeCapMultiplier`（`halt → 0`，结构性不可表达「缺数据即放行」）；⑤ 证据 `reports/v2/E-V31-1/`、`reports/v2/E-V32-1/` 与 `COVERAGE.md` 登记；⑥ 文档三处同步：`db-schema.md` §7.5、`api-schema.md` §1.1（同名同序）、`ARCHITECTURE.md` 词典口径与 §9.6。
- **④ 约束与非目标**：`DomainSnapshotHash` 域标签保持 `v1`；旧四类语义与 `ValidateScope`（各恰好一条）不变；`Snapshot.Hash()`/`Verify()` 帧结构不变；**不改** `internal/rule/{ddl.go,store.go,service.go,snapshot.go}`（盘前扫描归 W2 `I-V31.P3`）；不写生产快照（先升读者）；不引入 core → risk 运行时依赖；两族不内联全量名单标的（只按 `list_version_hash` 内容寻址）。
- **⑤ 验收（实测 2026-12-01）**：① `go test ./internal/rule -run 'TestBlacklistEntry|TestOvernightBudgetParams' -v` → exit 0（缺 `list_version_hash`/`as_of`/`source_policy` 任一、未知键、`as_of` 未来、hash 非 64 位小写 hex、`source_policy` 非 `fail_closed`、缺原因/缺有效期、阈值越域/未校准启用全部拒绝；两族同存时 `VersionHash`/`SnapshotHash` 稳定）；② `go test ./internal/rule -run TestParamsDictionary` → exit 0（旧 14 标量仍钉死 + 两族词条新钉）；③ `go build ./...`、`go vet ./...`、`go test ./... -count=1` 全绿，`staticcheck v0.8.2 ./...` 0 问题；④ 覆盖率 `internal/rule` 87.6%（改前 87.0%），新增两文件语句覆盖 93.0%；⑤ 破坏验证两轮（改坏即红、逐字节还原复绿，三处 SHA256 实测）：`reports/v2/E-V31-1/mutation.log`（摘掉「缺原因拒绝入库」⇒ `TestBlacklistEntry` 红）、`reports/v2/E-V32-1/mutation.log`（未校准改放行 ⇒ `TestOvernightBudgetParams` 红）；⑥ `go test ./internal/repoguard -run TestV2Evidence -count=1` → exit 0（`E-V32-1` 转正式产物、`E-V31-1` 按设计 `T` 类登记、`UNCOVERED.md` 删除）。
- **⑥ 边界**：本仓 `internal/rule/{model,params,blacklist,overnight}.go` 及其测试、`reports/v2/**`、`docs/{db-schema,api-schema,ARCHITECTURE}.md`；契约形状与发版归 `tellurion-contracts`（`v0.11.0` 已发，本仓只升 pin）；名单事件源归 data `I-V31.P1`，订单闸门/PIT 回测归 core `I-V31.P4/P5`。
- **重开条件（三条未覆盖，如实登记）**：
  1. **落库待 W2（PG CHECK）**：`risk.rule_defs.type` / `risk.rule_revisions.type` 的 `CHECK` 仍只列旧四类（`internal/rule/ddl.go:13`、`:27`），即两族规则**尚不能落 PG**（内存 Store 与快照读路径可用）；改 `ddl.go` 属 W2（新增两族取值 + 迁移三件套），本任务单明列禁改。重开 = W2 立单改 DDL 并同步 `docs/db-schema.md`。
     > 2026-12-01 更新：**第三族 `parameter_bounds` 已可落库**——两条 `DO $$ … $$` 迁移把该取值纳入两张表的 `type CHECK`（旧四类行不受影响、重复执行不报错；真库四态判据 `internal/pgstore/bounds_pg_test.go`，写法见 `docs/db-schema.md` §4/§7.5）。本条剩余部分只指 `governance_blacklist` / `overnight_budget` 两族**仍不可落** `risk.rule_*`；重开条件不变（各自立单放宽词表）。
     > 2026-12-01 更新（第三笔）：**两处闸门已接线**（不只是函数在旁边）：`governance_blacklist.as_of` 不得为未来 → `create`/`update` 写路径拒（时钟取 `Service.Now`，0 行落库、既有行 head/审计不动）；`overnight_budget` 未校准 → `approve` 调 `ValidateForActivation` 拒（错误点名阈值集 / 白名单 / 负责的阈值 / 补法；已 active 的重放保持幂等）。两处各有「摘掉接线必红」的反证用例：`internal/rule` 单测 + 真库腿 `internal/pgstore/families_pg_test.go`。
     > 2026-12-01 更新（同批第二笔）：**`governance_blacklist` / `overnight_budget` 也已落库**，本条「落库待 W2」**整条关闭**（词表 7 值、库侧不缺列，判据 `internal/pgstore/families_pg_test.go`）；当时登记的两处「校验写了没人调」缺口已由第三笔接线关闭。
  2. **阈值校准属 `I-V32.P6`（W2）**：`calibratedOvernightThresholdSets` 为空，任何 `overnight_budget` 阈值集启用都会被 `ValidateForActivation` 拒绝（这是预期行为，不是缺陷）；阈值须由历史分位 + 样本外校准得出。重开 = W2 产出 `reports/v2/E-V32-4/event-study.md` 后把版本登记进白名单，并在 `reports/v2/E-V32-1/thresholds.md` 更新校准状态。
  3. **盘前扫描属 `I-V31.P3~P6` + core `I-V31.P4/P5`**：名单生成、盘前扫描/漏扫告警、订单闸门、PIT 回测、复核与移除流程均未实现；名单条目表与按 `list_version_hash` 的内容寻址存储同样待立数据面单。重开 = 各自仓任务单承接；本仓只提供名单模型与规则参数真相。
     > 2026-12-01 更新：**复核与移除流程已由 `RISK-V2-W2-BLACKLIST-REVIEW` 落地**（名单条目表 + 复核留痕表 + 四端点）；仍未做的是**盘前扫描作业**（`I-V31.P3`）与 **core 侧订单闸门 / PIT 回测**（见 §3.1）。名单版本内容寻址（`list_id` 列 + 按名单过滤派生 hash）已于同日补落，见 §二重开条件 1。

<a id="task-RISK-V2-W2-BLACKLIST-REVIEW"></a>

### RISK-V2-W2-BLACKLIST-REVIEW · v2 治理黑名单复核面（申诉 / 审批 / 移除 / 历史）[P0] ✅ 2026-12-01（`eee0e2f`）

> 档 5（v2 门禁）· 来源：`tellurion-docs:docs/design/v2-0-implementation-design.md` §2.2 W2 ⑰（`I-V31.P3~P6`）、§3 `E-V31-4`（矩阵第 1054 行，类别 `T`）、行 683 落点 `risk:internal/httpapi`；裁决：ADR-046 D4（risk 是名单真相与审批面）；前置：`RISK-V2-W1-RULE-CONTRACT-EXT`（`27fbc02`）已交付名单模型与规则参数

- **① 目标**：误杀可申诉、可移除，且「移除须理由 + 审批」不是自报布尔位——没有理由或没有已批准申诉，**在库层与领域层都落不下去**；复核历史 append-only、可审计；名单入库不得「入库即生效」，也不得靠重放 ingest 复活已移除条目。
- **② 上下文（实测 2026-12-01）**：改动前 `internal/rule/blacklist.go` 只有 `BlacklistEntry` 模型与 `ActiveAt`（`[effective_from, expires_at)` PIT 判定），**没有任何存储**——`ddl.go` 无名单表、`pgstore` 无名单实现；`httpapi` 路由 13 条且与 `policy.go` 双向对拍（少一条即红），无任何 blacklist 路由；`E-V31-4` 在验收矩阵第 1054 行登记为「门禁未建」，建成前不得声称通过。同批 `E-V31-2`（行 681，core `pkg/risk/checkorder.go`）、`E-V31-3`（行 682，core `pkg/backtest`）、`E-V32-3`（行 697，core `pkg/risk`）三条落 core，本仓不越界（见 §3.1）。
- **③ 要求**（逐条落地）：① 新增 `internal/rule/blacklist_review.go`：`BlacklistStore` 端口（带 `Tx` 事务语义）+ Memory 实现 + `BlacklistService{Entry,UpsertEntry,SubmitAppeal,ApproveAppeal,Remove,History}`；② `BlacklistEntry.Validate` 增「公告时间必填」（无公告时间无法做 PIT），`UpsertEntry` 另加两条需时钟/既有状态的判定：`announce_time` 不得为未来（公告未发生不得入名单）、不得把已 `removed` 条目写成 `active`（复活必须走申诉/审批）；③ `ddl.go` 增 `risk.blacklist_entries` + `risk.blacklist_reviews` + 索引（12 → 15 条幂等 DDL），库层用 `CHECK ((kind = 'removal') = (approval_seq IS NOT NULL))` 让「无审批移除」不可表达；④ 新增 `internal/pgstore/blacklist.go`：独立 `BlacklistStore` 类型（`Tx` 复用包级事务骨架 + 事务内 `FOR UPDATE` 行锁），抽出 `inTx(ctx, db, fn)` 避免第二份 BEGIN/ROLLBACK/COMMIT；⑤ `httpapi` 增 4 端点（申诉 / 审批 / 移除 / 历史）+ `policy.go` 4 条（trader / admin / admin / viewer+trader+admin，均不开 `service`）+ 3 个错误码；⑥ `cmd/riskservice` Memory / PG 双模式都装配，未装配则四条路由不注册（不留「端点开着但写不进库」的假面）；⑦ 证据 `reports/v2/E-V31-4/` + `COVERAGE.d/w2-blacklist-review.md` 登记。
- **④ 约束与非目标**：只改 `tellurion-risk`；**不碰** `internal/repoguard/**`；**不改** core（订单闸门 / PIT 回测 / 降仓三条腿挂起，见 §3.1）；`BlacklistEntry.ActiveAt` 语义不变（左闭右开）；不做盘前扫描作业（`I-V31.P3`）与漏扫告警；不给名单条目加 `list_id` / `list_version_hash`（内容寻址随 `I-V31.P3/P5` 立单，见重开条件）；复核端点不开 `service` 角色。
- **⑤ 验收（实测 2026-12-01）**：① 判据 `go test ./internal/httpapi -run TestBlacklistReview -v` → exit 0（缺理由申诉 400 且不落库 / 无审批移除 409 且条目仍 active、历史不多一条 / 自批 409 / 缺理由移除 400 / 移除成功置 `removed` 且申诉+移除去两条历史按 `seq` 升序 / 同一审批二次消费 409 / 未知标的 404 / 非法 `seq` 与未知字段 400 / 空历史编码 `[]`）；② `go test ./internal/rule -run 'TestBlacklistReviewDomain|TestMemoryBlacklistStoreDirect' -v` → exit 0（ingest 缺公告时间与未来公告拒收、重复待决申诉拒、申诉人不得自己移除、ingest 不得复活 removed、Memory Store 端口逐个方法契约）；③ `RISK_TEST_DSN=…tellurion_risk_test go test ./internal/pgstore -count=1 -v` → exit 0（`TestBlacklistReviewOnRealPG` 真库落痕 + `TestMigrationReplay_Integration` 新表可重放）；④ `go build ./...`、`go vet ./...`、`go test ./... -count=1` 全绿；⑤ 覆盖率 total 77.4%（改前 74.6%，门 69），`internal/rule` 88.5%、`internal/httpapi` 90.3%、新增文件 `blacklist_review.go` 语句覆盖 93%+；⑥ 破坏验证两轮（`reports/v2/E-V31-4/mutation.log`，独立临时副本、逐字节还原、三处 SHA256 实测）：摘掉「已批准申诉」闸门 ⇒ 判据红；摘掉「移除理由」校验 ⇒ 判据红；⑦ `go test ./internal/repoguard -run TestV2Evidence -count=1` → exit 0。
- **⑥ 边界**：`internal/rule/{blacklist.go,blacklist_review.go,ddl.go,errors.go}` 及测试、`internal/pgstore/{blacklist.go,blacklist_pg_test.go,pgstore.go,migrate_test.go}`、`internal/httpapi/{api.go,policy.go,blacklist.go,api_test.go,blacklist_review_test.go}`、`cmd/riskservice/main.go`、`reports/v2/**`、`docs/{db-schema,api-schema,ARCHITECTURE}.md`；core 订单闸门/PIT/降仓与 data 名单事件源**不在**本单。
- **重开条件（如实登记）**：
  1. ~~**名单版本内容寻址未落**~~ **已落（2026-12-01 实测）**：`risk.blacklist_entries` 已加 `list_id`（旧行归 `default`，`rule.DefaultBlacklistListID`；列 NOT NULL 且无默认值，漏写被库拒 23502），主键换成 `(list_id, symbol)`；`ListVersion` / `VerifyListVersion` 按 `list_id` 过滤后再派生内容 hash（`list_id` 不参与 hash，但决定哪些条目算这份名单）。判据：内存腿 `TestListVersion_TwoListsDiffer`（两份名单 hash 必须不同、同一 symbol 可同属多名单且互不污染、拿 A 的 hash 验 B 必拒）、`TestListVersion_EntryOrderDoesNotMatter`、`TestListVersion_RequiresListID`；真库腿 `TestBlacklistListIDUpgradeOnRealPG`（退旧形状 → 迁移两遍 → 旧行归 `default`、漏 `list_id` 得 23502、复合主键、三份名单三 hash）。破证：去掉 `list_id` 过滤 ⇒ 两腿同时红（跨名单条目塌成一份、派生时 duplicate symbol 拒）。**摘外键的配套（同日）**：`risk.blacklist_reviews` 自带 `list_id` / `symbol` / `entry_announce_time` 快照，读历史给出 `entry_state`（current/removed/rebuilt/absent/unknown），判据 `TestHistory_RemovedThenRebuiltEntryIsNotClaimed` + 真库腿 `TestBlacklistReviewSnapshotsOnRealPG`（申诉→移除→同 symbol 重建→历史仍指回原来那次；条目消失 → absent 不报错；无快照旧留痕 → unknown）。剩余归 `I-V31.P3/P5` 的是**盘前扫描作业本身**与多名单复核 URL（复核面今天钉在默认名单，见 `docs/db-schema.md` §7.5）。~~原挂起说明：未落 `list_id` / `list_version_hash` 列~~
  2. **订单闸门 / PIT / 缺数据降级三条腿**：归 core，本仓不改；重开条件见 §3.1。
  3. **第 3 态四眼取舍**：`AUTH_INSECURE_EXPOSURE=loopback-published` 下所有调用方 actor 恒为 `open-access`，四眼原则会让审批恒 409（复核不可用）。这是「显式开放鉴权」的已知代价，不是缺陷；要复核就必须配 `JWT_SECRET`。重开 = 若主任要求第 3 态也能复核，须先裁决四眼豁免的口径（本仓不自行放宽）。**真鉴权下的四眼行为已实测（2026-12-16，§3.2）**：在 QA 的 core JWT 全闸栈（risk 第 1 态，`JWT_SECRET` 已配）跑完 7 条与补充四眼正证 —— 申诉/审批/移除/历史、401/403、库内 `removed` + 两条留痕全部符合；其中 trader A 执行审批/移除因 `policy.go` 只开 admin 档先得 `403`（非原文写的 `409`），另以 admin-self 同一 actor 自批/自移实证 `409 blacklist_review_conflict`（四眼）。复核面在第 1 态现可声称已验过；第 3 态下若需复核仍须先裁决四眼豁免口径（本仓不自行放宽）。

<a id="task-RISK-V2-W2-BLACKLIST-READ"></a>

### RISK-V2-W2-BLACKLIST-READ · 按内容哈希读取名单的服务间只读端点（service-only）[P0] ✅ 2026-12-16

> 来源：core 台账 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE`（2026-12-15，🔶）的最后一个装配阻塞——
> core `pkg/risk/governance.go` 的 `ResolveGovernanceSource` 有 `BlacklistReader` 接口，但本仓没有
> 「按 `list_version_hash` 取名单内容」的服务端端点，`E-V31-2` / `E-V31-3` 只能停在 `not_configured`。
> 裁决：ADR-0006 2026-12-16 修订段（新增第三条 service-only 链路）；契约不新增（复用 `contracts/risk.BlacklistList`）。

- **① 目标**：本仓提供 `POST /api/risk/blacklist/resolve`：按 `{list_id, list_version_hash}` 返回该名单条目、
  `resolved_at` 与元数据；hash 与内容不符（含跨名单 hash）返回 404；非 service 角色 403；空名单是合法内容（200 + `[]`）。
- **② 上下文**：名单领域已有 `ListBlacklistEntries(ctx, listID)`（按 symbol 升序）与
  `ListVersion` / `VerifyListVersion`（`internal/rule/blacklist_review.go`），hash 编码委托
  `contracts/risk.BlacklistList.Hash()`；`Hash()` **不含 list_id**（同内容不同名单同 hash）⇒ 端点必须同时收 `list_id`
  才能判「hash 与名单不匹配」。鉴权第 2 态（无 secret）按 HTTP 方法判定写口径（`internal/httpapi/auth.go` 的
  `isWriteRequest`），GET 会自动公开 ⇒ 必须用 POST 才能 fail-closed。
- **③ 要求**（逐条落地）：① `internal/rule/errors.go` 增 `ErrBlacklistListNotFound`；② `BlacklistService.ResolveList(ctx, listID, claimed)`：
  `list_id` 空 → `ErrInvalidParams`；`claimed` 必须 `^[0-9a-f]{64}$`；读条目 → 派生 hash → 不等即 `ErrBlacklistListNotFound`；
  内容编码失败包成普通错误（→500）；返回 `BlacklistList` + `s.now().UTC()`；③ `internal/httpapi/blacklist.go` 增 handler
  与局部 DTO（`{list_id, list_version_hash, entry_count, entries, resolved_at}`，entries nil→`[]`，**不改 contracts**）；
  ④ `api.go` routes() 在 `s.blacklist != nil` 块注册 `POST /api/risk/blacklist/resolve`，`classify` 增
  `ErrBlacklistListNotFound → 404 blacklist_list_not_found`；⑤ `policy.go` 增 `Roles: ["service"]`（service-only，不并列人角色）。
- **④ 约束与非目标**：只读、不写库、不改表、不新增写入口；不开 GET、不开给 viewer / trader / admin；
  不做「按 symbol 查全量名单」的通用读面；不改 contracts；不改 core（客户端与接线在 `tellurion` 同批另一单）。
- **⑤ 验收（实测）**：
  - `go test ./internal/rule -run 'TestResolveList_' -count=1 -v` → exit 0（正确 hash 返回内容 + 服务时钟；未知 hash 与
    跨名单 hash 均 `ErrBlacklistListNotFound`；空名单可寻址；空 `list_id` / 非 64 位小写 hex 一律 `ErrInvalidParams`）；
  - `go test ./internal/httpapi -run 'TestBlacklistResolve_' -count=1 -v` → exit 0（200 内容与 `resolved_at`、
    `entries:[]` 编码、404 且不携带内容、400 六类（缺 / 空白 list_id、缺 hash、短 hash、大写 hash、未知字段、非对象）、
    viewer 403 / 无凭证 401、第 2 态无 secret 503）；
  - `go test ./internal/httpapi -run 'TestPolicy_|TestRouteTableEqualsPolicyTable|TestAuth_' -count=1` → exit 0
    （service 三条声明、service-only 恰好只有 service、路由表 ≡ 策略表、第 2 态写口径含本端点）；
  - `go build ./...` / `go vet ./...` / `gofmt -l .`（无输出）/ `go test ./... -count=1` 全绿。
- **⑥ 边界**：`internal/rule/{errors.go,blacklist_review.go,blacklist_test.go}`、
  `internal/httpapi/{api.go,policy.go,blacklist.go,blacklist_resolve_test.go,policy_test.go,auth_test.go}`、
  `docs/{api-schema.md,ARCHITECTURE.md,TASKS.md}`、`docs/adr/0006-*.md`（追加修订段）、`AGENTS.md`；
  core 侧 `HTTPBlacklistReader` 与四处接线点归 `tellurion` 仓同批单。
- **重开条件**：若 core 需要「按 list_id 读当前版本（不要 hash）」或「按 symbol 查名单归属」，须另立单并先改 ADR-0006
  （当前刻意不提供这两个面）；若第 1 态下 service token 的 subject 形状仍被 kit 判 401（`docs/TASKS.md` QT-42 跨仓缺口），
  本端点的生产可达性随该缺口一起等 kit 放宽，本仓不改机制。

---

## 三、2026-12-16 隔离栈一次性验证收口（`RISK-EVENTS-COVERAGE`）

> 来源：`tellurion-risk:docs/TASKS.md` 重开条件「**仅当**出现「隔离栈一次性验证」需求时重开（临时起隔离 PG + 隔离 core / risk，显式把 `events_enabled` 置 true 跑一轮，验完即拆）；**不以任何部署默认开为前提**」。
> 2026-12-16 按此口径在 QA 环境（单节点 K3s + `qa-ops` 网关）执行一次；验完即拆，未改任何业务代码、未改部署默认值。

<a id="task-RISK-EVENTS-COVERAGE"></a>

### RISK-EVENTS-COVERAGE · 事件回传链路（`risk_service.events_enabled`）未覆盖 [P2] ✅ 2026-12-16（隔离栈一次性验证）

- **① 目标**：把「core 打开 `risk_service.events_enabled` → 事件投递到本仓 `/api/risk/events`」这条链真跑一次。
- **② 上下文**：出厂 `events_enabled=false`（`tellurion:config/analysis-service.yaml:211`），本仓 `internal/httpapi/monitor.go` 的 `configured:false` 分支与 `api.go` 的「本仓看不见 core 的开关」注释都说明这条链默认不在场上；`SVC-RISK-G3` 只验证了告警 outbox 的 `pending → sent / failed`，**没有**验证 core 真把事件 POST 过来。
- **③ 要求**：① 真栈打开 `events_enabled=true`，跑一次告警事件从 core outbox 到本仓落库；② 覆盖 401 / 超限 / 重投三种边界；③ 结果写进本节或另立收口记录。
- **④ 约束与非目标**：不改报文形状与状态词表；不引入 MQ。
- **⑤ 验收**：本仓侧能看到 core 投递的真实事件行；破坏验证 = 关掉开关 ⇒ 本仓 `/monitor` 报 `configured:false`。
- **⑥ 边界**：接收面归本仓；投递面归 `tellurion`（`cmd/analysis/wiring/risk_events.go`）。
- **重开条件**：**仅当**出现「隔离栈一次性验证」需求时重开（临时起隔离 PG + 隔离 core / risk，显式把 `events_enabled` 置 true 跑一轮，验完即拆）；**不以任何部署默认开为前提**。
- **挂起决定（2026-12-16，主任决定）**：**继续挂起，当前无启用计划**。`risk_service.events_enabled` 出厂仍为 `false`（`tellurion:config/analysis-service.yaml`），本仓与部署清单无任何默认开的覆盖；本条不计开放项、不占施工槽。挂起时间更新至 **2026-12-16**。
- **最近复核（2026-11-30）：不成立**。出厂默认仍是关——`tellurion:config/analysis-service.yaml:213` 为 `events_enabled: false`（`:196` 的注释同口径：「`events_enabled=false` ⇒ 不注册通道，本部署视为未接入 risk 服务」），仓内示例/部署清单也无任何默认开的覆盖 ⇒ 事件回传链路仍未被任何部署的真实流量覆盖。

> **收口记录（2026-12-16，QA 隔离栈一次性验证，验完即拆；证据 `~/qa-evidence/2026-12-16/05-risk-events-coverage.log`）**
>
> - **隔离环境**：`qa-ops` `create_env risk-events-1216` → 隔离库 `env_risk_events_1216`（TTL 7200s）；隔离 broker mock（`brokergateway -mock-prices 600000.SH=10`）；隔离 risk（`riskservice`，QA 真 `JWT_SECRET` ⇒ 全闸，`RISK_EVENTS_EXPECTED=true`）；隔离 core（`analysis-service`，指向隔离库/隔离 risk/隔离 broker，`RISK_SERVICE_EVENTS_ENABLED=true`、`RISK_SERVICE_EVENTS_RELAY_INTERVAL=1s`）；service / admin / viewer 令牌均为用 QA 真 `JWT_SECRET` 现签。
> - **① 真实事件链（core outbox → 本仓落库）**：隔离 broker 市价买入 `600000.SH` 2,100,000 股 @10 ⇒ 单票仓位 21% > 20%；`POST /api/alerts/force-check`（admin）⇒ `quant.alert_outbox` 行 `pending:0 → sent:0`（约 1s 内）⇒ relay `POST /api/risk/events`（service 真 JWT）返回 `accepted:1` ⇒ `risk.risk_events` 1 行（`run_id=core:alert-loop`、`reason=position_concentration`）；`GET /api/risk/monitor/alerts` 返回 `configured:true` 且含该告警（`count:1`）。
> - **② 三种边界**：**401** = 无 token / 非法 token 均 `401 unauthenticated`；**超限** = body > 1 MiB ⇒ `400 invalid_params`（`http: request body too large`），限流 300 并发 ⇒ 226×200 + 74×`429 rate_limited` + `Retry-After: 1`；**重投** = 同一事件原样重发 ⇒ `accepted:0 duplicates:1`，`risk.risk_events` 行数 1→1（未重复落库）。
> - **③ 破坏验证（关开关）**：重起隔离 risk，`RISK_EVENTS_EXPECTED=false` ⇒ `GET /api/risk/monitor/alerts` 返回 `configured:false`。
> - **验后清理**：进程全杀、`destroy_env risk-events-1216` 已拆库；未触碰共享 QA 部署与 `tellurion:config/analysis-service.yaml`（出厂仍 `false`）。
> - **口径**：本条 ✅ 仅指「隔离栈一次性验证已收口」；**不构成生产启用**，生产默认仍关闭，将来要默认开启须另立单。

---

## 四、2026-12-16 §3.2 黑名单复核面四眼实测归档

> 来源：`docs/TASKS.md` §3.2（2026-12-01 登记，2026-12-16 实测 ✅）。按「完成即归档」规则
> 逐字移入，未改写、未重算证据；活跃层只留指针。证据日志在 QA 主机
> `~/qa-evidence/2026-12-16/03-risk-3.2-jwt-foureyes.log`（未打印任何 token 值）。

<a id="task-SECTION-3.2-BLACKLIST-FOUREYES"></a>

### 3.2 JWT 复验必测项：黑名单复核面的四眼（与 core「配 `JWT_SECRET` 后全闸复验」联动）✅ 2026-12-16

**状态：✅ 已实测完成（2026-12-16 回填；结果见下方「实测」、`reports/v2/E-V31-4/review.md` §4；原「复核面重开条件 3」已随 `RISK-V2-W2-BLACKLIST-REVIEW` 归档，见 [`#task-RISK-V2-W2-BLACKLIST-REVIEW`](#task-RISK-V2-W2-BLACKLIST-REVIEW) 的重开条件 3）。**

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

> **归档记录（2026-12-16）**：本条从 `docs/TASKS.md` §3.2 移入本归档，活跃层只留指针。
> 归档不改变结论：第 1 态 7 条全绿 + 补充四眼正证；两处契约校正（trader A 审批/移除 `403` 而非 `409`）
> 以实跑为准。第 3 态（无 secret）下四眼仍不可用，这是显式开放鉴权的已知代价，未放宽策略。

---

## 五、2026-12-16 QA 真栈验收收口（§3.1 的 `E-V31-2` / `E-V32-3`）

> 来源：`docs/TASKS.md` §3.1 两行（2026-12-01 登记）。依据用户本地 QA 环境「QA 真栈验收报告 2026-12-16」；
> 本批只改台账与文档，零业务代码、零 DDL、不改 contracts。证据按报告原文引用，本仓不复制 QA 主机日志路径。
> 归档不改变边界：`E-V31-2` 的订单闸门实现与 `E-V32-3` 的降级执行**都在 core**（`tellurion`），
> 本仓只提供名单真相 / 阈值集与读取面。

<a id="task-E-V31-2"></a>

### E-V31-2 · `I-V31.P4` 订单闸门（黑名单命中买单被拒）✅ 2026-12-16

| 项 | 原文 |
|---|---|
| 设计点 | `I-V31.P4` 订单闸门 |
| 归属仓 / 落点 | `tellurion:pkg/risk/checkorder.go` |
| 设计判据 | 命中黑名单的**买单被拒**；名单缺失或 `list_version_hash` 不符 → fail-closed |
| 重开条件（原） | core 用该端点实现 `HTTPBlacklistReader` 并接进 `ResolveGovernanceSource`，加 `go test ./pkg/risk -run TestBlacklistGate -v` |

**收口证据（QA 真栈验收报告 2026-12-16）**：

- **名单**：`gov-qa-applylimits-1216`，`list_version_hash` 与名单内容自洽（内容寻址可解析）。
- **命中（被拒）**：`600000.SH` 买单 → `422`、`code=risk_rejected`、`gate=blacklist`、`rule=blacklist`；
  错误文案含 `list_id`、公告时间与生效时间。
- **对照（放行）**：不在名单的 `300750.SZ` 买单 → `201`。
- **装配**：core 启动日志 `governance_blacklist_order_gate:"wired"`，`blacklist_source` 指向本仓
  `POST /api/risk/blacklist/resolve`。
- **判据口径**：「`422` + `gate`/`rule` 双字段 + 对照 `201`」三件在同一次真栈运行里同时出现才判通过；
  只有 `201` 或只有报错文案都不算。
- **未覆盖（如实登记）**：本轮未单独演练「名单缺失 / `list_version_hash` 不符 ⇒ fail-closed」负例；
  该负例仍由 core 用例与后续复验覆盖，不因本条 ✅ 视为已验。

> **归档记录（2026-12-16）**：从 `docs/TASKS.md` §3.1 表行移入，活跃层只留 ✅ 指针。

<a id="task-E-V32-3"></a>

### E-V32-3 · `I-V32.P5` 缺数据降级（`conservative_default` 降仓而非放行）✅ 2026-12-16

| 项 | 原文 |
|---|---|
| 设计点 | `I-V32.P5` 缺数据降级 |
| 归属仓 / 落点 | `tellurion:pkg/risk` |
| 设计判据 | 盘前作业缺数据 → 执行 `conservative_default` **降仓而非放行**，且降级原因可审计 |
| 重开条件（原） | 本仓侧已满足（阈值集登记 + 显式启用 + 默认关闭）；剩余 = core 打开 `governance.overnight_degrade.enabled` 后补跑一条 `degraded` 证据行 |

**收口证据（QA 真栈验收报告 2026-12-16）**：

- **启用前（两条前置都实测到）**：`409 overnight_not_configured`（快照无 `overnight_budget` 族）与
  `503 overnight_degrade_disabled`（core 开关关闭）。
- **按本仓阈值集启用后**：core 调 `POST /api/risk/overnight_degrade` → `200`、`applied=true`、
  `posture=halt`、`cap_multiplier=0`、`threshold_set_version=ts-2026-12-policy-v1`、`pre=0.12` → `post=0`。
- **快照**：`POST /api/risk/resolve` 返回的快照含 `global-overnight-budget-v1`（revision 1、scope `global`、
  type `overnight_budget`、参数与基线一致、`active`、`version_hash=d2069d46…`）。
- **复跑**：不再出现 `503` / `409`。
- **判据口径**：`posture=halt` + `cap_multiplier=0` 即「降仓而非放行」；`pre=0.12 → post=0` 是同一次调用的
  前后值，不是推算值。
- **未覆盖（如实登记）**：本次真栈取的是该阈值集的 `halt` 姿态，`degrade → 0.5` 中间档未单独取证；
  「降级原因可审计」的审计行未在本轮证据集中单列，不扩写为已验。

> **归档记录（2026-12-16）**：从 `docs/TASKS.md` §3.1 表行移入，活跃层只留 ✅ 指针。

---

## 六、2026-12-17 B-1 真栈复验收口（§3.1 的 `E-V31-3`）

> 来源：`docs/TASKS.md` §3.1 表行（2026-12-01 登记）。依据用户 2026-12-17 提供的 B-1 真栈复验报告；
> 本批只改台账与归档，零业务代码、零 DDL、不改 contracts。归档不改变边界：`E-V31-3` 的回测 PIT 与
> 事件内核开仓闸门实现都在 core（`tellurion`），本仓只提供名单真相 / 内容寻址读取面。

<a id="task-E-V31-3"></a>

### E-V31-3 · `I-V31.P5` 回测 PIT（按公告时间生效，事后名单回灌即失败）✅ 2026-12-17

| 项 | 原文 |
|---|---|
| 设计点 | `I-V31.P5` 回测 PIT |
| 归属仓 / 落点 | `tellurion:pkg/backtest`（事件内核路径 `pkg/event`，名单判定 `pkg/risk/blacklist_pit.go`） |
| 设计判据 | **按公告时间生效**：事后名单回灌历史 → 测试红 |
| 重开条件（原） | 在可回放历史窗口的隔离栈跑一轮 `AttachBlacklistPIT`（事后名单回灌历史，判据须能红）与 run 起点守卫；两项都过 ⇒ 转 ✅ 归档，缺任一项 ⇒ 保持 🔶 |

**收口证据（B-1 真栈复验报告 2026-12-17）**：

- **栈与库**：core `a3e9bd2`（`k3_after` / `event_kernel`）、risk `8cc0214`、data `ae884a4`；隔离库 `env_v31e_1218`；5 条 run 全 `event_kernel`（报告未逐条列出 run id，此处不补造）。
- **① 公告后**：`600000.SH` 公告时间 2026-11-10 15:00，窗口 2026-11-01..2026-11-20；2026-11-11 起 0 成交，日志 `Open skipped: symbol blocked by governance blacklist`。
- **② 公告前**：`000001.SZ` 公告时间 2026-11-15；2026-11-03 买入成交 4200 股。
- **③ 起点守卫**：`as_of=2026-11-15`、首回放日 2026-11-02 ⇒ HTTP 400，点名首回放日与名单 id，未落 run。
- **④ 回灌**：`000001.SZ` 公告时间改到 2026-11-02 后，同一笔 2026-11-03 买入 0 成交；与回灌前 4200 股不同。
- **判据口径**：四条判据全过；公告后拦截 + `Open skipped` 日志、公告前放行成交、起点守卫 400 不落 run、回灌改变结果四件同时成立。
- **遗留观察（另行核查，不作为本单判据）**：同一内容寻址 run id 重发时响应与 DB metrics 不一致，另行核查，不改变本条 ✅ 结论。

> **归档记录（2026-12-17）**：从 `docs/TASKS.md` §3.1 表行移入，活跃层保留 ✅ 指针行；同批 core 父单 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 收口归档。
