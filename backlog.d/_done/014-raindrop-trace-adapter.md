---
id: 014-raindrop-trace-adapter
title: Add Raindrop Workshop as a local trace backend adapter
status: done
lifecycle_stage: Policy/Eval
owner: gradient-core
acceptance:
- Detect whether the raindrop CLI is installed and whether Workshop is running.
- Add a local trace reference command that can attach a Raindrop trace to a Gradient
  evidence packet.
- Keep raw trace payloads outside committed files unless explicitly exported and redacted.
- Add an eval case for required trace missing versus trace present.
- Document the operator install and setup path without running a remote installer
  automatically.
evidence_required:
- local raindrop status output or documented absence
- synthetic trace reference
- validation output
- eval output
refs:
- docs/raindrop-workshop-experiment.md
- https://www.raindrop.ai/docs/workshop/overview/
- https://github.com/raindrop-ai/workshop
---

# Add Raindrop Workshop as a local trace backend adapter

Now that Gradient has a vendor-neutral `trace_refs[]` evidence contract, test
Raindrop Workshop as the first local trace backend.

This work should not make Raindrop a required dependency. It should make
Raindrop one selectable backend for personal deployments that want local trace
inspection, replay, and eval loops.
