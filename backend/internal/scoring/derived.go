package scoring

import "strings"

// Derived domain metrics come from deterministic lookups on the domain record,
// never from model output. Semantic/brand/spell/SEO-fit scores are judgment
// inputs: they must arrive as evidence and stay MISSING otherwise — we do not
// fabricate defaults here (see the no-fabrication rule in scoring.go).

// TLDScore maps a TLD to a deterministic 0-100 suitability score.
func TLDScore(tld string) float64 {
	switch strings.ToLower(strings.TrimSpace(tld)) {
	case ".com":
		return 100
	case ".io":
		return 85
	case ".de":
		return 80
	case ".cc", ".co", ".net":
		return 55
	default:
		return 40
	}
}

// HistoryCleanScore maps a domain history status to a deterministic 0-100 score.
func HistoryCleanScore(status string) float64 {
	switch status {
	case "clean":
		return 95
	case "unchecked":
		return 70
	case "spam_risk":
		return 30
	case "penalty":
		return 5
	default:
		return 70
	}
}
