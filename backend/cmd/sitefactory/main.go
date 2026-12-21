package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"sitefactory/internal/config"
	"sitefactory/internal/lifecycle"
	"sitefactory/internal/piagent"
	"sitefactory/internal/planner"
	"sitefactory/internal/providers"
	"sitefactory/internal/rules"
	"sitefactory/internal/scoring"
	"sitefactory/internal/server"
	"sitefactory/internal/store"
)

func main() {
	cfg := config.Load()
	if len(os.Args) < 2 {
		printUsage()
		return
	}
	flag.CommandLine.SetOutput(io.Discard)
	rulesDir := flag.String("rules", cfg.RulesDir, "rules directory")
	dbPath := flag.String("db", cfg.DBPath, "sqlite path")
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		printUsage()
		return
	}
	set, err := rules.LoadSet(*rulesDir)
	if err != nil {
		fatal("load rules: %v", err)
	}
	if args[0] == "serve" {
		runServe(cfg, set, *dbPath)
		return
	}
	st, err := store.Open(*dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer st.Close()
	if err := runCommand(cfg, set, st, args); err != nil {
		fatal("%v", err)
	}
}

func runServe(cfg config.Config, set *rules.Set, dbPath string) {
	st, err := store.Open(dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer st.Close()
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	registry := providers.NewRegistry(
		providers.NewRDAP(cfg.Providers.RDAP, time.Duration(cfg.ProviderTimeoutSec)*time.Second),
		providers.NewWayback(cfg.Providers.Wayback, time.Duration(cfg.ProviderTimeoutSec)*time.Second),
		providers.NewGSC(cfg.Providers.GSC, time.Duration(cfg.ProviderTimeoutSec)*time.Second),
		providers.NewBing(cfg.Providers.Bing, time.Duration(cfg.ProviderTimeoutSec)*time.Second),
		providers.NewGoogleAds(cfg.Providers.GoogleAds),
		providers.NewAmazon(cfg.Providers.Amazon),
		providers.CSVProvider{},
	)
	var pi *piagent.PiClient
	if cfg.PiEnabled {
		ctx := context.Background()
		pi, err = piagent.New(ctx, cfg.PiBinary, cfg.PiArgs)
		if err != nil {
			logger.Warn("Pi unavailable; API remains usable", "error", err)
			pi = nil
		}
	}
	if pi != nil {
		defer pi.Close()
	}
	schedulerCtx, schedulerCancel := context.WithCancel(context.Background())
	defer schedulerCancel()
	go (&lifecycle.Scheduler{Store: st, Interval: time.Duration(cfg.ReviewIntervalSec) * time.Second, MinVisitsKill: cfg.MinVisitsKill, MinImpressions60d: cfg.MinImpressions60d, EvidenceMaxAgeDays: cfg.EvidenceMaxAgeDays, Logger: logger}).Run(schedulerCtx)
	srv := server.New(cfg, st, set, registry, pi, logger)
	if pi != nil {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		promptTimeout := time.Duration(cfg.PiTimeoutSec) * time.Second
		if promptTimeout <= 0 || promptTimeout > 30*time.Minute {
			promptTimeout = 30 * time.Minute
		}
		pipeline := &piagent.PipelineRunner{Client: pi, Store: st, WorkDir: cfg.WorkDir, SkillDir: filepath.Join(cfg.Root, ".agents", "skills"), AllowedCommands: cfg.AllowCommands, MaxRetries: 3, TimeoutPerTask: promptTimeout * 4, PromptTimeout: promptTimeout, Logger: logger}
		go pipeline.Run(ctx)
		logger.Info("Pi build pipeline active", "workdir", cfg.WorkDir, "skill_dir", filepath.Join(cfg.Root, ".agents", "skills"), "prompt_timeout", promptTimeout.String())
	}
	logger.Info("SiteFactory API listening", "addr", cfg.HTTPAddr, "rules", set.Version())
	if err := http.ListenAndServe(cfg.HTTPAddr, srv.Handler()); err != nil {
		fatal("server: %v", err)
	}
}

func runCommand(cfg config.Config, set *rules.Set, st *store.Store, args []string) error {
	switch args[0] {
	case "score":
		if len(args) < 3 {
			return fmt.Errorf("usage: score product|domain|site --json '{...}'")
		}
		return runScore(set, args[1], args[2:])
	case "gates":
		return runGates(set, args[1:])
	case "final":
		if len(args) < 4 {
			return fmt.Errorf("usage: final <product> <domain> <site>")
		}
		fmt.Printf("Final Score: %.1f\n", scoring.FinalScore(parseFloat(args[1]), parseFloat(args[2]), parseFloat(args[3]), &set.Matching))
		return nil
	case "eval":
		return runEval(set, st, args[1:])
	case "plan":
		return runPlan(set, st, args[1:])
	case "tasks":
		return runTasks(set, st, args[1:])
	case "build":
		return runBuild(st, args[1:])
	case "pipeline":
		return runPipeline(set, st, args[1:])
	case "import-domains":
		return runImportDomains(st, args[1:])
	case "keywords":
		return runKeywords(st, args[1:])
	case "match":
		return runMatch(set, st, args[1:])
	case "provider-status":
		registry := providers.NewRegistry(providers.NewRDAP(cfg.Providers.RDAP, 30*time.Second), providers.NewWayback(cfg.Providers.Wayback, 30*time.Second), providers.NewGSC(cfg.Providers.GSC, 30*time.Second), providers.NewBing(cfg.Providers.Bing, 30*time.Second), providers.NewGoogleAds(cfg.Providers.GoogleAds), providers.NewAmazon(cfg.Providers.Amazon), providers.CSVProvider{})
		return printJSON(registry.Statuses())
	case "backup":
		return runBackup(st, args[1:])
	case "openapi":
		return server.WriteOpenAPI(os.Stdout)
	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func printUsage() {
	fmt.Print(`SiteFactory

Usage:
  sitefactory [global flags] serve
  sitefactory [global flags] score product|domain|site --json '{...}'
  sitefactory [global flags] gates --json '{...}'
  sitefactory [global flags] eval --project ID --product ID --domain ID
  sitefactory [global flags] plan --project ID --product ID --domain ID --out DIR [--stack auto|astro|tanstack-start]
  sitefactory [global flags] tasks --project ID --plan DIR --out DIR
  sitefactory [global flags] build --project ID --plan DIR --out DIR
  sitefactory [global flags] pipeline --project ID --product ID --domain ID --out DIR [--stack auto|astro|tanstack-start]

One-shot website pipeline: sitefactory pipeline generates the plan package and
the dependency-aware Pi task DAG. With SITEFACTORY_PI_ENABLED=true the API
server promotes ready tasks automatically until QA and release phases complete.
  sitefactory [global flags] import-domains --file FILE
  sitefactory [global flags] keywords --product ID [--set '[{keyword,volume,cpc,kd,source,confidence}]']
  sitefactory [global flags] match
  sitefactory [global flags] provider-status
  sitefactory [global flags] backup --out FILE
  sitefactory [global flags] openapi

Runtime configuration uses SITEFACTORY_* environment variables. See .env.example.
`)
}
func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ERROR: "+format+"\n", args...)
	os.Exit(1)
}
func valueArg(args []string, name string) (string, error) {
	for i, a := range args {
		if a == name && i+1 < len(args) {
			return args[i+1], nil
		}
	}
	return "", fmt.Errorf("missing %s", name)
}
func parseFloat(v string) float64 { var n float64; _, _ = fmt.Sscanf(v, "%f", &n); return n }
func printJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

func runScore(set *rules.Set, kind string, args []string) error {
	jsonStr, err := valueArg(args, "--json")
	if err != nil {
		return err
	}
	var in scoring.Input
	if err := json.Unmarshal([]byte(jsonStr), &in); err != nil {
		return err
	}
	var out scoring.ScoreResult
	switch kind {
	case "product":
		out = scoring.Score(&set.Product, &in)
	case "domain":
		out = scoring.Score(&set.Domain, &in)
	case "site":
		out = scoring.Score(&set.Site, &in)
	default:
		return fmt.Errorf("unknown score kind: %s", kind)
	}
	return printJSON(out)
}
func runGates(set *rules.Set, args []string) error {
	v, err := valueArg(args, "--json")
	if err != nil {
		return err
	}
	var in scoring.GateInput
	if err := json.Unmarshal([]byte(v), &in); err != nil {
		return err
	}
	g := scoring.RunGates(set.Gates.Gates, in)
	d, r := scoring.Decide(g)
	return printJSON(map[string]any{"decision": d, "gates": g, "reasons": r})
}

func runEval(set *rules.Set, st *store.Store, args []string) error {
	pid, err := planner.ParseID(mustArg(args, "--project"))
	if err != nil {
		return err
	}
	productID, err := planner.ParseID(mustArg(args, "--product"))
	if err != nil {
		return err
	}
	domainID, err := planner.ParseID(mustArg(args, "--domain"))
	if err != nil {
		return err
	}
	project, err := st.GetProject(pid)
	if err != nil {
		return err
	}
	product, err := st.GetProduct(productID)
	if err != nil {
		return err
	}
	if project == nil || product == nil {
		return fmt.Errorf("project or product not found")
	}
	domains, err := st.ListDomains()
	if err != nil {
		return err
	}
	var domain *store.Domain
	for i := range domains {
		if domains[i].ID == domainID {
			domain = &domains[i]
		}
	}
	if domain == nil {
		return fmt.Errorf("domain not found")
	}
	summary := computeScores(st, set, project, product, domain)
	pScore, dScore, sScore := summary.product, summary.domain, summary.site
	final := summary.final
	gates := summary.gates
	decision, reasons := summary.decision, summary.reasons
	detail := map[string]any{"product": pScore, "domain": dScore, "site": sScore, "gates": gates, "reasons": reasons, "decision": decision}
	b, _ := json.Marshal(detail)
	e := &store.Evaluation{ProjectID: pid, ProductID: productID, DomainID: domainID, RulesVersion: set.Version(), ProductScore: pScore.Score, DomainScore: dScore.Score, SiteScore: sScore.Score, FinalScore: final, Detail: string(b), Verdict: decision}
	if err := st.SaveEvaluation(e); err != nil {
		return err
	}
	_ = st.SaveDecision(&store.Decision{EvaluationID: e.ID, Decision: decision, Gates: string(mustJSON(gates)), Reasons: strings.Join(reasons, "\n"), DecidedBy: "engine"})
	return printJSON(map[string]any{"evaluation": e, "decision": decision, "reasons": reasons})
}
func mustArg(args []string, name string) string { v, _ := valueArg(args, name); return v }
func mustJSON(v any) []byte                     { b, _ := json.Marshal(v); return b }
func ptr(v float64) *float64                    { return &v }
func inputFromEvidence(st *store.Store, subject string, id int64) *scoring.Input {
	in := &scoring.Input{}
	ev, _ := st.ListEvidence(subject, id)
	for _, e := range ev {
		v, _ := fmt.Sscanf(e.Value, "%f", new(float64))
		_ = v
		n, err := strconv.ParseFloat(e.Value, 64)
		if err != nil {
			if e.Metric == "trend_direction" {
				x := e.Value
				in.TrendDirection = &x
			}
			continue
		}
		switch e.Metric {
		case "search_volume":
			in.SearchVolume = &n
		case "cpc":
			in.CPC = &n
		case "affiliate_commission_pct":
			in.AffiliateCommissionPct = &n
		case "product_price":
			in.ProductPrice = &n
		case "keyword_difficulty":
			in.KeywordDifficulty = &n
		case "serp_big_brands":
			in.SerpBigBrands = &n
		case "supply_availability":
			in.SupplyAvailability = &n
		case "mvp_effort_days":
			in.MvpEffortDays = &n
		case "content_pages_estimate":
			in.ContentPagesEstimate = &n
		case "market_countries":
			in.MarketCountries = &n
		case "payback_months":
			in.PaybackMonths = &n
		case "validation_score":
			in.ValidationScore = &n
		case "keyword_coverage":
			in.KeywordCoverage = &n
		case "intent_clarity":
			in.IntentClarity = &n
		case "launch_page_count":
			in.LaunchPageCount = &n
		case "monetization_score":
			in.MonetizationScore = &n
		case "differentiation_score":
			in.DifferentiationScore = &n
		case "tech_score":
			in.TechScore = &n
		case "operational_score":
			in.OperationalScore = &n
		}
	}
	return in
}

type scoreSummary struct {
	product  *scoring.ScoreResult
	domain   *scoring.ScoreResult
	site     *scoring.ScoreResult
	final    float64
	input    *scoring.Input
	gates    []scoring.GateResult
	decision string
	reasons  []string
}

func computeScores(st *store.Store, set *rules.Set, project *store.Project, product *store.Product, domain *store.Domain) scoreSummary {
	in := inputFromEvidence(st, "product", product.ID)
	// merge site-type evidence (attached to project)
	siteIn := inputFromEvidence(st, "site", project.ID)
	if siteIn.ValidationScore != nil {
		in.ValidationScore = siteIn.ValidationScore
	}
	if siteIn.KeywordCoverage != nil {
		in.KeywordCoverage = siteIn.KeywordCoverage
	}
	if siteIn.IntentClarity != nil {
		in.IntentClarity = siteIn.IntentClarity
	}
	if siteIn.LaunchPageCount != nil {
		in.LaunchPageCount = siteIn.LaunchPageCount
	}
	if siteIn.MonetizationScore != nil {
		in.MonetizationScore = siteIn.MonetizationScore
	}
	if siteIn.DifferentiationScore != nil {
		in.DifferentiationScore = siteIn.DifferentiationScore
	}
	if siteIn.TechScore != nil {
		in.TechScore = siteIn.TechScore
	}
	if siteIn.OperationalScore != nil {
		in.OperationalScore = siteIn.OperationalScore
	}
	in.TLDScore = ptr(scoring.TLDScore(domain.TLD))
	in.HistoryClean = ptr(scoring.HistoryCleanScore(domain.HistoryStatus))
	pScore := scoring.Score(&set.Product, in)
	dScore := scoring.Score(&set.Domain, in)
	sScore := scoring.Score(&set.Site, in)
	final := scoring.FinalScore(pScore.Score, dScore.Score, sScore.Score, &set.Matching)
	hasKW, _ := st.HasVerifiedKeywords(product.ID)
	gates := scoring.RunGates(set.Gates.Gates, scoring.GateInput{HasProduct: true, BusinessModel: product.BusinessModel, DomainOwnership: domain.Ownership, DomainRegistered: domain.Registered != 0, TrademarkRisk: domain.TrademarkRisk != 0, HistoryStatus: domain.HistoryStatus, SpellScore: in.SpellScore, ExpectedMarket: domain.ExpectedMarket, ProjectMarket: project.Market, HasVerifiedKW: hasKW})
	decision, reasons := scoring.Decide(gates)
	return scoreSummary{product: &pScore, domain: &dScore, site: &sScore, final: final, input: in, gates: gates, decision: decision, reasons: reasons}
}

func runPlan(set *rules.Set, st *store.Store, args []string) error {
	pid, err := planner.ParseID(mustArg(args, "--project"))
	if err != nil {
		return err
	}
	productID, err := planner.ParseID(mustArg(args, "--product"))
	if err != nil {
		return err
	}
	domainID, err := planner.ParseID(mustArg(args, "--domain"))
	if err != nil {
		return err
	}
	out, _ := valueArg(args, "--out")
	if out == "" {
		out = filepath.Join("website-plan", fmt.Sprint(pid))
	}
	stackOverride, _ := valueArg(args, "--stack")
	p, err := st.GetProject(pid)
	if err != nil {
		return err
	}
	product, err := st.GetProduct(productID)
	if err != nil {
		return err
	}
	domains, err := st.ListDomains()
	if err != nil {
		return err
	}
	var domain *store.Domain
	for i := range domains {
		if domains[i].ID == domainID {
			domain = &domains[i]
		}
	}
	if p == nil || product == nil || domain == nil {
		return fmt.Errorf("project/product/domain not found")
	}
	summary := computeScores(st, set, p, product, domain)
	path, err := planner.Generate(planner.PlanInput{Project: p, Product: product, Domain: domain, FinalScore: summary.final, RulesVersion: set.Version(), OutputDir: out, StackOverride: stackOverride})
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"status": "created", "path": path, "final_score": summary.final})
}
func runTasks(set *rules.Set, st *store.Store, args []string) error {
	pid, err := planner.ParseID(mustArg(args, "--project"))
	if err != nil {
		return err
	}
	planDir, _ := valueArg(args, "--plan")
	if planDir == "" {
		return fmt.Errorf("missing --plan")
	}
	out, _ := valueArg(args, "--out")
	if out == "" {
		out = "tasks"
	}
	stack, err := stackFromPlan(planDir)
	if err != nil {
		return err
	}
	dir, tasks, err := planner.GenerateTaskPackage(pid, planDir, out, stack)
	if err != nil {
		return err
	}
	tasks, err = planner.SyncTasks(st, tasks)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"directory": dir, "tasks": tasks})
}

