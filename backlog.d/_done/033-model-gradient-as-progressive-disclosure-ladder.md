---
acceptance:
    - Gradient docs define adoption levels from harness-only through full control plane.
    - '`gradient init repo` defaults to the simplest useful level.'
    - Users can explicitly enable Work, Fleet, Context, Policy, and Evidence sophistication as appetite increases.
    - Profiles describe what each level commits to the repo and what remains local or optional.
    - The README and onboarding playbook explain when Gradient is worth more than a simple Codex + AGENTS.md harness.
evidence_required:
    - docs diff
    - profile/schema diff if needed
    - validation output
id: 033-model-gradient-as-progressive-disclosure-ladder
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - README.md
    - docs/onboarding-playbook.md
    - docs/architecture.md
    - docs/module-contracts.md
    - profiles/solo-frontier.yaml
    - profiles/org-engineering.yaml
    - profiles/enterprise.yaml
status: done
title: Model Gradient as a progressive disclosure ladder
---

# Model Gradient as a progressive disclosure ladder

## Goal

Make KISS a first-class product principle. Gradient should start as the
simplest useful harness and let users ratchet up sophistication only when the
benefit justifies the operational overhead.

## Problem

Gradient's architecture names Harness, Work, Fleet, Context, Policy, Evidence,
and Feedback from the beginning. That is useful for long-term standardization,
but risky for adoption: many individuals and teams may be better served at
first by Codex plus a good `AGENTS.md`, `.agents/skills`, and a few workflow
defaults.

## Proposed Ladder

Level 0: no Gradient. Use Codex/Claude with existing repo docs.

Level 1: Harness Kit. Commit `AGENTS.md`, `.agents/skills`, optional agents,
and harness bridges.

Level 2: Work Lite. Add `backlog.d` and simple acceptance criteria.

Level 3: Evidence Lite. Add capture, validation transcripts, and close rules.

Level 4: Policy/Eval. Add readiness, eval gates, evidence sufficiency checks,
and feedback routing.

Level 5: Context/Fleet. Add richer context sources, trace references, and
managed local or hosted fleet runs.

Level 6: Org Control Plane. Add profile repositories, standards manifests,
policy packs, adapters, dashboards, and rollout governance.

## Non-Goals

- Do not force every initialized repo into all modules.
- Do not hide future module boundaries; expose them only as the user needs them.
- Do not make a static harness worse in service of a grander platform story.

## Alternatives

Harness-only product: ship Gradient as a strong Codex/Claude harness generator.
This wins simplicity but loses durable Work/Evidence/Policy standardization.

Full control plane from day one: ship all modules as the default. This improves
org consistency but makes solo and early-team adoption heavier than needed.

Progressive ladder: default to harness-only and make each added module an
explicit upgrade. This best matches the name Gradient and lets complexity earn
its place.

## Risks

- Too many levels can become its own complexity.
- Users may not understand when to advance.
- Profiles can drift if the ladder is not enforced by schema and docs.

## Implementation Notes

Prefer command surfaces like:

```sh
gradient init system
gradient init repo --level harness
gradient enable work
gradient enable evidence
gradient readiness
```

The exact command names can change, but the product invariant should not:
Gradient starts simple and increases sophistication deliberately.
