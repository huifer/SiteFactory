---
name: sitefactory-pi-task-contract
description: SiteFactory Pi task executor parses the trailing completion JSON strictly — files_changed must be FileChange objects with FULL content, and workspaces/project-N is the only mutation root. Empty/omitted content truncates files to 0 bytes.
type: decision
---

## Why

Multiple SiteFactory Pi tasks ("Lock stack and site contract", "Define visual system", "Model content and routes", "Scaffold production website") failed or silently corrupted files. Root causes:

1. `backend/internal/piagent/pi_executor.go` unmarshals `files_changed` as `[]FileChange{path, operation, content}` and **rewrites each file from `content`**. Emitting bare strings fails parsing; emitting objects **without `content`** writes empty files (0 bytes) — every source file in the workspace was wiped this way on a scaffold task.
2. Writing deliverables at the repo root (e.g. `docs/sitefactory/`) is outside the workspace mutation root and pollutes the repo (`safePath` rejects absolute paths and `..` escapes).
3. The prompt template asks for `files_changed: []` which models read as "list paths only" — but the executor needs full file bodies.

## How to apply

- End every SiteFactory Pi task with ONE fenced `json` block where `files_changed` is an array of objects: `{"path": "relative/path", "operation": "create|modify|delete", "content": "<FULL file content>"}`. Content must be the complete file — the executor overwrites files from it.
- Build large completion JSONs programmatically (e.g. `python3` reading verified files from disk, asserting `len(content) > 0` per file) instead of typing content inline; validate with `json.tool` plus a shape assertion (`{'path','operation','content'} ⊆ keys`, content non-empty) before responding.
- All `files_changed` paths must be relative and stay inside `workspaces/project-<id>`; deliverables live at `docs/sitefactory/...` inside the workspace, never the repo root.
- `commands_run` accepts objects `{cmd, exit_code, stdout, stderr}` (strings tolerated by the parser, but objects are the contract).
- After any multi-file task, re-check file sizes (`wc -c`) — a prior successful build does not guarantee files survived the executor re-apply.
- Clean repo-root pollution from earlier attempts (`git status`) before completing.

## Related

[[open-source-pi-platform-scope]]
