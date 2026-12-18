package export

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sitefactory/internal/scoring"
	"sitefactory/internal/store"
)

func ExportEvaluation(e *store.Evaluation, p *store.Project, pd *store.Product, d *store.Domain, outDir string) (string, error) {
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return "", err
	}
	base := fmt.Sprintf("eval-%d-%s", e.ID, time.Now().UTC().Format("20060102T150405"))

	// JSON
	jp := filepath.Join(outDir, base+".json")
	if err := os.WriteFile(jp, []byte(e.Detail), 0644); err != nil {
		return "", err
	}

	// Markdown report
	md := buildMarkdown(e, p, pd, d)
	mp := filepath.Join(outDir, base+".md")
	if err := os.WriteFile(mp, []byte(md), 0644); err != nil {
		return "", err
	}

	// CSV
	cp := filepath.Join(outDir, base+".csv")
	if err := writeCSV(e, cp); err != nil {
		return "", err
	}

	return mp, nil
}

func buildMarkdown(e *store.Evaluation, p *store.Project, pd *store.Product, d *store.Domain) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# SiteFactory 评估报告\n\n"))
	b.WriteString(fmt.Sprintf("- **项目**: %s (ID %d)\n", p.Name, p.ID))
	if pd != nil {
		b.WriteString(fmt.Sprintf("- **产品**: %s (ID %d)\n", pd.Name, pd.ID))
	}
	if d != nil {
		b.WriteString(fmt.Sprintf("- **域名**: %s (ID %d)\n", d.Domain, d.ID))
	}
	b.WriteString(fmt.Sprintf("- **规则版本**: %s\n", e.RulesVersion))
	b.WriteString(fmt.Sprintf("- **生成时间**: %s\n\n", time.Now().UTC().Format(time.RFC3339)))

	b.WriteString("## 综合评分\n\n")
	b.WriteString(fmt.Sprintf("| 维度 | 得分 |\n|---|---:|\n"))
	b.WriteString(fmt.Sprintf("| Product Score | **%.1f** |\n", e.ProductScore))
	b.WriteString(fmt.Sprintf("| Domain Score  | **%.1f** |\n", e.DomainScore))
	b.WriteString(fmt.Sprintf("| Site Score    | **%.1f** |\n", e.SiteScore))
	b.WriteString(fmt.Sprintf("| **Final Score** | **%.1f** |\n\n", e.FinalScore))

	b.WriteString(fmt.Sprintf("- **结论**: %s\n\n", e.Verdict))

	// parse detail for dimensions
	var det scoring.ScoreResult
	if err := json.Unmarshal([]byte(e.Detail), &det); err == nil {
		for _, dim := range det.Dimensions {
			b.WriteString(fmt.Sprintf("### %s (%.1f%% 权重, 得分 %.1f)\n\n", dim.ID, dim.Weight, dim.Score))
			b.WriteString("| 指标 | 原始值 | 得分 | 权重 | 状态 | 命中区间 |\n|---|---:|---:|---:|---|---|\n")
			for _, m := range dim.Metrics {
				raw := ""
				if m.Raw != nil {
					raw = fmt.Sprintf("%.2f", *m.Raw)
				}
				b.WriteString(fmt.Sprintf("| %s | %s | %.1f | %.1f | %s | %s |\n", m.Label, raw, m.Score, m.Weight, m.Status, m.BandHit))
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

func writeCSV(e *store.Evaluation, path string) error {
	var det scoring.ScoreResult
	if err := json.Unmarshal([]byte(e.Detail), &det); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("dimension,metric,label,raw,score,weight,status,band_hit\n")
	for _, dim := range det.Dimensions {
		for _, m := range dim.Metrics {
			raw := ""
			if m.Raw != nil {
				raw = fmt.Sprintf("%.4f", *m.Raw)
			}
			b.WriteString(fmt.Sprintf("%s,%s,%s,%s,%.2f,%.2f,%s,%s\n",
				dim.ID, m.ID, m.Label, raw, m.Score, m.Weight, m.Status, m.BandHit))
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}
