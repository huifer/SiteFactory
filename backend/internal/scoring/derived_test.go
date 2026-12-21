package scoring

import "testing"

func TestTLDScoreIsDeterministic(t *testing.T) {
	cases := map[string]float64{".com": 100, ".io": 85, ".de": 80, ".net": 55, ".xyz": 40, "": 40, ".COM": 100}
	for tld, want := range cases {
		if got := TLDScore(tld); got != want {
			t.Errorf("TLDScore(%q) = %v, want %v", tld, got, want)
		}
	}
}

func TestHistoryCleanScoreIsDeterministic(t *testing.T) {
	cases := map[string]float64{"clean": 95, "unchecked": 70, "spam_risk": 30, "penalty": 5, "": 70, "bogus": 70}
	for status, want := range cases {
		if got := HistoryCleanScore(status); got != want {
			t.Errorf("HistoryCleanScore(%q) = %v, want %v", status, got, want)
		}
	}
}

// Domain matching must not fabricate judgment metrics: without evidence the
// domain score is honestly INCOMPLETE, not padded with defaults.
func TestDomainMatchingDoesNotFabricateJudgmentMetrics(t *testing.T) {
	set := load(t)
	products := []ProductMini{{ID: 1, Name: "p"}}
	domains := []DomainMini{{ID: 1, Domain: "example.com", TLD: ".com", HistoryStatus: "clean"}}
	results := MatchMatrix(products, domains, map[int64]float64{1: 80}, set)
	if len(results) != 1 {
		t.Fatalf("results = %d", len(results))
	}
	in := domainToInput(domains[0])
	if in.SemanticFit != nil || in.BrandScore != nil || in.SpellScore != nil || in.SeoTopicFit != nil || in.ExtensibilityScore != nil {
		t.Error("domainToInput must not fabricate judgment metrics")
	}
	if in.TLDScore == nil || *in.TLDScore != 100 {
		t.Errorf("TLDScore = %v, want 100 for .com", in.TLDScore)
	}
	if in.HistoryClean == nil || *in.HistoryClean != 95 {
		t.Errorf("HistoryClean = %v, want 95 for clean", in.HistoryClean)
	}
	r := Score(&set.Domain, in)
	if r.Status != "INCOMPLETE" {
		t.Errorf("status = %s, want INCOMPLETE without judgment evidence", r.Status)
	}
}
