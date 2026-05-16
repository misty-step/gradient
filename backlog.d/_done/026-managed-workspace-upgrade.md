---
id: 026-managed-workspace-upgrade
title: Add managed upgrade path for initialized workspaces
status: done
lifecycle_stage: Intent
owner: gradient-core
acceptance:
- gradient upgrade --dry-run <repo> reports add, update, preserve, and conflict actions
  without mutating the repo.
- gradient upgrade --apply <repo> updates non-conflicting managed Gradient assets
  and writes .gradient/managed-manifest.json.
- gradient init writes the initial managed manifest for newly initialized repos.
- Upgrade preserves repo-local gradient.yaml values, harness topology, backlog items,
  private context config, and non-managed files.
- Upgrade refuses to overwrite locally modified managed files and reports conflicts
  clearly.
- A synthetic initialized repo can be upgraded and then pass gradient resolve, gradient
  validate, and gradient eval.
evidence_required:
- dry-run upgrade report
- apply upgrade report
- conflict fixture output
- post-upgrade validation output
- post-upgrade eval output
refs:
- docs/context-packets/026-managed-workspace-upgrade.md
- scripts/init-workspace.sh
- scripts/gradient.sh
- scripts/status.sh
---

# Add managed upgrade path for initialized workspaces

Initialized repositories need an explicit way to receive updates from Gradient
core after `gradient init` has already run. Re-running init preserves existing
files, which is safe for first install but insufficient for managed updates.

Build a dry-run-first `gradient upgrade` path with a manifest so managed
Gradient assets can update while repo-owned files and local edits are preserved.
