package scoring

import (
	"strconv"

	"sitefactory/internal/rules"
)

// GateResult is one hard-gate check.
type GateResult struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Severity string `json:"severity"`
	Status   string `json:"status"` // PASS | FAIL | WARN | SKIP
	Detail   string `json:"detail"`
}

// GateInput provides the facts needed by the evaluators.
type GateInput struct {
	HasProduct       bool     `json:"has_product"`
	BusinessModel    string   `json:"business_model"`
	DomainOwnership  string   `json:"domain_ownership"`
	DomainRegistered bool     `json:"domain_registered"`
	TrademarkRisk    bool     `json:"trademark_risk"`
	HistoryStatus    string   `json:"history_status"`
	SpellScore       *float64 `json:"spell_score"`
	ExpectedMarket   string   `json:"expected_market"`
	ProjectMarket    string   `json:"project_market"`
	HasVerifiedKW    bool     `json:"has_verified_kw"`
}

// RunGates evaluates all hard gates. Any BLOCK FAIL vetoes the launch regardless of score.
func RunGates(gates []rules.Gate, in GateInput) []GateResult {
	out := make([]GateResult, 0, len(gates))
	for _, g := range gates {
		gr := GateResult{ID: g.ID, Label: g.Label, Severity: g.Severity}
		switch g.Evaluator {
		case "product_attached":
			if in.HasProduct {
				gr.Status, gr.Detail = "PASS", "项目已关联产品"
			} else {
				gr.Status, gr.Detail = "FAIL", "项目未关联任何产品"
			}
		case "business_model_set":
			if in.BusinessModel != "" && in.BusinessModel != "None" {
				gr.Status, gr.Detail = "PASS", "商业模式: "+in.BusinessModel
			} else {
				gr.Status, gr.Detail = "FAIL", "未声明商业模式"
			}
		case "domain_owned":
			if in.DomainRegistered && in.DomainOwnership == "owned" {
				gr.Status, gr.Detail = "PASS", "域名自有且已注册"
			} else if !in.DomainRegistered {
				gr.Status, gr.Detail = "FAIL", "域名未注册"
			} else {
				gr.Status, gr.Detail = "FAIL", "域名非自有(持有状态: "+in.DomainOwnership+")"
			}
		case "no_trademark_flag":
			if !in.TrademarkRisk {
				gr.Status, gr.Detail = "PASS", "无商标风险标记"
			} else {
				gr.Status, gr.Detail = "FAIL", "存在重大商标冲突风险"
			}
		case "history_not_spam":
			if in.HistoryStatus == "spam_risk" || in.HistoryStatus == "penalty" {
				gr.Status, gr.Detail = "WARN", "域名历史风险: "+in.HistoryStatus
			} else {
				gr.Status, gr.Detail = "PASS", "历史状态: "+orDefault(in.HistoryStatus, "unchecked")
			}
		case "spell_ok":
			if in.SpellScore == nil {
				gr.Status, gr.Detail = "WARN", "拼写评分缺失"
			} else if *in.SpellScore < 30 {
				gr.Status, gr.Detail = "WARN", "拼写歧义风险 (score="+num(*in.SpellScore)+")"
			} else {
				gr.Status, gr.Detail = "PASS", "拼写可接受"
			}
		case "market_match":
			if in.ExpectedMarket == "" || in.ExpectedMarket == "Global" || in.ExpectedMarket == in.ProjectMarket {
				gr.Status, gr.Detail = "PASS", "市场匹配"
			} else {
				gr.Status, gr.Detail = "WARN", "域名目标市场("+in.ExpectedMarket+")与项目市场("+in.ProjectMarket+")不一致"
			}
		case "keywords_verified":
			if in.HasVerifiedKW {
				gr.Status, gr.Detail = "PASS", "存在已验证关键词数据"
			} else {
				gr.Status, gr.Detail = "FAIL", "关键词数据缺失，不允许 AI 编造"
			}
		default:
			gr.Status, gr.Detail = "SKIP", "未知 evaluator: "+g.Evaluator
		}
		// BLOCK gate with FAIL → FAIL; WARN gate stays WARN/PASS; BLOCK FAIL is what matters
		if gr.Status == "FAIL" && g.Severity == "WARN" {
			gr.Status = "WARN"
		}
		out = append(out, gr)
	}
	return out
}

// Decide applies hard-gate veto over numeric scores.
func Decide(gates []GateResult) (decision string, reasons []string) {
	blocked := 0
	for _, g := range gates {
		switch g.Status {
		case "FAIL":
			if g.Severity == "BLOCK" {
				blocked++
				reasons = append(reasons, "[BLOCK] "+g.Label+": "+g.Detail)
			}
		case "WARN":
			reasons = append(reasons, "[WARN] "+g.Label+": "+g.Detail)
		}
	}
	if blocked > 0 {
		return "NO_GO", reasons
	}
	hasWarn := false
	for _, g := range gates {
		if g.Status == "WARN" {
			hasWarn = true
		}
	}
	if hasWarn {
		return "CONDITIONAL", reasons
	}
	return "GO", reasons
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

func num(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
