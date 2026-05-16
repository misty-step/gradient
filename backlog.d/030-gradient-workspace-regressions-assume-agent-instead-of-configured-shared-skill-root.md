---
id: 030-gradient-workspace-regressions-assume-agent-instead-of-configured-shared-skill-root
title: Gradient workspace regressions assume .agent instead of configured shared skill
  root
status: ready
lifecycle_stage: Intent
owner: gradient-core
acceptance:
- Gradient should honor gradient.yaml harness.shared_skill_root; a dogfood workspace uses .agents/skills,
  and core-only tests should not hard-code .agent/skills.
- Reproduce or explain the reported actual behavior.
- Add validation or eval evidence that covers the fix.
evidence_required:
- feedback record
- validation output
refs:
- .gradient/feedback/feedback-20260516t132604z-gradient-workspace-regressions-assume-agent-inst.json
---

# Gradient workspace regressions assume .agent instead of configured shared skill root

## Goal

Gradient should honor gradient.yaml harness.shared_skill_root; a dogfood workspace uses .agents/skills, and core-only tests should not hard-code .agent/skills.

## Non-Goals

- Do not store private transcripts, secrets, or raw telemetry in public-safe artifacts.

## Oracle

- Gradient should honor gradient.yaml harness.shared_skill_root; a dogfood workspace uses .agents/skills, and core-only tests should not hard-code .agent/skills.
- Reproduce or explain the reported actual behavior.
- Add validation or eval evidence that covers the fix.

## Actual Behavior

After syncing Gradient into a dogfood workspace, gradient eval failed because workspace regression tests called init from the target workspace and looked for .agent/skills/research even though a dogfood workspace's configured shared skill root is .agents/skills.

## Evidence

- a dogfood workspace eval failure: FileNotFoundError for <dogfood-workspace>/.agent/skills/research; gradient.yaml in a dogfood workspace declares shared_skill_root: .agents/skills.

## Residual Risk

- Operator review is required to confirm the routed work item is scoped correctly.
