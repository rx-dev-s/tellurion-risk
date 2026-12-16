package rule

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

// TestOvernightBudgetParams 覆盖隔夜预算阈值族（I-V32.P2 / E-V32-1）：
//
//   - 阈值集未校准时**拒绝启用**（fail-closed，不是放行）；
//   - `conservative_default` 缺省时取最保守姿态并标「未校准」；
//   - 词典口径：取值域、枚举、必填、未知键。
func TestOvernightBudgetParams(t *testing.T) {
	t.Run("absent conservative_default defaults to halt and stays uncalibrated", func(t *testing.T) {
		p, err := ParseOvernightBudgetParams(json.RawMessage(overnightParams))
		if err != nil {
			t.Fatalf("ParseOvernightBudgetParams: %v", err)
		}
		if p.ConservativeDefault != OvernightConservativeHalt {
			t.Fatalf("conservative_default: got %q, want %q（缺省取保守值）", p.ConservativeDefault, OvernightConservativeHalt)
		}
		if p.Calibrated {
			t.Fatal("threshold set ts-v1 has no calibration record yet, must be marked uncalibrated")
		}
		if err := p.ValidateForActivation(); !errors.Is(err, ErrInvalidParams) {
			t.Fatalf("uncalibrated thresholds must refuse activation, got %v", err)
		}
	})

	t.Run("conservative cap multiplier never means full exposure", func(t *testing.T) {
		halt, err := ParseOvernightBudgetParams(json.RawMessage(overnightParams))
		if err != nil {
			t.Fatalf("ParseOvernightBudgetParams: %v", err)
		}
		if got := halt.ConservativeCapMultiplier(); got != 0 {
			t.Fatalf("halt multiplier: got %v, want 0（不给新增隔夜敞口）", got)
		}
		degrade, err := ParseOvernightBudgetParams(json.RawMessage(
			`{"conservative_default":"degrade","exposure_cap_multiplier":0.5,` +
				`"leverage_cap":1.0,"threshold_set_version":"ts-v1"}`))
		if err != nil {
			t.Fatalf("ParseOvernightBudgetParams: %v", err)
		}
		if got := degrade.ConservativeCapMultiplier(); got != 0.5 {
			t.Fatalf("degrade multiplier: got %v, want 0.5", got)
		}
		if !strings.Contains(halt.DegradeReason(), "不是放行") ||
			!strings.Contains(degrade.DegradeReason(), "不是放行") {
			t.Fatal("degrade reason must state「不是放行」")
		}
	})

	t.Run("explicit degrade posture is parsed but activation still refused", func(t *testing.T) {
		raw := `{"conservative_default":"degrade","exposure_cap_multiplier":0.5,` +
			`"leverage_cap":1.0,"threshold_set_version":"ts-v1"}`
		p, err := ParseOvernightBudgetParams(json.RawMessage(raw))
		if err != nil {
			t.Fatalf("ParseOvernightBudgetParams: %v", err)
		}
		if p.ConservativeDefault != OvernightConservativeDegrade {
			t.Fatalf("conservative_default: got %q", p.ConservativeDefault)
		}
		if err := p.ValidateForActivation(); !errors.Is(err, ErrInvalidParams) {
			t.Fatalf("want ErrInvalidParams, got %v", err)
		}
	})

	t.Run("activation gate rejects a params value with no version", func(t *testing.T) {
		if err := (OvernightBudgetParams{}).ValidateForActivation(); !errors.Is(err, ErrInvalidParams) {
			t.Fatalf("want ErrInvalidParams, got %v", err)
		}
	})

	t.Run("calibrated threshold set passes the activation gate", func(t *testing.T) {
		// 白名单今天为空（尚无校准证据）；本用例临时登记一个版本，证明闸门是
		// 「查白名单」而不是「恒拒」——否则「未校准拒绝启用」可能被写成无条件失败。
		const version = "ts-test-calibrated"
		calibratedOvernightThresholdSets[version] = overnightThresholdSet{
			ExposureCapMultiplier: 0.5, LeverageCap: 1.0,
		}
		t.Cleanup(func() { delete(calibratedOvernightThresholdSets, version) })
		p, err := ParseOvernightBudgetParams(json.RawMessage(
			`{"exposure_cap_multiplier":0.5,"leverage_cap":1.0,"threshold_set_version":"` + version + `"}`))
		if err != nil {
			t.Fatalf("ParseOvernightBudgetParams: %v", err)
		}
		if !p.Calibrated {
			t.Fatal("registered threshold set must be reported calibrated")
		}
		if err := p.ValidateForActivation(); err != nil {
			t.Fatalf("calibrated set must be allowed to activate, got %v", err)
		}
	})

	t.Run("params must be a JSON object", func(t *testing.T) {
		if _, err := ParseOvernightBudgetParams(json.RawMessage(`{"threshold_set_version":["ts-v1"]}`)); !errors.Is(err, ErrInvalidParams) {
			t.Fatalf("want ErrInvalidParams, got %v", err)
		}
	})

	t.Run("write side enforces dictionary", func(t *testing.T) {
		cases := []struct {
			name   string
			params string
		}{
			{"missing threshold_set_version", `{"exposure_cap_multiplier":0.5,"leverage_cap":1.0}`},
			{"unknown key", `{"exposure_cap_multiplier":0.5,"leverage_cap":1.0,"threshold_set_version":"ts-v1","trigger_zscore":2}`},
			{"exposure multiplier above one", `{"exposure_cap_multiplier":1.5,"leverage_cap":1.0,"threshold_set_version":"ts-v1"}`},
			{"exposure multiplier zero", `{"exposure_cap_multiplier":0,"leverage_cap":1.0,"threshold_set_version":"ts-v1"}`},
			{"leverage cap not positive", `{"exposure_cap_multiplier":0.5,"leverage_cap":0,"threshold_set_version":"ts-v1"}`},
			{"conservative_default out of enum", `{"conservative_default":"pass","exposure_cap_multiplier":0.5,"leverage_cap":1.0,"threshold_set_version":"ts-v1"}`},
			{"threshold_set_version empty", `{"exposure_cap_multiplier":0.5,"leverage_cap":1.0,"threshold_set_version":""}`},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := ParseOvernightBudgetParams(json.RawMessage(tc.params)); !errors.Is(err, ErrInvalidParams) {
					t.Fatalf("ParseOvernightBudgetParams: want ErrInvalidParams, got %v", err)
				}
				rev := Revision{
					RuleID: "on", Revision: 1, Scope: ScopeGlobal,
					Type: RuleTypeOvernightBudget, Params: json.RawMessage(tc.params),
				}
				if err := rev.Validate(); !errors.Is(err, ErrInvalidParams) {
					t.Fatalf("write side: want ErrInvalidParams, got %v", err)
				}
			})
		}
	})

	t.Run("write side accepts a well formed threshold set", func(t *testing.T) {
		rev := Revision{
			RuleID: "on", Revision: 1, Scope: ScopeGlobal,
			Type: RuleTypeOvernightBudget, Params: json.RawMessage(overnightParams),
		}
		if err := rev.Validate(); err != nil {
			t.Fatalf("Validate: %v", err)
		}
	})
}

