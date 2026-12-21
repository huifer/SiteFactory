package piagent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"sitefactory/internal/store"
)

type PiExecutor struct {
	client          *PiClient
	projectID       int64
	store           *store.Store
	workDir         string
	allowedCommands []string
	maxRetries      int
	skillDir        string
	promptTimeout   time.Duration
}

type TaskSpec struct {
	ID         int64
	Kind       string
	Agent      string
	Title      string
	Prompt     string
	Skill      string
	Context    TaskContext
	Acceptance []string
	Commands   []string
	Phase      string
	TaskKey    string
	Priority   int
	DependsOn  string
	PlanDir    string
}
type TaskContext struct {
	ProjectName string
	Domain      string
	Product     string
	TechStack   TechStack
	PlanDir     string
	RepoURL     string
}
type TechStack struct{ Framework, Language, Styling, Hosting, Images, Search string }

type ExecutionResult struct {
	Success      bool          `json:"success"`
	Summary      string        `json:"summary"`
	FilesChanged []FileChange  `json:"files_changed,omitempty"`
	CommandsRun  []CommandRun  `json:"commands_run,omitempty"`
	Errors       []string      `json:"errors,omitempty"`
	Duration     time.Duration `json:"duration"`
	Attempts     int           `json:"attempts"`
}
type FileChange struct {
	Path      string `json:"path"`
	Operation string `json:"operation"`
	Content   string `json:"content,omitempty"`
}
type CommandRun struct {
	Cmd      string        `json:"cmd"`
	ExitCode int           `json:"exit_code"`
	Stdout   string        `json:"stdout,omitempty"`
	Stderr   string        `json:"stderr,omitempty"`
	Duration time.Duration `json:"duration"`
}

func NewPiExecutor(client *PiClient, projectID int64, st *store.Store, workDir string) *PiExecutor {
	return &PiExecutor{client: client, projectID: projectID, store: st, workDir: workDir, maxRetries: 3, skillDir: ".agents/skills", promptTimeout: 10 * time.Minute, allowedCommands: []string{"go", "npm", "npx", "git", "astro", "wrangler", "python3", "make"}}
}

// SetPromptTimeout bounds a single Pi run; the executor's context must cover all retries.
func (e *PiExecutor) SetPromptTimeout(d time.Duration) {
	if d > 0 {
		e.promptTimeout = d
	}
}
func (e *PiExecutor) SetAllowedCommands(commands []string) {
	e.allowedCommands = append([]string(nil), commands...)
}
func (e *PiExecutor) SetMaxRetries(n int) {
	if n > 0 {
		e.maxRetries = n
	}
}

func (e *PiExecutor) SetSkillDir(root string) {
	if strings.TrimSpace(root) == "" {
		return
	}
	e.skillDir = filepath.Join(root, ".agents", "skills")
}

// SetSkillDirFromDir points the executor at an already-resolved skills directory.
func (e *PiExecutor) SetSkillDirFromDir(dir string) {
	if strings.TrimSpace(dir) == "" {
		return
	}
	e.skillDir = dir
}

