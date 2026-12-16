package rule

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

// 本文件是 v2 隔夜风险预算（V-32 / ADR-046 D1/D4）在 risk 侧的阈值族。
//
// 边界：risk 只承载**阈值真相与校准状态**；盘前作业、动作与缺数据降级执行
// 在 orch / core（W2 的 `I-V32.P3` / `core I-V32.P4/P5`）。家族解析与校验不做 I/O、不读时钟；
// 只有显式启用时的 seed（`SeedOvernightBudget`）走 Store 事务。
//
// 核心判据（E-V32-1）：**阈值集未登记 ⇒ 拒绝启用**。校准状态不是注释里的口号，
// 而是登记表比对的结果：版本存在且数值逐字段相等，才允许 active。今天登记的是首版
// policy-anchored 阈值集（`ts-2026-12-policy-v1`）；实证校准（`I-V32.P6` 事件研究）仍未做，
// 因此启用必须由部署显式打开，且默认关闭。

// 缺数据降级姿态。两种都只降不升，禁止出现「放行」类取值（ADR-046 D4）。
const (
	// OvernightConservativeDegrade 按 `exposure_cap_multiplier` 降仓。
	OvernightConservativeDegrade = "degrade"
	// OvernightConservativeHalt 不给新增隔夜敞口（最保守）。
	OvernightConservativeHalt = "halt"
)

// DefaultOvernightConservative 是 `conservative_default` 缺省时的取值：
// 取最保守姿态，避免「少写一个字段 = 少降一档险」。
const DefaultOvernightConservative = OvernightConservativeHalt

// CalibratedOvernightThresholdSetV1 是首版阈值集的登记键。
//
// 它**不是**「历史分位 + 样本外校准」的产物：本仓没有价格 / 公告样本，事件研究属
// `I-V32.P6`（W2，`reports/v2/E-V32-4/event-study.md` 仍未产出）。本版是
// **口径锚定（policy-anchored）**阈值集：取值只锚在既有风控口径与契约域上（见
// `reports/v2/E-V32-1/thresholds.md` §1.1），并以「默认关闭 + 显式开关」限制风险。
// 因此它允许被启用，但不等于「已完成实证校准」；需要实证阈值时另立新版本，不改本版数值。
const CalibratedOvernightThresholdSetV1 = "ts-2026-12-policy-v1"

// overnightThresholdSet 是一版已登记阈值集的数值。
//
// 版本号不能单独当证据：登记项是「版本 + 数值逐字段相等」。否则同一个版本号可以被
// 挂上任意数字，「已校准」就退化成一句自报。
type overnightThresholdSet struct {
	ExposureCapMultiplier float64
	LeverageCap           float64
}

// calibratedOvernightThresholdSets 是阈值集登记表（V-32 判据 1）。
//
// 今天只有一条 policy-anchored 版本；未登记的版本与「登记版本 + 不同数值」都会在
// `ValidateForActivation` 被拒。往这里加条目 = 提交可复现的校准证据并新增版本号，
// 不是改一个常量就把任意阈值集打开。
var calibratedOvernightThresholdSets = map[string]overnightThresholdSet{
	CalibratedOvernightThresholdSetV1: {
		ExposureCapMultiplier: 0.5,
		LeverageCap:           1.0,
	},
}

// OvernightBudgetParams 是 `overnight_budget` 家族 params 的强类型视图。
//
// `Calibrated` 是**解析结果携带的判定**（由白名单派生），不是快照里可自报的字段：
// 写入方声称「已校准」不构成证据，否则未校准也能被启用。
type OvernightBudgetParams struct {
	ThresholdSetVersion   string
	ExposureCapMultiplier float64
	LeverageCap           float64
	ConservativeDefault   string
	Calibrated            bool
}