// TestApprove_RejectsUncalibratedThresholdSet 启用闸门必须真的在 approve 路径上：
// 未校准阈值集 approve 不得落成 active（定义 / revision / 审计都不变），
// 错误文本点名阈值集、当前校准状态、负责的阈值与补法；登记校准后同一条路必须放行。
func TestApprove_RejectsUncalibratedThresholdSet(t *testing.T) {
	svc, store := newHarness(t)
	ctx := context.Background()
	if _, _, _, err := svc.Create(ctx, CreateRequest{
		RuleID: "on-uncal", Scope: ScopeGlobal, Type: RuleTypeOvernightBudget,
		Params: json.RawMessage(overnightParams),
	}); err != nil {
		t.Fatalf("Create(overnight_budget): %v", err)
	}
	before, err := store.GetDefinition(ctx, "on-uncal")
	if err != nil {
		t.Fatalf("GetDefinition(before): %v", err)
	}

	_, _, err = svc.Approve(ctx, ApproveRequest{RuleID: "on-uncal", Revision: 1})
	if !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("approve 未校准阈值集: want ErrInvalidParams, got %v", err)
	}
	for _, want := range []string{
		"ts-v1", CalibratedOvernightThresholdSetV1, "exposure_cap_multiplier", "leverage_cap",
		"conservative_default", "event-study.md", "calibratedOvernightThresholdSets",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("错误文本缺 %q（operator 要能照它补）: %v", want, err)
		}
	}

	after, err := store.GetDefinition(ctx, "on-uncal")
	if err != nil {
		t.Fatalf("GetDefinition(after): %v", err)
	}
	if after.ActiveRevision != 0 || after.Status != StatusDraft || after.HeadRevision != before.HeadRevision {
		t.Fatalf("被拒的 approve 改动了定义: before=%+v after=%+v", before, after)
	}
	revs, err := store.ListRevisions(ctx, "on-uncal")
	if err != nil || len(revs) != 1 {
		t.Fatalf("revisions = %d err=%v, want 1", len(revs), err)
	}
	if revs[0].Status != StatusDraft || revs[0].ApprovedAt != nil {
		t.Fatalf("被拒的 approve 改动了 revision: %+v", revs[0])
	}
	if audits, err := svc.Audit(ctx, "on-uncal"); err != nil || len(audits) != 1 {
		t.Fatalf("被拒的 approve 不该留审批审计: len=%d err=%v", len(audits), err)
	}

	// 反证另一面：把版本登记进白名单后，同一条 approve 必须放行（闸门不是无条件拒绝）。
	calibratedOvernightThresholdSets["ts-v1"] = overnightThresholdSet{
		ExposureCapMultiplier: 0.5, LeverageCap: 1.0,
	}
	t.Cleanup(func() { delete(calibratedOvernightThresholdSets, "ts-v1") })
	def, rev, err := svc.Approve(ctx, ApproveRequest{RuleID: "on-uncal", Revision: 1})
	if err != nil {
		t.Fatalf("登记校准后 approve: %v", err)
	}
	if rev.Status != StatusActive || def.ActiveRevision != 1 || def.Status != StatusActive {
		t.Fatalf("登记校准后未激活: def=%+v rev=%+v", def, rev)
	}
}