func (e *PiExecutor) ExecuteTask(ctx context.Context, spec TaskSpec) (*ExecutionResult, error) {
	start := time.Now()
	work := filepath.Join(e.workDir, fmt.Sprintf("project-%d", e.projectID))
	if err := os.MkdirAll(work, 0755); err != nil {
		return nil, err
	}
	// Reuse the existing task row when the pipeline supplies one; create a row only for ad-hoc tasks.
	var task *store.AgentTask
	if spec.ID > 0 {
		existing, err := e.store.GetTask(spec.ID)
		if err != nil {
			return nil, err
		}
		if existing == nil {
			return nil, fmt.Errorf("task %d not found", spec.ID)
		}
		task = existing
		task.Status = "running"
		task.Result = ""
		if err := e.store.UpdateTask(task); err != nil {
			return nil, err
		}
	} else {
		task = &store.AgentTask{ProjectID: e.projectID, Kind: spec.Kind, Agent: "pi", Title: spec.Title, Prompt: spec.Prompt, Skill: spec.Skill, Status: "running", Phase: spec.Phase, TaskKey: spec.TaskKey, Priority: spec.Priority, DependsOn: spec.DependsOn, PlanDir: spec.PlanDir}
		if err := e.store.CreateTask(task); err != nil {
			return nil, fmt.Errorf("create task: %w", err)
		}
	}
	result := &ExecutionResult{}
	defer func() {
		task.Status = "done"
		if !result.Success {
			task.Status = "failed"
		}
		result.Duration = time.Since(start)
		data, _ := json.Marshal(result)
		task.Result = string(data)
		_ = e.store.UpdateTask(task)
		e.logExecution(task.ID, result)
	}()

	var lastErr error
	for attempt := 1; attempt <= e.maxRetries; attempt++ {
		result.Attempts = attempt
		prompt := e.buildPrompt(spec, work, attempt, lastErr)
		run, err := e.client.PromptAndWait(ctx, prompt, e.promptTimeout)
		if err != nil {
			lastErr = err
			e.store.LogTask(task.ID, "error", err.Error())
			continue
		}
		parsed := parseExecutionResult(run.Text, run.Response, spec.Title)
		if err := e.applyFileChanges(work, parsed.FilesChanged); err != nil {
			parsed.Success = false
			parsed.Errors = append(parsed.Errors, err.Error())
		}
		if parsed.Success {
			parsed.CommandsRun = append(parsed.CommandsRun, e.runChecks(ctx, work, spec.Commands)...)
			for _, cmd := range parsed.CommandsRun {
				if cmd.ExitCode != 0 {
					parsed.Success = false
					parsed.Errors = append(parsed.Errors, fmt.Sprintf("acceptance failed: %s", cmd.Cmd))
				}
			}
		}
		*result = *parsed
		if result.Success {
			return result, nil
		}
		lastErr = fmt.Errorf("Pi task failed: %s", result.Summary)
	}
	if lastErr != nil {
		result.Errors = append(result.Errors, lastErr.Error())
	}
	return result, nil
}

func (e *PiExecutor) buildPrompt(spec TaskSpec, work string, attempt int, previous error) string {
	var b strings.Builder
	b.WriteString("# SiteFactory Pi Task\n\n")
	b.WriteString(fmt.Sprintf("## Task\n- Title: %s\n- Project ID: %d\n- Attempt: %d\n- Skill: %s\n- Phase: %s\n- Task key: %s\n- Work directory: %s\n\n", spec.Title, e.projectID, attempt, spec.Skill, spec.Phase, spec.TaskKey, work))
	if spec.Context.ProjectName != "" {
		b.WriteString(fmt.Sprintf("## Context\n- Project: %s\n- Domain: %s\n- Product: %s\n- Repo: %s\n\n", spec.Context.ProjectName, spec.Context.Domain, spec.Context.Product, spec.Context.RepoURL))
	}
	if len(spec.Acceptance) > 0 {
		b.WriteString("## Acceptance\n")
		for _, a := range spec.Acceptance {
			b.WriteString("- [ ] " + a + "\n")
		}
		b.WriteString("\n")
	}
	if len(spec.Commands) > 0 {
		b.WriteString("## Allowed commands\n")
		for _, c := range spec.Commands {
			b.WriteString("- `" + c + "`\n")
		}
		b.WriteString("\n")
	}
	if spec.Skill != "" {
		skillPath := filepath.Join(e.skillDir, spec.Skill, "SKILL.md")
		if data, err := os.ReadFile(skillPath); err == nil && len(data) > 0 {
			// Embed the skill contract directly: the model cannot skip a file it
			// has already been given, and a missing skill no longer fails silently.
			b.WriteString("## Required skill: " + spec.Skill + "\n")
			b.WriteString("Follow this workflow contract for the whole task.\n\n")
			b.WriteString("<skill name=\"" + spec.Skill + "\" path=\"" + skillPath + "\">\n")
			b.Write(data)
			b.WriteString("</skill>\n\n")
		} else {
			b.WriteString("## Required skill missing\n")
			b.WriteString("The task requires skill `" + spec.Skill + "` but `" + skillPath + "` was not found. Report this in errors and do not proceed as if the skill existed.\n\n")
		}
	}
	b.WriteString("## Instructions\n" + spec.Prompt + "\n\n")
	if previous != nil {
		b.WriteString("## Previous attempt failed\n" + previous.Error() + "\nFix it before finishing.\n\n")
	}
	b.WriteString("## Completion contract\n")
	b.WriteString("Use the available Pi tools in the work directory. Run every check. End your response with one JSON object in a fenced json block:\n")
	b.WriteString("```json\n{\"success\":true,\"summary\":\"...\",\"files_changed\":[{\"path\":\"src/page.astro\",\"operation\":\"create\",\"content\":\"<FULL file content>\"}],\"commands_run\":[{\"cmd\":\"npm run build\",\"exit_code\":0}],\"errors\":[]}\n```\n")
	b.WriteString("Rules: files_changed entries are objects with path, operation and content. The executor REWRITES each file from `content`, so content must be the complete final file — an empty or omitted content field is rejected and destroys work. All paths are workspace-relative. commands_run accepts objects or plain strings.\n")
	return b.String()
}

