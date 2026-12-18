package rules

import "testing"

func TestLoadSet(t *testing.T) {
	s, err := LoadSet("../../rules")
	if err != nil {
		t.Fatalf("LoadSet: %v", err)
	}
	// Product weights must sum to 100
	var sum float64
	for _, w := range s.Product.Weights {
		sum += w
	}
	if sum != 100 {
		t.Errorf("product weights sum = %v, want 100", sum)
	}
	sum = 0
	for _, w := range s.Domain.Weights {
		sum += w
	}
	if sum != 100 {
		t.Errorf("domain weights sum = %v, want 100", sum)
	}
	sum = 0
	for _, w := range s.Site.Weights {
		sum += w
	}
	if sum != 100 {
		t.Errorf("site weights sum = %v, want 100", sum)
	}
	// Matching weights must sum to 1.0
	sum = 0
	for _, w := range s.Matching.Weights {
		sum += w
	}
	if sum < 0.99 || sum > 1.01 {
		t.Errorf("matching weights sum = %v, want 1.0", sum)
	}
	// FinalScore weights must sum to 1.0
	fw := s.Matching.FinalScore.ProductWeight + s.Matching.FinalScore.DomainWeight + s.Matching.FinalScore.SiteWeight
	if fw < 0.99 || fw > 1.01 {
		t.Errorf("final score weights sum = %v, want 1.0", fw)
	}
	if len(s.Gates.Gates) == 0 {
		t.Error("no hard gates loaded")
	}
	for _, g := range s.Gates.Gates {
		if g.Severity != "BLOCK" && g.Severity != "WARN" {
			t.Errorf("gate %s invalid severity %q", g.ID, g.Severity)
		}
	}
	if s.Version() == "" {
		t.Error("empty rules version")
	}
}
