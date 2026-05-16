---
id: 024-map-acceptance-criteria-to-evidence
title: Map acceptance criteria to evidence artifacts
status: done
lifecycle_stage: Evidence
owner: gradient-core
acceptance:
- Evidence packets include a per-acceptance criterion status map.
- Each acceptance item is marked pass, fail, or unverified with linked artifact references.
- Policy fails or needs review when required acceptance criteria have no evidence.
- Reports show acceptance coverage in human-readable form.
- Add fixtures for fully proven, partially unverified, and failed acceptance criteria.
evidence_required:
- schema update
- capture output with acceptance coverage
- report output
- policy fail and needs_review fixture output
refs:
- schemas/evidence-packet.schema.json
- schemas/policy-outcome.schema.json
- scripts/capture-evidence.sh
- scripts/report.sh
- scripts/validate.sh
---

# Map acceptance criteria to evidence artifacts

## Goal

Gradient should make the core review question explicit: for each acceptance criterion, what proves it?

Current evidence records artifacts and verification commands, but it does not map them back to individual acceptance criteria. That allows a packet to be structurally complete while still leaving the actual work oracle unproven.

## Non-Goals

- Do not require perfect automated proof of every criterion.
- Do not make agents fabricate evidence links.
- Do not block exploratory tasks that legitimately have qualitative acceptance; mark them reviewed or unverified with a reason.

## Oracle

Given a work item with three acceptance criteria:

- capture produces an `acceptance_evidence` section with one entry per criterion;
- each entry has `status`, `artifact_refs`, and `notes`;
- report output shows a compact acceptance table;
- policy is `pass` only when required criteria are proven or explicitly waived by policy;
- policy is `needs_review` when one criterion is marked unverified;
- policy is `fail` when one criterion is marked failed.

## Likely Files

- `schemas/evidence-packet.schema.json`
- `schemas/policy-outcome.schema.json`
- `schemas/work-item.schema.json`
- `scripts/capture-evidence.sh`
- `scripts/report.sh`
- `scripts/validate.sh`
- `evals/solo-mvp.md`
- `evals/gradient-contracts.md`

## Evidence

Add synthetic work items and evidence packets that cover all three states: fully proven, partially unverified, and failed. The report output should be included as review evidence.

## Residual Risk

The first implementation may require manual mapping during capture. That is still better than pretending command-level evidence proves every acceptance criterion.
