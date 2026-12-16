# E-V32-1 · 隔夜预算阈值族与「未登记 / 数值不符拒绝启用」判定

- 任务：R-01 `RISK-V2-W1-RULE-CONTRACT-EXT`（`I-V31.P2` + `I-V32.P2`）的 risk 侧
- 验收口径：设计 §3 → `E-V32-1`（`R`）；`go test ./internal/rule -run TestOvernightBudgetParams -v`
- 实现落点：`tellurion-risk:internal/rule/overnight.go`（阈值族与启用闸门）、
  `internal/rule/params.go`（词典词条）、`internal/rule/model.go`（类型词表）
- 契约来源：`contracts v0.11.0` `risk/snapshot.go`（`RuleTypeOvernightBudget = "overnight_budget"`）

## 1. 阈值表（2026-12-16：首版 policy-anchored 阈值集已登记）

| 字段 | 类型 / 取值域 | 单位口径 | 校准状态 | 说明 |
|---|---|---|---|---|
| `threshold_set_version` | string，非空白 | 校准登记键 | 已登记 `ts-2026-12-policy-v1` | 指向一版阈值集；启用时按它查登记表，且数值必须逐字段相等 |
| `exposure_cap_multiplier` | float，`(0, 1]` | 触发后仓位上限乘数（0.5 = 腰斩） | 已登记 `0.5` | 域上界为 1：触发后只许降仓，「>1 = 加仓」在语义上就是错的 |
| `leverage_cap` | float，`> 0` | 触发后总杠杆上限（倍数） | 已登记 `1.0` | 上界归 `parameter_bounds`（V-33）；本仓装配期另拒 `> 1.0`（隔夜降级只降不升） |
| `conservative_default` | string，枚举 `{degrade, halt}`，非必填 | 缺数据降级姿态 | 非数值校准项 | 缺省解析为 `halt`（最保守）；`degrade` 才使用 `0.5` 乘数 |

### 1.1 阈值集定义与取值依据（`ts-2026-12-policy-v1`）

**先说清性质**：这一版是 **policy-anchored（口径锚定）**，**不是** v2 设计要求的「历史分位 +
样本外校准」——本仓没有价格 / 公告样本，事件研究属 `I-V32.P6`（W2，`reports/v2/E-V32-4/event-study.md`
仍未产出）。登记它不等于宣称「已完成实证校准」；它的作用是让本仓能给出一个**版本化、数值明确、
可审计**的降级参数，并由「默认关闭 + 部署显式开关」限制暴露面。

| 取值 | 依据 | 与既有风控口径的关系 |
|---|---|---|
| `exposure_cap_multiplier = 0.5` | 降级姿态的最低对称档（腰斩） | 乘数域来自本仓词典 `(0, 1]`；与出厂 `position_sizing.max_position_weight=0.12` 相乘后，单票隔夜上限降到 `0.06`，仍高于 `min_position_weight=0.02`，不会把组合压到无法分散 |
| `leverage_cap = 1.0` | 「不放大」上界 | 与 `contracts/risk.ParameterBounds.MaxLeverage` 同源（`1 = 不允许杠杆`）；隔夜降级是减风险姿态（ADR-046 D4：只降不升），`> 1` 等于允许加杠杆，装配期直接拒 |
| `conservative_default = halt`（缺省） | 少写一个字段不会少降一档险 | 与 `OvernightBudgetParams` 的缺省解析一致；`halt → ConservativeCapMultiplier=0`，结构性不可表达「缺数据即放行」 |

**启用方式（默认关闭）**：部署显式设置 `RISK_OVERNIGHT_BUDGET_ENABLED=true` 并逐字段给出
`RISK_OVERNIGHT_BUDGET_THRESHOLD_SET_VERSION` / `RISK_OVERNIGHT_BUDGET_EXPOSURE_CAP_MULTIPLIER` /
`RISK_OVERNIGHT_BUDGET_LEVERAGE_CAP`（可选 `RISK_OVERNIGHT_BUDGET_CONSERVATIVE_DEFAULT`）。
半配（只写开关或只写部分阈值）在装配期拒绝启动；数值与登记表不一致同样拒绝。启用后启动时
seed 一条 `global-overnight-budget-v1`（active），快照因此多出 `overnight_budget` 族；
默认关闭时快照仍是出厂四类，`risk_rules_hash` 基线不变。

**为什么是「已登记」而不是某个数字**：v2 设计 §V-32 判据 1 要求阈值由**历史分位 + 样本外校准**
得出。今天只完成了「口径锚定 + 版本登记 + 默认关闭」这一半；实证校准仍未做，不能声称已完成。

## 2. 「未登记 / 数值不符 ⇒ 拒绝启用」判定

判据在 risk 侧唯一实现：`overnight.go` 的 `ValidateForActivation`。

- 校准状态**由登记表派生**，不是快照可自报的字段：`calibratedOvernightThresholdSets` 里
  **版本存在且两个数值逐字段相等**才算已登记（`ts-2026-12-policy-v1` 登记为 `0.5 / 1.0`）。
  写入方在 params 里声称「已校准」不构成证据，否则未校准也能被启用；同一个版本号也不能换数值。
- 未登记 / 数值不符 ⇒ `ValidateForActivation` 返回 `ErrInvalidParams`（→ `400 invalid_params`），
  错误文本点名阈值集版本、当前登记表与补法（`reports/v2/E-V32-4/event-study.md`）。
