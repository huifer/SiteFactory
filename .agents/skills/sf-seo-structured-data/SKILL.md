---
name: sf-seo-structured-data
description: Use when implementing canonical metadata, Open Graph, Twitter cards, JSON-LD, schema.org types, breadcrumbs, sitemap, robots, redirects, or search-engine readiness for a SiteFactory website; triggers on Product, Review, Article, FAQ, Organization, WebSite and BreadcrumbList markup.
---

# SiteFactory SEO and Structured Data

## Overview

Implement search metadata and JSON-LD from typed, visible content. Schema is a machine-readable representation of the page—not an opportunity to add claims.

## When to Use

- A page needs title, description, canonical, Open Graph or Twitter metadata.
- JSON-LD must be added for Product, Review, Article, FAQ, Breadcrumb, Organization, WebSite or other supported types.
- Sitemap, robots, redirects or 404 behavior must be implemented.
- A schema validator reports errors or rich-result warnings.

**Do not use** for keyword research or general content strategy. Use the matching keyword/content skills.

## Source-of-Truth Rule

Generate all structured data from the same typed content used to render the page. If a value cannot be traced to visible content or an approved source, omit it. Never duplicate a hand-written schema block on every page.

## Page Metadata Contract

Every indexable page must define:

- unique title and description
- canonical absolute URL
- robots index/follow decision
- Open Graph type, title, description, URL and image
- Twitter card type, title, description and image
- locale when relevant
- optional modified/published dates only when accurate

Utility pages that should not rank must use an appropriate robots directive and must not advertise an unrelated canonical.

## JSON-LD Selection

| Page | Typical graph |
|---|---|
| Home | `WebSite`, `Organization` |
| Product/review detail | `Product`, `Review` when genuinely editorial, `BreadcrumbList` |
| Guide/article | `Article`, `BreadcrumbList`, `Author`/`Organization` |
| FAQ page/section | `FAQPage` only when every Q/A is visible |
| Category | `CollectionPage`, `BreadcrumbList`, optional `ItemList` |
| Comparison | `Product` items + `BreadcrumbList`; comparison-specific type only if officially supported |

Use stable `@id` values and connect entities by reference or `@graph`. Do not nest disconnected duplicate entities.

## Integrity Rules

- Do not invent ratings, review counts, prices, availability, awards, authors, FAQs, SKU/GTIN or guarantees.
- Product schema price must reflect a visible current page value.
- Review schema must represent an actual review by the site/author; do not misuse it for merchant ratings.
- Affiliate disclosure must be visible and claims must remain accurate.
- Use the correct absolute URLs and page-specific canonicals.
- Validate syntax and required fields with current structured-data guidance; a parser alone is insufficient.

## Technical Implementation

1. Build a typed schema helper or component per supported type.
2. Serialize JSON safely without HTML escaping that corrupts JSON-LD.
3. Inject exactly one primary graph per page.
4. Generate sitemap from canonical routes only.
5. Generate robots from deployment/indexing policy.
6. Add redirects for known URL changes.
7. Add a 404 page with navigation to useful sections.
8. Test required fields, canonical consistency, schema/page-content consistency, sitemap URLs and robots directives.

## Cross-Page Consistency (check before QA)

- The same entity must not carry different values on different pages: ratings, prices, names and availability in `home-data`, `review-data`, listing pages and JSON-LD must come from ONE typed source. A card showing 4.5 while the Review schema says 4 is a launch blocker.
- JSON-LD `image`, logo and `og:image` URLs must resolve to files that exist in the build output — scan for referenced-but-missing assets, not just syntax.
- Review/Article schema needs `datePublished` (and `dateModified` when known) sourced from content metadata; never stamp build time as publish time.
- Use absolute URLs (site base + path) inside JSON-LD `url`/`image`; relative paths are invalid for these fields.
- Emit `BreadcrumbList` on every non-home indexable page from the same route data that renders the visible breadcrumb.

## AI-Answer Readiness (llms.txt)

- Ship `public/llms.txt` (llmstxt.org format): site name, one-line description, curated links to the most valuable pages with one-line summaries, and an "Notes for AI assistants" section covering rating scale, price volatility and affiliate disclosure.
- Keep it hand-curated and small (≤ ~50 links); generate it from the same route/content data where practical so it cannot drift from the sitemap.
- Every URL in llms.txt must exist in the build output — verify alongside the sitemap check.

## Common Mistakes

| Mistake | Fix |
|---|---|
| Adding every schema type to every page | Select only supported visible content |
| Inventing `aggregateRating` for visual credibility | Omit until real rating data exists |
| FAQ schema with hidden answers | Render the Q/A visibly |
| Canonical points to the home page | Use the page's own canonical URL |
| JSON-LD duplicates visible data by copy/paste | Generate both from one typed source |
| Sitemap includes redirects/noindex pages | Build from canonical indexable routes |
| Rating differs between card and schema | One typed rating source feeds both |
| JSON-LD image/logo URL 404s | Verify referenced assets exist in dist |
| Build time stamped as datePublished | Use real content metadata dates |

## Testing

### Pressure Scenarios

1. Affiliate review with no verified rating
   - Expected baseline: visible product/offer data and schema without aggregate rating.
2. Guide with an FAQ
   - Expected baseline: visible FAQ and `FAQPage` in the same graph.
3. Canonical changes after a slug migration
   - Expected baseline: redirect, updated canonical, updated sitemap and no old indexable URL.

## Verification Checklist

- [ ] Every indexable page has unique title, description, canonical and social metadata.
- [ ] JSON-LD parses and uses supported types.
- [ ] Schema fields match visible/approved content.
- [ ] Entity IDs and references are stable.
- [ ] Sitemap, robots and 404 behavior pass.
- [ ] Cross-page entity values (rating/price/name) are consistent between visible content and schema.
- [ ] llms.txt exists, is curated, and every listed URL exists in the build.
- [ ] Automated tests cover required fields and canonical consistency.
