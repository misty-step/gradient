---
acceptance:
    - Profile authors no longer need to reason about required, optional, and local skill buckets unless they are extending the harness.
    - Harness inventory validation is factored out of the monolithic `validateHarness` flow.
    - Default demo-only or media-specific skills are either excluded from consumer defaults or clearly scoped as local Gradient repo inventory.
    - The resolved harness still validates canonical skill and agent sources plus bridge projections.
evidence_required:
    - docs diff
    - validation output
    - eval output
id: 041-simplify-harness-primitive-inventory
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - cmd/gradient/main.go
    - docs/harness-engineering.md
    - harness/default/manifest.json
    - gradient.yaml
status: done
title: Simplify harness primitive inventory
---

# Simplify harness primitive inventory

## Goal

Keep the HARNESS contract deep after adding stricter inventory validation. The
system should validate primitive drift without making ordinary profile authors
manage internal bookkeeping categories.

## Problem

Backlog item 035 introduced `skills`, `optional_skills`, and `local_skills` so
Gradient can distinguish default workflow primitives, projected optional skills,
and source-only local skills. That fixed validation drift, but it exposed a
shallow interface risk: profile authors may have to understand projection
bookkeeping that should eventually live behind the harness module.

`validateHarness` is also accumulating inventory, projection, and agent bridge
rules in one procedural block.

## Shape

1. Introduce an internal harness inventory abstraction or manifest shape that
   can express required/projected/local primitives without leaking the buckets
   into ordinary profile authoring.
2. Keep strict validation for canonical source files and bridge projections.
3. Re-evaluate whether demo/media skills such as `remotion-best-practices`
   belong in the bundled default library, a local Gradient repo inventory, or a
   separate optional demo pack.

## Non-Goals

- Do not weaken the drift checks added by item 035.
- Do not remove useful local skills without a replacement path.
- Do not introduce a registry before local manifest semantics are clear.

