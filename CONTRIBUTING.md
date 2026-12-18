# Contributing to SiteFactory

Thanks for contributing.

## Before opening a pull request

```bash
make check
```

This runs Go formatting checks, Go tests and the web production build.

## Scope rules

- Keep scoring deterministic and rule-versioned.
- Keep external providers behind interfaces. Missing credentials must return `not_configured`.
- Store provenance for every external metric.
- Keep Pi as the agent runtime. Do not add a direct Codex runtime dependency.
- Do not commit `.env`, databases, generated binaries, `node_modules`, or local absolute paths.
- Add a focused test when changing scoring, lifecycle transitions, provider parsing, or Pi task execution.

## Commit and pull request guidance

Describe:

- the user-visible behavior;
- the rule or API changes;
- the tests run;
- any provider credentials or external services needed for manual verification.
