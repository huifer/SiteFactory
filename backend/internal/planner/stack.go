package planner

import (
	"fmt"
	"strings"

	"sitefactory/internal/store"
)

// StackDecision is deterministic so a project can be regenerated without a model changing the framework.
type StackDecision struct {
	Framework            string   `json:"framework"`
	Runtime              string   `json:"runtime"`
	Rendering            string   `json:"rendering"`
	Language             string   `json:"language"`
	Styling              string   `json:"styling"`
	Hosting              string   `json:"hosting"`
	ContentSource        string   `json:"content_source"`
	DataSource           string   `json:"data_source"`
	Search               string   `json:"search"`
	Testing              string   `json:"testing"`
	Deployment           string   `json:"deployment"`
	Reasons              []string `json:"reasons"`
	RejectedAlternatives []string `json:"rejected_alternatives"`
	DecisionVersion      string   `json:"decision_version"`
}

// SelectStack chooses between Astro and TanStack Start from product shape and operating constraints.
func SelectStack(project *store.Project, product *store.Product, override string) (StackDecision, error) {
	if project == nil || product == nil {
		return StackDecision{}, fmt.Errorf("project and product are required")
	}
	framework := strings.ToLower(strings.TrimSpace(override))
	if framework == "" {
		framework = "auto"
	}
	switch framework {
	case "auto", "astro", "tanstack-start", "tanstack":
	default:
		return StackDecision{}, fmt.Errorf("unsupported stack %q (use auto, astro, or tanstack-start)", override)
	}

	dynamicSignals := []string{}
	contentSignals := []string{}
	text := strings.ToLower(strings.Join([]string{
		project.BusinessModel, project.Goal, project.Notes, project.Category,
		product.BusinessModel, product.Name, product.Category, product.TargetUsers, product.CoreNeed,
	}, " "))
	for _, signal := range []string{"saas", "dashboard", "marketplace", "realtime", "real-time", "authentication", "account", "user login", "subscription", "workflow", "admin panel", "crm", "app"} {
		if strings.Contains(text, signal) {
			dynamicSignals = append(dynamicSignals, signal)
		}
	}
	for _, signal := range []string{"affiliate", "advertising", "lead gen", "lead generation", "seo", "content", "review", "comparison", "directory", "traffic", "editorial"} {
		if strings.Contains(text, signal) {
			contentSignals = append(contentSignals, signal)
		}
	}

	if framework == "auto" {
		if len(dynamicSignals) > 0 && len(contentSignals) == 0 {
			framework = "tanstack-start"
		} else {
			framework = "astro"
		}
	}

	decision := StackDecision{
		DecisionVersion: "stack-rules-v1",
		Language:        "TypeScript (strict)",
		Styling:         "Tailwind CSS v4 + CSS variables",
		Testing:         "Vitest",
	}
	switch framework {
	case "astro":
		decision.Framework = "Astro"
		decision.Runtime = "Static HTML + optional Astro islands"
		decision.Rendering = "Static by default; opt-in SSR only for a measured requirement"
		decision.Hosting = "Cloudflare Pages"
		decision.ContentSource = "Astro Content Collections (Markdown/MDX) + typed data files"
		decision.DataSource = "Build-time content collections; external APIs only through cached server endpoints"
		decision.Search = "Pagefind"
		decision.Deployment = "Cloudflare Pages build output with preview deployments"
		decision.Reasons = append(decision.Reasons, "The selected product and operating goal are content/SEO-led or do not require an authenticated application runtime.")
		if len(contentSignals) > 0 {
			decision.Reasons = append(decision.Reasons, "Detected content/site signals: "+strings.Join(contentSignals, ", ")+".")
		}
		if len(dynamicSignals) > 0 {
			decision.Reasons = append(decision.Reasons, "Dynamic signals were present ("+strings.Join(dynamicSignals, ", ")+") but content/SEO signals dominate; use islands instead of an application framework.")
		}
		decision.RejectedAlternatives = append(decision.RejectedAlternatives, "TanStack Start adds an application runtime that the current product shape does not require.")
	case "tanstack-start", "tanstack":
		decision.Framework = "TanStack Start"
		decision.Runtime = "React server runtime"
		decision.Rendering = "Server-rendered routes with client hydration only where needed"
		decision.Hosting = "Cloudflare Workers"
		decision.ContentSource = "Typed content/data services + React route loaders"
		decision.DataSource = "Server functions and external APIs with explicit configuration and error states"
		decision.Search = "Server-side search adapter or hosted provider when configured"
		decision.Deployment = "Cloudflare Workers deployment"
		decision.Reasons = append(decision.Reasons, "The selected product requires application-like state, routes, accounts, dashboards, or interactive workflows.")
		if len(dynamicSignals) > 0 {
			decision.Reasons = append(decision.Reasons, "Detected application signals: "+strings.Join(dynamicSignals, ", ")+".")
		}
		decision.RejectedAlternatives = append(decision.RejectedAlternatives, "Astro islands would increase coordination cost for a primarily interactive application.")
	}
	return decision, nil
}