// ── 部署配置：显式阈值集 + 独立启用开关（E-V32-3 risk 侧） ─────────────

func overnightFloat(v float64) *float64 { return &v }

// validOvernightConfig 是登记表里的首版阈值集 + 指定姿态。
func validOvernightConfig(posture string) OvernightBudgetConfig {
	return OvernightBudgetConfig{
		Enabled:               true,
		ThresholdSetVersion:   CalibratedOvernightThresholdSetV1,
		ExposureCapMultiplier: overnightFloat(0.5),
		LeverageCap:           overnightFloat(1.0),
		ConservativeDefault:   posture,
	}
}

// TestOvernightBudgetConfig_DisabledKeepsFamilyAbsent 钉住默认关闭的语义：
// 不配置 = 不 seed 任何 `overnight_budget` 规则，快照里没有该族 —— 这正是 core
// `POST /api/risk/overnight_degrade` 返回 `409 overnight_not_configured` 的前提。
// 未配置不得被读成「已启用但没触发」，也不得回退到一组内置阈值。
func TestOvernightBudgetConfig_DisabledKeepsFamilyAbsent(t *testing.T) {
	svc, _ := newHarness(t)
	ctx := context.Background()
	if _, err := svc.SeedFactory(ctx); err != nil {
		t.Fatalf("SeedFactory: %v", err)
	}
	report, err := svc.SeedOvernightBudget(ctx, OvernightBudgetConfig{})
	if err != nil {
		t.Fatalf("disabled SeedOvernightBudget: %v", err)
	}
	if len(report.Created) != 0 || len(report.Skipped) != 0 {
		t.Fatalf("disabled must not touch the store: created=%v skipped=%v", report.Created, report.Skipped)
	}
	snap, err := svc.Resolve(ctx, ResolveRequest{Ruleset: RulesetLatest})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	for _, r := range snap.Rules {
		if r.Type == RuleTypeOvernightBudget {
			t.Fatalf("disabled deployment must not expose overnight_budget: %+v", r)
		}
	}
}

