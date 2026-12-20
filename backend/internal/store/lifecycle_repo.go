package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type LifecycleEvent struct {
	ID         int64  `json:"id"`
	ProjectID  int64  `json:"project_id"`
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	Reason     string `json:"reason"`
	Actor      string `json:"actor"`
	CreatedAt  string `json:"created_at"`
}

type LifecycleReview struct {
	ID              int64   `json:"id"`
	ProjectID       int64   `json:"project_id"`
	DaysAfterLaunch int     `json:"days_after_launch"`
	NodeName        string  `json:"node_name"`
	DueAt           string  `json:"due_at"`
	Recommendation  string  `json:"recommendation"`
	Metrics         string  `json:"metrics"`
	Reasons         string  `json:"reasons"`
	Status          string  `json:"status"`
	ReviewedAt      *string `json:"reviewed_at,omitempty"`
	CreatedAt       string  `json:"created_at"`
}

type ProjectMetric struct {
	ID           int64   `json:"id"`
	ProjectID    int64   `json:"project_id"`
	Source       string  `json:"source"`
	PeriodStart  string  `json:"period_start"`
	PeriodEnd    string  `json:"period_end"`
	Impressions  int64   `json:"impressions"`
	Clicks       int64   `json:"clicks"`
	Visits       int64   `json:"visits"`
	Conversions  int64   `json:"conversions"`
	Revenue      float64 `json:"revenue"`
	IndexedPages int64   `json:"indexed_pages"`
	TotalPages   int64   `json:"total_pages"`
	Raw          string  `json:"raw"`
	CollectedAt  string  `json:"collected_at"`
}