// ParseOvernightBudgetParams 解析并校验 `overnight_budget` 的 params。
//
// 词典（键集合 / 必填 / 取值域 / 枚举）由 params.go 唯一裁定；本函数补两条：
// 缺省 `conservative_default` 取最保守姿态，并按白名单派生校准状态。
func ParseOvernightBudgetParams(raw json.RawMessage) (OvernightBudgetParams, error) {
	canonical, err := canonicalParams(raw)
	if err != nil {
		return OvernightBudgetParams{}, err
	}
	if err := validateParams(RuleTypeOvernightBudget, canonical); err != nil {
		return OvernightBudgetParams{}, err
	}
	var wire struct {
		ThresholdSetVersion   string  `json:"threshold_set_version"`
		ExposureCapMultiplier float64 `json:"exposure_cap_multiplier"`
		LeverageCap           float64 `json:"leverage_cap"`
		ConservativeDefault   *string `json:"conservative_default"`
	}
	// 键集合与类型已由词典拒过，这里解码不会失败；不吞错，仍显式返回。
	if err := json.Unmarshal(canonical, &wire); err != nil {
		return OvernightBudgetParams{}, fmt.Errorf("%w: overnight_budget params: %v", ErrInvalidParams, err)
	}
	posture := DefaultOvernightConservative
	if wire.ConservativeDefault != nil {
		posture = *wire.ConservativeDefault
	}
	p := OvernightBudgetParams{
		ThresholdSetVersion:   wire.ThresholdSetVersion,
		ExposureCapMultiplier: wire.ExposureCapMultiplier,
		LeverageCap:           wire.LeverageCap,
		ConservativeDefault:   posture,
	}
	// 校准状态由登记表派生：版本存在**且数值逐字段相等**才算已校准。
	if set, ok := calibratedOvernightThresholdSets[p.ThresholdSetVersion]; ok {
		p.Calibrated = set.ExposureCapMultiplier == p.ExposureCapMultiplier &&
			set.LeverageCap == p.LeverageCap
	}
	return p, nil
}

// ValidateForActivation 是启用闸门：阈值集未登记或数值与登记值不符即拒绝启用（fail-closed）。
//
// 判据来自登记表而不是调用方声明；错误复用 ErrInvalidParams（→ 400 invalid_params），
// 保持本仓错误码词表不变。错误文本要对 operator 有用：点名阈值集版本、当前登记状态、
// 这条版本负责哪些阈值、以及补法——只抛「未校准」会让人不知道该去登记什么。
func (p OvernightBudgetParams) ValidateForActivation() error {
	if p.ThresholdSetVersion == "" {
		return fmt.Errorf("%w: overnight_budget threshold_set_version is required", ErrInvalidParams)
	}
	set, ok := calibratedOvernightThresholdSets[p.ThresholdSetVersion]
	if !ok {
		return fmt.Errorf(
			"%w: overnight_budget 阈值集未登记，拒绝启用：threshold_set_version=%q 不在校准白名单"+
				"（当前已登记阈值集：%s）；该版本负责的阈值：%s；"+
				"补法：先按历史分位 + 样本外校准产出 reports/v2/E-V32-4/event-study.md，"+
				"再把该版本与数值登记进 calibratedOvernightThresholdSets（internal/rule/overnight.go）；"+
				"登记前该规则只能停在 draft/approved，不得 active",
			ErrInvalidParams, p.ThresholdSetVersion,
			calibratedThresholdSetsDesc(), strings.Join(overnightThresholdFields, " / "))
	}
	if p.ExposureCapMultiplier != set.ExposureCapMultiplier || p.LeverageCap != set.LeverageCap {
		return fmt.Errorf(
			"%w: overnight_budget 阈值与已登记数值不符，拒绝启用：threshold_set_version=%q 登记值"+
				" exposure_cap_multiplier=%v / leverage_cap=%v，本次请求 %v / %v；"+
				"同一个 threshold_set_version 不得换数值（改阈值 = 新版本号 + 新校准登记，"+
				"登记表 calibratedOvernightThresholdSets 见 internal/rule/overnight.go）",
			ErrInvalidParams, p.ThresholdSetVersion,
			set.ExposureCapMultiplier, set.LeverageCap,
			p.ExposureCapMultiplier, p.LeverageCap)
	}
	return nil
}

// overnightThresholdFields 是阈值集版本负责的字段（错误文本用；与 params.go 词典同名）。
var overnightThresholdFields = []string{
	"exposure_cap_multiplier",
	"leverage_cap",
	"conservative_default",
}

