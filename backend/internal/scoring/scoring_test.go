package scoring

import (
	"testing"

	"sitefactory/internal/rules"
)

func f(v float64) *float64 { return &v }
func s(v string) *string   { return &v }

func load(t *testing.T) *rules.Set {
	t.Helper()
	set, err := rules.LoadSet("../../rules")
	if err != nil {
		t.Fatalf("load rules: %v", err)
	}
	return set
}

// 确定性核心测试：相同输入 → 相同分数（跑两次比对）
func TestDeterministic(t *testing.T) {
	set := load(t)
	in := strongInput()
	r1 := Score(&set.Product, in)
	r2 := Score(&set.Product, in)
	if r1.Score != r2.Score || r1.Verdict != r2.Verdict {
		t.Fatalf("non-deterministic: %v/%s vs %v/%s", r1.Score, r1.Verdict, r2.Score, r2.Verdict)
	}
}

func strongInput() *Input {
	return &Input{
		SearchVolume:           f(60000),
		TrendDirection:         s("rising"),
		CPC:                    f(2.5),
		AffiliateCommissionPct: f(8),
		ProductPrice:           f(350),
		KeywordDifficulty:      f(20),
		SerpBigBrands:          f(30),
		SupplyAvailability:     f(9),
		MvpEffortDays:          f(5),
		ContentPagesEstimate:   f(150),
		MarketCountries:        f(4),
		PaybackMonths:          f(5),
		SemanticFit:            f(92),
		BrandScore:             f(88),
		SpellScore:             f(90),
		SeoTopicFit:            f(85),
		ExtensibilityScore:     f(88),
		TLDScore:               f(100),
		HistoryClean:           f(95),
		ValidationScore:        f(88),
		KeywordCoverage:        f(80),
		IntentClarity:          f(90),
		LaunchPageCount:        f(25),
		MonetizationScore:      f(85),
		DifferentiationScore:   f(75),
		TechScore:              f(95),
		OperationalScore:       f(85),
	}
}

func TestStrongInputScoresHigh(t *testing.T) {
	set := load(t)
	p := Score(&set.Product, strongInput())
	if p.Score < 75 {
		t.Errorf("product score = %v, want >=75 (strong input)", p.Score)
	}
	if p.Status != "COMPLETE" {
		t.Errorf("status = %s, want COMPLETE", p.Status)
	}
	if p.Verdict == "" {
		t.Error("empty verdict")
	}
}

func TestMissingDataIsNotFabricated(t *testing.T) {
	set := load(t)
	in := strongInput()
	in.SearchVolume = nil // 缺失
	in.CPC = nil
	r := Score(&set.Product, in)
	found := false
	for _, m := range r.Missing {
		if m == "search_volume" || m == "cpc" {
			found = true
		}
	}
	if !found {
		t.Error("missing metrics not reported")
	}
	if r.Status != "INCOMPLETE" {
		t.Errorf("status = %s, want INCOMPLETE", r.Status)
	}
	// 缺失指标得分必须为 0，不得编造
	for _, d := range r.Dimensions {
		for _, m := range d.Metrics {
			if m.Status == "MISSING" && m.Score != 0 {
				t.Errorf("missing metric %s has score %v, want 0", m.ID, m.Score)
			}
		}
	}
}

func TestCompetitionDirectionReversed(t *testing.T) {
	// 难度越低得分越高
	set := load(t)
	easy := strongInput()
	easy.KeywordDifficulty = f(10)
	easy.SerpBigBrands = f(10)
	hard := strongInput()
	hard.KeywordDifficulty = f(80)
	hard.SerpBigBrands = f(90)
	ps, ph := Score(&set.Product, easy), Score(&set.Product, hard)
	if ps.Score <= ph.Score {
		t.Errorf("easy(%v) should score higher than hard(%v)", ps.Score, ph.Score)
	}
}

func TestVerdictBands(t *testing.T) {
	set := load(t)
	tests := []struct {
		score   float64
		partial string
	}{
		{90, "强烈推荐"},
		{80, "推荐进入开发"},
		{70, "观察或补充研究"},
		{55, "暂缓"},
		{30, "淘汰"},
	}
	_ = set
	// verdicts are pure lookup; verify against loaded product verdicts
	for _, tc := range tests {
		got := verdictFor(set.Product.Verdicts, tc.score)
		if got != tc.partial {
			t.Errorf("score %v verdict = %q, want %q", tc.score, got, tc.partial)
		}
	}
}

func verdictFor(v []rules.Verdict, score float64) string {
	for _, vd := range v {
		if score >= vd.Min {
			return vd.Label
		}
	}
	return "淘汰"
}

func TestFinalScore(t *testing.T) {
	set := load(t)
	got := FinalScore(90, 80, 70, &set.Matching)
	// 90*0.4 + 80*0.25 + 70*0.35 = 36+20+24.5 = 80.5
	if got != 80.5 {
		t.Errorf("final = %v, want 80.5", got)
	}
}

func TestDomainScore(t *testing.T) {
	set := load(t)
	in := strongInput()
	d := Score(&set.Domain, in)
	if d.Score < 70 {
		t.Errorf("domain score = %v, want >=70", d.Score)
	}
}
