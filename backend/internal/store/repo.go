package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// ---------- Projects ----------

func (s *Store) CreateProject(p *Project) error {
	t := now()
	res, err := s.DB.Exec(`INSERT INTO projects(name,market,language,business_model,category,budget,goal,notes,status,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`, p.Name, p.Market, p.Language, p.BusinessModel, p.Category, p.Budget, p.Goal, p.Notes, p.Status, t, t)
	if err != nil {
		return err
	}
	p.ID, _ = res.LastInsertId()
	p.CreatedAt, p.UpdatedAt = t, t
	return nil
}

func (s *Store) ListProjects() ([]Project, error) {
	rows, err := s.DB.Query(`SELECT id,name,market,language,business_model,category,budget,goal,notes,status,created_at,updated_at
		FROM projects ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Market, &p.Language, &p.BusinessModel, &p.Category, &p.Budget, &p.Goal, &p.Notes, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProject(id int64) (*Project, error) {
	var p Project
	err := s.DB.QueryRow(`SELECT id,name,market,language,business_model,category,budget,goal,notes,status,created_at,updated_at
		FROM projects WHERE id=?`, id).Scan(&p.ID, &p.Name, &p.Market, &p.Language, &p.BusinessModel, &p.Category, &p.Budget, &p.Goal, &p.Notes, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &p, err
}

func (s *Store) UpdateProject(p *Project) error {
	_, err := s.DB.Exec(`UPDATE projects SET name=?,market=?,language=?,business_model=?,category=?,budget=?,goal=?,notes=?,status=?,updated_at=? WHERE id=?`,
		p.Name, p.Market, p.Language, p.BusinessModel, p.Category, p.Budget, p.Goal, p.Notes, p.Status, now(), p.ID)
	return err
}

func (s *Store) DeleteProject(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM projects WHERE id=?`, id)
	return err
}

// ---------- Products ----------

func (s *Store) CreateProduct(p *Product) error {
	t := now()
	res, err := s.DB.Exec(`INSERT INTO products(name,category,target_market,target_users,core_need,price_low,price_high,
		commission_model,commission_pct,business_model,keywords,data_source,status,reject_reason,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.Name, p.Category, p.TargetMarket, p.TargetUsers, p.CoreNeed, p.PriceLow, p.PriceHigh,
		p.CommissionModel, p.CommissionPct, p.BusinessModel, p.Keywords, p.DataSource, p.Status, p.RejectReason, t, t)
	if err != nil {
		return err
	}
	p.ID, _ = res.LastInsertId()
	p.CreatedAt, p.UpdatedAt = t, t
	return nil
}

func (s *Store) ListProducts() ([]Product, error) {
	return s.queryProducts(`SELECT id,name,category,target_market,target_users,core_need,price_low,price_high,
		commission_model,commission_pct,business_model,keywords,data_source,status,reject_reason,created_at,updated_at
		FROM products ORDER BY id DESC`)
}

func (s *Store) GetProduct(id int64) (*Product, error) {
	list, err := s.queryProducts(`SELECT id,name,category,target_market,target_users,core_need,price_low,price_high,
		commission_model,commission_pct,business_model,keywords,data_source,status,reject_reason,created_at,updated_at
		FROM products WHERE id=?`, id)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

func (s *Store) queryProducts(q string, args ...any) ([]Product, error) {
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.TargetMarket, &p.TargetUsers, &p.CoreNeed, &p.PriceLow, &p.PriceHigh,
			&p.CommissionModel, &p.CommissionPct, &p.BusinessModel, &p.Keywords, &p.DataSource, &p.Status, &p.RejectReason, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) UpdateProduct(p *Product) error {
	_, err := s.DB.Exec(`UPDATE products SET name=?,category=?,target_market=?,target_users=?,core_need=?,price_low=?,price_high=?,
		commission_model=?,commission_pct=?,business_model=?,keywords=?,data_source=?,status=?,reject_reason=?,updated_at=? WHERE id=?`,
		p.Name, p.Category, p.TargetMarket, p.TargetUsers, p.CoreNeed, p.PriceLow, p.PriceHigh, p.CommissionModel, p.CommissionPct,
		p.BusinessModel, p.Keywords, p.DataSource, p.Status, p.RejectReason, now(), p.ID)
	return err
}

func (s *Store) DeleteProduct(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM products WHERE id=?`, id)
	return err
}

// ---------- Domains ----------

