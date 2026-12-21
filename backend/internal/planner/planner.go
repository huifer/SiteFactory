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
	Project       *store.Project
	Product       *store.Product
	Domain        *store.Domain
	FinalScore    float64
	RulesVersion  string
	OutputDir     string
	StackOverride string
}

type TaskBlueprint struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Phase        string   `json:"phase"`
	Skill        string   `json:"skill"`
	Priority     int      `json:"priority"`
	DependsOn    []string `json:"depends_on"`
	Instructions string   `json:"instructions"`
	Acceptance   []string `json:"acceptance"`
	Checks       []string `json:"checks"`
	Commands     []string `json:"commands"`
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
	stack, err := SelectStack(in.Project, in.Product, in.StackOverride)
	if err != nil {
		return "", err
	}
	meta := map[string]any{
		"project_id": in.Project.ID, "project_name": in.Project.Name,
		"product_id": in.Product.ID, "product": in.Product.Name,
		"domain_id": in.Domain.ID, "domain": in.Domain.Domain,
		"final_score": in.FinalScore, "rules_version": in.RulesVersion,
		"generated_at": time.Now().UTC().Format(time.RFC3339),
		"tech_stack":   stack,
		"mvp_pages":    30, "est_dev_days": 7,
	}
	if err := writeJSON(filepath.Join(in.OutputDir, "meta.json"), meta); err != nil {
		return "", err
	}
	if err := writeJSON(filepath.Join(in.OutputDir, "stack-decision.json"), stack); err != nil {
		return "", err
	}
	files := map[string]string{
		"business-model.md":      fmt.Sprintf("# Business Model\n\n- Product: %s\n- Market: %s\n- Model: %s\n- Goal: %s\n\nValidate commissions and conversion assumptions with evidence before launch.\n", in.Product.Name, in.Project.Market, in.Project.BusinessModel, in.Project.Goal),
		"market-research.md":     fmt.Sprintf("# Market Research\n\n- Target market: %s\n- Language: %s\n- Users: %s\n- Need: %s\n\nAll demand, CPC, and competition numbers must come from stored evidence.\n", in.Project.Market, in.Project.Language, in.Product.TargetUsers, in.Product.CoreNeed),
		"domain-analysis.md":     fmt.Sprintf("# Domain Analysis\n\n- Domain: `%s`\n- TLD: `%s`\n- Ownership: `%s`\n- History: `%s`\n- Expected market: `%s`\n\nDomain history and trademark status require independent verification.\n", in.Domain.Domain, in.Domain.TLD, in.Domain.Ownership, in.Domain.HistoryStatus, in.Domain.ExpectedMarket),
		"competitor-analysis.md": "# Competitor Analysis\n\nPopulate from verified SERP and competitor evidence. Do not use unverified traffic estimates as facts.\n",
		"monetization.md":        fmt.Sprintf("# Monetization\n\nPrimary model: **%s**\n\nDocument partner terms, conversion events, disclosure requirements, and a stop condition before launch.\n", in.Product.BusinessModel),
		"technical-spec.md":      fmt.Sprintf("# Technical Specification\n\n- Framework: %s\n- Runtime: %s\n- Rendering: %s\n- Language: %s\n- Styling: %s\n- Hosting: %s\n- Content: %s\n- Search: %s\n- Testing: %s\n- Deployment: %s\n\n## Decisions\n%s\n\n## Required implementation details\n- Strict TypeScript and an explicit route/content model\n- Metadata, canonical URLs, Open Graph and Twitter metadata\n- JSON-LD generated from typed data, not hand-written per page\n- sitemap.xml, robots.txt and a 404 page\n- accessible navigation, focus states and reduced-motion behavior\n- no credentials or production secrets in the repository\n", stack.Framework, stack.Runtime, stack.Rendering, stack.Language, stack.Styling, stack.Hosting, stack.ContentSource, stack.Search, stack.Testing, stack.Deployment, bulletList(stack.Reasons)),
		"acceptance-criteria.md": acceptanceMarkdown(stack),
		"site-architecture.md":   fmt.Sprintf("# Site Architecture\n\n## Stack\n%s (%s)\n\nHome → Category → Review / Comparison / Guide → Conversion path.\n\nKeep templates separate from evidence and content data. For TanStack Start, add authenticated/application routes only when the selected product requires them.\n", stack.Framework, stack.Rendering),
		"visual-direction.md":    visualDirection(in.Project, in.Product, stack),
		"content-model.md":       contentModel(in.Product, stack),
		"seo-contract.md":        seoContract(in.Product, stack),
		"asset-manifest.md":      assetManifest(in.Product, stack),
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
	if stack.Framework == "TanStack Start" {
		routes["routes"] = append(routes["routes"].([]map[string]any),
			map[string]any{"path": "/app", "type": "application", "priority": 1, "template": "app-shell"},
			map[string]any{"path": "/app/settings", "type": "application", "priority": 2, "template": "app-settings"},
		)
	}
	if err := writeJSON(filepath.Join(in.OutputDir, "route-plan.json"), routes); err != nil {
		return "", err
	}
	if err := writeKeywordMap(filepath.Join(in.OutputDir, "keyword-map.csv"), in.Product); err != nil {
		return "", err
	}
	if err := writeContentPlan(filepath.Join(in.OutputDir, "content-plan.csv"), in.Product); err != nil {
		return "", err
	}
	if err := writeJSON(filepath.Join(in.OutputDir, "task-plan.json"), TaskBlueprints(stack)); err != nil {
		return "", err
	}
	return in.OutputDir, nil
}