func parseExecutionResult(text string, resp Response, title string) *ExecutionResult {
	result := &ExecutionResult{Success: resp.Success, Summary: "Pi completed: " + title}
	candidate := extractJSON(text)
	if candidate == "" {
		if !resp.Success {
			result.Errors = []string{resp.Error}
		}
		return result
	}
	var parsed struct {
		Success      bool            `json:"success"`
		Summary      string          `json:"summary"`
		FilesChanged []FileChange    `json:"files_changed"`
		CommandsRun  []CommandRun    `json:"commands_run"`
		Errors       []string        `json:"errors"`
		Raw          json.RawMessage `json:"-"`
	}
	// Pi models sometimes emit commands_run as strings; tolerate both shapes before failing the task.
	flexible := struct {
		Success      bool              `json:"success"`
		Summary      string            `json:"summary"`
		FilesChanged []FileChange      `json:"files_changed"`
		CommandsRun  []json.RawMessage `json:"commands_run"`
		Errors       []string          `json:"errors"`
	}{}
	if err := json.Unmarshal([]byte(candidate), &flexible); err != nil {
		result.Errors = []string{"invalid Pi result JSON: " + err.Error()}
		result.Success = false
		return result
	}
	parsed.Success, parsed.Summary, parsed.FilesChanged, parsed.Errors = flexible.Success, flexible.Summary, flexible.FilesChanged, flexible.Errors
	for _, raw := range flexible.CommandsRun {
		var run CommandRun
		if err := json.Unmarshal(raw, &run); err == nil {
			parsed.CommandsRun = append(parsed.CommandsRun, run)
			continue
		}
		var command string
		if err := json.Unmarshal(raw, &command); err == nil {
			parsed.CommandsRun = append(parsed.CommandsRun, CommandRun{Cmd: command})
		}
	}
	_ = parsed.Raw
	result.Success, result.Summary, result.FilesChanged, result.CommandsRun, result.Errors = parsed.Success, parsed.Summary, parsed.FilesChanged, parsed.CommandsRun, parsed.Errors
	return result
}

func extractJSON(text string) string {
	start := strings.LastIndex(text, "```json")
	if start >= 0 {
		start += len("```json")
		end := strings.Index(text[start:], "```")
		if end >= 0 {
			return strings.TrimSpace(text[start : start+end])
		}
	}
	start = strings.LastIndex(text, "{")
	end := strings.LastIndex(text, "}")
	if start >= 0 && end > start {
		return text[start : end+1]
	}
	return ""
}

