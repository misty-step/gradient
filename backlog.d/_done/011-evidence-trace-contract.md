---
id: 011-evidence-trace-contract
title: Define Gradient's evidence and trace contract
status: done
lifecycle_stage: Evidence
owner: gradient-core
acceptance:
- Document the distinction between raw traces, evidence packets, policy outcomes,
  and eval results.
- Update the evidence packet contract to name required artifact classes for a supervised
  local code change.
- Define a profile-level trace backend slot without binding Gradient to one tracing
  vendor.
- Explain how Raindrop Workshop, Langfuse, Helicone, OTLP, and local files can satisfy
  the trace/evidence contract.
- Keep Evidence as a first-class lifecycle record unless the contract work proves
  it should be folded into Policy.
evidence_required:
- docs contract update
- schema or profile example update
- validation output
- short reviewer note explaining why Evidence is separate from Policy or why it was
  collapsed
refs:
- docs/evals.md
- docs/module-contracts.md
- schemas/evidence-packet.schema.json
- backlog.d/006-raindrop-workshop-experiment.md
---

# Define Gradient's evidence and trace contract

Gradient currently treats evidence as a packet that links Work, Harness, Fleet,
Context, Policy, and Feedback artifacts. That is directionally right, but the
contract is too thin: it does not yet say what must be captured for different
workflow classes, how raw agent traces relate to curated evidence packets, or
how Policy decides whether the packet is sufficient.

This work should establish the smallest useful contract before integrating a
trace tool. The goal is not to build observability inside Gradient. The goal is
to make Gradient own the evidence shape and allow profiles to choose local
files, Raindrop Workshop, Langfuse, Helicone, OTLP, or another backend as trace
sources.

## Grooming Notes

- Lifecycle stage: Evidence.
- Core semantics: the evidence packet and trace-backend abstraction belong in
  Gradient core.
- Adapter behavior: Raindrop/Langfuse/Helicone/OTLP integrations should be
  adapters selected by profile.
- Public-safe boundary: use synthetic traces and local example packets only.
- Success evidence: a reviewer can answer "what happened?", "what was proven?",
  "what remains unverified?", and "what did Policy decide?" from one packet.

## Open Design Question

Evidence may remain a first-class lifecycle record while Policy owns evidence
requirements. Collapse it into Policy only if the resulting contract is simpler
without hiding Fleet, Context, or Work artifacts behind governance language.
