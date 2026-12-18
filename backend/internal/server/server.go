package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sitefactory/internal/config"
	"sitefactory/internal/lifecycle"
	"sitefactory/internal/piagent"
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
	mux.HandleFunc("GET /api/v1/tasks", s.tasks)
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
func (s *Server) runTask(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	if s.pi == nil {
		writeError(w, 424, errors.New("Pi is disabled or unavailable"))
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
	executor := piagent.NewPiExecutor(s.pi, task.ProjectID, s.store, s.cfg.WorkDir)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(s.cfg.PiTimeoutSec)*time.Second)
		defer cancel()
		_, _ = executor.ExecuteTask(ctx, piagent.TaskSpec{ID: task.ID, Kind: task.Kind, Agent: "pi", Title: task.Title, Prompt: task.Prompt, Skill: task.Skill})
	}()
	writeJSON(w, 202, map[string]any{"status": "started", "task_id": id})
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
  /api/v1/score/{kind}:
    post: {summary: Run deterministic product/domain/site score, responses: {"200": {description: OK}}}
  /api/v1/gates:
    post: {summary: Run hard gates, responses: {"200": {description: OK}}}
  /api/v1/tasks/{id}/run:
    post: {summary: Run a task through Pi RPC, responses: {"202": {description: Accepted}}}
`