func (e *PiExecutor) applyFileChanges(work string, changes []FileChange) error {
	for _, change := range changes {
		path, err := safePath(work, change.Path)
		if err != nil {
			return err
		}
		switch change.Operation {
		case "create", "modify":
			// The executor rewrites files from `content`; an empty body would
			// truncate the file to 0 bytes. Reject it instead of destroying work.
			if strings.TrimSpace(change.Content) == "" {
				return fmt.Errorf("file change %q has empty content; create/modify requires the full file body", change.Path)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				return err
			}
			if err := os.WriteFile(path, []byte(change.Content), 0644); err != nil {
				return err
			}
		case "delete":
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				return err
			}
		default:
			return fmt.Errorf("unsupported file operation %q", change.Operation)
		}
	}
	return nil
}

func safePath(work, path string) (string, error) {
	if filepath.IsAbs(path) {
		return "", fmt.Errorf("absolute file path rejected: %s", path)
	}
	clean := filepath.Clean(path)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes work directory: %s", path)
	}
	return filepath.Join(work, clean), nil
}

func (e *PiExecutor) runChecks(ctx context.Context, work string, checks []string) []CommandRun {
	var results []CommandRun
	for _, check := range checks {
		fields := strings.Fields(check)
		if len(fields) == 0 {
			continue
		}
		allowed := false
		for _, command := range e.allowedCommands {
			if fields[0] == command {
				allowed = true
				break
			}
		}
		if !allowed {
			results = append(results, CommandRun{Cmd: check, ExitCode: -1, Stderr: "command not in allowlist"})
			continue
		}
		start := time.Now()
		cmd := exec.CommandContext(ctx, fields[0], fields[1:]...)
		cmd.Dir = work
		stdout, errOut := cmd.Output()
		exit := 0
		stderr := ""
		if errOut != nil {
			exit = 1
			if ee, ok := errOut.(*exec.ExitError); ok {
				stderr = string(ee.Stderr)
			} else {
				stderr = errOut.Error()
			}
		}
		results = append(results, CommandRun{Cmd: check, ExitCode: exit, Stdout: string(stdout), Stderr: stderr, Duration: time.Since(start)})
	}
	return results
}

func (e *PiExecutor) logExecution(taskID int64, result *ExecutionResult) {
	level := "info"
	if !result.Success {
		level = "error"
	}
	_ = e.store.LogTask(taskID, level, fmt.Sprintf("success=%v attempts=%d duration=%v summary=%s", result.Success, result.Attempts, result.Duration, result.Summary))
	for _, f := range result.FilesChanged {
		_ = e.store.LogTask(taskID, "info", fmt.Sprintf("file %s %s", f.Operation, f.Path))
	}
	for _, c := range result.CommandsRun {
		_ = e.store.LogTask(taskID, "info", fmt.Sprintf("check %s exit=%d", c.Cmd, c.ExitCode))
	}
	for _, err := range result.Errors {
		_ = e.store.LogTask(taskID, "error", err)
	}
}

func (e *PiExecutor) ExecuteTaskFile(ctx context.Context, path string) (*ExecutionResult, error) {
	spec, err := ParseTaskFile(path)
	if err != nil {
		return nil, err
	}
	return e.ExecuteTask(ctx, spec)
}

// ParseAcceptance extracts the markdown acceptance checklist from a rendered task file.
func ParseAcceptance(prompt string) []string {
	return parseAcceptance(prompt)
}

// parseAcceptance extracts the markdown acceptance checklist from a rendered task file.
func parseAcceptance(prompt string) []string {
	var out []string
	inAcceptance := false
	for _, line := range strings.Split(prompt, "\n") {
		trim := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trim, "## "):
			inAcceptance = trim == "## Acceptance"
		case inAcceptance && strings.HasPrefix(trim, "- [ ]"):
			out = append(out, strings.TrimSpace(strings.TrimPrefix(trim, "- [ ]")))
		}
	}
	return out
}

// ParseChecks extracts the executable check commands from a rendered task file.
func ParseChecks(prompt string) []string {
	return parseChecks(prompt)
}

