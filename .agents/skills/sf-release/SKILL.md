---
name: sf-release
description: Use when preparing a SiteFactory website for deployment, preview, production release, rollback, domain configuration, analytics, conversion tracking, sitemap submission, or post-launch verification; triggers on Astro Cloudflare Pages and TanStack Start Cloudflare Workers releases.
---

# SiteFactory Release

## Overview

Package a verified website for a controlled release. Publishing is an explicit action; preparation must never imply that production was changed.

## When to Use

- The quality gate has passed and a deployable package is needed.
- Hosting, domain, environment, analytics or conversion setup must be documented.
- A preview, production release, rollback or post-launch check is planned.

**Do not use** for implementing missing pages or waiving quality failures.

## Release Inputs

Require:

- passing quality report
- selected stack decision
- production build output
- environment variable names with no values
- domain/canonical configuration
- analytics and conversion event map
- rollback target or previous deployment

## Environment Contract

- List variable names, purpose, required/optional status and safe example values.
- Never include real tokens, cookies, API keys, signing secrets or `.env` contents.
- Distinguish build-time from runtime variables.
- Define safe failure behavior when an external provider is absent.

## Preview Release

1. Build from a clean dependency install.
2. Deploy to a preview environment.
3. Apply preview-safe canonical/robots behavior so the preview is not indexed as production.
4. Run route, metadata, schema, responsive and form smoke tests.
5. Record the preview URL and build identifier.
6. Obtain explicit approval before production.

## Production Release

1. Confirm the quality verdict is `PASS` or approved `PASS_WITH_WARNINGS` with no BLOCK.
2. Confirm the production site URL is configured (framework `site` config, canonicals, sitemap, robots, llms.txt) — no placeholder domain such as example.com may ship; `python3 scripts/check-placeholders.py dist` must exit 0 against the production-configured build.
3. Confirm affiliate/monetization links are real, tested and carrying the correct rel attributes — truncated or fabricated URLs are a BLOCK.
4. Confirm domain DNS/hosting and HTTPS.
5. Set production environment variables in the secret manager.
6. Deploy the exact reviewed build.
7. Verify canonical URLs, sitemap, robots, redirects and 404.
8. Verify analytics/conversion events in a controlled test.
9. Submit sitemap only if the site is production-ready.
10. Record deployment identifier, timestamp and rollback target.

## Astro / Cloudflare Pages

- Confirm static output or intentionally enabled server routes.
- Confirm build command and output directory match the repository.
- Use Cloudflare Pages environment configuration for secrets.
- Configure preview deployment behavior and custom domain.

## TanStack Start / Cloudflare Workers

- Confirm Worker build command and compatibility settings.
- Keep secrets in Workers bindings/secret storage.
- Confirm database/external API bindings and error states.
- Use preview/deployment aliases for verification.

## Rollback

- Identify the previous known-good deployment.
- Document the exact rollback action and who can perform it.
- Verify routes and canonicals after rollback.
- If schema/content was migrated, include data rollback or forward-fix steps.

## Post-Launch Verification

Within the release window verify:

- home and representative templates return 200 over HTTPS
- no mixed content or console errors
- canonical domain and redirects are correct
- robots/sitemap match policy
- forms and conversion events work
- analytics receives test traffic
- error monitoring and backups are active where applicable

## Deliverable

Write `docs/sitefactory/release-checklist.md` with:

- build and deployment identifiers
- hosting and domain configuration
- environment variable names
- preview verification
- production steps and approval gate
- rollback steps
- post-launch checks
- owner and status for every step

## Common Mistakes

| Mistake | Fix |
|---|---|
| Publishing because the build passed | Require quality verdict and explicit approval |
| Committing `.env` | Use secret manager and list names only |
| Treating preview as production | Separate canonical, robots and environment config |
| Deploying from an unverified working tree | Build and record an immutable identifier |
| Omitting rollback | Define the previous known-good target before release |
| Claiming a submission without evidence | Record actual response and timestamp |

## Testing

### Pressure Scenarios

1. Static Astro site
   - Expected baseline: Pages build configuration, preview and custom-domain checks.
2. TanStack Start app with external API
   - Expected baseline: Worker bindings, secret handling, explicit API failure state and rollback.
3. Analytics token missing
   - Expected baseline: release may proceed only if analytics is optional; otherwise status is `not_configured` and the decision is explicit.

## Verification Checklist

- [ ] Quality gate has no BLOCK.
- [ ] Build is reproducible from lockfile.
- [ ] Environment values are absent from source.
- [ ] Preview passes route and metadata checks.
- [ ] Production publish requires explicit approval.
- [ ] Rollback target and steps exist.
- [ ] Post-launch checks are scheduled and recorded.
