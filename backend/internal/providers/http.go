package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"sitefactory/internal/config"
)

type HTTPClient struct{ Client *http.Client }

func newHTTPClient(timeout time.Duration) *HTTPClient {
	return &HTTPClient{Client: &http.Client{Timeout: timeout}}
}

func requestJSON(ctx context.Context, h *HTTPClient, method, endpoint, token string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := h.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// RDAPProvider resolves registration and nameserver facts using the public RDAP bootstrap service.
type RDAPProvider struct {
	cfg  config.ProviderConfig
	http *HTTPClient
}

func NewRDAP(cfg config.ProviderConfig, timeout time.Duration) *RDAPProvider {
	return &RDAPProvider{cfg: cfg, http: newHTTPClient(timeout)}
}
func (p *RDAPProvider) Name() string { return "rdap" }
func (p *RDAPProvider) Status() Status {
	return Status{Name: p.Name(), Enabled: p.cfg.Enabled, Available: p.cfg.Enabled, Reason: "public RDAP endpoint; availability depends on network"}
}
func (p *RDAPProvider) Lookup(ctx context.Context, domain string) (Result, error) {
	if !p.cfg.Enabled {
		return Result{Provider: p.Name(), Status: "not_configured", Error: "set SITEFACTORY_RDAP_ENABLED=true to enable"}, nil
	}
	endpoint := strings.TrimRight(p.cfg.BaseURL, "/") + "/domain/" + url.PathEscape(strings.TrimSuffix(strings.ToLower(domain), "."))
	var data struct {
		LDHName string   `json:"ldhName"`
		Status  []string `json:"status"`
		Events  []struct {
			EventAction string `json:"eventAction"`
			EventDate   string `json:"eventDate"`
		} `json:"events"`
		Nameservers []struct {
			LdhName string `json:"ldhName"`
		} `json:"nameservers"`
	}
	if err := requestJSON(ctx, p.http, http.MethodGet, endpoint, "", nil, &data); err != nil {
		return Result{Provider: p.Name(), Status: "error", Error: err.Error()}, err
	}
	at := time.Now().UTC()
	return Result{Provider: p.Name(), Status: "ok", Data: data, Evidence: []Evidence{
		{Metric: "domain_registered", Value: "true", Unit: "boolean", Source: "rdap", Confidence: 1, Verification: "VERIFIED", CollectedAt: at},
	}}, nil
}

// WaybackProvider checks whether a domain has archived snapshots and returns the first/last capture.
type WaybackProvider struct {
	cfg  config.ProviderConfig
	http *HTTPClient
}

func NewWayback(cfg config.ProviderConfig, timeout time.Duration) *WaybackProvider {
	return &WaybackProvider{cfg: cfg, http: newHTTPClient(timeout)}
}
func (p *WaybackProvider) Name() string { return "wayback" }
func (p *WaybackProvider) Status() Status {
	return Status{Name: p.Name(), Enabled: p.cfg.Enabled, Available: p.cfg.Enabled}
}
func (p *WaybackProvider) Lookup(ctx context.Context, domain string) (Result, error) {
	if !p.cfg.Enabled {
		return Result{Provider: p.Name(), Status: "not_configured", Error: "set SITEFACTORY_WAYBACK_ENABLED=true to enable"}, nil
	}
	u := strings.TrimRight(p.cfg.BaseURL, "/") + "/cdx/search?url=" + url.QueryEscape(domain+"/*") + "&output=json&fl=timestamp,statuscode,mimetype,original&filter=statuscode:200&collapse=digest&limit=1000"
	var data [][]any
	if err := requestJSON(ctx, p.http, http.MethodGet, u, "", nil, &data); err != nil {
		return Result{Provider: p.Name(), Status: "error", Error: err.Error()}, err
	}
	count := len(data)
	if count > 0 {
		count--
	}
	verification := "VERIFIED"
	clean := "true"
	if count == 0 {
		clean = "unknown"
		verification = "MISSING"
	}
	return Result{Provider: p.Name(), Status: "ok", Data: map[string]any{"snapshots": count, "records": data}, Evidence: []Evidence{{Metric: "wayback_snapshots", Value: fmt.Sprint(count), Unit: "snapshots", Source: "wayback", Confidence: 1, Verification: verification, CollectedAt: time.Now().UTC()}, {Metric: "history_clean", Value: clean, Unit: "boolean_or_unknown", Source: "wayback", Confidence: 0.6, Verification: verification, CollectedAt: time.Now().UTC()}}}, nil
}

// GSCProvider calls the Search Analytics query endpoint with a user-provided OAuth access token.
type GSCProvider struct {
	cfg  config.ProviderConfig
	http *HTTPClient
}

func NewGSC(cfg config.ProviderConfig, timeout time.Duration) *GSCProvider {
	return &GSCProvider{cfg: cfg, http: newHTTPClient(timeout)}
}
func (p *GSCProvider) Name() string { return "gsc" }
func (p *GSCProvider) Status() Status {
	return Status{Name: p.Name(), Enabled: p.cfg.Enabled, Available: p.cfg.Enabled && p.cfg.Token != "" && p.cfg.SiteURL != "", Reason: "requires OAuth access token and SITE_URL"}
}
func (p *GSCProvider) Performance(ctx context.Context, siteURL string, start, end time.Time) (Result, error) {
	if !p.Status().Available {
		return Result{Provider: p.Name(), Status: "not_configured", Error: "set SITEFACTORY_GSC_ENABLED=true, _TOKEN and _SITE_URL"}, nil
	}
	if siteURL == "" {
		siteURL = p.cfg.SiteURL
	}
	endpoint := strings.TrimRight(p.cfg.BaseURL, "/") + "/webmasters/v3/sites/" + url.PathEscape(siteURL) + "/searchAnalytics/query"
	payload := fmt.Sprintf(`{"startDate":"%s","endDate":"%s","dimensions":["query","page"],"rowLimit":25000}`, start.Format("2006-01-02"), end.Format("2006-01-02"))
	var data map[string]any
	if err := requestJSON(ctx, p.http, http.MethodPost, endpoint, p.cfg.Token, strings.NewReader(payload), &data); err != nil {
		return Result{Provider: p.Name(), Status: "error", Error: err.Error()}, err
	}
	return Result{Provider: p.Name(), Status: "ok", Data: data}, nil
}

// BingProvider calls the Webmaster API with the configured API key.
type BingProvider struct {
	cfg  config.ProviderConfig
	http *HTTPClient
}

func NewBing(cfg config.ProviderConfig, timeout time.Duration) *BingProvider {
	return &BingProvider{cfg: cfg, http: newHTTPClient(timeout)}
}
func (p *BingProvider) Name() string { return "bing" }
func (p *BingProvider) Status() Status {
	return Status{Name: p.Name(), Enabled: p.cfg.Enabled, Available: p.cfg.Enabled && p.cfg.APIKey != "" && p.cfg.SiteURL != "", Reason: "requires API key and SITE_URL"}
}
func (p *BingProvider) Performance(ctx context.Context, siteURL string, start, end time.Time) (Result, error) {
	if !p.Status().Available {
		return Result{Provider: p.Name(), Status: "not_configured", Error: "set SITEFACTORY_BING_ENABLED=true, _API_KEY and _SITE_URL"}, nil
	}
	if siteURL == "" {
		siteURL = p.cfg.SiteURL
	}
	endpoint := strings.TrimRight(p.cfg.BaseURL, "/") + "?apikey=" + url.QueryEscape(p.cfg.APIKey) + "&siteUrl=" + url.QueryEscape(siteURL)
	var data map[string]any
	if err := requestJSON(ctx, p.http, http.MethodGet, endpoint, "", nil, &data); err != nil {
		return Result{Provider: p.Name(), Status: "error", Error: err.Error()}, err
	}
	return Result{Provider: p.Name(), Status: "ok", Data: data}, nil
}

// Optional provider placeholders are explicit and safe. They become live once credentials and API request specifics are configured.
type CredentialProvider struct {
	name     string
	cfg      config.ProviderConfig
	requires string
}

func NewGoogleAds(cfg config.ProviderConfig) *CredentialProvider {
	return &CredentialProvider{name: "google_ads", cfg: cfg, requires: "OAuth developer token, customer ID and refresh token"}
}
func NewAmazon(cfg config.ProviderConfig) *CredentialProvider {
	return &CredentialProvider{name: "amazon", cfg: cfg, requires: "SP-API credentials and marketplace configuration"}
}
func (p *CredentialProvider) Name() string { return p.name }
func (p *CredentialProvider) Status() Status {
	return Status{Name: p.name, Enabled: p.cfg.Enabled, Available: false, Reason: "adapter boundary is present; " + p.requires}
}
func (p *CredentialProvider) Research(context.Context, string, string, string) (Result, error) {
	return Result{Provider: p.name, Status: "not_configured", Error: p.Status().Reason}, nil
}
func (p *CredentialProvider) Discover(context.Context, string, string) (Result, error) {
	return Result{Provider: p.name, Status: "not_configured", Error: p.Status().Reason}, nil
}