// calibratedThresholdSetsDesc 把登记表渲染成人可读的一句话（空 = 空集，不是「未设置」）。
// 排序后再拼，保证同一状态永远同一串文本（错误文本要可对拍）。
func calibratedThresholdSetsDesc() string {
	if len(calibratedOvernightThresholdSets) == 0 {
		return "空集（尚无任何阈值集登记）"
	}
	sets := make([]string, 0, len(calibratedOvernightThresholdSets))
	for version := range calibratedOvernightThresholdSets {
		sets = append(sets, version)
	}
	slices.Sort(sets)
	for i, version := range sets {
		set := calibratedOvernightThresholdSets[version]
		sets[i] = fmt.Sprintf("%s(exposure_cap_multiplier=%v, leverage_cap=%v)",
			version, set.ExposureCapMultiplier, set.LeverageCap)
	}
	return strings.Join(sets, ", ")
}

// DegradeReason 是给作业侧的中文原因串（审计与告警复用同一句话，避免各写一套）。
func (p OvernightBudgetParams) DegradeReason() string {
	if p.ConservativeDefault == OvernightConservativeHalt {
		return "隔夜数据缺失：按 conservative_default=halt 不给新增隔夜敞口（不是放行）"
	}
	return fmt.Sprintf("隔夜数据缺失：按 conservative_default=degrade 将仓位上限乘数降为 %v（不是放行）",
		p.ExposureCapMultiplier)
}

// ConservativeCapMultiplier 是缺数据时的仓位上限乘数（W2 作业侧的唯一入口）。
//
// halt = 0（不新增敞口），degrade = 配置乘数。两分支都不会返回 1（放行）——
// 「缺数据即放行」在结构上不可表达。
func (p OvernightBudgetParams) ConservativeCapMultiplier() float64 {
	if p.ConservativeDefault == OvernightConservativeHalt {
		return 0
	}
	return p.ExposureCapMultiplier
}

// ── 部署配置：显式阈值集 + 独立启用开关 ─────────────────────────────

// OvernightBudgetRuleID 是配置启用时 seed 的规则 id（global scope）。
//
// 与出厂四类规则分开：默认关闭的部署不会多出这条规则，`risk_rules_hash` 基线
// （`84a95d7d…`）不受影响；只有显式启用才改变快照内容。
const OvernightBudgetRuleID = "global-overnight-budget-v1"

// OvernightBudgetMaxLeverageCap 是隔夜降级杠杆上限的硬上界。
//
// 口径与 `contracts/risk.ParameterBounds.MaxLeverage` 同源：1 = 不允许放大。
// 隔夜降级是**减风险**姿态（ADR-046 D4：只降不升），杠杆上限 > 1 等于允许加杠杆，
// 与「降级」语义矛盾，因此在装配期直接拒，不留给运行期解释。
const OvernightBudgetMaxLeverageCap = 1.0

// OvernightBudgetConfig 是部署侧对 `overnight_budget` 的**显式**配置。
//
// 两个原则：
//   - 启用开关与阈值集分开：没有「一个 true 就套一组魔数」的路径，数值必须逐字段给出；
//   - 关闭时阈值集必须整体缺省：半配（只写版本 / 只写一个数值）是意图不明，装配期拒绝，
//     不静默忽略——否则运维以为改了阈值，实际进程按默认关闭跑。
type OvernightBudgetConfig struct {
	Enabled               bool
	ThresholdSetVersion   string
	ExposureCapMultiplier *float64
	LeverageCap           *float64
	ConservativeDefault   string
}

