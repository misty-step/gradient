---
acceptance:
    - Harness contracts explicitly decide whether agents/subagents are first-class resolved primitives or skill-internal execution strategy.
    - AGENTS.md is reduced to durable repo truth, authority order, invariants, and gate commands.
    - Skill and agent inventories move out of always-loaded guidance into manifest-backed docs or generated harness inventory.
    - The default harness defines when to use fixed named agents, ad hoc subagents, skills, hooks, MCPs, and persistent guidance.
    - Harness docs explain which public-safe constraints are Gradient-repo-specific and which are profile/policy concerns for consumer repositories.
evidence_required:
    - docs diff
    - schema or manifest diff if agents remain first-class
    - harness inventory validation output
    - reviewer note on fixed agents versus skill-owned reviewer recipes
id: 035-tighten-harness-contract-and-agents-guidance
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - AGENTS.md
    - docs/harness-engineering.md
    - docs/module-contracts.md
    - harness/default/manifest.json
    - schemas/harness-resolution.schema.json
status: done
title: Tighten HARNESS contract and repo guidance boundaries
---

# Tighten HARNESS contract and repo guidance boundaries

## Goal

Make Gradient's HARNESS feel like a deep module instead of a directory
convention. Agents using a Gradient-managed repo should see a compact durable
contract first, then load procedures and reviewers only when relevant.

## Problem

The current repo guidance is useful, but it mixes always-on instructions with
skill inventory, agent inventory, command explanations, public-safe repo policy,
and implementation layout. That makes the default harness heavier than it needs
to be and blurs whether fixed agents are a contract or a convenience.

The harness contract also resolves agents in `harness/default/manifest.json`,
but `docs/module-contracts.md` does not model them in the minimum Harness
contract. That is a real abstraction leak.

## Shape

1. Define a crisp placement rule:
   - persistent guidance: facts every session needs;
   - skills: repeatable workflows and references;
   - subagents: isolated read-heavy or critique-heavy work;
   - hooks: non-negotiable mechanical guardrails;
   - MCPs/connectors: external system access.
2. Decide whether Gradient agents are stable Harness primitives. If yes, add
   `AgentRef` to the contract and schema. If no, move philosophy-review roles
   into skill-owned reviewer recipes and keep only pipeline roles where needed.
3. Shrink `AGENTS.md` and make generated consumer guidance avoid
   Gradient-core-specific public-safe language unless selected by policy pack.
4. Add or extend validation so the manifest, `.agents/skills`, projections, and
   local-only exclusions agree.

## Research Notes

Current Claude Code docs recommend persistent project context for always-on
rules, skills for reusable workflows/reference material, subagents for isolated
context-heavy work, and hooks for hard automation. OpenAI's Codex materials
also point toward skill evals and trace-backed improvement loops as the way to
iterate harnesses rather than relying on vibes.

## Non-Goals

- Do not remove the five-module architecture.
- Do not delete useful skills simply because they are not in the default normal
  loop.
- Do not make consumer repositories inherit Gradient's public-repo constraints
  unless a profile or policy pack selects them.