// parseChecks extracts the executable check commands from a rendered task file.
func parseChecks(prompt string) []string {
	var out []string
	inChecks := false
	for _, line := range strings.Split(prompt, "\n") {
		trim := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trim, "## "):
			inChecks = trim == "## Checks" || trim == "## Commands"
		case inChecks && strings.HasPrefix(trim, "-"):
			cmd := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trim, "-")), "`")
			if cmd != "" {
				out = append(out, cmd)
			}
		}
	}
	return out
}

// ParseTaskFile supports the repository task format: markdown headings, checklists and fenced shell blocks.
func ParseTaskFile(path string) (TaskSpec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return TaskSpec{}, err
	}
	text := string(data)
	spec := TaskSpec{Title: filepath.Base(path), Skill: "sf-build", Agent: "pi", Prompt: text, Commands: []string{}}
	lines := strings.Split(text, "\n")
	inCommands := false
	inPrompt := false
	var prompt []string
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "# ") {
			spec.Title = strings.TrimSpace(strings.TrimPrefix(trim, "# "))
			inPrompt = false
			continue
		}
		if strings.HasPrefix(trim, "## Agent") {
			inPrompt = false
			continue
		}
		if strings.HasPrefix(trim, "## Acceptance") {
			inPrompt = false
			continue
		}
		if strings.HasPrefix(trim, "## Commands") || strings.HasPrefix(trim, "## Checks") {
			inCommands = true
			inPrompt = false
			continue
		}
		if strings.HasPrefix(trim, "## Skill") {
			inPrompt = false
			value := strings.TrimSpace(strings.TrimPrefix(trim, "## Skill"))
			value = strings.TrimSpace(strings.TrimPrefix(value, ":"))
			if value == "" && i+1 < len(lines) {
				i++
				value = strings.TrimSpace(lines[i])
			}
			if value != "" {
				spec.Skill = value
			}
			continue
		}
		if strings.HasPrefix(trim, "## Phase") {
			inPrompt = false
			value := strings.TrimSpace(strings.TrimPrefix(trim, "## Phase"))
			value = strings.TrimSpace(strings.TrimPrefix(value, ":"))
			if value == "" && i+1 < len(lines) {
				i++
				value = strings.TrimSpace(lines[i])
			}
			if value != "" {
				spec.Phase = value
			}
			continue
		}
		if strings.HasPrefix(trim, "## Priority") || strings.HasPrefix(trim, "## Depends On") || strings.HasPrefix(trim, "## Completion") {
			inCommands = false
			inPrompt = false
			continue
		}
		if strings.HasPrefix(trim, "## Context") {
			inCommands = false
			inPrompt = false
			continue
		}
		if strings.HasPrefix(trim, "## Instructions") || strings.HasPrefix(trim, "## Prompt") {
			inCommands = false
			inPrompt = true
			continue
		}
		if inCommands && strings.HasPrefix(trim, "-") {
			cmd := strings.TrimSpace(strings.TrimPrefix(trim, "-"))
			cmd = strings.Trim(cmd, "`")
			if cmd != "" {
				spec.Commands = append(spec.Commands, cmd)
			}
			continue
		}
		if strings.HasPrefix(trim, "- [ ]") {
			spec.Acceptance = append(spec.Acceptance, strings.TrimSpace(strings.TrimPrefix(trim, "- [ ]")))
			continue
		}
		if inPrompt {
			prompt = append(prompt, line)
		}
	}
	if len(prompt) > 0 {
		spec.Prompt = strings.TrimSpace(strings.Join(prompt, "\n"))
	}
	if len(spec.Commands) == 0 {
		spec.Commands = []string{"npm run build"}
	}
	return spec, nil
}

func (e *PiExecutor) ExecutePlan(ctx context.Context, planDir string) ([]*ExecutionResult, error) {
	var files []string
	err := filepath.WalkDir(planDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var results []*ExecutionResult
	for _, file := range files {
		result, err := e.ExecuteTaskFile(ctx, file)
		if err != nil {
			return results, err
		}
		results = append(results, result)
		if !result.Success {
			return results, fmt.Errorf("task failed: %s", file)
		}
	}
	return results, nil
}
