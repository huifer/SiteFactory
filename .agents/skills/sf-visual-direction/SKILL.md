---
name: sf-visual-direction
description: Use when defining a new website's visual language, design tokens, typography, color, imagery, component rules, responsive behavior, or motion direction; triggers on generic template appearance, visual polish, brand consistency, landing page design, and design system handoff.
---

# SiteFactory Visual Direction

## Overview

Create a specific visual system before page implementation. The goal is a coherent, accessible product experience—not a fashionable template.

## When to Use

- A project has no approved visual system.
- A generated site looks generic, interchangeable, or AI-default.
- Brand assets, type, color, imagery, component or motion rules need to be defined.
- Multiple templates need a shared visual contract.

**Do not use** for route implementation, technical SEO, or performance-only work.

## Design Read

Before writing the system, state one line:

> Reading this as: `<page kind>` for `<audience>`, with a `<emotional promise>` language, leaning toward `<visual family>`.

Infer from product, audience, market, trust level and business model. Ask exactly one question only when two materially different visual directions remain plausible.

## Required System

### 1. Visual Metaphor

Name one concrete organizing metaphor and translate it into layout, material and type. Examples: field guide, lab notebook, instrument panel, editorial index, trade counter.

### 2. Color

- One coherent neutral family and at most one primary accent.
- Define semantic light/dark tokens with contrast targets.
- Never default to AI-purple gradients, blue glow, glass cards, or the same beige/brass premium palette.
- Keep one palette across every template.

### 3. Typography

- Define display, body, label and numeric roles.
- Use self-hosted or system-safe fonts in production.
- Keep body copy near 65ch; headings compact and scannable.
- Use a serif only when the brand or editorial context genuinely justifies it.

### 4. Layout and Components

- Vary section composition; avoid repeated three-card feature grids.
- Use cards only when elevation communicates hierarchy.
- Define radius, border, shadow and spacing rules once.
- Specify the mobile collapse for every multi-column section.
- Hero content and primary CTA must fit the initial viewport.

### 5. Imagery

- Prefer real product/lifestyle imagery, supplied brand assets, or generated images.
- Never build fake product screenshots from div rectangles.
- Leave clearly named asset slots if a real image cannot be produced.
- Provide meaningful alt text and explicit dimensions.

### 6. Motion

- Motion must explain hierarchy, state change, storytelling or feedback.
- Honor `prefers-reduced-motion` and keep keyboard focus visible.
- Avoid perpetual animation, scroll-state React re-renders and motion unrelated to the task.

### 7. Interaction States

Implement or specify loading, empty, error, success, hover, focus and active states. Do not ship only the success state.

## Deliverable

Write `docs/sitefactory/visual-direction.md` with:

1. Design read and visual metaphor
2. Audience and trust/emotional constraints
3. Color token table
4. Typography scale
5. Spacing/radius/elevation rules
6. Component/page composition rules
7. Imagery direction and asset slots
8. Motion and reduced-motion policy
9. Responsive rules
10. Anti-pattern checklist specific to this project

## Common Mistakes

| Mistake | Fix |
|---|---|
| Three equal feature cards | Use a composition suited to the content |
| Purple gradient on every CTA | Lock one neutral family and one accent |
| Empty rounded rectangles as product previews | Use real screenshots, real UI, or photography |
| Serif because “premium” | Choose type from audience and brand language |
| Describing motion but implementing none | Lower the motion plan or implement meaningful motion |
| Separate visual styles per page | Apply one token system everywhere |

## Testing

### Pressure Scenarios

1. A pet-product affiliate site
   - Expected baseline: practical, trustworthy, image-led comparison system—not generic SaaS cards.
2. A developer dashboard
   - Expected baseline: information hierarchy, dense but readable, keyboard-complete; not a marketing hero treatment.
3. A luxury consumer shop
   - Expected baseline: deliberate type/material rules, real product media, one restrained accent.

## Verification Checklist

- [ ] Direction is specific to this product and audience.
- [ ] Tokens cover light and dark modes.
- [ ] Typography, spacing, radius and elevation are explicit.
- [ ] Mobile behavior is specified.
- [ ] Imagery and interaction states are addressed.
- [ ] Reduced motion and focus visibility are addressed.
