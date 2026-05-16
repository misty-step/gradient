---
id: 025-add-run-trace-references-for-agent-behavior
title: Add run trace references for agent behavior review
status: done
lifecycle_stage: Fleet Run
owner: gradient-core
acceptance:
- Fleet runs can link to redacted trace or transcript references when agent behavior
  is under review.
- Evidence packets distinguish product artifacts from agent-behavior trace artifacts.
- Trace references record backend, trace id, redaction level, summary, and public-safe
  status.
- Validation rejects raw local trace stores and private transcript paths in public-safe
  evidence.
- Reports show trace references without exposing raw private content.
evidence_required:
- synthetic trace reference fixture
- validation output rejecting unsafe raw trace artifact
- report output showing safe trace refs
- docs update
refs:
- schemas/fleet-run.schema.json
- schemas/evidence-packet.schema.json
- scripts/trace.sh
- scripts/capture-evidence.sh
- scripts/report.sh
- evals/trace-fixtures.json
---

# Add run trace references for agent behavior review

## Goal

Gradient should support reviewing agent behavior without committing raw transcripts or private telemetry. This matters when the question is not just "did the tests pass?" but "did the agent follow the harness, delegate correctly, respect policy, and avoid unsafe claims?"

The current trace fixture work establishes safety rules, but normal capture does not produce or attach meaningful trace references.

## Non-Goals

- Do not commit raw Codex, Claude, Raindrop, Langfuse, or local transcript stores.
- Do not require traces for every routine code change.
- Do not make trace capture a blocker when product artifacts are sufficient.

## Oracle

- A run can attach a public-safe trace reference through `gradient trace attach` or capture metadata.
- Evidence reports show trace references separately from product artifacts.
- Validation accepts redacted or synthetic trace refs.
- Validation rejects `.db`, `.sqlite`, `raindrop_workshop.db`, and `.gradient/private` trace artifacts.
- Policy can require an agent trace only for work classes that need behavior review.

## Likely Files

- `scripts/trace.sh`
- `scripts/capture-evidence.sh`
- `scripts/report.sh`
- `scripts/validate.sh`
- `schemas/evidence-packet.schema.json`
- `schemas/fleet-run.schema.json`
- `evals/trace-fixtures.json`
- `docs/module-contracts.md`

## Evidence

Use synthetic traces first. Include one passing redacted trace reference and one failing raw-store reference. The report should show enough metadata for a reviewer to find the trace without exposing raw content.

## Residual Risk

Trace systems vary by harness and provider. Keep the core contract small: reference, redaction, summary, backend, and safety status.
