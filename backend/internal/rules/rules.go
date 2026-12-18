package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// ---------- 权重与分级 ----------

type Verdict struct {
	Min   float64 `yaml:"min"`
	Label string  `yaml:"label"`
	Color string  `yaml:"color"`
}

type Band struct {
	Min   *float64 `yaml:"min"`
	Max   *float64 `yaml:"max"`
	Equal string   `yaml:"equal"`
	Score float64  `yaml:"score"`
}

type Metric struct {
	ID     string  `yaml:"id"`
	Label  string  `yaml:"label"`
	Weight float64 `yaml:"weight"`
	Bands  []Band  `yaml:"bands"`
}

type Dimension struct {
	ID      string   `yaml:"-"`
	Weight  float64  `yaml:"weight"`
	Metrics []Metric `yaml:"metrics"`
}

type ScoreFile struct {
	Version  int                 `yaml:"version"`
	Weights  map[string]float64  `yaml:"weights"`
	Metrics  map[string][]Metric `yaml:"metrics"`
	Verdicts []Verdict           `yaml:"verdicts"`
}

// ---------- 硬性门槛 ----------

type Gate struct {
	ID        string `yaml:"id"`
	Dimension string `yaml:"dimension"`
	Label     string `yaml:"label"`
	Severity  string `yaml:"severity"` // BLOCK | WARN
	Evaluator string `yaml:"evaluator"`
}

type GatesFile struct {
	Version int    `yaml:"version"`
	Gates   []Gate `yaml:"gates"`
}

// ---------- 匹配与全局 ----------

type MatchingFile struct {
	Version    int                `yaml:"version"`
	Weights    map[string]float64 `yaml:"weights"`
	FinalScore struct {
		ProductWeight float64 `yaml:"product_weight"`
		DomainWeight  float64 `yaml:"domain_weight"`
		SiteWeight    float64 `yaml:"site_weight"`
	} `yaml:"final_score"`
}

type ThresholdsFile struct {
	Version              int      `yaml:"version"`
	EvidenceMaxAgeDays   int      `yaml:"evidence_max_age_days"`
	LaunchReviewNodes    []int    `yaml:"launch_review_nodes_days"`
	GSCMinImpressions60d int      `yaml:"gsc_min_impressions_60d"`
	MinMonthlyVisitsKill int      `yaml:"min_monthly_visits_kill"`
	Agent                AgentCfg `yaml:"agent"`
}

type AgentCfg struct {
	PiRpcBin  string `yaml:"pi_rpc_bin"`
	PiRpcArgs string `yaml:"pi_rpc_args"`
}

// ---------- 加载 ----------

func loadYAML(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, out); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

// Set bundles every rule file. Load once at startup; version-tagged on save.
type Set struct {
	Dir        string
	Product    ScoreFile
	Domain     ScoreFile
	Site       ScoreFile
	Gates      GatesFile
	Matching   MatchingFile
	Thresholds ThresholdsFile
	LoadedAt   time.Time
}

func LoadSet(dir string) (*Set, error) {
	s := &Set{Dir: dir}
	var err error
	if err = loadYAML(filepath.Join(dir, "product.yaml"), &s.Product); err != nil {
		return nil, err
	}
	if err = loadYAML(filepath.Join(dir, "domain.yaml"), &s.Domain); err != nil {
		return nil, err
	}
	if err = loadYAML(filepath.Join(dir, "site.yaml"), &s.Site); err != nil {
		return nil, err
	}
	if err = loadYAML(filepath.Join(dir, "hard-gates.yaml"), &s.Gates); err != nil {
		return nil, err
	}
	if err = loadYAML(filepath.Join(dir, "matching.yaml"), &s.Matching); err != nil {
		return nil, err
	}
	if err = loadYAML(filepath.Join(dir, "thresholds.yaml"), &s.Thresholds); err != nil {
		return nil, err
	}
	s.LoadedAt = time.Now()
	return s, nil
}

// Version returns a fingerprint of the current rule set (for evaluation records).
func (s *Set) Version() string {
	sum := fmt.Sprintf("%v|%v|%v|%d|%d", s.Product.Weights, s.Domain.Weights, s.Site.Weights, s.Gates.Version, s.Matching.Version)
	return fmt.Sprintf("rules-v%d-%x", s.Product.Version, fnv32(sum))
}

func fnv32(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}
