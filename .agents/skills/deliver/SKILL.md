---
name: deliver
description: |
  Take one shaped Gradient docs/schema/profile task to merge-ready. Composes
  /shape, /implement, /code-review, /ci, /qa, /demo, and /refactor as needed.
  Stops before merge. Trigger: /deliver.
argument-hint: "[task|context-packet]"
---

# /deliver

Deliver one coherent public-safe change. In this repo, merge-ready means the
change strengthens a named lifecycle stage, respects module boundaries, and has
evidence for the current manual gate.

## Procedure

1. Confirm the shaped goal and non-goals.
2. Make the smallest docs/schema/profile/harness change that satisfies it.
3. Run `/code-review` against public-safe, lifecycle, and profile semantics.
4. Run `/ci` for the current gate.
5. Run `/qa` for changed artifact inspection.
6. Use `/demo` when a reviewer needs a transcript, fixture, or walkthrough.
7. Run `/refactor` only to simplify the changed surface; do not broaden scope.

## Gate

The load-bearing ship gate is `./scripts/validate.sh`, plus reviewer
judgment for lifecycle semantics in `docs/architecture.md` and
`docs/module-contracts.md` when docs change.

## Receipt

Report changed files, lifecycle stage strengthened, evidence gathered, and
remaining unverified paths.
