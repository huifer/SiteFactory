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

## Common Mistakes

| Mistake | Fix |
|---|---|
| Adding every schema type to every page | Select only supported visible content |
| Inventing `aggregateRating` for visual credibility | Omit until real rating data exists |
| FAQ schema with hidden answers | Render the Q/A visibly |
| Canonical points to the home page | Use the page's own canonical URL |
| JSON-LD duplicates visible data by copy/paste | Generate both from one typed source |
| Sitemap includes redirects/noindex pages | Build from canonical indexable routes |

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
- [ ] Automated tests cover required fields and canonical consistency.