// TestOvernightBudgetConfig_InvalidRefused 覆盖装配期拒绝的每一类非法配置：
// 缺失、负数、越出既有上限、互相矛盾、未登记版本、开关与阈值集半配。
// 全部错误必须是 ErrInvalidParams（→ 启动失败），不得静默回退。
func TestOvernightBudgetConfig_InvalidRefused(t *testing.T) {
	cases := []struct {
		name string
		cfg  OvernightBudgetConfig
		want string
	}{
		{"enabled without version", OvernightBudgetConfig{
			Enabled: true, ExposureCapMultiplier: overnightFloat(0.5), LeverageCap: overnightFloat(1),
		}, "THRESHOLD_SET_VERSION"},
		{"enabled without exposure multiplier", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1, LeverageCap: overnightFloat(1),
		}, "EXPOSURE_CAP_MULTIPLIER"},
		{"enabled without leverage cap", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(0.5),
		}, "LEVERAGE_CAP"},
		{"negative exposure multiplier", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(-0.5), LeverageCap: overnightFloat(1),
		}, "exposure_cap_multiplier"},
		{"exposure multiplier above one", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(1.5), LeverageCap: overnightFloat(1),
		}, "exposure_cap_multiplier"},
		{"zero leverage cap", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(0.5), LeverageCap: overnightFloat(0),
		}, "leverage_cap"},
		{"negative leverage cap", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(0.5), LeverageCap: overnightFloat(-1),
		}, "leverage_cap"},
		{"leverage cap above existing cap", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(0.5), LeverageCap: overnightFloat(1.5),
		}, "超过既有上限"},
		{"NaN exposure multiplier", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(math.NaN()), LeverageCap: overnightFloat(1),
		}, "有限值"},
		{"infinite leverage cap", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(0.5), LeverageCap: overnightFloat(math.Inf(1)),
		}, "有限值"},
		{"unregistered threshold set version", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: "ts-not-registered",
			ExposureCapMultiplier: overnightFloat(0.5), LeverageCap: overnightFloat(1),
		}, "不在校准白名单"},
		{"registered version with different multiplier", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(0.4), LeverageCap: overnightFloat(1),
		}, "与已登记数值不符"},
		{"registered version with different leverage", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(0.5), LeverageCap: overnightFloat(0.5),
		}, "与已登记数值不符"},
		{"invalid conservative posture", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(0.5), LeverageCap: overnightFloat(1),
			ConservativeDefault: "release",
		}, "must be one of"},
		{"degrade without a real reduction", OvernightBudgetConfig{
			Enabled: true, ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
			ExposureCapMultiplier: overnightFloat(1), LeverageCap: overnightFloat(1),
			ConservativeDefault: OvernightConservativeDegrade,
		}, "矛盾"},
		{"disabled but version configured", OvernightBudgetConfig{
			ThresholdSetVersion: CalibratedOvernightThresholdSetV1,
		}, "未启用"},
		{"disabled but multiplier configured", OvernightBudgetConfig{
			ExposureCapMultiplier: overnightFloat(0.5),
		}, "未启用"},
		{"disabled but posture configured", OvernightBudgetConfig{
			ConservativeDefault: OvernightConservativeHalt,
		}, "未启用"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.cfg.Params()
			if !errors.Is(err, ErrInvalidParams) {
				t.Fatalf("want ErrInvalidParams, got %v", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误文本缺 %q（operator 要能照它改）: %v", tc.want, err)
			}
		})
	}
}

