package piagent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseTaskFileReadsSkillPhaseAndCommands(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "task.md")
	content := `# Build pages

## Agent
pi

## Skill
sf-implementation

## Phase
build

## Priority
50

## Depends On
- 04-scaffold-app

## Context
- Plan directory: exports/plan

## Instructions
Implement pages.

## Acceptance
- [ ] Routes render

## Checks
- npm run build
- npm run test

## Completion
Return JSON.
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	spec, err := ParseTaskFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if spec.Skill != "sf-implementation" || spec.Phase != "build" {
		t.Fatalf("skill/phase = %s/%s", spec.Skill, spec.Phase)
	}
	if len(spec.Commands) != 2 || !strings.Contains(spec.Commands[0], "npm run build") {
		t.Fatalf("commands = %#v", spec.Commands)
	}
	if !strings.Contains(spec.Prompt, "Implement pages") {
		t.Fatalf("prompt = %q", spec.Prompt)
	}
}

func TestParseChecksReturnsExecutableCommandsOnly(t *testing.T) {
	prompt := `# Lock stack

## Acceptance
- [ ] The selected framework is explicit

## Checks
- npm run build
`
	checks := ParseChecks(prompt)
	if len(checks) != 1 || checks[0] != "npm run build" {
		t.Fatalf("checks = %#v", checks)
	}
	acceptance := ParseAcceptance(prompt)
	if len(acceptance) != 1 || acceptance[0] != "The selected framework is explicit" {
		t.Fatalf("acceptance = %#v", acceptance)
	}
}

func TestApplyFileChangesRejectsEmptyContent(t *testing.T) {
	dir := t.TempDir()
	e := NewPiExecutor(nil, 1, nil, dir)
	err := e.applyFileChanges(dir, []FileChange{{Path: "src/app.ts", Operation: "create", Content: "   "}})
	if err == nil {
		t.Fatal("empty content must be rejected, not truncate the file to 0 bytes")
	}
	// A real body still applies.
	if err := e.applyFileChanges(dir, []FileChange{{Path: "src/app.ts", Operation: "create", Content: "console.log(1)\n"}}); err != nil {
		t.Fatal(err)
	}
}

func TestBuildPromptEmbedsSkillAndStrictContract(t *testing.T) {
	dir := t.TempDir()
	skillRoot := t.TempDir()
	skillDir := filepath.Join(skillRoot, ".agents", "skills", "sf-build")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Skill contract\nRun every check.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	e := NewPiExecutor(nil, 1, nil, dir)
	e.SetSkillDirFromDir(filepath.Join(skillRoot, ".agents", "skills"))
	prompt := e.buildPrompt(TaskSpec{Title: "t", Skill: "sf-build", Prompt: "do work"}, dir, 1, nil)
	if !strings.Contains(prompt, "<skill name=\"sf-build\"") || !strings.Contains(prompt, "Run every check.") {
		t.Fatal("skill content must be embedded in the prompt")
	}
	if strings.Contains(prompt, "if it exists") {
		t.Fatal("soft skill reference must be gone")
	}
	if !strings.Contains(prompt, "complete final file") {
		t.Fatal("completion contract must state the full-content rule")
	}
	// Missing skill must be reported, not silently skipped.
	prompt = e.buildPrompt(TaskSpec{Title: "t", Skill: "sf-missing", Prompt: "do work"}, dir, 1, nil)
	if !strings.Contains(prompt, "Required skill missing") {
		t.Fatal("missing skill must be surfaced in the prompt")
	}
}
