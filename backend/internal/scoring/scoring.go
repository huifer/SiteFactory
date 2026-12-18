package scoring

import (
	"fmt"
	"math"
	"sort"

	"sitefactory/internal/rules"
)

// ---------- 输入值 ----------

// Input carries all raw values the deterministic engine needs.
// Values come from evidence (VERIFIED/ESTIMATED) or AI_JUDGMENT — never invented.
type Input struct {
	// product metrics
	SearchVolume           *float64 `json:"search_volume"`
	TrendDirection         *string  `json:"trend_direction"`
	CPC                    *float64 `json:"cpc"`
	AffiliateCommissionPct *float64 `json:"affiliate_commission_pct"`
	ProductPrice           *float64 `json:"product_price"`
	KeywordDifficulty      *float64 `json:"keyword_difficulty"`
	SerpBigBrands          *float64 `json:"serp_big_brands"`
	SupplyAvailability     *float64 `json:"supply_availability"`
	MvpEffortDays          *float64 `json:"mvp_effort_days"`
	ContentPagesEstimate   *float64 `json:"content_pages_estimate"`
	MarketCountries        *float64 `json:"market_countries"`
	PaybackMonths          *float64 `json:"payback_months"`

	// domain metrics (per product)
	SemanticFit        *float64 `json:"semantic_fit"`
	BrandScore         *float64 `json:"brand_score"`
	SpellScore         *float64 `json:"spell_score"`
	SeoTopicFit        *float64 `json:"seo_topic_fit"`
	ExtensibilityScore *float64 `json:"extensibility_score"`
	TLDScore           *float64 `json:"tld_score"`
	HistoryClean       *float64 `json:"history_clean"`

	// site metrics
	ValidationScore      *float64 `json:"validation_score"`
	KeywordCoverage      *float64 `json:"keyword_coverage"`
	IntentClarity        *float64 `json:"intent_clarity"`
	LaunchPageCount      *float64 `json:"launch_page_count"`
	MonetizationScore    *float64 `json:"monetization_score"`
	DifferentiationScore *float64 `json:"differentiation_score"`
	TechScore            *float64 `json:"tech_score"`
	OperationalScore     *float64 `json:"operational_score"`
}

// Get resolves a metric id to its value.
func (in *Input) Get(metricID string) *float64 {
	switch metricID {
	case "search_volume":
		return in.SearchVolume
	case "trend_direction":
		// string metric, handled separately in Score()
		return nil
	case "cpc":
		return in.CPC
	case "affiliate_commission_pct":
		return in.AffiliateCommissionPct
	case "product_price":
		return in.ProductPrice
	case "keyword_difficulty":
		return in.KeywordDifficulty
	case "serp_big_brands":
		return in.SerpBigBrands
	case "supply_availability":
		return in.SupplyAvailability
	case "mvp_effort_days":
		return in.MvpEffortDays
	case "content_pages_estimate":
		return in.ContentPagesEstimate
	case "market_countries":
		return in.MarketCountries
	case "payback_months":
		return in.PaybackMonths
	case "semantic_fit":
		return in.SemanticFit
	case "brand_score":
		return in.BrandScore
	case "spell_score":
		return in.SpellScore
	case "seo_topic_fit":
		return in.SeoTopicFit
	case "extensibility_score":
		return in.ExtensibilityScore
	case "tld_score":
		return in.TLDScore
	case "history_clean":
		return in.HistoryClean
	case "validation_score":
		return in.ValidationScore
	case "keyword_coverage":
		return in.KeywordCoverage
	case "intent_clarity":
		return in.IntentClarity
	case "launch_page_count":
		return in.LaunchPageCount
	case "monetization_score":
		return in.MonetizationScore
	case "differentiation_score":
		return in.DifferentiationScore
	case "tech_score":
		return in.TechScore
	case "operational_score":
		return in.OperationalScore
	}
	return nil
}

// ---------- 结果 ----------

type MetricResult struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Raw     *float64 `json:"raw"`    // 输入原始值
	Score   float64  `json:"score"`  // 0-100
	Weight  float64  `json:"weight"` // 维度内权重
	Status  string   `json:"status"` // SCORED | MISSING
	BandHit string   `json:"band_hit"`
}

type DimensionResult struct {
	ID      string         `json:"id"`
	Weight  float64        `json:"weight"` // 总分内权重
	Score   float64        `json:"score"`  // 0-100
	Status  string         `json:"status"` // SCORED | PARTIAL | MISSING
	Metrics []MetricResult `json:"metrics"`
}

