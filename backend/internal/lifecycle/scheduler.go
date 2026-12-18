package lifecycle

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"sitefactory/internal/store"
)

type Scheduler struct {
	Store              *store.Store
	Interval           time.Duration
	MinVisitsKill      int64
	MinImpressions60d  int64
	EvidenceMaxAgeDays int
	Logger             *slog.Logger
}

// Run keeps lifecycle reviews current. It is safe to run more than one time because
// reviewed rows are not selected again.
func (s *Scheduler) Run(ctx context.Context) {
	interval := s.Interval
	if interval <= 0 {
		interval = time.Hour
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	s.runOnce()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.runOnce()
		}
	}
}

func (s *Scheduler) runOnce() {
	maxAge := s.EvidenceMaxAgeDays
	if maxAge <= 0 {
		maxAge = 180
	}
	_, _ = s.Store.MarkStaleEvidence(time.Now().UTC(), maxAge)
	reviews, err := s.Store.CompleteDueReviews(time.Now().UTC(), s.MinVisitsKill, s.MinImpressions60d)
	if err != nil {
		if s.Logger != nil {
			s.Logger.Error("lifecycle review failed", "error", err)
		}
		return
	}
	for _, review := range reviews {
		if s.Logger != nil {
			var reasons []string
			_ = json.Unmarshal([]byte(review.Reasons), &reasons)
			s.Logger.Info("lifecycle review completed", "project_id", review.ProjectID, "node", review.NodeName, "recommendation", review.Recommendation, "reasons", reasons)
		}
	}
}
