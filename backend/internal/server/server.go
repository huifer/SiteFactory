package server

import (
	"context"
	"encoding/json"
	"errors"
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
	"sitefactory/internal/store"
)

type Server struct {
	cfg       config.Config
	store     *store.Store
	rules     *rules.Set
	providers *providers.Registry
	pi        *piagent.PiClient
	logger    *slog.Logger
}

func New(cfg config.Config, st *store.Store, ruleSet *rules.Set, registry *providers.Registry, pi *piagent.PiClient, logger *slog.Logger) *Server {
	return &Server{cfg: cfg, store: st, rules: ruleSet, providers: registry, pi: pi, logger: logger}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /api/v1/provider-status", s.providerStatus)
	mux.HandleFunc("GET /api/v1/projects", s.projects)
	mux.HandleFunc("POST /api/v1/projects", s.createProject)
	mux.HandleFunc("GET /api/v1/projects/{id}", s.project)
	mux.HandleFunc("POST /api/v1/projects/{id}/transition", s.transition)
	mux.HandleFunc("GET /api/v1/projects/{id}/lifecycle", s.lifecycle)
	mux.HandleFunc("POST /api/v1/projects/{id}/metrics", s.metrics)
	mux.HandleFunc("POST /api/v1/projects/{id}/performance", s.performance)
	mux.HandleFunc("GET /api/v1/products", s.products)
	mux.HandleFunc("POST /api/v1/products", s.createProduct)
	mux.HandleFunc("GET /api/v1/domains", s.domains)
	mux.HandleFunc("POST /api/v1/domains/import", s.importDomains)
	mux.HandleFunc("POST /api/v1/domains/{domain}/lookup", s.lookupDomain)
	mux.HandleFunc("GET /api/v1/evidence/{subjectType}/{subjectID}", s.evidence)
	mux.HandleFunc("POST /api/v1/research/keywords", s.researchKeywords)
	mux.HandleFunc("POST /api/v1/products/{id}/keywords", s.importKeywords)
	mux.HandleFunc("GET /api/v1/tasks", s.tasks)
	mux.HandleFunc("GET /api/v1/evaluations", s.evaluations)
	mux.HandleFunc("GET /api/v1/evaluations/{id}", s.evaluationDetail)
	mux.HandleFunc("GET /api/v1/match", s.matchMatrix)
	mux.HandleFunc("GET /api/v1/projects/{id}/tasks", s.projectTasks)
	mux.HandleFunc("POST /api/v1/projects/{id}/pipeline", s.startPipeline)
	mux.HandleFunc("POST /api/v1/tasks/{id}/run", s.runTask)
	mux.HandleFunc("POST /api/v1/score/{kind}", s.score)
	mux.HandleFunc("POST /api/v1/gates", s.gates)
	return cors(s.cfg.CORSOrigin, mux)
}

func cors(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": err.Error()})
}
func decode(r *http.Request, out any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(out)
}
func idParam(r *http.Request) (int64, error) { return strconv.ParseInt(r.PathValue("id"), 10, 64) }

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"status": "ok", "environment": s.cfg.Environment, "rules_version": s.rules.Version(), "pi_enabled": s.pi != nil})
}
func (s *Server) providerStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.providers.Statuses())
}

func (s *Server) projects(w http.ResponseWriter, r *http.Request) {
	out, err := s.store.ListProjects()
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	var p store.Project
	if err := decode(r, &p); err != nil {
		writeError(w, 400, err)
		return
	}
	if p.Name == "" {
		writeError(w, 400, errors.New("name is required"))
		return
	}
	if p.Status == "" {
		p.Status = lifecycle.Idea
	}
	if err := s.store.CreateProject(&p); err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 201, p)
}
func (s *Server) project(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	p, err := s.store.GetProject(id)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	if p == nil {
		writeError(w, 404, errors.New("project not found"))
		return
	}
	products, _ := s.store.ProjectProducts(id)
	domains, _ := s.store.ProjectDomains(id)
	events, _ := s.store.ListLifecycleEvents(id)
	reviews, _ := s.store.ListReviews(id, false)
	writeJSON(w, 200, map[string]any{"project": p, "products": products, "domains": domains, "events": events, "reviews": reviews})
}

