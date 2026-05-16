---
id: 023-capture-repo-gate-evidence
title: Capture repository gate evidence separately from Gradient validation
status: done
lifecycle_stage: Evidence
owner: gradient-core
acceptance:
- Evidence capture records the target repo's configured product gate separately from
  Gradient structural validation.
- Policy output distinguishes "Gradient artifacts validate" from "the repository ship
  gate passed".
- Repo gate commands can be declared in gradient.yaml or discovered from active harness
  guidance.
- Capture records command, exit status, timestamp, stdout/stderr artifact path, and
  whether the command was skipped or unverified.
- Add a fixture for a repo whose real gate is pnpm lint/type-check/test/build.
evidence_required:
- capture transcript with both Gradient validation and repo gate evidence
- generated evidence packet showing separate verification entries
- policy output showing pass, fail, and unverified cases
- documentation update
refs:
- scripts/capture-evidence.sh
- scripts/validate.sh
- schemas/evidence-packet.schema.json
- schemas/policy-outcome.schema.json
- gradient.yaml
---

# Capture repository gate evidence separately from Gradient validation

## Goal

Gradient should stop treating `./scripts/validate.sh` as if it proves the target product is correct. In a dogfood workspace, Gradient validation proves that Gradient artifacts are well formed. The real a dogfood workspace gate is:

```sh
pnpm lint && pnpm type-check && pnpm --filter web test && pnpm --filter extension build
```

Those are different claims. Evidence and Policy should keep them separate.

## Non-Goals

- Do not hard-code a dogfood workspace's gate into Gradient core.
- Do not run expensive commands implicitly without a profile or operator-controlled policy.
- Do not weaken a repo's existing gates to make capture pass.
- Do not claim DB-backed coverage when the configured command did not exercise a DB path.

## Oracle

- A target repo can declare its ship gate in `gradient.yaml` or a profile-selected adapter.
- `gradient capture backlog.d/<item>.md` writes one artifact for Gradient validation and one artifact per repo gate command.
- The evidence packet contains separate verification entries, for example `gradient-validate: pass` and `repo-gate: unverified|pass|fail`.
- Policy verdict is `needs_review` when Gradient validation passes but the repo gate is unverified for a work item that requires it.
- Documentation tells operators how to mark a gate explicitly unverified with a reason.

## Likely Files

- `gradient.yaml`
- `schemas/gradient.schema.json`
- `schemas/evidence-packet.schema.json`
- `schemas/policy-outcome.schema.json`
- `scripts/capture-evidence.sh`
- `scripts/report.sh`
- `docs/module-contracts.md`
- `docs/onboarding-playbook.md`

## Evidence

Use a synthetic fixture repo with a harmless gate command before trying this in a real app. Then dogfood in a dogfood workspace with the real pnpm gate or an explicit unverified note if runtime dependencies are not available.

## Residual Risk

Automatically running a full product gate can be slow or side-effectful. The first version should support recording declared commands and explicit operator choice, then later add profile policy for when capture may run them automatically.
