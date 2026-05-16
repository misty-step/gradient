---
id: 016-tailor-init-to-existing-harness-topology
title: Tailor gradient init to existing harness topology
status: done
lifecycle_stage: Intent
owner: gradient-core
acceptance:
- gradient init detects an existing shared skill root such as .agents/skills before
  creating .agents/skills.
- gradient.yaml uses the detected shared_skill_root and bridge directories.
- Init adds only missing Gradient-required skills instead of copying a parallel full
  harness tree.
- Existing Claude, Codex, and Pi skill bridges are preserved and extended without
  breaking symlinks.
- Validation passes after init in a repo that already has repo-local harness skills.
evidence_required:
- fixture repo with existing .agents/skills and bridge symlinks
- init output showing detected topology
- generated gradient.yaml
- validation output
refs:
- scripts/init-workspace.sh
- scripts/resolve-harness.sh
- gradient.yaml
- AGENTS.md
---

# Tailor gradient init to existing harness topology

## Dogfood Finding

a dogfood workspace already had a tailored cross-harness layout:

```text
.agents/skills/<skill>/SKILL.md
.claude/skills/<skill> -> ../../.agents/skills/<skill>
.codex/skills/<skill> -> ../../.agents/skills/<skill>
.pi/skills/<skill> -> ../../.agents/skills/<skill>
```

The Gradient template uses `.agents/skills` as its shared root. A literal copy of the template would have introduced a second, competing skill tree into a repo that already had one. That would make the harness harder to reason about and would violate the cross-harness-first principle the target repo already follows.

I manually adapted `gradient.yaml` to:

```yaml
harness:
  shared_skill_root: .agents/skills
  bridges:
    - .claude/skills
    - .codex/skills
    - .pi/skills
```

I then copied only the missing Gradient-specific skills (`agent-readiness`, `gradient-contracts`, `harness`, `zero-tech-debt`) into `.agents/skills` and added matching bridge symlinks.

## Expected Behavior

`gradient init` should inspect the target repo before copying harness assets. If it finds an existing shared skill root and bridge symlinks, it should extend that topology instead of imposing Gradient's own repo topology.

The command should print what it detected:

```text
detected shared skill root: .agents/skills
detected bridges: .claude/skills, .codex/skills, .pi/skills
add missing skill: .agents/skills/gradient-contracts
add bridge: .codex/skills/gradient-contracts -> ../../.agents/skills/gradient-contracts
```

## Suggested Detection Heuristic

1. Prefer a repo-local `gradient.yaml` if it already exists.
2. Else inspect common shared skill roots in this order:
   - `.agents/skills`
   - a configured alternate shared skill root
   - `.claude/skills` when it contains real directories rather than only symlinks
3. Detect bridges by checking `.claude/skills`, `.codex/skills`, and `.pi/skills` for symlinks pointing at the shared root.
4. Preserve any existing bridge directories and add missing Gradient skill links only.

## Why It Matters

Gradient is supposed to be a control surface over existing governed agent work, not a separate harness that duplicates it. The current template-first init makes a clean demo easy but creates avoidable topology debt in real repositories that already have skills.
