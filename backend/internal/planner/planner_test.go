package planner

import (
	"testing"

	"sitefactory/internal/store"
)

func TestSelectStackChoosesAstroForContentSite(t *testing.T) {
	project := &store.Project{BusinessModel: "Affiliate", Goal: "SEO traffic", Category: "Pet Supplies"}
	product := &store.Product{Name: "Automatic Cat Litter Box", BusinessModel: "Affiliate", Category: "Pet Tech", CoreNeed: "Comparison"}
	decision, err := SelectStack(project, product, "auto")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Framework != "Astro" {
		t.Fatalf("framework = %s, want Astro", decision.Framework)
	}
	if decision.Hosting != "Cloudflare Pages" {
		t.Fatalf("hosting = %s, want Cloudflare Pages", decision.Hosting)
	}
}

func TestSelectStackChoosesTanStackForApplication(t *testing.T) {
	project := &store.Project{BusinessModel: "SaaS", Goal: "Authenticated dashboard", Notes: "Real-time workflow with user login"}
	product := &store.Product{Name: "Operations SaaS", BusinessModel: "Own product", Category: "Productivity"}
	decision, err := SelectStack(project, product, "auto")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Framework != "TanStack Start" {
		t.Fatalf("framework = %s, want TanStack Start", decision.Framework)
	}
	if decision.Hosting != "Cloudflare Workers" {
		t.Fatalf("hosting = %s, want Cloudflare Workers", decision.Hosting)
	}
}

func TestSelectStackSupportsExplicitOverride(t *testing.T) {
	project := &store.Project{BusinessModel: "Affiliate"}
	product := &store.Product{Name: "Review site"}
	decision, err := SelectStack(project, product, "astro")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Framework != "Astro" {
		t.Fatalf("framework = %s, want Astro", decision.Framework)
	}
}

func TestTaskBlueprintDependencyGraph(t *testing.T) {
	blueprints := TaskBlueprints(StackDecision{Framework: "Astro"})
	if len(blueprints) != 9 {
		t.Fatalf("task count = %d, want 9", len(blueprints))
	}
	known := map[string]bool{}
	for _, task := range blueprints {
		if known[task.ID] {
			t.Fatalf("duplicate task id %s", task.ID)
		}
		known[task.ID] = true
		if task.Skill == "" || task.Phase == "" {
			t.Fatalf("task %s missing skill or phase", task.ID)
		}
	}
	for _, task := range blueprints {
		for _, dependency := range task.DependsOn {
			if !known[dependency] {
				t.Fatalf("task %s has unknown dependency %s", task.ID, dependency)
			}
		}
	}
}