- 闸门是「查登记表」而非「恒拒」：`TestOvernightBudgetParams/calibrated_threshold_set_passes_the_activation_gate`
  临时登记一个版本后必须放行（用例结束即清理），避免把「未登记拒绝」写成无条件失败。

**现状（2026-12-16）**：首版 policy-anchored 阈值集已登记，因此显式配置且数值一致时**可以**启用；
未登记版本与「登记版本 + 不同数值」仍被拒。默认关闭：不配置 `RISK_OVERNIGHT_BUDGET_*` 时不会
产生任何 `overnight_budget` 规则，core 的降级入口仍是 `not_configured` 语义。
（2026-12-01：闸门已接进 `approve` 路径；2026-12-16：登记表 + 装配期配置校验 + seed 接线。）

## 3. 缺数据不变量（不是放行）

- `conservative_default` 缺省 = `halt`：少写一个字段不会少降一档险。
- `ConservativeCapMultiplier()` 只返回两种值：`halt → 0`（不给新增隔夜敞口）、
  `degrade → 登记乘数 0.5`。**永不返回 1**，「缺数据即放行」在结构上不可表达。
- `DegradeReason()` 供审计/告警复用同一句中文原因，避免作业侧各写一套。

## 4. 验证（实测）

```
go test ./internal/rule -run TestOvernightBudgetParams -v   →  exit code: 0（全部 subtest 全绿）
go test ./internal/rule -run 'TestOvernightBudgetConfig_|TestSeedOvernightBudget_' -v  →  exit code: 0
go test ./cmd/riskservice -run TestOvernightBudgetConfigFromEnv_ -v  →  exit code: 0
go test ./internal/rule -run TestParamsDictionary_OptionalFamiliesPinned -v  →  exit code: 0
go test ./internal/repoguard -run TestV2Evidence -v         →  exit code: 0（本目录已登记）
```

覆盖断言（本任务新增用例钉住）：

- 缺 `threshold_set_version` / 未知键 / `exposure_cap_multiplier` 越出 `(0,1]` / `leverage_cap ≤ 0` /
  `conservative_default` 越出枚举 / 版本串为空 ⇒ 全部 `ErrInvalidParams`（写侧 `Revision.Validate` 同口径）。
- **默认关闭**：`OvernightBudgetConfig{}` ⇒ `SeedOvernightBudget` 不写任何规则，快照无该族
  （`TestOvernightBudgetConfig_DisabledKeepsFamilyAbsent`）。
- **非法配置拒绝**：缺失 / 负数 / `> 1` / `> leverage_cap 上限 1.0` / NaN / Inf / 未登记版本 /
  数值与登记不符 / `degrade` 但乘数 1 / 开关与阈值集半配 ⇒ 全部 `ErrInvalidParams`
  （`TestOvernightBudgetConfig_InvalidRefused`、`TestOvernightBudgetConfigFromEnv_InvalidRefused`）。
- **合法启用**：seed 出 active 规则，快照含 `overnight_budget`，`Calibrated=true`、
  `ValidateForActivation` 放行、`ConservativeCapMultiplier` 为 `0.5`（degrade）或 `0`（halt）
  （`TestOvernightBudgetConfig_EnabledSeedsUsableDegradeDecision`）。
- **一致性**：配置与库内生效值不一致 ⇒ 拒绝启动且不改写已生效规则；同名规则只有 draft ⇒ 拒绝启用。
- 两族同存时 `VersionHash` / `SnapshotHash` 稳定（同输入反复 derive 同值，见 `TestBlacklistEntry`）。

破坏验证（四要素见 `mutation.log`）：把启用闸门改成放行 ⇒ `TestOvernightBudgetParams` 必须红；
逐字节还原后复绿。

## 5. 未覆盖（如实登记）

| 缺口 | 原因 | 重开条件 |
|---|---|---|
| 阈值集的**实证校准** | `I-V32.P6` 事件研究属 W2；本仓没有价格 / 公告样本。今天的 `ts-2026-12-policy-v1` 是 policy-anchored，不是历史分位 + 样本外校准（§1.1） | W2 产出 `reports/v2/E-V32-4/event-study.md` 后，新增版本号（不改本版数值）并登记；本版保持默认关闭直到有实证证据 |
| 阈值**落库**（`risk.rule_*` 表） | ~~`overnight_budget` 不在 `type CHECK` 词表内~~ **已解除（2026-12-01）**：两族已纳入词表，规则能落库；**启用闸门也已接线**（`approve` 调 `ValidateForActivation`，摘掉接线单测/真库腿必红） | 无需再动；本族真正剩余的只有实证校准证据（见上一条） |
| 盘前作业 / 动作 / 缺数据降级执行 | `I-V32.P3`（orch）与 `I-V32.P4/P5`（core）不在本仓、不在 W1 | 由各自仓的任务单承接；本仓只提供阈值真相与启用闸门。**2026-12-16**：本仓侧已可 seed 出 active 族；端到端 `degraded` 仍等 core `governance.overnight_degrade.enabled` |
| 海外盘前可见性 | ADR-049 D5 已裁「未覆盖」（`ingest_time` 不冒充盘前可见） | 不重开，按 ADR 记录接受边界 |
