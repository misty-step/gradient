---
id: 013-local-work-command
title: Add a local backlog.d work control command
status: done
lifecycle_stage: Work Graph
owner: gradient-core
acceptance:
- Add a Gradient CLI command for listing active and archived backlog.d work.
- Add commands to show, claim, and transition local work items without hand-editing
  frontmatter.
- Preserve existing work-item schema validation and closure gates.
- Update CLI help so agents can discover the Work surface.
evidence_required:
- work command output
- validation output
- eval output
refs:
- scripts/gradient.sh
- scripts/work.sh
- schemas/work-item.schema.json
---

# Add a local backlog.d work control command

Gradient needs a usable local Work surface before it can be a personal control
plane. The first slice should keep `backlog.d` as the source of truth while
adding CLI primitives that agents and operators can call consistently.

The command should not replace closure policy. Closing work still goes through
the existing evidence and policy gate.
