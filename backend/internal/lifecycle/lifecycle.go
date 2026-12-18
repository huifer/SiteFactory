package lifecycle

import (
	"fmt"
	"sort"
	"time"
)

const (
	Idea     = "idea"
	Research = "research"
	Approved = "approved"
	Building = "building"
	Launched = "launched"
	Growth   = "growth"
	Scale    = "scale"
	Hold     = "hold"
	Killed   = "killed"
)

var transitions = map[string]map[string]bool{
	Idea:     {Research: true, Killed: true},
	Research: {Approved: true, Idea: true, Killed: true},
	Approved: {Building: true, Research: true, Killed: true},
	Building: {Launched: true, Approved: true, Killed: true},
	Launched: {Growth: true, Hold: true, Killed: true},
	Growth:   {Scale: true, Hold: true, Killed: true},
	Scale:    {Growth: true, Hold: true, Killed: true},
	Hold:     {Growth: true, Scale: true, Killed: true},
	Killed:   {Research: true}, // restart requires explicit new research
}

func ValidateTransition(from, to string) error {
	if from == to {
		return nil
	}
	if transitions[from][to] {
		return nil
	}
	return fmt.Errorf("invalid lifecycle transition %q -> %q", from, to)
}

func AllowedNext(from string) []string {
	var out []string
	for next := range transitions[from] {
		out = append(out, next)
	}
	sort.Strings(out)
	return out
}

type Metrics struct {
	Impressions    int64   `json:"impressions"`
	Clicks         int64   `json:"clicks"`
	Visits         int64   `json:"visits"`
	Conversions    int64   `json:"conversions"`
	Revenue        float64 `json:"revenue"`
	IndexedPages   int64   `json:"indexed_pages"`
	TotalPages     int64   `json:"total_pages"`
	CTR            float64 `json:"ctr"`
	ConversionRate float64 `json:"conversion_rate"`
}

type ReviewNode struct {
	DaysAfterLaunch int
	Name            string
}

func DefaultReviewNodes() []ReviewNode {
	return []ReviewNode{{30, "indexing_and_technical"}, {60, "impressions_and_keywords"}, {90, "traffic_and_conversion"}, {180, "scale_hold_kill"}}
}

type ReviewDecision struct {
	Recommendation string    `json:"recommendation"` // scale|hold|kill|continue
	Reasons        []string  `json:"reasons"`
	Due            time.Time `json:"due"`
}

// Recommend is deliberately conservative: missing measurements never trigger kill.
func Recommend(node ReviewNode, launchDate time.Time, m Metrics, minVisitsKill int64, minImpressions60d int64) ReviewDecision {
	due := launchDate.AddDate(0, 0, node.DaysAfterLaunch)
	result := ReviewDecision{Recommendation: "continue", Due: due}
	switch node.DaysAfterLaunch {
	case 30:
		if m.TotalPages > 0 && m.IndexedPages == 0 {
			result.Recommendation = "hold"
			result.Reasons = append(result.Reasons, "上线 30 天仍无已收录页面，先修复抓取/索引")
		}
	case 60:
		if m.Impressions > 0 && m.Impressions < minImpressions60d {
			result.Recommendation = "hold"
			result.Reasons = append(result.Reasons, "搜索曝光低于复核阈值，补充关键词与内容证据")
		}
	case 90:
		if m.Impressions > 0 && m.Clicks == 0 {
			result.Recommendation = "hold"
			result.Reasons = append(result.Reasons, "已有曝光但没有点击，检查标题、摘要和搜索意图匹配")
		}
	case 180:
		if m.Visits > 0 && m.Visits < minVisitsKill {
			result.Recommendation = "kill"
			result.Reasons = append(result.Reasons, "180 天访问量低于停止投入阈值")
		} else if m.Visits >= minVisitsKill && (m.Conversions > 0 || m.Revenue > 0) {
			result.Recommendation = "scale"
			result.Reasons = append(result.Reasons, "已有访问与商业转化，进入扩张评估")
		} else {
			result.Recommendation = "hold"
			result.Reasons = append(result.Reasons, "有访问但缺少商业转化，继续观察并验证变现")
		}
	}
	return result
}
