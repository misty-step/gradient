---
acceptance:
    - Gradient global initialization writes a general-purpose machine AGENTS.md brief, not a Gradient-product-specific brief.
    - The brief still makes Gradient discoverable and points agents to the Gradient skill or local `gradient` command when installed.
    - The brief emphasizes Ousterhout strategic design, pragmatic programming, maintainability, extensibility, public-safe discipline, and well-designed tests that avoid internal mocks.
    - Re-running Gradient global initialization on this system refreshes the generated AGENTS.md without damaging unrelated user content.
    - Critic subagents review the generated AGENTS.md and any blockers are fixed before closure.
dependencies:
    - 041-simplify-harness-primitive-inventory
evidence_required:
    - gradient work show 042-generalize-global-agents-brief
    - generated ~/.gradient/AGENTS.md review transcript or captured artifact
    - gradient install-global or equivalent global initialization rerun output
    - critic subagent review notes
    - gradient validate
id: 042-generalize-global-agents-brief
labels:
    - global-install
    - harness
    - onboarding
lifecycle_stage: Feedback
module: Harness
refs:
    - docs/gradient-machine-brief.md
    - cmd/gradient/main.go
    - .agents/skills/gradient/SKILL.md
status: done
title: Generalize the system-wide AGENTS brief
---

# Generalize the system-wide AGENTS brief

## Goal

Make the machine-level AGENTS brief world-class general guidance for coding
agents on this machine. It should mention Gradient as the local control surface
when available, but it should not read like a Gradient repository product brief.

## Shape

The generated global brief should:

- start from durable engineering principles rather than Gradient-specific module
  architecture;
- tell agents to check for Gradient availability and use the Gradient skill or
  CLI for repository initialization, validation, work capture, and harness
  refresh;
- encode strong defaults for Ousterhout-style deep modules, pragmatic
  programming, maintainable/extensible design, clear boundaries, and small
  verified changes;
- call out test design quality, including not mocking internals when an
  integration or public interface can be tested;
- preserve the managed-snippet model so global install can refresh Gradient
  guidance without trampling unrelated user-authored harness text.

## Verification

Re-run the global initialization on this system. Inspect the generated
`~/.gradient/AGENTS.md`, then use critic subagents to attack its clarity,
generality, durability, and usefulness for Codex, Claude Code, OpenCode, Pi, and
other coding agents. Iterate until no blocker remains.
