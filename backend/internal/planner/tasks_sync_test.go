package planner

import (
	"path/filepath"
	"testing"

	"sitefactory/internal/store"
)

func openStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func seedProject(t *testing.T, st *store.Store) *store.Project {
	t.Helper()
	p := &store.Project{Name: "test project", Status: "research"}
	if err := st.CreateProject(p); err != nil {
		t.Fatal(err)
	}
	return p
}

func seedTask(t *testing.T, st *store.Store, projectID int64, key string) *store.AgentTask {
	t.Helper()
	task := store.AgentTask{
		ProjectID: projectID, Kind: "build", Agent: "pi", Title: "task " + key,
		Prompt: "original prompt", Status: "pending", Skill: "sf-build", Phase: "build",
		TaskKey: key, Priority: 10, DependsOn: "[]",
	}
	if err := st.CreateTask(&task); err != nil {
		t.Fatal(err)
	}
	return &task
}

// Pipeline contract: re-running the pipeline must reuse the task row with the
// same task_key instead of creating duplicates.
func TestSyncTasksReusesExistingRow(t *testing.T) {
	st := openStore(t)
	project := seedProject(t, st)
	existing := seedTask(t, st, project.ID, "01-stack-contract")
	incoming := []store.AgentTask{{
		ProjectID: project.ID, Kind: "build", Agent: "pi", Title: "task 01-stack-contract",
		Prompt: "updated prompt", Status: "pending", Skill: "sf-build", Phase: "build",
		TaskKey: "01-stack-contract", Priority: 10, DependsOn: "[]",
	}}
	out, err := SyncTasks(st, incoming)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].ID != existing.ID {
		t.Fatalf("SyncTasks = %+v, want reuse of id %d", out, existing.ID)
	}
	tasks, err := st.ListTasks()
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 {
		t.Fatalf("task rows = %d, want 1 (no duplicate)", len(tasks))
	}
	// Pending rows get their definition refreshed.
	fresh, err := st.GetTask(existing.ID)
	if err != nil || fresh == nil {
		t.Fatal(err)
	}
	if fresh.Prompt != "updated prompt" {
		t.Errorf("prompt = %q, want updated prompt", fresh.Prompt)
	}
}

// Rows that already started must keep their state and history.
func TestSyncTasksKeepsRunningTaskState(t *testing.T) {
	st := openStore(t)
	project := seedProject(t, st)
	existing := seedTask(t, st, project.ID, "04-scaffold-app")
	existing.Status = "running"
	if err := st.UpdateTask(existing); err != nil {
		t.Fatal(err)
	}
	incoming := []store.AgentTask{{
		ProjectID: project.ID, Kind: "build", Agent: "pi", Title: "task", Prompt: "new prompt",
		Status: "pending", Skill: "sf-build", Phase: "build", TaskKey: "04-scaffold-app",
	}}
	out, err := SyncTasks(st, incoming)
	if err != nil {
		t.Fatal(err)
	}
	if out[0].Status != "running" {
		t.Errorf("status = %q, want running preserved", out[0].Status)
	}
	fresh, _ := st.GetTask(existing.ID)
	if fresh.Prompt != "original prompt" {
		t.Error("running task prompt must not be overwritten")
	}
}

func TestSyncTasksInsertsNewKeys(t *testing.T) {
	st := openStore(t)
	project := seedProject(t, st)
	seedTask(t, st, project.ID, "01-stack-contract")
	incoming := []store.AgentTask{
		{ProjectID: project.ID, TaskKey: "01-stack-contract", Status: "pending"},
		{ProjectID: project.ID, TaskKey: "02-visual-direction", Status: "pending"},
	}
	out, err := SyncTasks(st, incoming)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("out = %d, want 2", len(out))
	}
	tasks, _ := st.ListTasks()
	if len(tasks) != 2 {
		t.Fatalf("rows = %d, want 2", len(tasks))
	}
}