func (s *Server) transition(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	var req struct {
		To     string `json:"to"`
		Reason string `json:"reason"`
		Actor  string `json:"actor"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err)
		return
	}
	if req.Actor == "" {
		req.Actor = "api"
	}
	event, err := s.store.TransitionProject(id, req.To, req.Reason, req.Actor)
	if err != nil {
		writeError(w, 409, err)
		return
	}
	if req.To == lifecycle.Launched {
		_ = s.store.ScheduleReviews(id, time.Now())
	}
	writeJSON(w, 200, event)
}
func (s *Server) lifecycle(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	p, err := s.store.GetProject(id)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	if p == nil {
		writeError(w, 404, errors.New("project not found"))
		return
	}
	writeJSON(w, 200, map[string]any{"current": p.Status, "allowed_next": lifecycle.AllowedNext(p.Status), "events": mustListEvents(s.store, id), "reviews": mustListReviews(s.store, id)})
}
func mustListEvents(st *store.Store, id int64) []store.LifecycleEvent {
	v, _ := st.ListLifecycleEvents(id)
	return v
}
func mustListReviews(st *store.Store, id int64) []store.LifecycleReview {
	v, _ := st.ListReviews(id, false)
	return v
}

func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	var m store.ProjectMetric
	if err := decode(r, &m); err != nil {
		writeError(w, 400, err)
		return
	}
	m.ProjectID = id
	if m.Source == "" {
		m.Source = "manual"
	}
	if err := s.store.SaveProjectMetric(&m); err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 201, m)
}
func (s *Server) products(w http.ResponseWriter, r *http.Request) {
	v, err := s.store.ListProducts()
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	var p store.Product
	if err := decode(r, &p); err != nil {
		writeError(w, 400, err)
		return
	}
	if p.Name == "" {
		writeError(w, 400, errors.New("name is required"))
		return
	}
	if p.Status == "" {
		p.Status = "candidate"
	}
	if err := s.store.CreateProduct(&p); err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 201, p)
}
func (s *Server) domains(w http.ResponseWriter, r *http.Request) {
	v, err := s.store.ListDomains()
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) importDomains(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Domains []string `json:"domains"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err)
		return
	}
	n, err := s.store.InsertDomainsBulk(req.Domains)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 201, map[string]any{"inserted": n})
}
func (s *Server) lookupDomain(w http.ResponseWriter, r *http.Request) {
	domain := r.PathValue("domain")
	result := s.providers.LookupDomain(r.Context(), domain)
	subjectID := int64(0)
	if domains, err := s.store.ListDomains(); err == nil {
		for _, item := range domains {
			if strings.EqualFold(item.Domain, domain) {
				subjectID = item.ID
				break
			}
		}
	}
	s.persistProviderEvidence(result, "domain", subjectID)
	_ = s.store.SaveProviderRun(result.Provider, "domain_lookup", "domain", subjectID, result.Status, result.Data, providerResultError(result), time.Now())
	writeJSON(w, statusForProvider(result), result)
}
func (s *Server) evidence(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("subjectID"), 10, 64)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	v, err := s.store.ListEvidence(r.PathValue("subjectType"), id)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) researchKeywords(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Seed      string `json:"seed"`
		Market    string `json:"market"`
		Language  string `json:"language"`
		ProductID int64  `json:"product_id"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err)
		return
	}
	if req.Seed == "" {
		writeError(w, 400, errors.New("seed is required"))
		return
	}
	result := s.providers.ResearchKeywords(r.Context(), req.Seed, req.Market, req.Language)
	s.persistProviderEvidence(result, "product", req.ProductID)
	writeJSON(w, statusForProvider(result), result)
}

// importKeywords stores a VERIFIED keyword set for a product from a JSON or
// CSV body. This is the evidence path behind the keywords_verified hard gate.
func (s *Server) importKeywords(w http.ResponseWriter, r *http.Request) {
	productID, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	product, err := s.store.GetProduct(productID)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	if product == nil {
		writeError(w, 404, errors.New("product not found"))
		return
	}
	var keywords []store.Keyword
	if err := decode(r, &keywords); err != nil {
		writeError(w, 400, err)
		return
	}
	if len(keywords) == 0 {
		writeError(w, 400, errors.New("keyword set is empty"))
		return
	}
	for i := range keywords {
		if keywords[i].Keyword == "" {
			writeError(w, 400, errors.New("keyword entry missing keyword"))
			return
		}
		if keywords[i].Source == "" {
			keywords[i].Source = "manual-import"
		}
		if keywords[i].Confidence == 0 {
			keywords[i].Confidence = 1
		}
	}
	if err := s.store.SaveKeywordSet(productID, "api-import", keywords); err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 201, map[string]any{"product_id": productID, "keywords": len(keywords)})
}
func (s *Server) performance(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	var req struct {
		SiteURL string `json:"site_url"`
		Start   string `json:"start"`
		End     string `json:"end"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err)
		return
	}
	start, err := time.Parse("2006-01-02", req.Start)
	if err != nil {
		writeError(w, 400, fmt.Errorf("invalid start: %w", err))
		return
	}
	end, err := time.Parse("2006-01-02", req.End)
	if err != nil {
		writeError(w, 400, fmt.Errorf("invalid end: %w", err))
		return
	}
	result := s.providers.SearchPerformance(r.Context(), req.SiteURL, start, end)
	if result.Status == "ok" {
		raw, _ := json.Marshal(result.Data)
		_ = s.store.SaveProviderRun("search-performance", "performance", "project", id, result.Status, result.Data, nil, time.Now())
		_ = s.store.SaveProjectMetric(&store.ProjectMetric{ProjectID: id, Source: result.Provider, PeriodStart: req.Start, PeriodEnd: req.End, Raw: string(raw)})
	}
	writeJSON(w, statusForProvider(result), result)
}

