package server

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sitefactory/internal/config"
	"sitefactory/internal/providers"
	"sitefactory/internal/rules"
	"sitefactory/internal/store"
)

func TestHealthAndScoringAPI(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	set, err := rules.LoadSet("../../rules")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Load()
	cfg.CORSOrigin = "*"
	registry := providers.NewRegistry(providers.CSVProvider{})
	srv := New(cfg, st, set, registry, nil, slog.New(slog.NewTextHandler(os.Stderr, nil)))

	r := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("health status = %d", w.Code)
	}

	r = httptest.NewRequest(http.MethodPost, "/api/v1/score/product", strings.NewReader(`{"search_volume":60000,"trend_direction":"rising","cpc":2.5,"affiliate_commission_pct":8,"product_price":350,"keyword_difficulty":20,"serp_big_brands":30,"supply_availability":9,"mvp_effort_days":5,"content_pages_estimate":150,"market_countries":4,"payback_months":5}`))
	r.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("score status = %d: %s", w.Code, w.Body.String())
	}
}

func TestProviderNotConfiguredIsExplicit(t *testing.T) {
	p := providers.NewGSC(config.ProviderConfig{}, time.Second)
	if p.Status().Available {
		t.Fatal("GSC should not be available without credentials")
	}
	result, err := p.Performance(context.Background(), "", time.Now().Add(-24*time.Hour), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "not_configured" {
		t.Fatalf("status = %s", result.Status)
	}
}
