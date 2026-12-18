package providers

import (
	"context"
	"errors"
	"time"
)

var ErrNotConfigured = errors.New("provider not configured")
var ErrUnsupported = errors.New("provider operation unsupported")

// Status describes whether a provider can be used without exposing credentials.
type Status struct {
	Name      string `json:"name"`
	Enabled   bool   `json:"enabled"`
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

// Evidence is the common provider output. It can be persisted directly to store.Evidence.
type Evidence struct {
	SubjectType  string    `json:"subject_type"`
	SubjectID    int64     `json:"subject_id"`
	Metric       string    `json:"metric"`
	Value        string    `json:"value"`
	Unit         string    `json:"unit"`
	Source       string    `json:"source"`
	Market       string    `json:"market"`
	Language     string    `json:"language"`
	Confidence   float64   `json:"confidence"`
	Verification string    `json:"verification"`
	CollectedAt  time.Time `json:"collected_at"`
}

type Result struct {
	Provider string     `json:"provider"`
	Status   string     `json:"status"` // ok|not_configured|error|partial
	Evidence []Evidence `json:"evidence,omitempty"`
	Data     any        `json:"data,omitempty"`
	Error    string     `json:"error,omitempty"`
}

// Provider is the optional external data boundary. Deterministic scoring never calls it directly.
type Provider interface {
	Name() string
	Status() Status
}

type DomainLookupProvider interface {
	Provider
	Lookup(ctx context.Context, domain string) (Result, error)
}

type KeywordProvider interface {
	Provider
	Research(ctx context.Context, seed, market, language string) (Result, error)
}

type SearchPerformanceProvider interface {
	Provider
	Performance(ctx context.Context, siteURL string, start, end time.Time) (Result, error)
}

type ProductProvider interface {
	Provider
	Discover(ctx context.Context, category, market string) (Result, error)
}

type Registry struct {
	all     []Provider
	domain  []DomainLookupProvider
	keyword []KeywordProvider
	search  []SearchPerformanceProvider
	product []ProductProvider
}

func NewRegistry(providers ...Provider) *Registry {
	r := &Registry{}
	for _, p := range providers {
		if p == nil {
			continue
		}
		r.all = append(r.all, p)
		if p, ok := p.(DomainLookupProvider); ok {
			r.domain = append(r.domain, p)
		}
		if p, ok := p.(KeywordProvider); ok {
			r.keyword = append(r.keyword, p)
		}
		if p, ok := p.(SearchPerformanceProvider); ok {
			r.search = append(r.search, p)
		}
		if p, ok := p.(ProductProvider); ok {
			r.product = append(r.product, p)
		}
	}
	return r
}

func (r *Registry) Statuses() []Status {
	out := make([]Status, 0, len(r.all))
	for _, p := range r.all {
		out = append(out, p.Status())
	}
	return out
}

func firstAvailable[T any](items []T, status func(T) Status) (T, error) {
	for _, item := range items {
		if status(item).Available {
			return item, nil
		}
	}
	var zero T
	return zero, ErrNotConfigured
}

func (r *Registry) LookupDomain(ctx context.Context, domain string) Result {
	p, err := firstAvailable(r.domain, func(p DomainLookupProvider) Status { return p.Status() })
	if err != nil {
		return Result{Status: "not_configured", Error: err.Error()}
	}
	result, err := p.Lookup(ctx, domain)
	if err != nil {
		result.Status = "error"
		result.Error = err.Error()
	}
	return result
}

func (r *Registry) ResearchKeywords(ctx context.Context, seed, market, language string) Result {
	p, err := firstAvailable(r.keyword, func(p KeywordProvider) Status { return p.Status() })
	if err != nil {
		return Result{Status: "not_configured", Error: err.Error()}
	}
	result, err := p.Research(ctx, seed, market, language)
	if err != nil {
		result.Status = "error"
		result.Error = err.Error()
	}
	return result
}

func (r *Registry) SearchPerformance(ctx context.Context, siteURL string, start, end time.Time) Result {
	p, err := firstAvailable(r.search, func(p SearchPerformanceProvider) Status { return p.Status() })
	if err != nil {
		return Result{Status: "not_configured", Error: err.Error()}
	}
	result, err := p.Performance(ctx, siteURL, start, end)
	if err != nil {
		result.Status = "error"
		result.Error = err.Error()
	}
	return result
}

func (r *Registry) DiscoverProducts(ctx context.Context, category, market string) Result {
	p, err := firstAvailable(r.product, func(p ProductProvider) Status { return p.Status() })
	if err != nil {
		return Result{Status: "not_configured", Error: err.Error()}
	}
	result, err := p.Discover(ctx, category, market)
	if err != nil {
		result.Status = "error"
		result.Error = err.Error()
	}
	return result
}
