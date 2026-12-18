package planner

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"sitefactory/internal/store"
)

type PlanInput struct {
	Project      *store.Project
	Product      *store.Product
	Domain       *store.Domain
	FinalScore   float64
	RulesVersion string
	OutputDir    string
}

func Generate(in PlanInput) (string, error) {
	if in.Project == nil || in.Product == nil || in.Domain == nil {
		return "", fmt.Errorf("project, product and domain are required")
	}
	if in.OutputDir == "" {
		return "", fmt.Errorf("output directory is required")
	}
	if err := os.MkdirAll(in.OutputDir, 0755); err != nil {
		return "", err
	}
	meta := map[string]any{
		"project_id": in.Project.ID, "project_name": in.Project.Name,
		"product_id": in.Product.ID, "product": in.Product.Name,
		"domain_id": in.Domain.ID, "domain": in.Domain.Domain,
		"final_score": in.FinalScore, "rules_version": in.RulesVersion,
		"generated_at": time.Now().UTC().Format(time.RFC3339),
		"tech_stack":   map[string]any{"framework": "Astro", "ssg": true, "hosting": "Cloudflare Pages", "images": "R2", "search": "Pagefind", "content_source": "Git"},
		"mvp_pages":    30, "est_dev_days": 7,
	}
	if err := writeJSON(filepath.Join(in.OutputDir, "meta.json"), meta); err != nil {
		return "", err
	}
	files := map[string]string{
		"business-model.md":      fmt.Sprintf("# Business Model\n\n- Product: %s\n- Market: %s\n- Model: %s\n- Goal: %s\n\nValidate commissions and conversion assumptions with evidence before launch.\n", in.Product.Name, in.Project.Market, in.Project.BusinessModel, in.Project.Goal),
		"market-research.md":     fmt.Sprintf("# Market Research\n\n- Target market: %s\n- Language: %s\n- Users: %s\n- Need: %s\n\nAll demand, CPC, and competition numbers must come from stored evidence.\n", in.Project.Market, in.Project.Language, in.Product.TargetUsers, in.Product.CoreNeed),
		"domain-analysis.md":     fmt.Sprintf("# Domain Analysis\n\n- Domain: `%s`\n- TLD: `%s`\n- Ownership: `%s`\n- History: `%s`\n- Expected market: `%s`\n\nDomain history and trademark status require independent verification.\n", in.Domain.Domain, in.Domain.TLD, in.Domain.Ownership, in.Domain.HistoryStatus, in.Domain.ExpectedMarket),
		"competitor-analysis.md": "# Competitor Analysis\n\nPopulate from verified SERP and competitor evidence. Do not use unverified traffic estimates as facts.\n",
		"monetization.md":        fmt.Sprintf("# Monetization\n\nPrimary model: **%s**\n\nDocument partner terms, conversion events, disclosure requirements, and a stop condition before launch.\n", in.Product.BusinessModel),
		"technical-spec.md":      "# Technical Specification\n\n- Astro static output\n- TypeScript strict mode\n- Cloudflare Pages deployment\n- R2 for media\n- Pagefind search\n- JSON-LD: Product, Review, FAQ, Breadcrumb\n- robots.txt and sitemap.xml\n",
		"acceptance-criteria.md": "# Acceptance Criteria\n\n- [ ] All MVP routes return 200\n- [ ] Build succeeds\n- [ ] No console errors\n- [ ] Schema markup validates\n- [ ] Sitemap and robots.txt exist\n- [ ] Search works\n- [ ] Core Web Vitals checked\n- [ ] No provider or evidence value was invented\n",
		"site-architecture.md":   "# Site Architecture\n\nHome → Category → Review / Comparison / Guide → Conversion path.\n\nKeep templates separate from evidence and content data.\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(in.OutputDir, name), []byte(content), 0644); err != nil {
			return "", err
		}
	}
	routes := map[string]any{"routes": []map[string]any{
		{"path": "/", "type": "home", "priority": 1}, {"path": "/reviews/", "type": "category", "priority": 1},
		{"path": "/reviews/best-[category]/", "type": "list", "priority": 1, "template": "best-list"},
		{"path": "/reviews/[product-slug]/", "type": "review", "priority": 1, "template": "review-detail"},
		{"path": "/compare/[a]-vs-[b]/", "type": "compare", "priority": 2}, {"path": "/guides/", "type": "category", "priority": 2},
		{"path": "/guides/[slug]/", "type": "guide", "priority": 2}, {"path": "/deals/", "type": "deals", "priority": 2}, {"path": "/about/", "type": "static", "priority": 3},
	}, "collections": []string{"reviews", "guides", "deals"}}
	if err := writeJSON(filepath.Join(in.OutputDir, "route-plan.json"), routes); err != nil {
		return "", err
	}
	if err := writeKeywordMap(filepath.Join(in.OutputDir, "keyword-map.csv"), in.Product); err != nil {
		return "", err
	}
	if err := writeContentPlan(filepath.Join(in.OutputDir, "content-plan.csv"), in.Product); err != nil {
		return "", err
	}
	return in.OutputDir, nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0644)
}
func writeKeywordMap(path string, p *store.Product) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{"keyword", "intent", "source", "verification", "confidence"})
	for _, k := range strings.Split(p.Keywords, ",") {
		k = strings.TrimSpace(k)
		if k != "" {
			_ = w.Write([]string{k, "commercial", "manual", "MISSING", "0"})
		}
	}
	w.Flush()
	return w.Error()
}
func writeContentPlan(path string, p *store.Product) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{"type", "slug", "title", "target_keyword", "intent", "priority", "est_words", "assigned_to"})
	name := strings.ToLower(strings.ReplaceAll(p.Name, " ", "-"))
	rows := [][]string{{"best", "best-" + name, "Best " + p.Name, "best " + p.Name, "commercial", "1", "3000", "pi+human"}, {"review", name + "-review", p.Name + " Review", p.Name, "commercial", "1", "2500", "pi+human"}, {"guide", "how-to-choose-" + name, "How to Choose " + p.Name, "how to choose " + p.Name, "informational", "2", "2000", "pi"}}
	for _, r := range rows {
		_ = w.Write(r)
	}
	w.Flush()
	return w.Error()
}
func ParseID(value string) (int64, error) { return strconv.ParseInt(value, 10, 64) }
