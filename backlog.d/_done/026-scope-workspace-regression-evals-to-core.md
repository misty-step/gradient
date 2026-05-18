---
acceptance:
    - gradient eval passes in an initialized target workspace that uses a non-default shared skill root.
    - Core-only workspace adoption and upgrade regression tests run from the Gradient core checkout or an explicit source root, not from arbitrary target repos.
    - Target workspaces still run public-safe, evidence completeness, context provenance, trace, and policy evals.
    - The eval runner prints which suites were run and which core-only suites were skipped with a reason.
    - Add a regression fixture for a target repo whose `shared_skill_root` differs from Gradient core's default.
evidence_required:
    - failing a dogfood workspace eval reproduction
    - fixed eval output in Gradient core
    - fixed eval output in a target workspace
    - validation output
id: 026-scope-workspace-regression-evals-to-core
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - scripts/eval-gradient.sh
    - scripts/test-evidence-truth.sh
    - scripts/test-workspace-adoption.sh
    - scripts/test-workspace-upgrade.sh
    - gradient.yaml
status: done
title: Scope workspace regression evals to Gradient core
---

# Scope workspace regression evals to Gradient core

## Dogfood Finding

After syncing the upgraded Gradient runtime into a dogfood workspace, `gradient validate` passed, but `gradient eval` failed. The eval runner invoked workspace regression tests from the target repo, and those tests called:

```sh
"$ROOT/scripts/gradient.sh" init "$TMP_ROOT/target"
```

In a dogfood workspace, `ROOT` is the initialized target workspace, not Gradient
core. The workspace can use its own configured `shared_skill_root`, while the
core init regression assumed a Gradient core source tree. The result was:

```text
FileNotFoundError: ... <dogfood-workspace>/<default-shared-skill-root>/research
FAIL evidence truth regression failed
```

## Expected Behavior

Target workspaces should be able to run `gradient eval` without pretending to be Gradient core. Core implementation regression tests should either:

- run only when the current workspace is Gradient core;
- use a configured Gradient core source root; or
- be split under a separate `gradient eval --core-regressions` mode.

The normal target-workspace eval should still check the target workspace's public-safe boundary, evidence completeness, context provenance, trace references, and policy verdicts.

## Non-Goals

- Do not remove the core regression tests.
- Do not require every initialized workspace to carry Gradient core's `.agents` source tree.
- Do not hide failures in target-workspace evidence or policy checks.

## Oracle

- `gradient eval` in Gradient core runs the full suite, including workspace adoption and upgrade regressions.
- `gradient eval` in a dogfood workspace runs target-safe evals and reports that core-only workspace regressions were skipped or run against the configured core source.
- `GRADIENT_SKIP_WORKSPACE_REGRESSIONS=1` is no longer required for ordinary target workspace evals.

## Likely Files

- `scripts/eval-gradient.sh`
- `scripts/test-evidence-truth.sh`
- `scripts/test-workspace-adoption.sh`
- `scripts/test-workspace-upgrade.sh`
- `scripts/status.sh`
- `docs/evals.md`

## Residual Risk

Skipping core regressions in target repos is correct, but the skip must be explicit in output so operators do not mistake target eval coverage for full Gradient implementation coverage.
