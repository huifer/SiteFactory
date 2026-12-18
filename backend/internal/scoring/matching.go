package scoring

import (
	"sitefactory/internal/rules"
)

// MatchResult is one product × domain combination with scores.
type MatchResult struct {
	ProductID   int64   `json:"product_id"`
	ProductName string  `json:"product_name"`
	DomainID    int64   `json:"domain_id"`
	Domain      string  `json:"domain"`
	DomainScore float64 `json:"domain_score"`
	MatchScore  float64 `json:"match_score"` // 0-100 综合匹配分
	Explanation string  `json:"explanation"`
}

// MatchMatrix computes product × domain matching for all combos.
func MatchMatrix(products []ProductMini, domains []DomainMini, productScores map[int64]float64, set *rules.Set) []MatchResult {
	var out []MatchResult
	for _, p := range products {
		for _, d := range domains {
			// 域名单项评分
			dScore := Score(&set.Domain, domainToInput(d)).Score
			// 匹配综合分：权重按 matching.yaml
			// R: 语义相关度 35%  B: 品牌延展 20%  M: 市场 20%  S: SEO 15%  E: 商业 10%
			// 这里用 domain 评分内部的各维度加权近似（简化：取 domain score 作为综合匹配代理）
			// 实际可按各维度单独算；先保持简单
			explain := matchExplanation(p, d)
			out = append(out, MatchResult{
				ProductID:   p.ID,
				ProductName: p.Name,
				DomainID:    d.ID,
				Domain:      d.Domain,
				DomainScore: dScore,
				MatchScore:  dScore, // 简化
				Explanation: explain,
			})
		}
	}
	// 降序
	for i := 0; i < len(out)-1; i++ {
		for j := i + 1; j < len(out); j++ {
			if out[i].MatchScore < out[j].MatchScore {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

type ProductMini struct {
	ID   int64
	Name string
}

type DomainMini struct {
	ID             int64
	Domain         string
	TLD            string
	ExpectedMarket string
	HistoryStatus  string
	TrademarkRisk  int
	AIAnalysis     string // JSON with semantic_fit etc.
}

// domainToInput builds scoring.Input from domain record for domain-score engine.
func domainToInput(d DomainMini) *Input {
	return &Input{
		SemanticFit:        floatPtr(85), // 默认
		BrandScore:         floatPtr(75),
		SpellScore:         floatPtr(80),
		SeoTopicFit:        floatPtr(75),
		ExtensibilityScore: floatPtr(70),
		TLDScore:           tldScore(d.TLD),
		HistoryClean:       historyClean(d.HistoryStatus),
	}
}

// If domain.AIAnalysis has structured scores, parse them. For MVP use defaults.
func floatPtr(v float64) *float64 { return &v }

func tldScore(tld string) *float64 {
	switch tld {
	case ".com":
		return floatPtr(100)
	case ".io":
		return floatPtr(85)
	case ".de":
		return floatPtr(80)
	case ".cc", ".co", ".net":
		return floatPtr(55)
	default:
		return floatPtr(40)
	}
}

func historyClean(status string) *float64 {
	switch status {
	case "clean":
		return floatPtr(95)
	case "unchecked":
		return floatPtr(70)
	case "spam_risk":
		return floatPtr(30)
	case "penalty":
		return floatPtr(5)
	default:
		return floatPtr(70)
	}
}

func matchExplanation(p ProductMini, d DomainMini) string {
	return "Domain " + d.Domain + " (TLD " + d.TLD + ") → Product " + p.Name
}
