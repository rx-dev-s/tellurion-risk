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
