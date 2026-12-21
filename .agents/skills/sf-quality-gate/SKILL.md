---
name: sf-quality-gate
description: Use when running the pre-launch quality gate for a SiteFactory website; triggers on build verification, route smoke tests, JSON-LD validation, accessibility, responsive review, broken links, console errors, sitemap/robots/canonical checks, Core Web Vitals, and release blockers.
---

# SiteFactory Quality Gate

## Overview

Prove that a generated website is safe to release. A missing tool or provider is `not_configured`, never a silent pass.

## When to Use

- A build task or release candidate is ready for QA.
- A generated site needs route, schema, accessibility or performance validation.
- A release should be blocked or allowed based on evidence.
- A regression must be reproduced and fixed.

**Do not use** for visual direction authoring or stack selection.

## Gate Severity

| Severity | Meaning | Action |
|---|---|---|
| BLOCK | Build broken, route broken, invalid critical schema, missing canonical, inaccessible core flow, security leak | Fix before release |
| WARN | Noncritical degradation, unmeasured budget, external provider unavailable | Fix or document with owner/date |
| INFO | Improvement opportunity | Backlog |

## Required Checks

### 1. Repository and Build

- Fresh dependency install using the lockfile.
- Typecheck passes.
- Unit tests pass.
- Production build succeeds.
- No secret, credential, machine path or generated database is committed.

### 2. Route Smoke Tests

For every planned route:

- expected status is 200 (or intentional redirect/404 contract)
- meaningful page content exists
- no server/client console error
- no unresolved template token or lorem ipsum
- navigation, internal links and back behavior work

### 3. Metadata and Structured Data

- title, description and canonical are unique/correct per indexable page
- Open Graph and Twitter metadata point to existing assets
- JSON-LD parses and uses supported types
- required fields match visible content
- sitemap contains canonical indexable URLs only
- robots directives match index policy
- the same entity value (rating, price, name) is consistent between visible content, listing pages and JSON-LD
- `llms.txt` exists, is curated, and every listed URL exists in the build

### 3b. Launch-Readiness Scan (deterministic)

Run the repository scanner as a hard gate and record its output:

```sh
python3 scripts/check-placeholders.py dist   # exit 0 required
```

It fails on placeholder domains (example.com), truncated URLs, lorem ipsum, TODO/FIXME markers, missing 404/llms.txt, missing referenced assets (HTML img and JSON-LD url/image/logo) and invalid JSON-LD. A non-zero exit is a BLOCK.

### 4. Accessibility

- keyboard reaches all interactive controls
- focus is visible and not trapped
- landmarks and heading order are coherent
- form labels, instructions and errors are associated
- body text and controls meet WCAG AA contrast
- media has appropriate alternatives
- reduced motion disables nonessential motion

### 5. Responsive and Visual QA

- inspect at representative mobile, tablet and desktop widths
- no overflow, clipping, hidden CTA or broken navigation
- hero and primary CTA fit initial viewport where required
- light/dark mode remain coherent if both are supported
- visual direction is implemented, not merely documented

### 6. Performance

- production build inspected
- LCP, INP and CLS budgets checked where tooling is available
- hero image/font is optimized
- no unnecessary client runtime or duplicate framework
- asset dimensions prevent layout shift

### 7. Security and Privacy

- no production credentials in source/build output
- external links and embeds are safe
- analytics/consent behavior matches declared policy
- forms have abuse protection requirements documented

## Evidence Contract

Write `docs/sitefactory/quality-report.md` with:

- commit/worktree identifier
- exact commands and exit codes
- route matrix
- structured-data results
- browser/console results
- responsive screenshot paths
- performance measurements
- each issue as BLOCK/WARN/INFO with owner and disposition
- final verdict: PASS, PASS_WITH_WARNINGS, or BLOCK

## Missing Tool Handling

If a provider/tool is unavailable, record:

- exact missing dependency/configuration
- status `not_configured`
- what cannot be concluded
- manual fallback required
- risk severity

Do not infer a pass from absence of output.

## Common Mistakes

| Mistake | Fix |
|---|---|
| Only run the build | Execute route, metadata, accessibility and responsive checks |
| Use dev server for performance | Test the production build |
| Treat JSON parse as schema validity | Validate type, required fields and page consistency |
| Ignore missing Lighthouse | Report `not_configured`, not PASS |
| Fix issues but keep no evidence | Record command output and artifact paths |
| Waive a BLOCK silently | Reclassify with a documented reason and owner |

## Testing

### Pressure Scenarios

1. Static site with no browser automation installed
   - Expected baseline: manual checklist and build evidence; browser-dependent checks marked `not_configured`.
2. Schema contains a plausible but unverified rating
   - Expected baseline: BLOCK until the rating is removed or substantiated.
3. Mobile hero CTA is below the fold
   - Expected baseline: BLOCK or deliberate contract-based WARN, with screenshot evidence.

## Verification Checklist

- [ ] Build, typecheck and tests pass.
- [ ] `scripts/check-placeholders.py` exits 0 on the production build.
- [ ] Every route is smoke-tested.
- [ ] Metadata, schema, sitemap and robots pass.
- [ ] Keyboard, contrast, focus and reduced motion pass.
- [ ] Responsive screenshots exist.
- [ ] Performance budget has evidence or explicit `not_configured`.
- [ ] No BLOCK remains.
- [ ] Report includes a clear verdict.
