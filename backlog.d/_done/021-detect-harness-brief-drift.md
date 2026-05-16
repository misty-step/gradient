---
id: 021-detect-harness-brief-drift
title: Detect drift between harness brief and active repo guidance
status: done
lifecycle_stage: Intent
owner: gradient-core
acceptance:
- Gradient validation or agent-readiness detects contradictions between .spellbook/repo-brief.md
  and active AGENTS/skill guidance.
- Drift findings name the conflicting files and exact invariant.
- The check covers tracker source of truth, base branch, package manager, and gate
  command.
- The check can be warning-level during init but blocking for capture/close when the
  conflict affects evidence.
- Add a fixture where repo-brief says GitHub Issues and AGENTS says backlog.d.
evidence_required:
- drift fixture
- validation or readiness output
- docs update explaining authority order
refs:
- .spellbook/repo-brief.md
- AGENTS.md
- gradient.yaml
- scripts/validate.sh
- .agents/skills/agent-readiness/SKILL.md
---

# Detect drift between harness brief and active repo guidance

## Dogfood Finding

In a dogfood workspace, the active `AGENTS.md` and tailored skills say the source of truth for work is `backlog.d`. The installed `.spellbook/repo-brief.md` still says:

```text
Source of truth for work tracking is GitHub Issues, not backlog.d.
```

That is not harmless documentation drift. It changes how an agent chooses work, records closure, and links evidence.

## Expected Behavior

Gradient should surface this as harness drift. At minimum, `gradient validate` or an agent-readiness command should warn:

```text
harness drift: .spellbook/repo-brief.md says tracker=GitHub Issues, AGENTS.md says tracker=backlog.d
```

If the conflict affects Work or Policy closure, capture/close should require operator acknowledgement or a resolved source of truth.

## Why It Matters

Gradient relies on Harness to define the allowed working environment. If two harness artifacts disagree on the tracker or gate, the rest of the lifecycle can produce well-formed but wrong evidence.
