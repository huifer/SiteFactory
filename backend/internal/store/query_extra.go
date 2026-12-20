package store

import "database/sql"

func (s *Store) GetTask(id int64) (*AgentTask, error) {
	var t AgentTask
	err := s.DB.QueryRow(`SELECT id,project_id,kind,agent,title,prompt,status,result,skill,phase,task_key,priority,depends_on,plan_dir,created_at,updated_at FROM agent_tasks WHERE id=?`, id).Scan(
		&t.ID, &t.ProjectID, &t.Kind, &t.Agent, &t.Title, &t.Prompt, &t.Status, &t.Result, &t.Skill, &t.Phase, &t.TaskKey, &t.Priority, &t.DependsOn, &t.PlanDir, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &t, err
}

func (s *Store) TaskByKey(projectID int64, taskKey string) (*AgentTask, error) {
	var t AgentTask
	err := s.DB.QueryRow(`SELECT id,project_id,kind,agent,title,prompt,status,result,skill,phase,task_key,priority,depends_on,plan_dir,created_at,updated_at FROM agent_tasks WHERE project_id=? AND task_key=? ORDER BY id DESC LIMIT 1`, projectID, taskKey).Scan(
		&t.ID, &t.ProjectID, &t.Kind, &t.Agent, &t.Title, &t.Prompt, &t.Status, &t.Result, &t.Skill, &t.Phase, &t.TaskKey, &t.Priority, &t.DependsOn, &t.PlanDir, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &t, err
}

func (s *Store) ListLifecycleEvents(projectID int64) ([]LifecycleEvent, error) {
	rows, err := s.DB.Query(`SELECT id,project_id,from_status,to_status,reason,actor,created_at FROM lifecycle_events WHERE project_id=? ORDER BY id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LifecycleEvent
	for rows.Next() {
		var e LifecycleEvent
		if err := rows.Scan(&e.ID, &e.ProjectID, &e.FromStatus, &e.ToStatus, &e.Reason, &e.Actor, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
