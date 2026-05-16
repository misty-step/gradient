---
id: 005-symphony-work-fleet-experiment
title: Prototype Symphony-shaped Work and Fleet experiment
status: done
lifecycle_stage: Fleet Run
owner: fleet:local-demo-1
acceptance:
- A synthetic board source normalizes into Gradient work items.
- A bounded worker-slot fixture leases one item and creates a Fleet run.
- The run records workflow prompt version, slot ID, artifacts, and handoff state.
- Evidence links work item, run, prompt version, and PR/evidence placeholder.
evidence_required:
- synthetic fixture
- fleet run record
- evidence packet
- validation output
refs:
- docs/experimentation-roadmap.md
- docs/source-dependencies.md
---

# Prototype Symphony-shaped Work and Fleet experiment

Borrow Symphony's operational shape: issue tracker as control surface, bounded
worker slots, repo-owned workflow prompt, and reviewable PR/evidence outputs.
Start with `backlog.d`, not Linear.