func (s *Store) CreateDomain(d *Domain) error {
	t := now()
	res, err := s.DB.Exec(`INSERT INTO domains(domain,registered,ownership,tld,original_use,history_status,trademark_risk,expected_market,notes,ai_analysis,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		d.Domain, d.Registered, d.Ownership, d.TLD, d.OriginalUse, d.HistoryStatus, d.TrademarkRisk, d.ExpectedMarket, d.Notes, d.AIAnalysis, t, t)
	if err != nil {
		return err
	}
	d.ID, _ = res.LastInsertId()
	d.CreatedAt, d.UpdatedAt = t, t
	return nil
}

func (s *Store) ListDomains() ([]Domain, error) {
	rows, err := s.DB.Query(`SELECT id,domain,registered,ownership,tld,original_use,history_status,trademark_risk,expected_market,notes,ai_analysis,created_at,updated_at
		FROM domains ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Domain
	for rows.Next() {
		var d Domain
		if err := rows.Scan(&d.ID, &d.Domain, &d.Registered, &d.Ownership, &d.TLD, &d.OriginalUse, &d.HistoryStatus, &d.TrademarkRisk, &d.ExpectedMarket, &d.Notes, &d.AIAnalysis, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) UpdateDomain(d *Domain) error {
	_, err := s.DB.Exec(`UPDATE domains SET domain=?,registered=?,ownership=?,tld=?,original_use=?,history_status=?,trademark_risk=?,expected_market=?,notes=?,ai_analysis=?,updated_at=? WHERE id=?`,
		d.Domain, d.Registered, d.Ownership, d.TLD, d.OriginalUse, d.HistoryStatus, d.TrademarkRisk, d.ExpectedMarket, d.Notes, d.AIAnalysis, now(), d.ID)
	return err
}

func (s *Store) DeleteDomain(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM domains WHERE id=?`, id)
	return err
}

// InsertDomainsBulk imports many domains; existing ones skipped (INSERT OR IGNORE).
func (s *Store) InsertDomainsBulk(domains []string) (int, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	t := now()
	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO domains(domain,tld,created_at,updated_at) VALUES(?,?,?,?)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	n := 0
	for _, raw := range domains {
		d := strings.ToLower(strings.TrimSpace(raw))
		if d == "" {
			continue
		}
		i := strings.LastIndex(d, ".")
		tld := ""
		if i > 0 {
			tld = "." + d[i+1:]
		}
		res, err := stmt.Exec(d, tld, t, t)
		if err != nil {
			return n, err
		}
		ch, _ := res.RowsAffected()
		n += int(ch)
	}
	return n, tx.Commit()
}

// ---------- 关联 (M:N) ----------

func (s *Store) LinkProjectProducts(projectID, productID int64) error {
	_, err := s.DB.Exec(`INSERT OR IGNORE INTO project_products(project_id,product_id) VALUES(?,?)`, projectID, productID)
	return err
}

func (s *Store) LinkProjectDomains(projectID, domainID int64) error {
	_, err := s.DB.Exec(`INSERT OR IGNORE INTO project_domains(project_id,domain_id) VALUES(?,?)`, projectID, domainID)
	return err
}

func (s *Store) ProjectProducts(projectID int64) ([]Product, error) {
	return s.queryProducts(`SELECT p.id,p.name,p.category,p.target_market,p.target_users,p.core_need,p.price_low,p.price_high,
		p.commission_model,p.commission_pct,p.business_model,p.keywords,p.data_source,p.status,p.reject_reason,p.created_at,p.updated_at
		FROM products p JOIN project_products pp ON pp.product_id=p.id WHERE pp.project_id=? ORDER BY p.id ASC`, projectID)
}

func (s *Store) ProjectDomains(projectID int64) ([]Domain, error) {
	rows, err := s.DB.Query(`SELECT d.id,d.domain,d.registered,d.ownership,d.tld,d.original_use,d.history_status,d.trademark_risk,d.expected_market,d.notes,d.ai_analysis,d.created_at,d.updated_at
		FROM domains d JOIN project_domains pd ON pd.domain_id=d.id WHERE pd.project_id=? ORDER BY d.id ASC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Domain
	for rows.Next() {
		var d Domain
		if err := rows.Scan(&d.ID, &d.Domain, &d.Registered, &d.Ownership, &d.TLD, &d.OriginalUse, &d.HistoryStatus, &d.TrademarkRisk, &d.ExpectedMarket, &d.Notes, &d.AIAnalysis, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ---------- Evidence ----------

func (s *Store) SaveEvidence(e *Evidence) error {
	t := now()
	res, err := s.DB.Exec(`INSERT INTO evidence(subject_type,subject_id,metric,value,unit,source,market,language,confidence,verification,collected_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`, e.SubjectType, e.SubjectID, e.Metric, e.Value, e.Unit, e.Source, e.Market, e.Language, e.Confidence, e.Verification, t)
	if err != nil {
		return err
	}
	e.ID, _ = res.LastInsertId()
	e.CollectedAt = t
	return nil
}

func (s *Store) ListEvidence(subjectType string, subjectID int64) ([]Evidence, error) {
	rows, err := s.DB.Query(`SELECT id,subject_type,subject_id,metric,value,unit,source,market,language,confidence,verification,collected_at
		FROM evidence WHERE subject_type=? AND subject_id=? ORDER BY id DESC`, subjectType, subjectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Evidence
	for rows.Next() {
		var e Evidence
		if err := rows.Scan(&e.ID, &e.SubjectType, &e.SubjectID, &e.Metric, &e.Value, &e.Unit, &e.Source, &e.Market, &e.Language, &e.Confidence, &e.Verification, &e.CollectedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ---------- Evaluations / Decisions ----------

func (s *Store) SaveEvaluation(e *Evaluation) error {
	res, err := s.DB.Exec(`INSERT INTO evaluations(project_id,product_id,domain_id,rules_version,product_score,domain_score,site_score,final_score,detail,verdict,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`, e.ProjectID, e.ProductID, e.DomainID, e.RulesVersion, e.ProductScore, e.DomainScore, e.SiteScore, e.FinalScore, e.Detail, e.Verdict, now())
	if err != nil {
		return err
	}
	e.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) SaveDecision(d *Decision) error {
	t := now()
	res, err := s.DB.Exec(`INSERT INTO decisions(evaluation_id,decision,gates,reasons,decided_by,decided_at) VALUES(?,?,?,?,?,?)`,
		d.EvaluationID, d.Decision, d.Gates, d.Reasons, d.DecidedBy, t)
	if err != nil {
		return err
	}
	d.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) ListEvaluations(projectID int64) ([]Evaluation, error) {
	rows, err := s.DB.Query(`SELECT id,project_id,product_id,domain_id,rules_version,product_score,domain_score,site_score,final_score,detail,verdict,created_at
		FROM evaluations WHERE project_id=? ORDER BY id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Evaluation
	for rows.Next() {
		var e Evaluation
		if err := rows.Scan(&e.ID, &e.ProjectID, &e.ProductID, &e.DomainID, &e.RulesVersion, &e.ProductScore, &e.DomainScore, &e.SiteScore, &e.FinalScore, &e.Detail, &e.Verdict, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) LatestDecision(projectID int64) (*Decision, error) {
	var d Decision
	err := s.DB.QueryRow(`SELECT d.id,d.evaluation_id,d.decision,d.gates,d.reasons,d.decided_by,d.decided_at
	FROM decisions d JOIN evaluations e ON e.id=d.evaluation_id
	WHERE e.project_id=? ORDER BY d.id DESC LIMIT 1`, projectID).Scan(
		&d.ID, &d.EvaluationID, &d.Decision, &d.Gates, &d.Reasons, &d.DecidedBy, &d.DecidedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &d, err
}

// ---------- Agent tasks ----------

func (s *Store) CreateTask(t *AgentTask) error {
	n := now()
	res, err := s.DB.Exec(`INSERT INTO agent_tasks(project_id,kind,agent,title,prompt,status,result,skill,phase,task_key,priority,depends_on,plan_dir,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, t.ProjectID, t.Kind, t.Agent, t.Title, t.Prompt, t.Status, t.Result, t.Skill, t.Phase, t.TaskKey, t.Priority, t.DependsOn, t.PlanDir, n, n)
	if err != nil {
		return err
	}
	t.ID, _ = res.LastInsertId()
	t.CreatedAt, t.UpdatedAt = n, n
	return nil
}

func (s *Store) UpdateTask(t *AgentTask) error {
	_, err := s.DB.Exec(`UPDATE agent_tasks SET status=?,result=?,updated_at=? WHERE id=?`, t.Status, t.Result, now(), t.ID)
	return err
}

// UpdateTaskPrompt refreshes a pending task's definition without touching its status or result.
func (s *Store) UpdateTaskPrompt(t *AgentTask) error {
	_, err := s.DB.Exec(`UPDATE agent_tasks SET prompt=?,plan_dir=?,depends_on=?,priority=?,updated_at=? WHERE id=?`, t.Prompt, t.PlanDir, t.DependsOn, t.Priority, now(), t.ID)
	return err
}

func (s *Store) ListTasks() ([]AgentTask, error) {
	return s.listTasks(`SELECT id,project_id,kind,agent,title,prompt,status,result,skill,phase,task_key,priority,depends_on,plan_dir,created_at,updated_at FROM agent_tasks ORDER BY id DESC`)
}

func (s *Store) ListProjectTasks(projectID int64) ([]AgentTask, error) {
	return s.listTasks(`SELECT id,project_id,kind,agent,title,prompt,status,result,skill,phase,task_key,priority,depends_on,plan_dir,created_at,updated_at FROM agent_tasks WHERE project_id=? ORDER BY priority ASC,id ASC`, projectID)
}

func (s *Store) listTasks(query string, args ...any) ([]AgentTask, error) {
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AgentTask
	for rows.Next() {
		var t AgentTask
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Kind, &t.Agent, &t.Title, &t.Prompt, &t.Status, &t.Result, &t.Skill, &t.Phase, &t.TaskKey, &t.Priority, &t.DependsOn, &t.PlanDir, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) LogTask(taskID int64, level, msg string) error {
	_, err := s.DB.Exec(`INSERT INTO execution_logs(task_id,level,message,created_at) VALUES(?,?,?,?)`, taskID, level, msg, now())
	return err
}

// ---------- Keyword sets ----------

// SaveKeywordSet replaces all keyword rows for a product with the given set.
// Keywords are the VERIFIED keyword evidence the keywords_verified gate relies on.
func (s *Store) SaveKeywordSet(productID int64, name string, keywords []Keyword) error {
	if productID <= 0 {
		return fmt.Errorf("product ID is required")
	}
	if len(keywords) == 0 {
		return fmt.Errorf("keyword set is empty")
	}
	data, err := json.Marshal(keywords)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`DELETE FROM keyword_sets WHERE product_id=?`, productID)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`INSERT INTO keyword_sets(product_id,name,keywords,created_at) VALUES(?,?,?,?)`, productID, name, string(data), now())
	return err
}

// ListKeywordSets returns keyword sets for a product, newest first.
func (s *Store) ListKeywordSets(productID int64) ([]KeywordSet, error) {
	rows, err := s.DB.Query(`SELECT id,product_id,name,keywords,created_at FROM keyword_sets WHERE product_id=? ORDER BY id DESC`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KeywordSet
	for rows.Next() {
		var k KeywordSet
		if err := rows.Scan(&k.ID, &k.ProductID, &k.Name, &k.Keywords, &k.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// HasVerifiedKeywords reports whether a product has at least one stored
// keyword set with at least one keyword. This is the fact behind the
// keywords_verified hard gate — product score completeness is NOT a proxy.
func (s *Store) HasVerifiedKeywords(productID int64) (bool, int) {
	sets, err := s.ListKeywordSets(productID)
	if err != nil {
		return false, 0
	}
	for _, set := range sets {
		var keywords []Keyword
		if err := json.Unmarshal([]byte(set.Keywords), &keywords); err == nil && len(keywords) > 0 {
			return true, len(keywords)
		}
	}
	return false, 0
}

// ListAllEvaluations returns evaluations across all projects, newest first,
// joined with project/product/domain names for list views.
func (s *Store) ListAllEvaluations() ([]EvaluationRow, error) {
	rows, err := s.DB.Query(`SELECT e.id,e.project_id,e.product_id,e.domain_id,e.rules_version,e.product_score,e.domain_score,e.site_score,e.final_score,e.verdict,e.created_at,
		p.name,p.status FROM evaluations e
		JOIN projects p ON p.id=e.project_id
		ORDER BY e.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EvaluationRow
	for rows.Next() {
		var r EvaluationRow
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.ProductID, &r.DomainID, &r.RulesVersion, &r.ProductScore, &r.DomainScore, &r.SiteScore, &r.FinalScore, &r.Verdict, &r.CreatedAt, &r.ProjectName, &r.ProjectStatus); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetEvaluationDetail returns one evaluation with its full detail JSON.
func (s *Store) GetEvaluationDetail(id int64) (*Evaluation, error) {
	var e Evaluation
	err := s.DB.QueryRow(`SELECT id,project_id,product_id,domain_id,rules_version,product_score,domain_score,site_score,final_score,detail,verdict,created_at
		FROM evaluations WHERE id=?`, id).Scan(
		&e.ID, &e.ProjectID, &e.ProductID, &e.DomainID, &e.RulesVersion, &e.ProductScore, &e.DomainScore, &e.SiteScore, &e.FinalScore, &e.Detail, &e.Verdict, &e.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &e, err
}
