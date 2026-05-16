---
id: 022-validate-repo-truth-claims
title: Validate repo truth claims across harness artifacts
status: done
lifecycle_stage: Policy/Eval
owner: gradient-core
acceptance:
- Add a validation pass that extracts and compares load-bearing repo claims across
  gradient.yaml, AGENTS.md, repo briefs, and skills.
- The pass covers at least work tracker, base branch, package manager, gate command,
  closure rule, and public/private evidence boundary.
- Conflicts produce actionable diagnostics naming the conflicting files and values.
- Validation distinguishes blocking conflicts from warning-level stale notes.
- Add fixtures for matching claims, tracker drift, gate drift, and base-branch drift.
evidence_required:
- truth-claim fixture set
- validation output for pass and fail cases
- docs update explaining authority order and conflict severity
refs:
- scripts/validate.sh
- gradient.yaml
- AGENTS.md
- .spellbook/repo-brief.md
- .agents/skills/agent-readiness/SKILL.md
---

# Validate repo truth claims across harness artifacts

## Goal

Gradient should validate the truth claims that make a repo runnable, not only the shape of Gradient JSON. The dogfood setup showed a serious example: active a dogfood workspace guidance said work lives in `backlog.d`, while an installed Spellbook repo brief said GitHub Issues were the source of truth. Both files looked valid. Together they were contradictory.

Gradient should surface these contradictions before an agent starts work or captures evidence.

## Non-Goals

- Do not build a general natural-language theorem prover.
- Do not require every README sentence to be machine-parseable.
- Do not block on low-impact wording differences.
- Do not replace human review for ambiguous instructions.

## Oracle

- `gradient validate` or `gradient agent-readiness` reports no conflicts for a fixture where `gradient.yaml`, `AGENTS.md`, repo brief, and skills agree.
- A fixture where `AGENTS.md` says `backlog.d` and `.spellbook/repo-brief.md` says GitHub Issues produces a named tracker conflict.
- A fixture where a skill says `npm test` but AGENTS says `pnpm lint && pnpm type-check` produces a named gate conflict.
- A fixture where `gradient.yaml.work.source` disagrees with AGENTS produces a blocking Work conflict.
- Diagnostics include the file path, extracted value, conflicting value, and suggested authority order.

## Likely Files

- `scripts/validate.sh`
- `scripts/status.sh`
- `schemas/gradient.schema.json`
- `docs/module-contracts.md`
- `docs/onboarding-playbook.md`
- `.agents/skills/agent-readiness/SKILL.md`
- `evals/gradient-contracts.md`

## Evidence

Required proof is a fixture-driven validation transcript showing pass and fail cases. For each failure, include the exact diagnostic text so reviewers can judge whether an operator would know what to fix.

## Residual Risk

Claim extraction will start heuristic. That is acceptable if Gradient focuses on a small set of high-value invariants and makes false positives warning-level until fixtures stabilize.
