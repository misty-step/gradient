---
acceptance:
    - Gradient should honor gradient.yaml harness.shared_skill_root; core-only tests should not hard-code the default shared skill root.
    - Reproduce or explain the reported actual behavior.
    - Add validation or eval evidence that covers the fix.
evidence_required:
    - feedback record
    - validation output
id: 030-gradient-workspace-regressions-assume-agent-instead-of-configured-shared-skill-root
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - .gradient/feedback/feedback-20260516t132604z-gradient-workspace-regressions-assume-agent-inst.json
status: done
title: Gradient workspace regressions assume default shared skill root instead of configured shared skill root
---

# Gradient workspace regressions assume default shared skill root instead of configured shared skill root

## Goal

Gradient should honor `gradient.yaml` `harness.shared_skill_root`; core-only
tests should not hard-code the default shared skill root.

## Non-Goals

- Do not store private transcripts, secrets, or raw telemetry in public-safe artifacts.

## Oracle

- Gradient should honor `gradient.yaml` `harness.shared_skill_root`; core-only
  tests should not hard-code the default shared skill root.
- Reproduce or explain the reported actual behavior.
- Add validation or eval evidence that covers the fix.

## Actual Behavior

After syncing Gradient into a dogfood workspace, `gradient eval` failed because
workspace regression tests called init from the target workspace and looked for
the default shared skill root instead of the workspace's configured
`harness.shared_skill_root`.

## Evidence

- a dogfood workspace eval failure: `FileNotFoundError` under the default shared
  skill root while the workspace declared a different `shared_skill_root`.

## Residual Risk

- Operator review is required to confirm the routed work item is scoped correctly.