func providerResultError(result providers.Result) error {
	if result.Error == "" {
		return nil
	}
	return errors.New(result.Error)
}

func (s *Server) persistProviderEvidence(result providers.Result, subjectType string, subjectID int64) {
	if result.Status != "ok" {
		return
	}
	for _, evidence := range result.Evidence {
		_ = s.store.SaveEvidence(&store.Evidence{
			SubjectType: subjectType, SubjectID: subjectID, Metric: evidence.Metric,
			Value: evidence.Value, Unit: evidence.Unit, Source: evidence.Source,
			Market: evidence.Market, Language: evidence.Language, Confidence: evidence.Confidence,
			Verification: evidence.Verification, CollectedAt: evidence.CollectedAt.UTC().Format(time.RFC3339),
		})
	}
}

func statusForProvider(result providers.Result) int {
	switch result.Status {
	case "ok":
		return 200
	case "not_configured":
		return 424
	case "error":
		return 502
	default:
		return 200
	}
}

func (s *Server) tasks(w http.ResponseWriter, r *http.Request) {
	v, err := s.store.ListTasks()
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, v)
}

// evaluations lists all stored evaluations with project context.
func (s *Server) evaluations(w http.ResponseWriter, r *http.Request) {
	v, err := s.store.ListAllEvaluations()
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, v)
}

// evaluationDetail returns one evaluation with its full scoring detail.
func (s *Server) evaluationDetail(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	e, err := s.store.GetEvaluationDetail(id)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	if e == nil {
		writeError(w, 404, errors.New("evaluation not found"))
		return
	}
	writeJSON(w, 200, e)
}

// matchMatrix returns the deterministic product × domain matching matrix.
func (s *Server) matchMatrix(w http.ResponseWriter, r *http.Request) {
	products, err := s.store.ListProducts()
	if err != nil {
		writeError(w, 500, err)
		return
	}
	domains, err := s.store.ListDomains()
	if err != nil {
		writeError(w, 500, err)
		return
	}
	productMinis := make([]scoring.ProductMini, 0, len(products))
	for _, p := range products {
		productMinis = append(productMinis, scoring.ProductMini{ID: p.ID, Name: p.Name})
	}
	domainMinis := make([]scoring.DomainMini, 0, len(domains))
	for _, d := range domains {
		domainMinis = append(domainMinis, scoring.DomainMini{ID: d.ID, Domain: d.Domain, TLD: d.TLD, ExpectedMarket: d.ExpectedMarket, HistoryStatus: d.HistoryStatus, TrademarkRisk: d.TrademarkRisk, AIAnalysis: d.AIAnalysis})
	}
	results := scoring.MatchMatrix(productMinis, domainMinis, map[int64]float64{}, s.rules)
	writeJSON(w, 200, map[string]any{"matches": results, "count": len(results)})
}

