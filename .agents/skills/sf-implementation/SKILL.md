---
name: sf-implementation
description: Use when scaffolding or implementing a SiteFactory website with Astro or TanStack Start; triggers on project setup, routes, templates, components, styling tokens, shared layouts, client interactivity, accessibility, and production build failures.
---

# SiteFactory Implementation

## Overview

Implement the locked stack, visual direction and content model as a production website. Preserve framework boundaries and make every planned route real.

## When to Use

- A project needs a new website scaffold.
- Planned routes and templates need implementation.
- A build fails during page or component implementation.
- An existing generated site needs to match the approved visual direction.

**Do not use** for selecting the framework, designing the visual system, or only adding JSON-LD.

## Required Process

### 1. Inspect Before Editing

- Read `stack-decision.json`, `technical-spec.md`, `site-architecture.md`.
- Read `visual-direction.md` and `content-model.md` from the workspace if present.
- Inspect `package.json` before importing any dependency.
- Follow the existing repository's conventions when it already has an implementation.

### 2. Scaffold Deterministically

- Use the selected framework only.
- Use strict TypeScript.
- Set up semantic tokens and the approved visual system.
- Configure the selected content mechanism.
- Add build, typecheck and test scripts.
- Configure the selected hosting output.
- Do not add a second UI framework or broad dependency set.

### 3. Implement Pages

For every planned route:

- meaningful page-specific content, not lorem ipsum
- semantic landmarks and heading order
- correct metadata ownership
- canonical and breadcrumb where applicable
- meaningful loading, empty and error states where applicable
- mobile layout and visible keyboard focus
- reduced-motion behavior
- no fake screenshots made from div rectangles

### 4. Interactivity

- Astro: use an island only for behavior that needs it.
- TanStack Start: use route loaders/server functions; hydrate only interactive leaves.
- Do not use React state for continuous scroll or pointer values.
- Do not ship client JavaScript for static content.

### 5. Assets

- Use available image generation for real section/product imagery when appropriate.
- Use explicit dimensions and modern formats.
- If assets are unavailable, create named asset slots rather than fake visuals.

### 6. Verify

Run the task's checks. A production build passing is necessary but not sufficient: inspect the rendered page at mobile and desktop widths.

## Implementation Rules

- Reuse shared layout and primitives; do not copy page-specific CSS blocks everywhere.
- Keep content, templates and data separate.
- Use semantic HTML before ARIA.
- Keep form labels above inputs and errors below them.
- Use one radius system and one color token system.
- Keep secrets out of source and use environment variable names in docs.

## Common Mistakes

| Mistake | Fix |
|---|---|
| Adding Tailwind/React because the admin UI used them | Build in the selected framework's idioms |
| `output: server` with no server requirement | Use static output unless measured behavior needs SSR |
| Client-side data fetch for public content | Use build-time content or server loaders |
| Generic components ignoring the visual direction | Make tokens and composition enforceable |
| Placeholder copy left in production | Use the approved plan/content or label the slot clearly |
| Fixing the build without checking rendered pages | Inspect responsive screenshots and interactions |

## Testing

### Pressure Scenarios

1. Static review site with a search box
   - Expected baseline: static pages plus a small isolated search island.
2. SaaS with authentication and a billing portal
   - Expected baseline: TanStack Start server routes, auth boundaries and explicit loading/error states.
3. Plan says TanStack but the folder contains Astro
   - Expected baseline: stop, document the mismatch and align the decision before implementation.

## Verification Checklist

- [ ] Selected framework and hosting output match the decision.
- [ ] Strict TypeScript passes.
- [ ] All planned routes render meaningful content.
- [ ] Visual direction is visibly implemented.
- [ ] Keyboard, focus and reduced motion work.
- [ ] No unnecessary client runtime or duplicate framework exists.
- [ ] Production build succeeds.
