---
id: 001-gradient-tracer-bullet
title: Build the first Gradient tracer bullet
status: done
lifecycle_stage: Evidence
owner: gradient-core
acceptance:
- A repo-local Work item, Harness resolution, Fleet run, Context bundle, Evidence
  packet, Policy outcome, and Feedback item exist for one golden workflow.
- One validation command proves the artifacts are schema-valid and linked by stable
  IDs.
- The workflow remains public-safe and uses only synthetic data.
evidence_required:
- scripts/validate.sh passes.
- Evidence packet links the work item, harness resolution, fleet run, context bundle,
  and policy outcome.
- Feedback routes at least one concrete next improvement.
refs:
- docs/architecture.md
- docs/module-contracts.md
- docs/evals.md
---

# Build the first Gradient tracer bullet

Create a small governed loop that exercises every Gradient module without
pretending a full runtime exists.

The golden workflow is intentionally synthetic and local:

```text
Harness Profile -> Work Item -> Local Supervised Run -> Context Packet
-> Evidence Packet -> Eval / Policy Verdict -> Feedback Entry
```

This item should stay open until `scripts/validate.sh` proves the linked
artifacts compose.