// TestSeedOvernightBudget_InvalidConfigWritesNothing 确认非法配置在 seed 入口也
// 同样拒绝，并且不留下任何规则（拒绝要在写库之前，而不是写一半再回滚报错）。
func TestSeedOvernightBudget_InvalidConfigWritesNothing(t *testing.T) {
	svc, store := newHarness(t)
	ctx := context.Background()
	cfg := validOvernightConfig("")
	cfg.LeverageCap = overnightFloat(2)
	if _, err := svc.SeedOvernightBudget(ctx, cfg); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("want ErrInvalidParams, got %v", err)
	}
	if _, err := store.GetDefinition(ctx, OvernightBudgetRuleID); !errors.Is(err, ErrRuleNotFound) {
		t.Fatalf("被拒的配置不该留下规则: %v", err)
	}
}

// TestOvernightBudgetConfig_EnabledSeedsUsableDegradeDecision 是「配置合法且启用」
// 的正证：规则落成 active、进快照、家族解析通过，且 `ConservativeCapMultiplier`
// 给出可用的降级参数（degrade = 配置乘数；halt = 0，永不返回 1）。
func TestOvernightBudgetConfig_EnabledSeedsUsableDegradeDecision(t *testing.T) {
	cases := []struct {
		name        string
		posture     string
		wantCap     float64
		wantPosture string
	}{
		{"explicit degrade halves exposure", OvernightConservativeDegrade, 0.5, OvernightConservativeDegrade},
		{"absent posture defaults to halt", "", 0, OvernightConservativeHalt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, store := newHarness(t)
			ctx := context.Background()
			if _, err := svc.SeedFactory(ctx); err != nil {
				t.Fatalf("SeedFactory: %v", err)
			}
			report, err := svc.SeedOvernightBudget(ctx, validOvernightConfig(tc.posture))
			if err != nil {
				t.Fatalf("SeedOvernightBudget: %v", err)
			}
			if len(report.Created) != 1 || report.Created[0] != OvernightBudgetRuleID {
				t.Fatalf("created = %v, want [%s]", report.Created, OvernightBudgetRuleID)
			}
			def, err := store.GetDefinition(ctx, OvernightBudgetRuleID)
			if err != nil {
				t.Fatalf("GetDefinition: %v", err)
			}
			if def.Status != StatusActive || def.ActiveRevision != 1 {
				t.Fatalf("seeded rule must be active: %+v", def)
			}

			snap, err := svc.Resolve(ctx, ResolveRequest{Ruleset: RulesetLatest})
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			var found *SnapshotRule
			for i := range snap.Rules {
				if snap.Rules[i].Type == RuleTypeOvernightBudget {
					found = &snap.Rules[i]
					break
				}
			}
			if found == nil {
				t.Fatal("enabled deployment must expose overnight_budget in the snapshot")
			}
			p, err := ParseOvernightBudgetParams(found.Params)
			if err != nil {
				t.Fatalf("ParseOvernightBudgetParams: %v", err)
			}
			if !p.Calibrated {
				t.Fatal("seeded threshold set must be reported calibrated")
			}
			if err := p.ValidateForActivation(); err != nil {
				t.Fatalf("seeded threshold set must pass activation gate: %v", err)
			}
			if p.ConservativeDefault != tc.wantPosture {
				t.Fatalf("conservative_default = %q, want %q", p.ConservativeDefault, tc.wantPosture)
			}
			if got := p.ConservativeCapMultiplier(); got != tc.wantCap {
				t.Fatalf("ConservativeCapMultiplier = %v, want %v（缺数据只降不升）", got, tc.wantCap)
			}
			if !strings.Contains(p.DegradeReason(), "不是放行") {
				t.Fatalf("degrade reason must state「不是放行」: %s", p.DegradeReason())
			}

			// 幂等：第二次 seed 跳过同一规则，快照 hash 不变。
			second, err := svc.SeedOvernightBudget(ctx, validOvernightConfig(tc.posture))
			if err != nil {
				t.Fatalf("second SeedOvernightBudget: %v", err)
			}
			if len(second.Created) != 0 || len(second.Skipped) != 1 {
				t.Fatalf("second seed = %+v, want skipped", second)
			}
			snap2, err := svc.Resolve(ctx, ResolveRequest{Ruleset: RulesetLatest})
			if err != nil {
				t.Fatalf("Resolve(second): %v", err)
			}
			if snap2.RiskRulesHash != snap.RiskRulesHash {
				t.Fatalf("idempotent seed changed snapshot hash: %s -> %s", snap.RiskRulesHash, snap2.RiskRulesHash)
			}
		})
	}
}