func runBuild(st *store.Store, args []string) error {
	pid, err := planner.ParseID(mustArg(args, "--project"))
	if err != nil {
		return err
	}
	planDir, _ := valueArg(args, "--plan")
	if planDir == "" {
		return fmt.Errorf("missing --plan")
	}
	out, _ := valueArg(args, "--out")
	if out == "" {
		out = "tasks"
	}
	stack, err := stackFromPlan(planDir)
	if err != nil {
		return err
	}
	dir, tasks, err := planner.GenerateTaskPackage(pid, planDir, out, stack)
	if err != nil {
		return err
	}
	tasks, err = planner.SyncTasks(st, tasks)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"status": "created", "directory": dir, "tasks": tasks})
}

func runPipeline(set *rules.Set, st *store.Store, args []string) error {
	pid, err := planner.ParseID(mustArg(args, "--project"))
	if err != nil {
		return err
	}
	productID, err := planner.ParseID(mustArg(args, "--product"))
	if err != nil {
		return err
	}
	domainID, err := planner.ParseID(mustArg(args, "--domain"))
	if err != nil {
		return err
	}
	out, _ := valueArg(args, "--out")
	if out == "" {
		out = filepath.Join("exports", fmt.Sprint(pid))
	}
	stackOverride, _ := valueArg(args, "--stack")
	planPath, err := runPlanToPath(set, st, pid, productID, domainID, out, stackOverride)
	if err != nil {
		return err
	}
	stack, err := stackFromPlan(planPath)
	if err != nil {
		return err
	}
	taskDir, tasks, err := planner.GenerateTaskPackage(pid, planPath, filepath.Join(out, "tasks"), stack)
	if err != nil {
		return err
	}
	tasks, err = planner.SyncTasks(st, tasks)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"status": "created", "plan": planPath, "task_directory": taskDir, "tasks": tasks})
}

