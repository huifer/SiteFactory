package store

// ---------- 实体 ----------

type Project struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Market        string `json:"market"`
	Language      string `json:"language"`
	BusinessModel string `json:"business_model"`
	Category      string `json:"category"`
	Budget        string `json:"budget"`
	Goal          string `json:"goal"`
	Notes         string `json:"notes"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

type Product struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	Category        string  `json:"category"`
	TargetMarket    string  `json:"target_market"`
	TargetUsers     string  `json:"target_users"`
	CoreNeed        string  `json:"core_need"`
	PriceLow        float64 `json:"price_low"`
	PriceHigh       float64 `json:"price_high"`
	CommissionModel string  `json:"commission_model"`
	CommissionPct   float64 `json:"commission_pct"`
	BusinessModel   string  `json:"business_model"`
	Keywords        string  `json:"keywords"`
	DataSource      string  `json:"data_source"`
	Status          string  `json:"status"`
	RejectReason    string  `json:"reject_reason"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type Domain struct {
	ID             int64  `json:"id"`
	Domain         string `json:"domain"`
	Registered     int    `json:"registered"`
	Ownership      string `json:"ownership"`
	TLD            string `json:"tld"`
	OriginalUse    string `json:"original_use"`
	HistoryStatus  string `json:"history_status"`
	TrademarkRisk  int    `json:"trademark_risk"`
	ExpectedMarket string `json:"expected_market"`
	Notes          string `json:"notes"`
	AIAnalysis     string `json:"ai_analysis"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type Keyword struct {
	Keyword    string  `json:"keyword"`
	Volume     int     `json:"volume"`
	CPC        float64 `json:"cpc"`
	KD         float64 `json:"kd"`
	Source     string  `json:"source"`
	Confidence float64 `json:"confidence"`
}

type KeywordSet struct {
	ID        int64  `json:"id"`
	ProductID int64  `json:"product_id"`
	Name      string `json:"name"`
	Keywords  string `json:"keywords"` // JSON array of Keyword
	CreatedAt string `json:"created_at"`
}

type Evidence struct {
	ID           int64   `json:"id"`
	SubjectType  string  `json:"subject_type"`
	SubjectID    int64   `json:"subject_id"`
	Metric       string  `json:"metric"`
	Value        string  `json:"value"`
	Unit         string  `json:"unit"`
	Source       string  `json:"source"`
	Market       string  `json:"market"`
	Language     string  `json:"language"`
	Confidence   float64 `json:"confidence"`
	Verification string  `json:"verification"`
	CollectedAt  string  `json:"collected_at"`
}

type Evaluation struct {
	ID           int64   `json:"id"`
	ProjectID    int64   `json:"project_id"`
	ProductID    int64   `json:"product_id"`
	DomainID     int64   `json:"domain_id"`
	RulesVersion string  `json:"rules_version"`
	ProductScore float64 `json:"product_score"`
	DomainScore  float64 `json:"domain_score"`
	SiteScore    float64 `json:"site_score"`
	FinalScore   float64 `json:"final_score"`
	Detail       string  `json:"detail"`
	Verdict      string  `json:"verdict"`
	CreatedAt    string  `json:"created_at"`
}

type Decision struct {
	ID           int64  `json:"id"`
	EvaluationID int64  `json:"evaluation_id"`
	Decision     string `json:"decision"`
	Gates        string `json:"gates"`
	Reasons      string `json:"reasons"`
	DecidedBy    string `json:"decided_by"`
	DecidedAt    string `json:"decided_at"`
}

type AgentTask struct {
	ID        int64  `json:"id"`
	ProjectID int64  `json:"project_id"`
	Kind      string `json:"kind"`
	Agent     string `json:"agent"`
	Title     string `json:"title"`
	Prompt    string `json:"prompt"`
	Status    string `json:"status"`
	Result    string `json:"result"`
	Skill     string `json:"skill"`
	Phase     string `json:"phase"`
	TaskKey   string `json:"task_key"`
	Priority  int    `json:"priority"`
	DependsOn string `json:"depends_on"`
	PlanDir   string `json:"plan_dir"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type ExecutionLog struct {
	ID        int64  `json:"id"`
	TaskID    int64  `json:"task_id"`
	Level     string `json:"level"`
	Message   string `json:"message"`
	CreatedAt string `json:"created_at"`
}

// EvaluationRow is an evaluation joined with its project for list views.
type EvaluationRow struct {
	ID            int64   `json:"id"`
	ProjectID     int64   `json:"project_id"`
	ProductID     int64   `json:"product_id"`
	DomainID      int64   `json:"domain_id"`
	RulesVersion  string  `json:"rules_version"`
	ProductScore  float64 `json:"product_score"`
	DomainScore   float64 `json:"domain_score"`
	SiteScore     float64 `json:"site_score"`
	FinalScore    float64 `json:"final_score"`
	Verdict       string  `json:"verdict"`
	CreatedAt     string  `json:"created_at"`
	ProjectName   string  `json:"project_name"`
	ProjectStatus string  `json:"project_status"`
}
