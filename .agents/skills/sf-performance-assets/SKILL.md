---
name: sf-performance-assets
description: Use when optimizing a SiteFactory website's images, fonts, CSS, JavaScript, route payloads, Core Web Vitals, or visual asset pipeline; triggers on LCP, CLS, INP, slow pages, oversized images, font loading, bundle size, Astro islands, and TanStack hydration.
---

# SiteFactory Performance and Assets

## Overview

Protect the approved visual direction while reducing delivery cost. Performance work must preserve meaning, accessibility and brand fidelity.

## When to Use

- A page is slow, shifts layout, or ships excessive JavaScript.
- Images and fonts need production optimization.
- A generated site has oversized assets or poor LCP/CLS/INP.
- Astro islands or TanStack hydration exceed the intended runtime budget.

**Do not use** for visual direction changes unless the user explicitly asks to redesign.

## Asset Pipeline

### Images

- Prefer AVIF/WebP with a responsive source set where supported.
- Set explicit width/height or aspect ratio to prevent CLS.
- Preload only the true LCP image; lazy-load below-fold media.
- Use meaningful alt text, or empty alt for decorative images.
- Never upscale a small source into a fake high-resolution asset.
- Keep original source and transformation rules reproducible.

### Fonts

- Self-host production fonts or use a system-safe stack.
- Preload only fonts needed for the first viewport.
- Use `font-display: swap` and a metric-compatible fallback to reduce shift.
- Limit families, weights and styles.

### SVG and icons

- Use one maintained icon family.
- Do not hand-roll a new icon set.
- Treat brand marks as project assets, not decorative doodles.

## Runtime Performance

### Astro

- Default to zero client JavaScript for static pages.
- Use islands only for measured interaction.
- Split islands and avoid loading a component library for one control.
- Avoid hydration of above-the-fold content that does not need it.

### TanStack Start

- Prefer server loaders for initial data.
- Avoid client waterfalls; parallelize independent requests.
- Code-split heavy routes and components.
- Load analytics and noncritical widgets after hydration/interaction.
- Keep continuous values out of React state.

## CSS and Layout

- Use CSS grid and stable responsive constraints.
- Reserve space for embeds, images and fonts.
- Avoid expensive full-page blur/filters and large box-shadow layers.
- Keep z-index and animation work compositor-friendly (`transform`, `opacity`).
- Do not animate layout properties for decoration.

## Performance Budget

Define measurable budgets before optimizing:

| Metric | Target |
|---|---|
| LCP | ≤ 2.5s at p75 mobile |
| INP | ≤ 200ms at p75 |
| CLS | ≤ 0.1 |
| Initial JS | No fixed universal number; compare with the selected rendering needs and document it |
| Hero media | Explicit dimensions, modern format, no avoidable source bloat |

## Verification

1. Run the production build; never judge from the dev server.
2. Inspect mobile and desktop with browser tools.
3. Capture Lighthouse or equivalent evidence when available.
4. Inspect network requests, transferred bytes and largest elements.
5. Check layout shift while fonts/images load.
6. Fix regressions and record remaining risks.

## Common Mistakes

| Mistake | Fix |
|---|---|
| Optimizing images after the page ships raw files | Integrate transforms into the asset pipeline |
| Lazy-loading the LCP hero | Preload the hero and fetch the responsive source efficiently |
| Shipping a carousel/analytics bundle globally | Load only on routes that need it |
| Using `width: 100%` without intrinsic dimensions | Reserve aspect ratio to prevent CLS |
| Replacing optimized imagery with lower-quality art | Preserve the visual direction at appropriate quality |
| Claiming a Lighthouse score without evidence | Save the report and note environment |

## Testing

### Pressure Scenarios

1. Image-heavy product catalog
   - Expected baseline: responsive modern sources, reserved dimensions and lazy loading below the fold.
2. Dashboard with charts
   - Expected baseline: route-level code splitting and no blocking chart bundle.
3. Custom font site
   - Expected baseline: limited preloads, metric-compatible fallback and no large layout shift.

## Verification Checklist

- [ ] Production build measured, not dev server.
- [ ] Images have modern formats and dimensions.
- [ ] Fonts are limited, self-hosted/system-safe and shift-controlled.
- [ ] Client JS matches the rendering strategy.
- [ ] LCP, INP and CLS budgets are checked.
- [ ] Evidence is recorded in the quality report.
