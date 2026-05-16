---
id: 012-personal-context-v0
title: Add personal Context V0 with private local source adapters
status: done
lifecycle_stage: Evidence
owner: gradient-core
acceptance:
- Define a public-safe Context V0 contract for repo/docs/evidence plus private local
  sources.
- Add an ignored local-source configuration path for personal sources such as Daybook.
- Document Daybook as a read-only, QMD-mediated private adapter pattern without committing
  vault paths or content.
- Provide a smoke-test command or fixture that proves private context bundles can
  validate without leaking private data.
- Keep committed examples synthetic and public-safe.
evidence_required:
- context contract update
- ignored local-source config example
- validation output
- public-safe scan
refs:
- docs/context-engine.md
- docs/private-context.md
- schemas/context-bundle.schema.json
---

# Add personal Context V0 with private local source adapters

Gradient is currently repo-aware, but a personal control plane needs a safe path
to private operating context. For this deployment, the most useful private
source is a personal knowledge vault. The public Gradient repo must not contain
vault paths, raw notes, people context, task data, or generated private bundles.

The v0 design should keep Context simple:

- committed profile sources stay public-safe: repo, docs, evidence;
- private personal sources live in ignored local config;
- Daybook-style sources are read through a bounded query adapter, not raw vault
  ingestion;
- generated private context bundles stay local and are excluded from public
  validation scans unless represented by synthetic fixtures.

## Recommended Daybook Pattern

Use a read-only QMD-mediated adapter:

```text
qmd query "<bounded question>" -c <local collection> -n 5
```

The adapter should return short cited items, not full pages. Each item should
carry `permission_label: private/<source>`, source provenance, freshness, and a
local citation that lets the operator re-find the source.

## Public-Safe Risk

Do not add real Daybook paths or query results to committed files. If Gradient
needs examples, use synthetic private-source names and synthetic snippets only.