func (s *Server) startPipeline(w http.ResponseWriter, r *http.Request) {
	projectID, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	var req struct {
		ProductID int64  `json:"product_id"`
		DomainID  int64  `json:"domain_id"`
		OutputDir string `json:"output_dir"`
		Stack     string `json:"stack"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err)
		return
	}
	if req.ProductID <= 0 || req.DomainID <= 0 {
		writeError(w, 400, errors.New("product_id and domain_id are required"))
		return
	}
	project, err := s.store.GetProject(projectID)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	product, err := s.store.GetProduct(req.ProductID)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	domains, err := s.store.ListDomains()
	if err != nil {
		writeError(w, 500, err)
		return
	}
	var domain *store.Domain
	for i := range domains {
		if domains[i].ID == req.DomainID {
			domain = &domains[i]
		}
	}
	if project == nil || product == nil || domain == nil {
		writeError(w, 404, errors.New("project/product/domain not found"))
		return
	}
	if project.Status != lifecycle.Approved && project.Status != lifecycle.Building {
		writeError(w, 409, fmt.Errorf("project must be approved before pipeline start (status=%s)", project.Status))
		return
	}
	if req.OutputDir == "" {
		req.OutputDir = filepath.Join(s.cfg.ExportDir, fmt.Sprintf("project-%d-plan", projectID))
	}
	finalScore := s.pipelineScore(project, product, domain)
	planPath, err := planner.Generate(planner.PlanInput{Project: project, Product: product, Domain: domain, FinalScore: finalScore, RulesVersion: s.rules.Version(), OutputDir: req.OutputDir, StackOverride: req.Stack})
	if err != nil {
		writeError(w, 500, err)
		return
	}
	stack, err := readStackDecision(planPath)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	taskDir, tasks, err := planner.GenerateTaskPackage(projectID, planPath, filepath.Join(req.OutputDir, "tasks"), stack)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	tasks, err = planner.SyncTasks(s.store, tasks)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	if project.Status == lifecycle.Approved {
		_, _ = s.store.TransitionProject(projectID, lifecycle.Building, "website pipeline created", "pipeline")
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"status": "ready", "project_id": projectID, "plan": planPath, "task_directory": taskDir, "final_score": finalScore, "tasks": tasks})
}

func readStackDecision(planDir string) (planner.StackDecision, error) {
	data, err := os.ReadFile(filepath.Join(planDir, "stack-decision.json"))
	if err != nil {
		return planner.StackDecision{}, err
	}
	var stack planner.StackDecision
	if err := json.Unmarshal(data, &stack); err != nil {
		return planner.StackDecision{}, err
	}
	return stack, nil
}

func (s *Server) pipelineScore(project *store.Project, product *store.Product, domain *store.Domain) float64 {
	in := s.evidenceInput("product", product.ID)
	// merge site-type evidence (attached to project) when present
	siteIn := s.evidenceInput("site", project.ID)
	mergeSiteEvidence(in, siteIn)
	// Only deterministic derived metrics are filled from the domain record.
	// Judgment metrics (semantic fit, brand score, ...) must come from stored
	// evidence; missing ones stay MISSING so the result is honestly INCOMPLETE.
	in.TLDScore = floatPtr(scoring.TLDScore(domain.TLD))
	in.HistoryClean = floatPtr(scoring.HistoryCleanScore(domain.HistoryStatus))
	return scoring.FinalScore(scoring.Score(&s.rules.Product, in).Score, scoring.Score(&s.rules.Domain, in).Score, scoring.Score(&s.rules.Site, in).Score, &s.rules.Matching)
}

func mergeSiteEvidence(in, siteIn *scoring.Input) {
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
}

// evidenceInput maps stored evidence rows onto a scoring Input. Values that
// fail to parse are skipped, never invented; trend_direction is the only
// string metric.
func (s *Server) evidenceInput(subject string, id int64) *scoring.Input {
	in := &scoring.Input{}
	for _, e := range s.mustEvidence(subject, id) {
		value, err := strconv.ParseFloat(e.Value, 64)
		if err != nil {
			if e.Metric == "trend_direction" {
				v := e.Value
				in.TrendDirection = &v
			}
			continue
		}
		switch e.Metric {
		case "search_volume":
			in.SearchVolume = &value
		case "cpc":
			in.CPC = &value
		case "affiliate_commission_pct":
			in.AffiliateCommissionPct = &value
		case "product_price":
			in.ProductPrice = &value
		case "keyword_difficulty":
			in.KeywordDifficulty = &value
		case "serp_big_brands":
			in.SerpBigBrands = &value
		case "supply_availability":
			in.SupplyAvailability = &value
		case "mvp_effort_days":
			in.MvpEffortDays = &value
		case "content_pages_estimate":
			in.ContentPagesEstimate = &value
		case "market_countries":
			in.MarketCountries = &value
		case "payback_months":
			in.PaybackMonths = &value
		case "validation_score":
			in.ValidationScore = &value
		case "keyword_coverage":
			in.KeywordCoverage = &value
		case "intent_clarity":
			in.IntentClarity = &value
		case "launch_page_count":
			in.LaunchPageCount = &value
		case "monetization_score":
			in.MonetizationScore = &value
		case "differentiation_score":
			in.DifferentiationScore = &value
		case "tech_score":
			in.TechScore = &value
		case "operational_score":
			in.OperationalScore = &value
		case "semantic_fit":
			in.SemanticFit = &value
		case "brand_score":
			in.BrandScore = &value
		case "spell_score":
			in.SpellScore = &value
		case "seo_topic_fit":
			in.SeoTopicFit = &value
		case "extensibility_score":
			in.ExtensibilityScore = &value
		}
	}
	return in
}

func (s *Server) mustEvidence(subject string, id int64) []store.Evidence {
	v, _ := s.store.ListEvidence(subject, id)
	return v
}
func floatPtr(value float64) *float64 { return &value }

func (s *Server) projectTasks(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	v, err := s.store.ListProjectTasks(id)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) runTask(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	task, err := s.store.GetTask(id)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	if task == nil {
		writeError(w, 404, errors.New("task not found"))
		return
	}
	if blocked, reason := s.taskDependenciesBlocked(task); blocked {
		writeError(w, 409, errors.New(reason))
		return
	}
	if s.pi == nil {
		writeError(w, 424, errors.New("Pi is disabled or unavailable"))
		return
	}
	executor := piagent.NewPiExecutor(s.pi, task.ProjectID, s.store, s.cfg.WorkDir)
	executor.SetSkillDir(s.cfg.Root)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(s.cfg.PiTimeoutSec)*time.Second)
		defer cancel()
		_, _ = executor.ExecuteTask(ctx, piagent.TaskSpec{ID: task.ID, Kind: task.Kind, Agent: "pi", Title: task.Title, Prompt: task.Prompt, Skill: task.Skill, Acceptance: piagent.ParseAcceptance(task.Prompt), Commands: piagent.ParseChecks(task.Prompt), Phase: task.Phase, TaskKey: task.TaskKey, Priority: task.Priority, DependsOn: task.DependsOn, PlanDir: task.PlanDir})
	}()
	writeJSON(w, 202, map[string]any{"status": "started", "task_id": id})
}

func (s *Server) taskDependenciesBlocked(task *store.AgentTask) (bool, string) {
	if task.TaskKey == "" || task.DependsOn == "" || task.DependsOn == "[]" {
		return false, ""
	}
	var dependencies []string
	if err := json.Unmarshal([]byte(task.DependsOn), &dependencies); err != nil {
		return true, "invalid task dependency metadata"
	}
	for _, dependency := range dependencies {
		upstream, err := s.store.TaskByKey(task.ProjectID, dependency)
		if err != nil {
			return true, fmt.Sprintf("check dependency %s: %v", dependency, err)
		}
		if upstream == nil || upstream.Status != "done" {
			return true, fmt.Sprintf("task %s is blocked by unfinished dependency %s", task.TaskKey, dependency)
		}
	}
	return false, ""
}

func (s *Server) score(w http.ResponseWriter, r *http.Request) {
	var in scoring.Input
	if err := decode(r, &in); err != nil {
		writeError(w, 400, err)
		return
	}
	var result scoring.ScoreResult
	switch r.PathValue("kind") {
	case "product":
		result = scoring.Score(&s.rules.Product, &in)
	case "domain":
		result = scoring.Score(&s.rules.Domain, &in)
	case "site":
		result = scoring.Score(&s.rules.Site, &in)
	default:
		writeError(w, 404, errors.New("unknown score kind"))
		return
	}
	writeJSON(w, 200, result)
}
func (s *Server) gates(w http.ResponseWriter, r *http.Request) {
	var in scoring.GateInput
	if err := decode(r, &in); err != nil {
		writeError(w, 400, err)
		return
	}
	gates := scoring.RunGates(s.rules.Gates.Gates, in)
	decision, reasons := scoring.Decide(gates)
	writeJSON(w, 200, map[string]any{"decision": decision, "gates": gates, "reasons": reasons})
}

func WriteOpenAPI(w io.Writer) error { _, err := io.WriteString(w, openAPI); return err }

var openAPI = `openapi: 3.0.3
info:
  title: SiteFactory API
  version: 0.2.0
paths:
  /healthz:
    get:
      summary: Health check
      responses: {"200": {description: OK}}
  /api/v1/provider-status:
    get:
      summary: Provider availability without credentials
      responses: {"200": {description: OK}}
  /api/v1/projects:
    get: {summary: List projects, responses: {"200": {description: OK}}}
    post: {summary: Create project, responses: {"201": {description: Created}}}
  /api/v1/projects/{id}/transition:
    post: {summary: Apply a validated lifecycle transition, responses: {"200": {description: OK}}}
  /api/v1/projects/{id}/metrics:
    post: {summary: Save measured project metrics, responses: {"201": {description: Created}}}
  /api/v1/domains/import:
    post: {summary: Import domains, responses: {"201": {description: Created}}}
  /api/v1/domains/{domain}/lookup:
    post: {summary: Run configured RDAP/Wayback provider, responses: {"200": {description: OK}}}
  /api/v1/research/keywords:
    post: {summary: Run configured keyword provider, responses: {"200": {description: OK}}}
  /api/v1/products/{id}/keywords:
    post: {summary: Store a VERIFIED keyword set for a product (keywords_verified gate evidence), responses: {"201": {description: Created}}}
  /api/v1/evaluations:
    get: {summary: List all evaluations with project context, responses: {"200": {description: OK}}}
  /api/v1/evaluations/{id}:
    get: {summary: Get one evaluation with full scoring detail, responses: {"200": {description: OK}}}
  /api/v1/match:
    get: {summary: Deterministic product x domain matching matrix, responses: {"200": {description: OK}}}
  /api/v1/score/{kind}:
    post: {summary: Run deterministic product/domain/site score, responses: {"200": {description: OK}}}
  /api/v1/gates:
    post: {summary: Run hard gates, responses: {"200": {description: OK}}}
  /api/v1/tasks:
    get: {summary: List build tasks, responses: {"200": {description: OK}}}
  /api/v1/projects/{id}/tasks:
    get: {summary: List project build tasks in dependency order, responses: {"200": {description: OK}}}
  /api/v1/projects/{id}/pipeline:
    post: {summary: Generate the deterministic plan and start the automated build pipeline, responses: {"202": {description: Accepted}, "409": {description: Project not approved}}}
  /api/v1/tasks/{id}/run:
    post: {summary: Run a dependency-ready task through Pi RPC, responses: {"202": {description: Accepted}, "409": {description: Blocked by dependency}}}
`
