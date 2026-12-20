---
name: sf-task-orchestrator
description: Use when creating, dependency-ordering, running, retrying, reviewing, or reporting SiteFactory build tasks; triggers on task DAG, blocked dependencies, phases, Pi task execution, acceptance checks, task status, retries, and release workflow automation.
---

# SiteFactory Task Orchestrator

## Overview

Treat website construction as a dependency graph of evidence-producing tasks, not a list of markdown files. A task runs only when its dependencies are complete and its checks pass.

## When to Use

- A plan must become executable tasks.
- Tasks need skills, dependencies, priorities and acceptance commands.
- A task is blocked, failed, retried or needs review.
- The UI/API should show the true build workflow.

**Do not use** for selecting the framework or writing a page. Route work to the matching skill.

## Canonical DAG

| ID | Phase | Skill | Depends on |
|---|---|---|---|
| `01-stack-contract` | plan | sf-stack-selector | none |
| `02-visual-direction` | design | sf-visual-direction | stack contract |
| `03-content-model` | design | sf-content-model | stack contract |
| `04-scaffold-app` | build | sf-implementation | visual + content |
| `05-implement-pages` | build | sf-implementation | scaffold |
| `06-seo-structured-data` | seo | sf-seo-structured-data | pages |
| `07-performance-assets` | performance | sf-performance-assets | pages |
| `08-quality-gate` | qa | sf-quality-gate | SEO + performance |
| `09-release-package` | release | sf-release | quality gate |

Visual and content tasks may run in parallel after the stack contract. SEO and performance may run in parallel after pages. Quality waits for both.

## Task Contract

Every task must define:

- stable task key
- title and phase
- required skill
- priority
- dependency task keys
- plan directory
- concrete instructions
- acceptance criteria
- executable checks

Do not use “implement the plan artifact” as the whole instruction. Do not attach unrelated `go test ./...` to a frontend-only task.

## Status Model

| Status | Meaning |
|---|---|
| pending | Dependencies not yet complete |
| blocked | A dependency failed or was cancelled |
| running | Pi is executing it |
| done | Instructions and checks passed |
| failed | Execution or checks failed after retries |
| cancelled | Deliberately stopped |

A failed dependency blocks downstream tasks. Do not run SEO before pages exist, or release before QA passes.

## Execution Rules

1. Load the required skill before task work.
2. Use the task workspace as the only file mutation root.
3. Run every specified check.
4. Record changed files, command results and errors.
5. Retry with the previous failure context.
6. Mark done only when all checks pass.
7. Keep external provider absence as `not_configured`, never success.

## Completion JSON

End each Pi task with one JSON object:

```json
{
  "success": true,
  "summary": "What changed and what was verified",
  "files_changed": [{"path": "relative/path", "operation": "create|modify|delete", "content": "..."}],
  "commands_run": [{"cmd": "npm run build", "exit_code": 0, "stdout": "...", "stderr": ""}],
  "errors": []
}
```

Paths must be relative and remain inside the project workspace.

## Common Mistakes

| Mistake | Fix |
|---|---|
| One task per planning artifact | Use phase-level tasks with real deliverables |
| Every task depends on the previous one | Parallelize independent branches |
| Run endpoint ignores dependencies | Check upstream task keys before starting |
| “Build succeeds” is the only acceptance | Add route/schema/accessibility/performance checks appropriate to phase |
| A failed task allows downstream work | Block dependents and report the root failure |
| Retrying without previous errors | Include the last failure in the retry prompt |
| Calling the model for stack scoring | Use the deterministic planner decision |

## Testing

### Pressure Scenarios

1. Visual task succeeds but content task fails
   - Expected baseline: scaffold remains blocked; no partial app build.
2. SEO fails while performance succeeds
   - Expected baseline: quality gate remains blocked.
3. Task retry receives the same prompt without failure context
   - Expected baseline: rejected by task contract; failure evidence must be included.

## Verification Checklist

- [ ] Every task has one required skill.
- [ ] Dependencies form a valid DAG.
- [ ] Checks are executable and phase-appropriate.
- [ ] Blocked/failed tasks cannot run downstream work.
- [ ] Completion JSON matches the executor contract.
- [ ] Task status and phase are visible in the UI/API.