// JSON 把已解析的阈值集渲染成规则 params（四个键与 params.go 词典同名）。
//
// 不直接 marshal OvernightBudgetParams：它带着 `Calibrated` 这个派生字段，
// 落进 params 会变成「写入方自报已校准」——正是本文件禁止的事。
func (p OvernightBudgetParams) JSON() (json.RawMessage, error) {
	raw, err := json.Marshal(struct {
		ThresholdSetVersion   string  `json:"threshold_set_version"`
		ExposureCapMultiplier float64 `json:"exposure_cap_multiplier"`
		LeverageCap           float64 `json:"leverage_cap"`
		ConservativeDefault   string  `json:"conservative_default"`
	}{
		ThresholdSetVersion:   p.ThresholdSetVersion,
		ExposureCapMultiplier: p.ExposureCapMultiplier,
		LeverageCap:           p.LeverageCap,
		ConservativeDefault:   p.ConservativeDefault,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: overnight_budget params: %v", ErrInvalidParams, err)
	}
	return raw, nil
}

// Params 校验配置并转成 family params。任何非法配置都返回 error（装配期拒绝启动）。
//
// 校验顺序：开关一致性 → 必填/有限值 → 词典（键集与取值域）→ 与既有上限比较 →
// 跨字段矛盾 → 校准登记表。词典仍是取值域的唯一真相，这里不另抄一份域。
func (c OvernightBudgetConfig) Params() (OvernightBudgetParams, error) {
	version := strings.TrimSpace(c.ThresholdSetVersion)
	posture := strings.TrimSpace(c.ConservativeDefault)
	if !c.Enabled {
		if version != "" || c.ExposureCapMultiplier != nil || c.LeverageCap != nil || posture != "" {
			return OvernightBudgetParams{}, fmt.Errorf(
				"%w: overnight budget 未启用（RISK_OVERNIGHT_BUDGET_ENABLED=false）却配置了阈值集"+
					"（version=%q multiplier=%v leverage_cap=%v conservative_default=%q）；"+
					"启用开关与阈值集必须一致：要么都配并启用，要么都不配",
				ErrInvalidParams, version, c.ExposureCapMultiplier, c.LeverageCap, posture)
		}
		return OvernightBudgetParams{}, nil
	}
	if version == "" {
		return OvernightBudgetParams{}, fmt.Errorf(
			"%w: overnight budget 已启用但缺 RISK_OVERNIGHT_BUDGET_THRESHOLD_SET_VERSION", ErrInvalidParams)
	}
	if c.ExposureCapMultiplier == nil {
		return OvernightBudgetParams{}, fmt.Errorf(
			"%w: overnight budget 已启用但缺 RISK_OVERNIGHT_BUDGET_EXPOSURE_CAP_MULTIPLIER", ErrInvalidParams)
	}
	if c.LeverageCap == nil {
		return OvernightBudgetParams{}, fmt.Errorf(
			"%w: overnight budget 已启用但缺 RISK_OVERNIGHT_BUDGET_LEVERAGE_CAP", ErrInvalidParams)
	}
	for name, v := range map[string]float64{
		"exposure_cap_multiplier": *c.ExposureCapMultiplier,
		"leverage_cap":            *c.LeverageCap,
	} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return OvernightBudgetParams{}, fmt.Errorf(
				"%w: overnight budget %s 必须是有限值，得到 %v", ErrInvalidParams, name, v)
		}
	}
	// 词典是键集与取值域的唯一真相：先用 canonical params 过一遍写侧校验，
	// 再补本族的两条跨字段约束与校准登记表判定。
	raw, err := json.Marshal(struct {
		ThresholdSetVersion   string  `json:"threshold_set_version"`
		ExposureCapMultiplier float64 `json:"exposure_cap_multiplier"`
		LeverageCap           float64 `json:"leverage_cap"`
		ConservativeDefault   string  `json:"conservative_default,omitempty"`
	}{
		ThresholdSetVersion:   version,
		ExposureCapMultiplier: *c.ExposureCapMultiplier,
		LeverageCap:           *c.LeverageCap,
		ConservativeDefault:   posture,
	})
	if err != nil {
		return OvernightBudgetParams{}, fmt.Errorf("%w: overnight_budget params: %v", ErrInvalidParams, err)
	}
	p, err := ParseOvernightBudgetParams(raw)
	if err != nil {
		return OvernightBudgetParams{}, err
	}
	if p.LeverageCap > OvernightBudgetMaxLeverageCap {
		return OvernightBudgetParams{}, fmt.Errorf(
			"%w: overnight budget leverage_cap=%v 超过既有上限 %v"+
				"（隔夜降级只降不升；上界口径同 contracts/risk.ParameterBounds.MaxLeverage，1 = 不放大）",
			ErrInvalidParams, p.LeverageCap, OvernightBudgetMaxLeverageCap)
	}
	if p.ConservativeDefault == OvernightConservativeDegrade && p.ExposureCapMultiplier >= 1 {
		return OvernightBudgetParams{}, fmt.Errorf(
			"%w: overnight budget conservative_default=degrade 与 exposure_cap_multiplier=%v 矛盾："+
				"degrade 必须真的降仓（乘数 < 1），乘数 1 = 不降仓",
			ErrInvalidParams, p.ExposureCapMultiplier)
	}
	if err := p.ValidateForActivation(); err != nil {
		return OvernightBudgetParams{}, err
	}
	return p, nil
}