func TaskBlueprints(stack StackDecision) []TaskBlueprint {
	return []TaskBlueprint{
		{ID: "01-stack-contract", Title: "Lock stack and site contract", Phase: "plan", Skill: "sf-stack-selector", Priority: 10, Instructions: "Read `{{PLAN_DIR}}/stack-decision.json`, `technical-spec.md`, and `site-architecture.md`. Write `docs/sitefactory/stack-decision.md` and `docs/sitefactory/site-architecture.md`. Preserve the deterministic stack choice; record explicit overrides and trade-offs instead of silently changing frameworks.", Checks: []string{"The selected framework, rendering model, hosting target and content boundary are explicit."}},
		{ID: "02-visual-direction", Title: "Define visual system", Phase: "design", Skill: "sf-visual-direction", Priority: 20, DependsOn: []string{"01-stack-contract"}, Instructions: "Read `{{PLAN_DIR}}/visual-direction.md`, product and audience context. Create a concrete, non-generic visual system in `docs/sitefactory/visual-direction.md`: audience, visual metaphor, typography, color tokens, spacing, radius, imagery direction, motion, light/dark policy and accessibility constraints. This task defines the design system; it does not invent product claims.", Checks: []string{"The visual direction is specific to this product and audience.", "The system defines accessible color/typography rules and reduced-motion behavior."}},
		{ID: "03-content-model", Title: "Model content and routes", Phase: "design", Skill: "sf-content-model", Priority: 30, DependsOn: []string{"01-stack-contract"}, Instructions: "Read `{{PLAN_DIR}}/content-model.md`, `route-plan.json`, and `content-plan.csv`. Define typed content schemas, route/content mappings, navigation, internal-link rules and source/verification boundaries in `docs/sitefactory/content-model.md`. Use the selected stack's native content model.", Checks: []string{"Every planned route maps to a typed content source and template.", "Unverified evidence and product claims are clearly separated."}},
		{ID: "04-scaffold-app", Title: "Scaffold production website", Phase: "build", Skill: "sf-implementation", Priority: 40, DependsOn: []string{"02-visual-direction", "03-content-model"}, Instructions: "Create the selected production website in the workspace using the exact framework and versions from the stack decision. Set up strict TypeScript, styling tokens, shared layout, accessibility baseline, route generation, metadata helpers, testing and build scripts. Do not add a second UI framework or unnecessary client runtime.", Acceptance: []string{"`npm run build`"}, Checks: []string{"The repository contains only the selected framework and its required dependencies.", "A production build succeeds."}},
		{ID: "05-implement-pages", Title: "Implement MVP routes and design", Phase: "build", Skill: "sf-implementation", Priority: 50, DependsOn: []string{"04-scaffold-app"}, Instructions: "Implement the planned MVP routes using the locked content model and visual direction. Include real loading/empty/error states where relevant, responsive layouts, semantic HTML, keyboard navigation, visible focus and reduced-motion fallbacks. Use available image generation tools for real visual assets when appropriate; do not fake screenshots with divs.", Acceptance: []string{"`npm run build`"}, Checks: []string{"All planned MVP routes render with meaningful content and no placeholder lorem ipsum.", "The implementation visibly follows the visual direction rather than a generic template."}},
		{ID: "06-seo-structured-data", Title: "Implement SEO and JSON-LD", Phase: "seo", Skill: "sf-seo-structured-data", Priority: 60, DependsOn: []string{"05-implement-pages"}, Instructions: "Read `{{PLAN_DIR}}/seo-contract.md`. Implement canonical metadata, Open Graph/Twitter cards, sitemap, robots, redirects and JSON-LD from typed data. Add only schema types supported by visible page content and current search-engine guidance. Include tests for valid JSON, required fields, canonical consistency and one entity per graph node.", Acceptance: []string{"`npm run build`", "`npm run test`"}, Checks: []string{"JSON-LD is generated from shared typed data and does not contain invented ratings, prices, availability or claims.", "Sitemap and robots files are generated by the build."}},
		{ID: "07-performance-assets", Title: "Optimize delivery and visual assets", Phase: "performance", Skill: "sf-performance-assets", Priority: 70, DependsOn: []string{"05-implement-pages"}, Instructions: "Audit images, fonts, CSS/JS, route payloads and Core Web Vitals risks. Convert source images to modern formats with explicit dimensions, self-host fonts, reserve layout space, lazy-load below-fold media, reduce client JavaScript and add a lightweight image treatment. Preserve the visual direction.", Acceptance: []string{"`npm run build`"}, Checks: []string{"Images have dimensions and modern source formats.", "No unnecessary client-side JavaScript is shipped for static content."}},
		{ID: "08-quality-gate", Title: "Run release quality gate", Phase: "qa", Skill: "sf-quality-gate", Priority: 80, DependsOn: []string{"06-seo-structured-data", "07-performance-assets"}, Instructions: "Run the full quality gate: unit tests, production build, type checks, route smoke tests, JSON-LD parsing/validation, sitemap/robots/canonical checks, llms.txt presence and link validity, referenced-asset existence (og:image, logo, JSON-LD image/url), placeholder scan, accessibility review, responsive screenshots and performance budget. The placeholder scan must fail on any `example.com`, truncated/ellipsis placeholder URL (e.g. `dp/B0C...`), lorem ipsum, TODO/FIXME marker, missing 404 page, missing llms.txt, or any image/asset reference without a matching file in the build output; replace every hit with real values or remove the feature. Fix all release-blocking defects and write the evidence to `docs/sitefactory/quality-report.md`. A missing provider is `not_configured`, never a pass.", Acceptance: []string{"`npm run build`", "`npm run test`"}, Checks: []string{"The quality report contains command output, route results, screenshots/evidence and remaining non-blocking risks.", "The placeholder scan reports zero hits for example.com, truncated URLs, lorem ipsum, TODO/FIXME, missing 404/llms.txt and missing referenced assets.", "No BLOCK-level defect remains."}},
		{ID: "09-release-package", Title: "Prepare release package", Phase: "release", Skill: "sf-release", Priority: 90, DependsOn: []string{"08-quality-gate"}, Instructions: "Prepare the deployable release package and `docs/sitefactory/release-checklist.md`: environment variables (names only), domain/canonical configuration, hosting steps, analytics/conversion events, rollback steps, sitemap submission and post-launch checks. Never commit secrets or publish without explicit approval.", Acceptance: []string{"`npm run build`"}, Checks: []string{"The release checklist includes preview, production, rollback and post-launch verification.", "No credential or production secret is included."}},
	}
}

