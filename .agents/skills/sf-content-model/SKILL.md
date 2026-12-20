---
name: sf-content-model
description: Use when defining typed content schemas, route/content mappings, collections, navigation, internal links, source provenance, or editorial boundaries for a SiteFactory website; triggers on Astro collections, MDX, content types, slug design, and template-to-data mapping.
---

# SiteFactory Content Model

## Overview

Model content as typed, versionable data before implementing templates. The model is the contract between evidence, pages, navigation and structured data.

## When to Use

- A plan has routes but no content schema.
- The site mixes editorial content, product facts, and structured data in one blob.
- Pages need collections, details, comparisons, guides, FAQs, authors, or categories.
- A template-driven site needs predictable data boundaries.

**Do not use** for visual style, metadata implementation, or general copywriting.

## Required Model

### Entity Types

Define only the types the site needs, but consider:

- `Product`
- `Review`
- `Article` / `Guide`
- `Comparison`
- `FAQ`
- `Author` / `Organization`
- `Category` / `Topic`
- `Offer` / `Deal`
- `WebSite`

### Shared Fields

Every indexable entity should define:

- stable ID and slug
- title and summary/description
- intent and status
- canonical path
- template/route type
- source/provenance metadata
- verification state for external facts
- dates and author/publisher when relevant
- optional image/media references
- related entities and internal-link anchors

## Route Mapping

For every route:

1. State the content query and parameters.
2. State the template and layout.
3. State metadata ownership.
4. State canonical and breadcrumb behavior.
5. State the 404/not-found behavior.
6. State whether the page is indexable.

## Source Boundaries

Separate four categories:

| Category | Rule |
|---|---|
| Stored evidence | Carry source, market, language, collected date and verification state |
| Product facts | Must come from an approved source or be labeled missing |
| Editorial copy | Must not masquerade as measured fact |
| Structured data | Must derive from visible/approved typed data |

Missing provider data is `not_configured`, never a model estimate.

## Deliverable

Write `docs/sitefactory/content-model.md` containing:

1. Entity schemas with field types and required/optional status
2. Route/content mapping table
3. Navigation and internal-link rules
4. Provenance and verification model
5. Slug and canonical rules
6. Examples using only supplied data

## Common Mistakes

| Mistake | Fix |
|---|---|
| Template reads free-form Markdown and guesses fields | Use a typed schema and validation |
| One giant `metadata` JSON field | Separate entity facts from page metadata |
| Invented author, rating or price fields | Omit or mark missing until sourced |
| Route collection without detail pages | Define both explicitly |
| URL changes bypass redirects | Use stable slugs and a redirect contract |

## Testing

### Pressure Scenarios

1. A review page with affiliate offers
   - Expected baseline: review, product, offer and organization remain separate types.
2. A guide series with shared FAQs
   - Expected baseline: FAQs are reusable and only emitted where visible.
3. A product page missing a current price
   - Expected baseline: the field is absent/unknown; no invented price.

## Verification Checklist

- [ ] Every route maps to a typed content query.
- [ ] Required and optional fields are explicit.
- [ ] Source and verification metadata are modeled.
- [ ] Structured data can derive from the same model.
- [ ] Canonical, breadcrumb and 404 behavior are defined.
