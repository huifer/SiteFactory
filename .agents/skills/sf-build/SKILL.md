---
name: sf-build
description: Use when executing SiteFactory website build tasks through Pi, applying safe workspace changes, running acceptance checks, retrying failures, or coordinating the selected Astro/TanStack implementation workflow.
---

# SiteFactory Build

## Overview

Execute one SiteFactory build task safely and verifiably. The build phase is a shared entry point; specialized skills own the details.

## When to Use

- A SiteFactory task asks Pi to modify a website workspace.
- A build attempt failed and must be retried.
- A task needs file changes and acceptance checks applied safely.
- The build phase coordinates implementation specialists.

**Do not use** for selecting the framework, designing the visual direction, or making a release decision.

## Required Inputs

- task title, phase and stable key
- required skill
- plan directory
- concrete instructions and acceptance criteria
- executable checks
- dependency status

## Execution Contract

1. Verify dependencies are done.
2. Load the task's required skill and follow it.
3. Work only inside the project workspace.
4. Use relative paths in the completion JSON.
5. Run every specified check.
6. Include changed files and command evidence in the result.
7. Fix failures and retry with the previous error.
8. Mark success only after checks pass.

## Phase Routing

| Phase | Required skill |
|---|---|
| plan | sf-stack-selector |
| design | sf-visual-direction or sf-content-model |
| build | sf-implementation |
| seo | sf-seo-structured-data |
| performance | sf-performance-assets |
| qa | sf-quality-gate |
| release | sf-release |

The orchestrator may combine phases only when every included skill's checks are present.

## Safety

- Reject absolute paths and path traversal.
- Do not modify files outside the workspace.
- Do not run commands outside the configured allowlist.
- Never commit `.env`, credentials, databases, generated binaries or machine paths.
- Do not publish production without explicit release approval.

## Completion JSON

```json
{
  "success": true,
  "summary": "Result and verification",
  "files_changed": [{"path": "src/page.astro", "operation": "create", "content": "..."}],
  "commands_run": [{"cmd": "npm run build", "exit_code": 0, "stdout": "...", "stderr": ""}],
  "errors": []
}
```

## Common Mistakes

| Mistake | Fix |
|---|---|
| Claim success before running checks | Run and record checks first |
| Ignore the task skill | Load and follow it before edits |
| Retry with no failure context | Include the previous error |
| Apply absolute paths | Use workspace-relative paths |
| Mix several phase skills without their checks | Split tasks or add every required check |

## Testing

### Pressure Scenarios

1. Build succeeds but schema test fails
   - Expected baseline: task remains failed and downstream work is blocked.
2. Retry after missing dependency
   - Expected baseline: task is blocked; no mutation occurs.
3. Result path escapes the workspace
   - Expected baseline: file application fails safely.

## Verification Checklist

- [ ] Dependencies are done.
- [ ] Required skill was loaded and followed.
- [ ] All changes are workspace-relative.
- [ ] Every acceptance check ran and passed.
- [ ] Completion JSON is valid and complete.
- [ ] No secret or generated local artifact was added.