// SeedOvernightBudget 把显式配置的阈值集落成 active 规则（幂等、不覆盖人工改动）。
//
//   - 未启用 ⇒ 不写任何规则，快照里没有该族（core 仍得到「未配置」语义）；
//   - 已启用 + 配置非法 ⇒ 返回 error，由进程入口拒绝启动（不静默回退）；
//   - 规则不存在 ⇒ 同一事务内 create + approve，终态 active；
//   - 规则已 active ⇒ 不覆盖；但**必须与配置逐字段一致**且仍是可用阈值集，
//     否则拒绝启动（配置与库内生效值互相矛盾时，选谁都是静默回退）；
//   - 规则存在但没有 active revision ⇒ 拒绝启动（启用不可达）。
func (s *Service) SeedOvernightBudget(ctx context.Context, cfg OvernightBudgetConfig) (SeedReport, error) {
	report := SeedReport{Created: []string{}, Skipped: []string{}}
	params, err := cfg.Params()
	if err != nil {
		return report, err
	}
	if !cfg.Enabled {
		return report, nil
	}
	raw, err := params.JSON()
	if err != nil {
		return report, err
	}
	var created bool
	err = s.store.Tx(ctx, func(st Store) error {
		def, err := st.GetDefinition(ctx, OvernightBudgetRuleID)
		switch {
		case errors.Is(err, ErrRuleNotFound):
			if _, _, _, err := s.create(ctx, st, CreateRequest{
				RuleID: OvernightBudgetRuleID,
				Scope:  ScopeGlobal,
				Type:   RuleTypeOvernightBudget,
				Params: raw,
				Description: "配置启用：隔夜缺数据降级阈值集" +
					"（policy-anchored，非投资建议）",
				Actor: FactorySeedActor,
			}); err != nil {
				return err
			}
			if _, _, err := s.approve(ctx, st, ApproveRequest{
				RuleID: OvernightBudgetRuleID, Revision: 1, Actor: FactorySeedActor,
			}); err != nil {
				return err
			}
			created = true
			return nil
		case err != nil:
			return err
		}
		if def.ActiveRevision == 0 {
			return fmt.Errorf(
				"%w: overnight budget 已启用但规则 %s 没有 active revision（head=%d status=%s）："+
					"先审批一条可用阈值集，或删除该规则后重启",
				ErrInvalidParams, OvernightBudgetRuleID, def.HeadRevision, def.Status)
		}
		rev, err := st.GetRevision(ctx, OvernightBudgetRuleID, def.ActiveRevision)
		if err != nil {
			return err
		}
		existing, err := ParseOvernightBudgetParams(rev.Params)
		if err != nil {
			return fmt.Errorf("overnight budget rule %s@%d 不是合法阈值集: %w",
				OvernightBudgetRuleID, rev.Revision, err)
		}
		if existing.ThresholdSetVersion != params.ThresholdSetVersion ||
			existing.ExposureCapMultiplier != params.ExposureCapMultiplier ||
			existing.LeverageCap != params.LeverageCap ||
			existing.ConservativeDefault != params.ConservativeDefault {
			return fmt.Errorf(
				"%w: overnight budget 配置与库内生效阈值集不一致：库内 %s@%d 为"+
					" version=%q multiplier=%v leverage_cap=%v conservative_default=%q，"+
					"配置为 version=%q multiplier=%v leverage_cap=%v conservative_default=%q；"+
					"改阈值须走 PUT/approve 并同步更新 RISK_OVERNIGHT_BUDGET_*，二者不一致时拒绝启动",
				ErrInvalidParams, OvernightBudgetRuleID, rev.Revision,
				existing.ThresholdSetVersion, existing.ExposureCapMultiplier, existing.LeverageCap,
				existing.ConservativeDefault,
				params.ThresholdSetVersion, params.ExposureCapMultiplier, params.LeverageCap,
				params.ConservativeDefault)
		}
		if err := existing.ValidateForActivation(); err != nil {
			return fmt.Errorf("overnight budget rule %s@%d 不是可用阈值集: %w",
				OvernightBudgetRuleID, rev.Revision, err)
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrIdempotencyConflict) {
			// 并发实例同时 seed：对方先插入并在同一事务里 approve，按「已存在」跳过。
			report.Skipped = append(report.Skipped, OvernightBudgetRuleID)
			return report, nil
		}
		return report, err
	}
	if created {
		report.Created = append(report.Created, OvernightBudgetRuleID)
	} else {
		report.Skipped = append(report.Skipped, OvernightBudgetRuleID)
	}
	return report, nil
}
