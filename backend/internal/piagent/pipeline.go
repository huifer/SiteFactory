package piagent

import (
	"context"
	"encoding/json"
	"time"

	"log/slog"

	"sitefactory/internal/store"
)

// PipelineRunner continuously promotes dependency-ready tasks through Pi.
// It is the single automation loop of the website factory: claim → execute → record → advance.
type PipelineRunner struct {
	Client          *PiClient
	Store           *store.Store
	WorkDir         string
	SkillDir        string
	AllowedCommands []string
	MaxRetries      int
	TimeoutPerTask  time.Duration
	PromptTimeout   time.Duration
	Logger          *slog.Logger
	interval        time.Duration
	staleRunning    time.Duration
}

// staleAfter bounds how long a "running" row may sit without progress before the
// pipeline reclaims it after a server restart. Defaults to one hour.
func (r *PipelineRunner) staleAfter() time.Duration {
	if r.staleRunning > 0 {
		return r.staleRunning
	}
	return time.Hour
}

func (r *PipelineRunner) Run(ctx context.Context) {
	if r.interval <= 0 {
		r.interval = 2 * time.Second
	}
	if r.MaxRetries <= 0 {
		r.MaxRetries = 3
	}
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.tick(ctx)
		}
	}
}

func (r *PipelineRunner) tick(ctx context.Context) {
	if _, err := r.Store.RecoverStaleRunningTasks(r.staleAfter()); err != nil {
		r.warn("recover stale running tasks", err)
	}
	projectIDs, err := r.pipelineProjectIDs()
	if err != nil {
		r.warn("list pipeline projects", err)
		return
	}
	for _, projectID := range projectIDs {
		if ctx.Err() != nil {
			return
		}
		r.advanceProject(ctx, projectID)
	}
}

// advanceProject runs at most one task at a time per project to keep the workspace coherent.
func (r *PipelineRunner) advanceProject(ctx context.Context, projectID int64) {
	tasks, err := r.Store.ListProjectTasks(projectID)
	if err != nil {
		r.warn("list tasks", err)
		return
	}
	for _, task := range tasks {
		switch task.Status {
		case "running":
			return // wait for the active task before promoting another one
		case "cancelled", "blocked":
			return // stop the pipeline until a human resolves the stop
		}
	}
	candidate := r.nextReadyTask(tasks)
	if candidate == nil {
		return
	}
	r.execute(ctx, *candidate)
}

func (r *PipelineRunner) nextReadyTask(tasks []store.AgentTask) *store.AgentTask {
	status := map[string]string{}
	for _, task := range tasks {
		if task.TaskKey != "" {
			status[task.TaskKey] = task.Status
		}
	}
	for i := range tasks {
		task := tasks[i]
		if task.Status != "pending" && task.Status != "failed" {
			continue
		}
		ready := true
		var dependencies []string
		if err := unmarshalJSON(task.DependsOn, &dependencies); err != nil {
			ready = false
		}
		for _, dependency := range dependencies {
			if status[dependency] != "done" {
				ready = false
				break
			}
		}
		if ready {
			return &task
		}
	}
	return nil
}

func (r *PipelineRunner) execute(ctx context.Context, task store.AgentTask) {
	executor := NewPiExecutor(r.Client, task.ProjectID, r.Store, r.WorkDir)
	executor.SetSkillDirFromDir(r.SkillDir)
	if len(r.AllowedCommands) > 0 {
		executor.SetAllowedCommands(r.AllowedCommands)
	}
	executor.SetMaxRetries(r.MaxRetries)
	if r.PromptTimeout > 0 {
		executor.SetPromptTimeout(r.PromptTimeout)
	}
	runCtx, cancel := context.WithTimeout(ctx, r.TimeoutPerTask)
	defer cancel()
	result, err := executor.ExecuteTask(runCtx, TaskSpec{
		ID: task.ID, Kind: task.Kind, Agent: "pi", Title: task.Title, Prompt: task.Prompt, Skill: task.Skill,
		Acceptance: taskAcceptance(task), Commands: taskCommands(task),
		Phase: task.Phase, TaskKey: task.TaskKey, Priority: task.Priority, DependsOn: task.DependsOn, PlanDir: task.PlanDir,
	})
	if err != nil {
		r.warn("execute task", err)
		return
	}
	if !result.Success && r.Logger != nil {
		r.Logger.Warn("pipeline task failed", "task_id", task.ID, "title", task.Title, "summary", result.Summary)
	}
}

func (r *PipelineRunner) pipelineProjectIDs() ([]int64, error) {
	tasks, err := r.Store.ListTasks()
	if err != nil {
		return nil, err
	}
	seen := map[int64]bool{}
	var out []int64
	for _, task := range tasks {
		if task.TaskKey == "" {
			continue
		}
		if !seen[task.ProjectID] {
			seen[task.ProjectID] = true
			out = append(out, task.ProjectID)
		}
	}
	return out, nil
}

func (r *PipelineRunner) warn(message string, err error) {
	if r.Logger != nil {
		r.Logger.Warn("pipeline", "message", message, "error", err.Error())
	}
}

func unmarshalJSON(data string, out any) error {
	return json.Unmarshal([]byte(data), out)
}

// taskAcceptance derives human-visible acceptance lines from the task prompt.
func taskAcceptance(task store.AgentTask) []string { return parseAcceptance(task.Prompt) }

// taskCommands derives the executable checks recorded in the task file.
func taskCommands(task store.AgentTask) []string { return parseChecks(task.Prompt) }