func acceptanceMarkdown(stack StackDecision) string {
	return fmt.Sprintf(`# Acceptance Criteria

- [ ] %s production build succeeds
- [ ] Strict TypeScript passes
- [ ] All MVP routes return 200 and render meaningful content
- [ ] No console errors or broken links
- [ ] Schema markup parses and matches visible content
- [ ] Sitemap, robots.txt, canonical URLs and 404 page exist
- [ ] Search works when configured, otherwise reports not_configured
- [ ] Accessibility: keyboard, focus, contrast and reduced motion pass
- [ ] Responsive layouts pass at mobile and desktop widths
- [ ] Core Web Vitals budget is checked
- [ ] No provider or evidence value was invented

Selected stack: %s / %s.
`, stack.Framework, stack.Framework, stack.Runtime)
}

func visualDirection(project *store.Project, product *store.Product, stack StackDecision) string {
	return fmt.Sprintf(`# Visual Direction

**Status:** AI_JUDGMENT — refine with real brand assets and user feedback.

- Product: %s
- Audience: %s
- Core need: %s
- Market/language: %s / %s
- Stack: %s

## Required design read
State the page kind, audience, emotional promise and one visual metaphor before writing code. Do not default to purple gradients, generic glass cards, centered AI-style heroes or interchangeable feature triplets.

## Design system requirements
- One coherent palette with one primary accent; include accessible light/dark token values.
- A type scale with self-hosted or system-safe fonts and a clear editorial/content hierarchy.
- Spacing, radius, border and elevation rules that stay consistent across templates.
- Real product/lifestyle imagery or clearly labeled asset slots; no div-built fake screenshots.
- Motion must communicate hierarchy or feedback and honor the prefers-reduced-motion setting.
- Responsive behavior is specified for every multi-column section.

## Deliverable
Write the final system to docs/sitefactory/visual-direction.md, including component and page composition rules that the implementation task can follow.
`, product.Name, product.TargetUsers, product.CoreNeed, project.Market, project.Language, stack.Framework)
}

