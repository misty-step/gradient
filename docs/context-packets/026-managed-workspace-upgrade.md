# Context Packet: Managed Workspace Upgrade

## Goal

Give initialized repositories, such as a dogfood workspace, a safe way to receive updates
from the Gradient core checkout after `gradient init` has already run.

The user outcome is: an operator can run one command from either Gradient core
or the target repository, see what managed Gradient files would change, apply
the update without clobbering repo-local decisions, then validate the upgraded
workspace.

## Lifecycle Stage Strengthened

- **Intent:** installed workspaces can discover their current Gradient core and
  update path.
- **Harness:** skills, bridge scripts, schemas, and evals stay aligned with the
  active Gradient control plane.
- **Policy/Eval:** upgrade produces an evidence-grade report and refuses unsafe
  overwrites.
- **Feedback:** upgrade conflicts become structured follow-up work instead of
  silent drift.

## Non-Goals And Public-Safe Boundary

- Do not build package distribution, Homebrew, npm, or remote auto-update.
- Do not silently overwrite repo-owned files.
- Do not sync private source adapters, secrets, telemetry, traces, or
  deployment-local config.
- Do not use a dogfood workspace-specific paths or assumptions in core logic.
- Do not make `init` double as `upgrade`; init may call shared discovery code,
  but upgrade needs its own explicit product surface.

## Authority Order

1. `docs/decision-log.md`: integrator first; profiles/adapters, not forks;
   public-safe core.
2. `docs/architecture.md`: stable lifecycle and module semantics.
3. `docs/module-contracts.md`: Harness owns runtime/skill contracts; Policy owns
   evidence and gates.
4. `scripts/init-workspace.sh`: current adoption behavior and managed-file
   source set.
5. `scripts/status.sh`: current global/workspace discovery surface.
6. `schemas/*`, `scripts/*`, `evals/*`, `standards/*`, selected harness skills:
   managed payload candidates.

## Repo Anchors

- `scripts/gradient.sh`
- `scripts/init-workspace.sh`
- `scripts/status.sh`
- `scripts/resolve-harness.sh`
- `scripts/validate.sh`
- `scripts/eval-gradient.sh`
- `gradient.yaml`
- `.gradient/harness/resolution.json`
- `go.mod`
- `schemas/`
- `scripts/`
- `evals/`
- `standards/`
- `.agents/skills/`

## Alternatives

### Minimal viable: `gradient upgrade [--dry-run] [--apply] <repo>`

Add a command that computes a managed-file plan from Gradient core to the target
repo. Dry-run is default. Apply copies only files classified as managed,
preserves target-owned files, and reports conflicts when a managed file changed
locally since install.

Failure mode: without a manifest, the command may guess wrong about ownership.

Mitigation: create an explicit `.gradient/managed-manifest.json` during init and
refresh it during upgrade.

### Ideal: content-addressed managed artifact store

Track every installed artifact with source path, target path, SHA-256 at
install, current source SHA, current target SHA, owner class, and upgrade policy.
Upgrade becomes a three-way decision: unchanged target can update; modified
target conflicts; repo-owned files are ignored.

Failure mode: more machinery than needed for first dogfood.

Mitigation: implement the manifest now with only the owner classes needed by
current files; defer signed releases and remote versions.

### Rejected: tell operators to `rsync scripts/ schemas/ evals/`

This is fast but unsafe. It does not explain ownership, does not preserve local
edits, does not update harness skills consistently, and does not produce
evidence.

Conclusion: reject as product behavior. Keep it only as an emergency manual
workaround.

## Acceptance Criteria

- `gradient upgrade --dry-run <repo>` reports managed files to add, update,
  preserve, and conflict without mutating the target repo.
- `gradient upgrade --apply <repo>` applies non-conflicting managed updates and
  writes `.gradient/managed-manifest.json`.
- Init writes the initial managed manifest for newly initialized repos.
- Upgrade preserves repo-local `gradient.yaml` values, existing harness topology,
  local backlog items, private context config, and existing non-managed files.
- Upgrade copies current managed assets needed by the CLI: scripts, script libs,
  schemas, profiles, standards, evals, Go module files, and Gradient-managed
  harness skills.
- Upgrade detects target-local edits to previously managed files and refuses to
  overwrite them unless an explicit future force flag is added.
- The upgrade report includes source Gradient core path, target repo path,
  counts by action, and conflict details.
- `gradient validate` and `gradient eval` pass in a synthetic initialized repo
  after applying an upgrade.

## Evidence

Required evidence should include:

- fixture repo initialized with an older managed manifest;
- dry-run report showing pending updates;
- apply report showing copied files and preserved repo-owned files;
- conflict fixture where a managed target file was edited locally;
- post-upgrade `gradient resolve`, `gradient validate`, and `gradient eval`
  output from the target repo;
- evidence packet and policy verdict for this work item.

## Implementation Sequence

1. Define a managed manifest shape under `.gradient/managed-manifest.json`.
2. Extract the managed payload list from `init-workspace.sh` into one shared
   source of truth or a helper used by both init and upgrade.
3. Teach init to write the manifest with hashes for copied managed files.
4. Add `scripts/upgrade-workspace.sh` and wire `gradient upgrade`.
5. Implement dry-run planning first: add/update/preserve/conflict.
6. Implement apply for add/update only when target hash matches the prior
   manifest hash or the file is absent.
7. Add a synthetic regression script that initializes a repo, mutates a managed
   file, verifies conflict behavior, resets, applies upgrade, and validates.
8. Document the operator path in README and onboarding text.
9. Capture and close the backlog item after validation and eval pass.

## Risks And Rollback

- Risk: manifest ownership is wrong and blocks legitimate local edits. Rollback
  by marking disputed paths as repo-owned in the manifest and requiring manual
  adoption before managing them again.
- Risk: upgrade duplicates init topology logic. Rollback by factoring shared
  adoption helpers once both commands exist and tests prove behavior.
- Risk: copied harness skills overwrite repo-tailored skill changes. Rollback by
  treating skill directories as managed only when their prior manifest hash
  matches; otherwise report conflict.
- Risk: dry-run report is too noisy. Rollback by grouping paths by action and
  showing conflict details first.
