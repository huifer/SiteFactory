package providers

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

// CSVProvider is the offline-first provider. It enables all workflows without API credentials.
type CSVProvider struct{}

func (CSVProvider) Name() string   { return "csv" }
func (CSVProvider) Status() Status { return Status{Name: "csv", Enabled: true, Available: true} }

func (CSVProvider) Lookup(ctx context.Context, domain string) (Result, error) {
	return Result{Provider: "csv", Status: "not_configured", Error: "CSV provider requires an import operation"}, nil
}
func (CSVProvider) Research(ctx context.Context, seed, market, language string) (Result, error) {
	return Result{Provider: "csv", Status: "not_configured", Error: "CSV provider requires an import operation"}, nil
}
func (CSVProvider) Performance(ctx context.Context, siteURL string, start, end time.Time) (Result, error) {
	return Result{Provider: "csv", Status: "not_configured", Error: "CSV provider requires an import operation"}, nil
}
func (CSVProvider) Discover(ctx context.Context, category, market string) (Result, error) {
	return Result{Provider: "csv", Status: "not_configured", Error: "CSV provider requires an import operation"}, nil
}

func ParseKeywordsCSV(r io.Reader, source, market, language string) ([]Evidence, error) {
	reader := csv.NewReader(r)
	headers, err := reader.Read()
	if err != nil {
		return nil, err
	}
	idx := map[string]int{}
	for i, h := range headers {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	required := []string{"keyword"}
	for _, key := range required {
		if _, ok := idx[key]; !ok {
			return nil, fmt.Errorf("missing CSV column %q", key)
		}
	}
	var out []Evidence
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		get := func(key string) string {
			if i, ok := idx[key]; ok && i < len(record) {
				return strings.TrimSpace(record[i])
			}
			return ""
		}
		keyword := get("keyword")
		if keyword == "" {
			continue
		}
		for _, metric := range []struct{ key, unit string }{{"volume", "monthly_searches"}, {"cpc", "usd"}, {"kd", "score"}} {
			value := get(metric.key)
			if value == "" {
				continue
			}
			if _, err := strconv.ParseFloat(value, 64); err != nil {
				return nil, fmt.Errorf("keyword %q: %s must be numeric", keyword, metric.key)
			}
			out = append(out, Evidence{Metric: metric.key, Value: value, Unit: metric.unit, Source: source, Market: market, Language: language, Confidence: 1, Verification: "VERIFIED", CollectedAt: time.Now().UTC()})
		}
	}
	return out, nil
}

func ParseProductsCSV(r io.Reader, source string) ([]map[string]any, error) {
	reader := csv.NewReader(r)
	headers, err := reader.Read()
	if err != nil {
		return nil, err
	}
	var out []map[string]any
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		item := map[string]any{"data_source": source}
		for i, h := range headers {
			if i < len(record) {
				item[strings.TrimSpace(h)] = strings.TrimSpace(record[i])
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func ParseDomainsCSV(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	var out []string
	for scanner.Scan() {
		for _, value := range strings.Split(scanner.Text(), ",") {
			value = strings.TrimSpace(strings.ToLower(value))
			if value != "" {
				out = append(out, value)
			}
		}
	}
	return out, scanner.Err()
}

func EvidenceJSON(e Evidence) string { b, _ := json.Marshal(e); return string(b) }

func FileReader(path string) (io.ReadCloser, error) { return os.Open(path) }
