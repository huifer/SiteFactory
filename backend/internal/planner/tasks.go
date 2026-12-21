package planner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sitefactory/internal/store"
)

// SyncTasks makes the database task rows idempotent for a generated DAG.
// Existing rows with the same task_key are reused (pipeline contract: never
// create duplicate task rows for the same task_key); new keys are inserted.
// Completed/running rows are never requeued by a re-run.
func SyncTasks(st *store.Store, tasks []store.AgentTask) ([]store.AgentTask, error) {
	out := make([]store.AgentTask, 0, len(tasks))
	for _, task := range tasks {
		if task.TaskKey == "" {
			if err := st.CreateTask(&task); err != nil {
				return nil, err
			}
			out = append(out, task)
			continue
		}
		existing, err := st.TaskByKey(task.ProjectID, task.TaskKey)
		if err != nil {
			return nil, err
		}
		if existing == nil {
			if err := st.CreateTask(&task); err != nil {
				return nil, err
			}
			out = append(out, task)
			continue
		}
		// Re-run only requeues tasks that have not started yet; done/running/
		// failed rows keep their state so the pipeline never loses history.
		if existing.Status == "pending" {
			existing.Prompt = task.Prompt
			existing.PlanDir = task.PlanDir
			existing.DependsOn = task.DependsOn
			if err := st.UpdateTaskPrompt(existing); err != nil {
				return nil, err
			}
		}
		out = append(out, *existing)
	}
	return out, nil
}

// GenerateTaskPackage converts the task DAG into portable task files.
func GenerateTaskPackage(projectID int64, planDir, outputDir string, stack StackDecision) (string, []store.AgentTask, error) {
	if projectID <= 0 {
		return "", nil, fmt.Errorf("project ID is required")
	}
	if planDir == "" {
		return "", nil, fmt.Errorf("plan directory is required")
	}
	if outputDir == "" {
		outputDir = "tasks"
	}
	blueprints := TaskBlueprints(stack)
	dir := filepath.Join(outputDir, fmt.Sprint(projectID))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", nil, err
	}
	tasks := make([]store.AgentTask, 0, len(blueprints))
	for _, blueprint := range blueprints {
		content := RenderTaskFile(blueprint, planDir)
		filename := blueprint.ID + "-" + slugify(blueprint.Title) + ".md"
		if err := os.WriteFile(filepath.Join(dir, filename), []byte(content), 0644); err != nil {
			return "", nil, err
		}
		tasks = append(tasks, store.AgentTask{
			ProjectID: projectID, Kind: blueprint.Phase, Agent: "pi", Title: blueprint.Title,
			Prompt: content, Status: "pending", Skill: blueprint.Skill, Phase: blueprint.Phase,
			TaskKey: blueprint.ID, Priority: blueprint.Priority, DependsOn: mustJSON(blueprint.DependsOn), PlanDir: planDir,
		})
	}
	return dir, tasks, nil
}

func RenderTaskFile(blueprint TaskBlueprint, planDir string) string {
	var b strings.Builder
	b.WriteString("# " + blueprint.Title + "\n\n## Agent\npi\n\n")
	b.WriteString("## Skill\n" + blueprint.Skill + "\n\n## Phase\n" + blueprint.Phase + "\n\n")
	b.WriteString("## Task Key\n" + blueprint.ID + "\n\n## Priority\n" + fmt.Sprint(blueprint.Priority) + "\n\n## Depends On\n")
	if len(blueprint.DependsOn) == 0 {
		b.WriteString("- none\n")
	} else {
		for _, dependency := range blueprint.DependsOn {
			b.WriteString("- " + dependency + "\n")
		}
	}
	b.WriteString("\n## Context\n- Plan directory: `" + planDir + "`\n\n")
	b.WriteString("## Instructions\n" + strings.ReplaceAll(blueprint.Instructions, "{{PLAN_DIR}}", planDir) + "\n\n")
	b.WriteString("## Acceptance\n")
	for _, check := range blueprint.Checks {
		b.WriteString("- [ ] " + check + "\n")
	}
	if len(blueprint.Checks) == 0 {
		b.WriteString("- [ ] Task artifacts are complete and internally consistent\n")
	}
	// Only executable commands run as gates; prose acceptance criteria are reviewed by the required skill.
	if commands := normalizeCommands(blueprint.Acceptance); len(commands) > 0 {
		b.WriteString("\n## Checks\n")
		for _, command := range commands {
			b.WriteString("- `" + command + "`\n")
		}
	}
	b.WriteString("\n## Completion\nLoad and follow `.agents/skills/" + blueprint.Skill + "/SKILL.md`. Run every check, fix failures, then end with the structured JSON completion contract required by SiteFactory.\n")
	return b.String()
}

// normalizeCommands strips markdown backticks from blueprint acceptance commands.
func normalizeCommands(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		command := strings.TrimSpace(strings.Trim(strings.TrimSpace(value), "`"))
		if command != "" {
			out = append(out, command)
		}
	}
	return out
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "/", "-")
	value = strings.ReplaceAll(value, " ", "-")
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		valid := r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
		if valid {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteRune('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func mustJSON(value any) string { data, _ := json.Marshal(value); return string(data) }