func contentModel(product *store.Product, stack StackDecision) string {
	return fmt.Sprintf(`# Content Model

Product: %s

## Model rules
- Define explicit schemas for %s content.
- Separate source facts, editorial copy, product facts and structured-data fields.
- Store verification status/source metadata with claims that depend on external evidence.
- Give every page a stable slug, title, description, intent, canonical path and template.
- Define collection/detail routes, related-content links and breadcrumb behavior.
- Use the native content mechanism selected by the stack decision: %s.

## Minimum schemas
Review, Product, Article/Guide, FAQ, Author/Organization, BreadcrumbList and WebSite where the page actually supports them.

## Deliverable
Write typed schemas and route mappings to docs/sitefactory/content-model.md.
`, product.Name, product.Category, stack.ContentSource)
}

func seoContract(product *store.Product, stack StackDecision) string {
	return fmt.Sprintf(`# SEO and Structured Data Contract

Stack: %s

## Page contract
Every indexable page must define title, description, canonical URL, robots directive, Open Graph, Twitter card, breadcrumbs and one primary JSON-LD graph. Non-indexable utility routes must not advertise indexable canonicals.

## JSON-LD rules
- Generate from shared typed content, never duplicate hand-written strings in page markup.
- Include only fields visible or substantiated on the page.
- Do not invent ratings, review counts, prices, availability, awards, authors or FAQs.
- Product and Review schema must reflect the visible page and the site's actual review/affiliate context.
- FAQ schema is allowed only when the complete question and answer are visible.
- Use stable @id values and connect entities with references or @graph.

## Validation
Add automated checks for JSON parsing, required fields, canonical consistency, schema/page-content consistency, sitemap URLs and robots directives.
`, stack.Framework)
}

func assetManifest(product *store.Product, stack StackDecision) string {
	return fmt.Sprintf(`# Asset Manifest

Product: %s

| Asset | Purpose | Format | Required behavior |
|---|---|---|---|
| Brand mark | Header/footer | SVG/AVIF/PNG | Accessible text alternative; no hand-drawn generic icon substitute |
| Hero media | Primary conversion page | AVIF/WebP | Explicit dimensions, responsive source set, preload only for LCP |
| Supporting media | Content sections | AVIF/WebP | Lazy-load below fold; descriptive alt text |
| OG image | Social preview | PNG/JPEG | 1200×630 target; stable URL and correct metadata |
| Favicon | Browser chrome | SVG/ICO | Correct theme and contrast |

Rules:
- Generate real visual assets with the available image tool when suitable; otherwise leave named asset slots and a source request.
- Do not embed copyrighted assets without a license or user-provided source.
- Never encode critical text inside raster images.
`, product.Name)
}

func bulletList(values []string) string {
	if len(values) == 0 {
		return "- No additional reason recorded"
	}
	var b strings.Builder
	for _, value := range values {
		b.WriteString("- " + value + "\n")
	}
	return strings.TrimSpace(b.String())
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