type ScoreResult struct {
	Score      float64           `json:"score"` // 0-100
	Verdict    string            `json:"verdict"`
	Color      string            `json:"color"`
	Dimensions []DimensionResult `json:"dimensions"`
	Missing    []string          `json:"missing"` // 缺失的指标 id
	Status     string            `json:"status"`  // COMPLETE | INCOMPLETE
}

// bandScore finds the score for a numeric value against bands.
// Bands are evaluated in file order; first match wins.
// min band: value >= min; max band: value <= max; equal band: string compare via numeric proxy not used.
func bandScore(bands []rules.Band, v *float64) (float64, string, bool) {
	if v == nil {
		return 0, "", false
	}
	for _, b := range bands {
		if b.Equal != "" {
			continue // string bands handled separately
		}
		if b.Min != nil && *v >= *b.Min {
			return b.Score, fmt.Sprintf(">=%.6g", *b.Min), true
		}
		if b.Max != nil && *v <= *b.Max {
			return b.Score, fmt.Sprintf("<=%.6g", *b.Max), true
		}
	}
	// no band matched: floor score 0
	return 0, "no_band", true
}

func stringBand(bands []rules.Band, s *string) (float64, string, bool) {
	if s == nil {
		return 0, "", false
	}
	for _, b := range bands {
		if b.Equal == *s {
			return b.Score, "=" + *s, true
		}
	}
	return 0, "no_match", true
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Score computes the deterministic score for one dimension-set (product/domain/site).
func Score(file *rules.ScoreFile, in *Input) ScoreResult {
	// stable dimension order from weights map
	dimIDs := make([]string, 0, len(file.Weights))
	for id := range file.Weights {
		dimIDs = append(dimIDs, id)
	}
	sort.Strings(dimIDs)

	res := ScoreResult{Score: 0, Missing: []string{}}
	totalW := 0.0
	weightSum := 0.0
	for _, dimID := range dimIDs {
		dw := file.Weights[dimID]
		weightSum += dw
		dim := DimensionResult{ID: dimID, Weight: dw, Status: "SCORED", Metrics: []MetricResult{}}
		metricW := 0.0
		got := 0.0
		for _, m := range file.Metrics[dimID] {
			metricW += m.Weight
			mr := MetricResult{ID: m.ID, Label: m.Label, Weight: m.Weight, Status: "MISSING"}
			if m.ID == "trend_direction" {
				v, _, ok := stringBand(m.Bands, in.TrendDirection)
				if !ok {
					res.Missing = append(res.Missing, m.ID)
					dim.Metrics = append(dim.Metrics, mr)
					continue
				}
				mr.Raw, mr.Score, mr.Status, mr.BandHit = nil, v, "SCORED", "="+derefStr(in.TrendDirection)
				got += v * m.Weight
				dim.Metrics = append(dim.Metrics, mr)
				continue
			}
			raw := in.Get(m.ID)
			if raw == nil {
				res.Missing = append(res.Missing, m.ID)
				dim.Metrics = append(dim.Metrics, mr)
				continue
			}
			v, hit, _ := bandScore(m.Bands, raw)
			mr.Raw, mr.Score, mr.Status, mr.BandHit = raw, v, "SCORED", hit
			got += v * m.Weight
			dim.Metrics = append(dim.Metrics, mr)
		}
		if metricW > 0 {
			dimScore := got / metricW
			dim.Score = math.Round(dimScore*100) / 100
			if len(res.Missing) > 0 && got < metricW {
				dim.Status = "PARTIAL"
			}
		}
		res.Dimensions = append(res.Dimensions, dim)
		totalW += dw * (dim.Score / 100)
	}
	if weightSum > 0 {
		res.Score = math.Round((totalW/weightSum)*100*10) / 10
	}
	// verdict: lowest matching band
	for _, vd := range file.Verdicts {
		if res.Score >= vd.Min {
			res.Verdict, res.Color = vd.Label, vd.Color
			break
		}
	}
	if len(res.Missing) == 0 {
		res.Status = "COMPLETE"
	} else {
		res.Status = "INCOMPLETE"
	}
	return res
}

// FinalScore = P*wp + D*wd + S*ws (weights from matching.yaml).
func FinalScore(p, d, s float64, m *rules.MatchingFile) float64 {
	v := p*m.FinalScore.ProductWeight + d*m.FinalScore.DomainWeight + s*m.FinalScore.SiteWeight
	return math.Round(v*10) / 10
}