func runPlanToPath(set *rules.Set, st *store.Store, pid, productID, domainID int64, out, stackOverride string) (string, error) {
	p, err := st.GetProject(pid)
	if err != nil {
		return "", err
	}
	product, err := st.GetProduct(productID)
	if err != nil {
		return "", err
	}
	domains, err := st.ListDomains()
	if err != nil {
		return "", err
	}
	var domain *store.Domain
	for i := range domains {
		if domains[i].ID == domainID {
			domain = &domains[i]
		}
	}
	if p == nil || product == nil || domain == nil {
		return "", fmt.Errorf("project/product/domain not found")
	}
	summary := computeScores(st, set, p, product, domain)
	return planner.Generate(planner.PlanInput{Project: p, Product: product, Domain: domain, FinalScore: summary.final, RulesVersion: set.Version(), OutputDir: out, StackOverride: stackOverride})
}

func stackFromPlan(planDir string) (planner.StackDecision, error) {
	data, err := os.ReadFile(filepath.Join(planDir, "stack-decision.json"))
	if err != nil {
		return planner.StackDecision{}, fmt.Errorf("read stack decision: %w", err)
	}
	var stack planner.StackDecision
	if err := json.Unmarshal(data, &stack); err != nil {
		return planner.StackDecision{}, fmt.Errorf("parse stack decision: %w", err)
	}
	return stack, nil
}
func runImportDomains(st *store.Store, args []string) error {
	path, err := valueArg(args, "--file")
	if err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r := csv.NewReader(f)
	var domains []string
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		for _, v := range row {
			v = strings.TrimSpace(v)
			if v != "" && v != "domain" {
				domains = append(domains, v)
			}
		}
	}
	n, err := st.InsertDomainsBulk(domains)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"inserted": n})
}
func runBackup(st *store.Store, args []string) error {
	out, err := valueArg(args, "--out")
	if err != nil {
		return err
	}
	return fmt.Errorf("use sitefactory-backup --db <source> --out %s", out)
}