func (s *Store) TransitionProject(id int64, to, reason, actor string) (*LifecycleEvent, error) {
	p, err := s.GetProject(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, sql.ErrNoRows
	}
	if err := validateTransitionInStore(p.Status, to); err != nil {
		return nil, err
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := now()
	if _, err = tx.Exec(`UPDATE projects SET status=?,updated_at=? WHERE id=?`, to, now, id); err != nil {
		return nil, err
	}
	res, err := tx.Exec(`INSERT INTO lifecycle_events(project_id,from_status,to_status,reason,actor,created_at) VALUES(?,?,?,?,?,?)`, id, p.Status, to, reason, actor, now)
	if err != nil {
		return nil, err
	}
	eventID, _ := res.LastInsertId()
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &LifecycleEvent{ID: eventID, ProjectID: id, FromStatus: p.Status, ToStatus: to, Reason: reason, Actor: actor, CreatedAt: now}, nil
}

func (s *Store) CreateReview(r *LifecycleReview) error {
	res, err := s.DB.Exec(`INSERT INTO lifecycle_reviews(project_id,days_after_launch,node_name,due_at,recommendation,metrics,reasons,status,created_at) VALUES(?,?,?,?,?,?,?,?,?)`, r.ProjectID, r.DaysAfterLaunch, r.NodeName, r.DueAt, r.Recommendation, r.Metrics, r.Reasons, r.Status, now())
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) ListReviews(projectID int64, pendingOnly bool) ([]LifecycleReview, error) {
	query := `SELECT id,project_id,days_after_launch,node_name,due_at,recommendation,metrics,reasons,status,reviewed_at,created_at FROM lifecycle_reviews WHERE project_id=?`
	args := []any{projectID}
	if pendingOnly {
		query += ` AND status='pending'`
	}
	query += ` ORDER BY due_at ASC`
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LifecycleReview
	for rows.Next() {
		var r LifecycleReview
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.DaysAfterLaunch, &r.NodeName, &r.DueAt, &r.Recommendation, &r.Metrics, &r.Reasons, &r.Status, &r.ReviewedAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) SaveProjectMetric(m *ProjectMetric) error {
	res, err := s.DB.Exec(`INSERT INTO project_metrics(project_id,source,period_start,period_end,impressions,clicks,visits,conversions,revenue,indexed_pages,total_pages,raw,collected_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, m.ProjectID, m.Source, m.PeriodStart, m.PeriodEnd, m.Impressions, m.Clicks, m.Visits, m.Conversions, m.Revenue, m.IndexedPages, m.TotalPages, m.Raw, now())
	if err != nil {
		return err
	}
	m.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) LatestProjectMetric(projectID int64) (*ProjectMetric, error) {
	var m ProjectMetric
	err := s.DB.QueryRow(`SELECT id,project_id,source,period_start,period_end,impressions,clicks,visits,conversions,revenue,indexed_pages,total_pages,raw,collected_at FROM project_metrics WHERE project_id=? ORDER BY period_end DESC LIMIT 1`, projectID).Scan(&m.ID, &m.ProjectID, &m.Source, &m.PeriodStart, &m.PeriodEnd, &m.Impressions, &m.Clicks, &m.Visits, &m.Conversions, &m.Revenue, &m.IndexedPages, &m.TotalPages, &m.Raw, &m.CollectedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &m, err
}

func (s *Store) ScheduleReviews(projectID int64, launchDate time.Time) error {
	nodes := []struct {
		days int
		name string
	}{{30, "indexing_and_technical"}, {60, "impressions_and_keywords"}, {90, "traffic_and_conversion"}, {180, "scale_hold_kill"}}
	for _, node := range nodes {
		due := launchDate.AddDate(0, 0, node.days)
		r := &LifecycleReview{ProjectID: projectID, DaysAfterLaunch: node.days, NodeName: node.name, DueAt: due.UTC().Format(time.RFC3339), Recommendation: "continue", Metrics: mustJSON(map[string]any{}), Reasons: "[]", Status: "pending"}
		if err := s.CreateReview(r); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) SaveProviderRun(provider, operation, subjectType string, subjectID int64, status string, result any, runErr error, started time.Time) error {
	resultJSON, _ := json.Marshal(result)
	errText := ""
	if runErr != nil {
		errText = runErr.Error()
	}
	_, err := s.DB.Exec(`INSERT INTO provider_runs(provider,operation,subject_type,subject_id,status,result,error,started_at,finished_at) VALUES(?,?,?,?,?,?,?,?,?)`, provider, operation, subjectType, subjectID, status, string(resultJSON), errText, started.UTC().Format(time.RFC3339), now())
	return err
}

func (s *Store) CompleteDueReviews(nowTime time.Time, minVisits, minImpressions int64) ([]LifecycleReview, error) {
	rows, err := s.DB.Query(`SELECT id,project_id,days_after_launch,node_name,due_at,recommendation,metrics,reasons,status,reviewed_at,created_at FROM lifecycle_reviews WHERE status='pending' AND due_at<=? ORDER BY due_at ASC`, nowTime.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LifecycleReview
	for rows.Next() {
		var r LifecycleReview
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.DaysAfterLaunch, &r.NodeName, &r.DueAt, &r.Recommendation, &r.Metrics, &r.Reasons, &r.Status, &r.ReviewedAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		var metrics struct {
			Impressions, Visits, Conversions int64
			Revenue                          float64
		}
		if latest, metricErr := s.LatestProjectMetric(r.ProjectID); metricErr == nil && latest != nil {
			metrics.Impressions = latest.Impressions
			metrics.Visits = latest.Visits
			metrics.Conversions = latest.Conversions
			metrics.Revenue = latest.Revenue
		} else {
			_ = json.Unmarshal([]byte(r.Metrics), &metrics)
		}
		recommendation := "continue"
		reasonsList := []string{}
		if r.DaysAfterLaunch == 60 && metrics.Impressions > 0 && metrics.Impressions < minImpressions {
			recommendation = "hold"
			reasonsList = append(reasonsList, "搜索曝光低于复核阈值")
		}
		if r.DaysAfterLaunch == 180 && metrics.Visits > 0 && metrics.Visits < minVisits {
			recommendation = "kill"
			reasonsList = append(reasonsList, "访问量低于停止投入阈值")
		}
		if r.DaysAfterLaunch == 180 && metrics.Visits >= minVisits && (metrics.Conversions > 0 || metrics.Revenue > 0) {
			recommendation = "scale"
			reasonsList = append(reasonsList, "已有访问与商业转化")
		}
		reasons, _ := json.Marshal(reasonsList)
		metricsJSON, _ := json.Marshal(metrics)
		reviewed := now()
		if _, err := s.DB.Exec(`UPDATE lifecycle_reviews SET recommendation=?,metrics=?,reasons=?,status='reviewed',reviewed_at=? WHERE id=?`, recommendation, string(metricsJSON), string(reasons), reviewed, r.ID); err != nil {
			return nil, err
		}
		r.Recommendation, r.Metrics, r.Reasons, r.Status, r.ReviewedAt = recommendation, string(metricsJSON), string(reasons), "reviewed", &reviewed
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) MarkStaleEvidence(nowTime time.Time, maxAgeDays int) (int64, error) {
	cutoff := nowTime.AddDate(0, 0, -maxAgeDays).UTC().Format(time.RFC3339)
	res, err := s.DB.Exec(`UPDATE evidence SET verification='STALE' WHERE collected_at < ? AND verification IN ('VERIFIED','ESTIMATED','AI_JUDGMENT')`, cutoff)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) RecoverStaleRunningTasks(staleAfter time.Duration) (int64, error) {
	cutoff := time.Now().UTC().Add(-staleAfter).Format(time.RFC3339)
	res, err := s.DB.Exec(`UPDATE agent_tasks SET status='failed', result=?, updated_at=? WHERE status='running' AND updated_at < ?`,
		`{"success":false,"summary":"task reclaimed after server restart or timeout","errors":["stale running state"]}`, now(), cutoff)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) ValidateStore() error {
	var n int
	if err := s.DB.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table'`).Scan(&n); err != nil {
		return err
	}
	if n < 10 {
		return fmt.Errorf("database schema incomplete: %d tables", n)
	}
	return nil
}
