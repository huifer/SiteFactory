package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	DB *sql.DB
}

func Open(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite 单写者
	s := &Store{DB: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error { return s.DB.Close() }

func (s *Store) migrate() error {
	if _, err := s.DB.Exec(schema); err != nil {
		return err
	}
	// Additive migrations keep existing local databases usable without destructive resets.
	for _, migration := range []string{
		"ALTER TABLE agent_tasks ADD COLUMN phase TEXT NOT NULL DEFAULT 'build'",
		"ALTER TABLE agent_tasks ADD COLUMN task_key TEXT NOT NULL DEFAULT ''",
		"ALTER TABLE agent_tasks ADD COLUMN priority INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE agent_tasks ADD COLUMN depends_on TEXT NOT NULL DEFAULT '[]'",
		"ALTER TABLE agent_tasks ADD COLUMN plan_dir TEXT DEFAULT ''",
	} {
		if _, err := s.DB.Exec(migration); err != nil && !strings.Contains(err.Error(), "duplicate column name") {
			return err
		}
	}
	return nil
}

const schema = `
CREATE TABLE IF NOT EXISTS projects (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  market TEXT NOT NULL DEFAULT 'US',
  language TEXT NOT NULL DEFAULT 'English',
  business_model TEXT NOT NULL DEFAULT 'Affiliate',
  category TEXT NOT NULL DEFAULT 'Any',
  budget TEXT NOT NULL DEFAULT 'Solo',
  goal TEXT NOT NULL DEFAULT 'SEO traffic',
  notes TEXT DEFAULT '',
  status TEXT NOT NULL DEFAULT 'idea',   -- idea|research|approved|building|launched|growth|scale|hold|killed
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS products (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  category TEXT DEFAULT '',
  target_market TEXT DEFAULT 'US',
  target_users TEXT DEFAULT '',
  core_need TEXT DEFAULT '',
  price_low REAL, price_high REAL,
  commission_model TEXT DEFAULT 'Affiliate',
  commission_pct REAL,
  business_model TEXT DEFAULT 'Affiliate',
  keywords TEXT DEFAULT '',               -- 逗号分隔
  data_source TEXT DEFAULT 'manual',
  status TEXT NOT NULL DEFAULT 'candidate', -- candidate|researched|approved|rejected
  reject_reason TEXT DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS domains (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  domain TEXT NOT NULL UNIQUE,
  registered INTEGER NOT NULL DEFAULT 0,
  ownership TEXT NOT NULL DEFAULT 'none',  -- owned|registrar|none
  tld TEXT DEFAULT '',
  original_use TEXT DEFAULT '',
  history_status TEXT DEFAULT 'unchecked', -- unchecked|clean|spam_risk|penalty
  trademark_risk INTEGER NOT NULL DEFAULT 0,
  expected_market TEXT DEFAULT 'Global',
  notes TEXT DEFAULT '',
  ai_analysis TEXT DEFAULT '',             -- AI 语义分析 JSON
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS project_products (
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  PRIMARY KEY (project_id, product_id)
);

CREATE TABLE IF NOT EXISTS project_domains (
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  domain_id INTEGER NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
  PRIMARY KEY (project_id, domain_id)
);

CREATE TABLE IF NOT EXISTS product_research (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,                      -- market|keyword|competitor|supply
  data TEXT NOT NULL,                      -- JSON
  collected_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS keyword_sets (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  keywords TEXT NOT NULL,                  -- JSON array of {keyword,volume,cpc,kd,source,confidence}
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS evidence (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  subject_type TEXT NOT NULL,  -- product|domain|site
  subject_id INTEGER NOT NULL,
  metric TEXT NOT NULL,
  value TEXT NOT NULL,
  unit TEXT DEFAULT '',
  source TEXT NOT NULL,
  market TEXT DEFAULT '',
  language TEXT DEFAULT '',
  confidence REAL DEFAULT 0.5,
  verification TEXT NOT NULL DEFAULT 'MISSING', -- VERIFIED|ESTIMATED|AI_JUDGMENT|MISSING|STALE
  collected_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS evaluations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  product_id INTEGER REFERENCES products(id),
  domain_id INTEGER REFERENCES domains(id),
  rules_version TEXT NOT NULL,
  product_score REAL, domain_score REAL, site_score REAL, final_score REAL,
  detail TEXT NOT NULL,                    -- JSON 完整评分明细
  verdict TEXT DEFAULT '',
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS decisions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  evaluation_id INTEGER NOT NULL REFERENCES evaluations(id) ON DELETE CASCADE,
  decision TEXT NOT NULL,                  -- GO|NO_GO|CONDITIONAL
  gates TEXT NOT NULL,                     -- JSON gate 结果
  reasons TEXT DEFAULT '',
  decided_by TEXT NOT NULL DEFAULT 'engine',
  decided_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS agent_tasks (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id INTEGER REFERENCES projects(id),
  kind TEXT NOT NULL,                      -- research|plan|design|build|seo|performance|qa|release|review
  agent TEXT NOT NULL DEFAULT 'pi',        -- pi only
  title TEXT NOT NULL,
  prompt TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending',  -- pending|blocked|running|done|failed|cancelled
  result TEXT DEFAULT '',
  skill TEXT DEFAULT '',                   -- 使用的 skill 名
  phase TEXT NOT NULL DEFAULT 'build',
  task_key TEXT NOT NULL DEFAULT '',
  priority INTEGER NOT NULL DEFAULT 0,
  depends_on TEXT NOT NULL DEFAULT '[]',   -- JSON array of task blueprint IDs
  plan_dir TEXT DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS execution_logs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id INTEGER NOT NULL REFERENCES agent_tasks(id) ON DELETE CASCADE,
  level TEXT NOT NULL DEFAULT 'info',
  message TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_eval_project ON evaluations(project_id);
CREATE INDEX IF NOT EXISTS idx_evidence_subject ON evidence(subject_type, subject_id);
CREATE INDEX IF NOT EXISTS idx_tasks_project ON agent_tasks(project_id);

CREATE TABLE IF NOT EXISTS lifecycle_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  from_status TEXT NOT NULL,
  to_status TEXT NOT NULL,
  reason TEXT DEFAULT '',
  actor TEXT NOT NULL DEFAULT 'system',
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS lifecycle_reviews (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  days_after_launch INTEGER NOT NULL,
  node_name TEXT NOT NULL,
  due_at TEXT NOT NULL,
  recommendation TEXT NOT NULL DEFAULT 'continue',
  metrics TEXT NOT NULL DEFAULT '{}',
  reasons TEXT NOT NULL DEFAULT '[]',
  status TEXT NOT NULL DEFAULT 'pending',
  reviewed_at TEXT,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS provider_runs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  provider TEXT NOT NULL,
  operation TEXT NOT NULL,
  subject_type TEXT DEFAULT '',
  subject_id INTEGER DEFAULT 0,
  status TEXT NOT NULL,
  result TEXT NOT NULL DEFAULT '{}',
  error TEXT DEFAULT '',
  started_at TEXT NOT NULL,
  finished_at TEXT
);

CREATE TABLE IF NOT EXISTS project_metrics (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  source TEXT NOT NULL,
  period_start TEXT NOT NULL,
  period_end TEXT NOT NULL,
  impressions INTEGER NOT NULL DEFAULT 0,
  clicks INTEGER NOT NULL DEFAULT 0,
  visits INTEGER NOT NULL DEFAULT 0,
  conversions INTEGER NOT NULL DEFAULT 0,
  revenue REAL NOT NULL DEFAULT 0,
  indexed_pages INTEGER NOT NULL DEFAULT 0,
  total_pages INTEGER NOT NULL DEFAULT 0,
  raw TEXT NOT NULL DEFAULT '{}',
  collected_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_lifecycle_reviews_due ON lifecycle_reviews(status, due_at);
CREATE INDEX IF NOT EXISTS idx_project_metrics_period ON project_metrics(project_id, period_end);
`

// ---------- 时间 ----------

func now() string { return time.Now().UTC().Format(time.RFC3339) }

// ---------- 通用 JSON 辅助 ----------

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
