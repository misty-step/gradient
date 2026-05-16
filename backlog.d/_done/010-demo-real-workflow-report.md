---
id: 010-demo-real-workflow-report
title: Show a real Gradient workflow in the demo artifact
status: done
lifecycle_stage: Evidence
owner: gradient-core
acceptance:
- Add a human-readable report command for a generated evidence packet.
- Run a real Gradient capture for this work item.
- Update the Remotion demo to show the actual workflow surface, not only the concept.
- Render the updated demo video.
- gradient validate and gradient eval pass.
evidence_required:
- report command output
- evidence packet
- rendered demo video
- validation output
refs:
- docs/demo-day.md
- demo/gradient-demo-video/src/Composition.tsx
---

# Show a real Gradient workflow in the demo artifact

Make the demo artifact show a real Gradient work item moving through the
repo-local lifecycle: Work, Harness, Fleet, Context, Evidence, Policy/Eval, and
Feedback.