// TestSeedOvernightBudget_RefusesConfigDrift 钉住「配置与库内生效值不一致 ⇒ 拒绝启动」：
// 不覆盖人工改动，也不静默按库内旧值跑 —— 两者矛盾时选谁都是静默回退。
func TestSeedOvernightBudget_RefusesConfigDrift(t *testing.T) {
	svc, store := newHarness(t)
	ctx := context.Background()
	if _, err := svc.SeedFactory(ctx); err != nil {
		t.Fatalf("SeedFactory: %v", err)
	}
	if _, err := svc.SeedOvernightBudget(ctx, validOvernightConfig(OvernightConservativeDegrade)); err != nil {
		t.Fatalf("first SeedOvernightBudget: %v", err)
	}
	_, err := svc.SeedOvernightBudget(ctx, validOvernightConfig(OvernightConservativeHalt))
	if !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("drifted config: want ErrInvalidParams, got %v", err)
	}
	if !strings.Contains(err.Error(), "不一致") {
		t.Fatalf("drift error must name the conflict: %v", err)
	}
	def, err := store.GetDefinition(ctx, OvernightBudgetRuleID)
	if err != nil {
		t.Fatalf("GetDefinition: %v", err)
	}
	rev, err := store.GetRevision(ctx, OvernightBudgetRuleID, def.ActiveRevision)
	if err != nil {
		t.Fatalf("GetRevision: %v", err)
	}
	p, err := ParseOvernightBudgetParams(rev.Params)
	if err != nil {
		t.Fatalf("ParseOvernightBudgetParams: %v", err)
	}
	if p.ConservativeDefault != OvernightConservativeDegrade {
		t.Fatalf("被拒的 drift 不该改写已生效规则: %+v", p)
	}
}

// TestSeedOvernightBudget_RefusesDraftOnlyRule 钉住「启用不可达」：同名规则存在但
// 没有 active revision 时，启用不可能生效，必须在装配期拒绝而不是带着 draft 起服务。
func TestSeedOvernightBudget_RefusesDraftOnlyRule(t *testing.T) {
	svc, _ := newHarness(t)
	ctx := context.Background()
	if _, _, _, err := svc.Create(ctx, CreateRequest{
		RuleID: OvernightBudgetRuleID, Scope: ScopeGlobal, Type: RuleTypeOvernightBudget,
		Params: json.RawMessage(overnightParams),
	}); err != nil {
		t.Fatalf("Create(draft): %v", err)
	}
	_, err := svc.SeedOvernightBudget(ctx, validOvernightConfig(""))
	if !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("want ErrInvalidParams, got %v", err)
	}
	if !strings.Contains(err.Error(), "没有 active revision") {
		t.Fatalf("draft-only error must say why: %v", err)
	}
}