// runKeywords stores or lists a product's VERIFIED keyword set:
//
//	sitefactory keywords --product ID --set '[{...}]'   (store)
//	sitefactory keywords --product ID                  (list/verify)
func runKeywords(st *store.Store, args []string) error {
	pid, err := planner.ParseID(mustArg(args, "--product"))
	if err != nil {
		return err
	}
	product, err := st.GetProduct(pid)
	if err != nil {
		return err
	}
	if product == nil {
		return fmt.Errorf("product not found")
	}
	setJSON, _ := valueArg(args, "--set")
	if setJSON == "" {
		ok, count := st.HasVerifiedKeywords(pid)
		sets, err := st.ListKeywordSets(pid)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"product_id": pid, "has_verified_keywords": ok, "keyword_count": count, "sets": sets})
	}
	var keywords []store.Keyword
	if err := json.Unmarshal([]byte(setJSON), &keywords); err != nil {
		return fmt.Errorf("invalid --set JSON: %w", err)
	}
	if err := st.SaveKeywordSet(pid, "cli-import", keywords); err != nil {
		return err
	}
	return printJSON(map[string]any{"product_id": pid, "stored": len(keywords)})
}

// runMatch computes the product × domain matching matrix from stored records.
// Domain scores use deterministic derivations only; judgment metrics come from
// stored domain evidence when present.
func runMatch(set *rules.Set, st *store.Store, args []string) error {
	products, err := st.ListProducts()
	if err != nil {
		return err
	}
	domains, err := st.ListDomains()
	if err != nil {
		return err
	}
	productMinis := make([]scoring.ProductMini, 0, len(products))
	for _, p := range products {
		productMinis = append(productMinis, scoring.ProductMini{ID: p.ID, Name: p.Name})
	}
	domainMinis := make([]scoring.DomainMini, 0, len(domains))
	for _, d := range domains {
		domainMinis = append(domainMinis, scoring.DomainMini{ID: d.ID, Domain: d.Domain, TLD: d.TLD, ExpectedMarket: d.ExpectedMarket, HistoryStatus: d.HistoryStatus, TrademarkRisk: d.TrademarkRisk, AIAnalysis: d.AIAnalysis})
	}
	productScores := map[int64]float64{}
	results := scoring.MatchMatrix(productMinis, domainMinis, productScores, set)
	return printJSON(map[string]any{"matches": results, "count": len(results)})
}
