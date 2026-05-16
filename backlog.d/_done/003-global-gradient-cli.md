---
id: 003-global-gradient-cli
title: Install Gradient as a global CLI with user config
status: done
lifecycle_stage: Intent
owner: gradient-core
acceptance:
- bin/gradient dispatches to the repo implementation.
- scripts/install-global.sh installs gradient on PATH and creates ~/.gradient/config.yaml
  when absent.
- gradient config prints the user config.
- gradient init can seed another git repo.
evidence_required:
- scripts/gradient.sh install-global
- gradient config
- gradient validate
refs:
- gradient.yaml
- README.md
---

# Install Gradient as a global CLI with user config

Make Gradient usable from any repository through a global `gradient` command.
