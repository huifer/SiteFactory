package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config contains runtime configuration. All defaults are safe for local development.
type Config struct {
	Root               string
	HTTPAddr           string
	DBPath             string
	RulesDir           string
	WorkDir            string
	ExportDir          string
	PiBinary           string
	PiArgs             string
	PiEnabled          bool
	PiTimeoutSec       int
	ProviderTimeoutSec int
	ReviewIntervalSec  int
	EvidenceMaxAgeDays int
	MinVisitsKill      int64
	MinImpressions60d  int64
	LogLevel           string
	CORSOrigin         string
	Environment        string
	AllowCommands      []string

	Providers ProvidersConfig
}

type ProvidersConfig struct {
	RDAP      ProviderConfig
	Wayback   ProviderConfig
	GSC       ProviderConfig
	Bing      ProviderConfig
	GoogleAds ProviderConfig
	Amazon    ProviderConfig
}

type ProviderConfig struct {
	Enabled      bool
	BaseURL      string
	APIKey       string
	ClientID     string
	ClientSecret string
	Token        string
	SiteURL      string
}

func Load() Config {
	root := env("SITEFACTORY_ROOT", ".")
	return Config{
		Root:               root,
		HTTPAddr:           env("SITEFACTORY_HTTP_ADDR", ":8080"),
		DBPath:             env("SITEFACTORY_DB_PATH", filepath.Join(root, "data", "sitefactory.db")),
		RulesDir:           env("SITEFACTORY_RULES_DIR", filepath.Join(root, "backend", "rules")),
		WorkDir:            env("SITEFACTORY_WORK_DIR", filepath.Join(root, "workspaces")),
		ExportDir:          env("SITEFACTORY_EXPORT_DIR", filepath.Join(root, "exports")),
		PiBinary:           env("SITEFACTORY_PI_BINARY", "pi"),
		PiArgs:             env("SITEFACTORY_PI_ARGS", "--mode rpc --no-session"),
		PiEnabled:          boolEnv("SITEFACTORY_PI_ENABLED", true),
		PiTimeoutSec:       intEnv("SITEFACTORY_PI_TIMEOUT_SEC", 900),
		ProviderTimeoutSec: intEnv("SITEFACTORY_PROVIDER_TIMEOUT_SEC", 30),
		ReviewIntervalSec:  intEnv("SITEFACTORY_REVIEW_INTERVAL_SEC", 3600),
		EvidenceMaxAgeDays: intEnv("SITEFACTORY_EVIDENCE_MAX_AGE_DAYS", 180),
		MinVisitsKill:      int64(intEnv("SITEFACTORY_MIN_MONTHLY_VISITS_KILL", 50)),
		MinImpressions60d:  int64(intEnv("SITEFACTORY_GSC_MIN_IMPRESSIONS_60D", 500)),
		LogLevel:           env("SITEFACTORY_LOG_LEVEL", "info"),
		CORSOrigin:         env("SITEFACTORY_CORS_ORIGIN", "http://localhost:5173"),
		Environment:        env("SITEFACTORY_ENV", "development"),
		AllowCommands:      csvEnv("SITEFACTORY_ALLOWED_COMMANDS", "go,npm,npx,git,astro,wrangler,python3,make"),
		Providers: ProvidersConfig{
			RDAP:      provider("RDAP", "https://rdap.org"),
			Wayback:   provider("WAYBACK", "https://web.archive.org"),
			GSC:       provider("GSC", "https://searchconsole.googleapis.com"),
			Bing:      provider("BING", "https://www.bing.com/webmasters/api.svc/json"),
			GoogleAds: provider("GOOGLE_ADS", "https://googleads.googleapis.com"),
			Amazon:    provider("AMAZON", "https://sellingpartnerapi-na.amazon.com"),
		},
	}
}

func provider(prefix, defaultURL string) ProviderConfig {
	return ProviderConfig{
		Enabled:      boolEnv("SITEFACTORY_"+prefix+"_ENABLED", false),
		BaseURL:      env("SITEFACTORY_"+prefix+"_BASE_URL", defaultURL),
		APIKey:       os.Getenv("SITEFACTORY_" + prefix + "_API_KEY"),
		ClientID:     os.Getenv("SITEFACTORY_" + prefix + "_CLIENT_ID"),
		ClientSecret: os.Getenv("SITEFACTORY_" + prefix + "_CLIENT_SECRET"),
		Token:        os.Getenv("SITEFACTORY_" + prefix + "_TOKEN"),
		SiteURL:      os.Getenv("SITEFACTORY_" + prefix + "_SITE_URL"),
	}
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func boolEnv(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func intEnv(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return i
}

func csvEnv(key, fallback string) []string {
	v := env(key, fallback)
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
