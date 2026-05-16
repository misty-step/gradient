---
id: 002-gradient-solo-mvp
title: Make Gradient usable for solo repo-local work
status: done
lifecycle_stage: Evidence
owner: gradient-core
acceptance:
- A command captures Fleet, Context, Evidence, Policy, and Feedback artifacts from
  this work item.
- A command runs structural evals for public-safe, evidence completeness, and context
  provenance.
- A command closes the work item only after linked evidence and policy pass.
- The validation gate proves generated artifacts are schema-valid and linked.
evidence_required:
- scripts/capture-evidence.sh backlog.d/002-gradient-solo-mvp.md creates linked artifacts.
- scripts/eval-gradient.sh passes.
- scripts/close-work.sh refuses to close work without passing policy.
- scripts/validate.sh passes.
refs:
- docs/context-packets/002-gradient-solo-mvp.md
- docs/architecture.md
- docs/module-contracts.md
---

# Make Gradient usable for solo repo-local work

Turn the tracer bullet into commands that can be used during ordinary local
development.
