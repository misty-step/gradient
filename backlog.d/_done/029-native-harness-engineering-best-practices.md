---
id: 029-native-harness-engineering-best-practices
title: Map harness engineering best practices into the native default HARNESS
status: done
lifecycle_stage: Intent
owner: gradient-core
acceptance:
- Document current public harness engineering best practices with official source
  links.
- Map persistent guidance, SDLC workflow skills, and subagent definitions to Gradient
  HARNESS artifacts.
- Give Gradient a native default harness manifest that does not depend on Spellbook.
- Add native shared agent definitions under .agents/agents.
- Validate that resolved skills, resolved agents, skill bridges, and agent bridges
  exist.
- Preserve initialized workspace upgrade behavior for the native default harness.
evidence_required:
- research summary
- harness manifest
- native agent files
- validation output
- eval output
refs:
- docs/harness-engineering.md
- harness/default/manifest.json
- .agents/agents
- scripts/eval-gradient.sh
- scripts/validate.sh
---

# Map harness engineering best practices into the native default HARNESS

Make the Gradient default HARNESS resilient enough that removing Spellbook does
not remove the operating instructions, skills, agents, or validation contract.
