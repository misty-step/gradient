---
id: 009-gradient-global-discovery
title: Make Gradient discoverable from every local agent harness
status: done
lifecycle_stage: Intent
owner: gradient-core
acceptance:
- gradient install-global writes a canonical machine brief under ~/.gradient.
- gradient install-global updates Claude, Codex, OpenCode, and Pi global harness guidance
  with a managed Gradient block.
- gradient status reports command, config, machine brief, workspace profile, and harness
  snippet state.
- gradient validate and gradient eval pass after installation.
evidence_required:
- gradient install-global
- gradient status --check
- validation output
- eval output
refs:
- docs/gradient-machine-brief.md
- scripts/install-global.sh
- scripts/status.sh
---

# Make Gradient discoverable from every local agent harness

Close the bootstrapping loop: once Gradient is globally installed, every local
agent harness should know that Gradient exists, where its machine-level brief
lives, and which commands to use in Gradient-managed repositories.
