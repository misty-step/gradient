---
acceptance:
    - Repo init no longer infers product gates from package manifests alone.
    - Repo init still extracts explicitly documented product gates from target guidance.
    - Repo init still discovers committed executable validation entrypoints.
    - Harness guidance requires source-backed tailoring and contrasting sparse/nonstandard fixtures for future repo-tailoring changes.
    - A regression fixture proves a sparse repo with `package.json` does not receive an invented `npm test` product gate.
    - A regression fixture proves a repo with a documented nonstandard gate receives that documented gate.
evidence_required:
    - scripts/test-tailoring-generality.sh
    - scripts/test-tailored-repo-init.sh
    - go test ./cmd/gradient
    - ./scripts/gradient.sh validate
id: 045-prevent-overfit-repo-tailoring
labels:
    - harness
    - init
    - regression
    - source-backed
lifecycle_stage: Feedback
module: Harness
refs:
    - cmd/gradient/init.go
    - docs/harness-engineering.md
    - .agents/skills/harness/SKILL.md
    - .agents/skills/harness/references/triad-loop.md
    - scripts/test-tailoring-generality.sh
status: done
title: Prevent overfit repo-tailoring doctrine
---

# Prevent Overfit Repo-Tailoring Doctrine

## Goal

Make the previous tailoring fix durable by preventing Gradient core from
encoding one real repository's stack, command names, or architectural doctrine
as universal harness behavior.

## Shape

`gradient init repo` should scan for source-backed facts and preserve unknowns.
It may report discovered manifests and language signals, but it must not infer
verification commands or workflow rules from those signals alone. Product gates
must come from target guidance, committed executable gate scripts, selected
profiles/policy packs, or operator input.

Future harness work should carry this rule in the native harness guidance, not
just in one implementation patch.
