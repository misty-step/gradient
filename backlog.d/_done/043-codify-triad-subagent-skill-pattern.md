---
acceptance:
    - Harness engineering docs describe the planner/executor/critic triad as the default pattern for substantial skill-driven work.
    - Gradient skill templates explain when to invoke planner, executor, and critic subagents, how to loop on critique, and when the pattern is too heavy.
    - Repo-specific initialized skills can opt into the triad pattern without hardcoding one agent runtime or provider.
    - The pattern preserves the operator as final decision-maker and requires executable evidence before closure.
    - At least one Gradient-managed repo skill or fixture demonstrates the triad loop in a public-safe way.
dependencies:
    - 041-simplify-harness-primitive-inventory
evidence_required:
    - docs diff
    - skill template diff
    - public-safe fixture or example
    - gradient validate
id: 043-codify-triad-subagent-skill-pattern
labels:
    - harness
    - skills
    - agents
    - quality
lifecycle_stage: Feedback
module: Harness
refs:
    - docs/harness-engineering.md
    - harness/default/manifest.json
    - .agents/skills/
status: done
title: Codify triad sub-agent loops as a harness skill pattern
---

# Codify triad sub-agent loops as a harness skill pattern

## Goal

Make the planner/executor/critic triad a first-class harness engineering best
practice for substantial agent workflows.

For nontrivial shaping, implementation, research, QA, and repo-specific skill
work, Gradient should bias toward a small loop:

1. planner clarifies the objective, constraints, plan, and acceptance evidence;
2. executor performs the concrete work or proposes exact patches;
3. critic attacks the result against correctness, scope, simplicity, evidence,
   and operator intent;
4. the loop repeats until the operator or lead agent has a high-quality result.

## Problem

Skills often encode what to do, but not enough about how to create quality under
uncertainty. A single agent can converge too early, overfit its own plan, or
miss failure modes. A triad gives Gradient-initialized repositories a durable,
provider-neutral way to get plan quality, execution momentum, and skeptical
review without turning every task into a heavyweight fleet.

## Shape

- Add the triad pattern to Harness docs as a recommended default for substantial
  work and a non-goal for tiny one-command tasks.
- Update skill-creation or skill-template guidance so new skills can state
  whether they use the triad, which roles they need, and what evidence ends the
  loop.
- Keep role names semantic rather than provider-specific: planner, executor,
  critic.
- Require the lead agent/operator to integrate and decide; subagents advise and
  execute within scoped ownership.
- Include a public-safe example showing a repo skill using the loop to shape a
  ticket, implement it, and critique the result before closure.

## Non-Goals

- Do not require multiple agents for trivial tasks.
- Do not assume a specific runtime such as Codex, Claude Code, or a hosted
  orchestrator.
- Do not let the triad replace executable tests, policy evidence, or human
  operator judgment.
- Do not create autonomous background fleets as part of this item.
