---
acceptance:
    - '`gradient eval` writes a durable report that includes every check it runs, not only named quality gates.'
    - Eval reports record each check's suite, id, module, runner, command or internal evaluator, status, duration, artifact path, and summary.
    - Eval artifacts include enough public-safe detail to understand what was asserted without opening the implementation script first.
    - '`gradient eval list` and a new report-inspection path make it easy to see what was evaluated and how Gradient scored.'
    - Docs explain which evals are Gradient-core evals, which are target-repo harness evals, and how profile-selected eval packs should evolve.'
    - At least one red/green regression fixture proves a known bad harness-tailoring behavior fails before it passes.
evidence_required:
    - go test ./cmd/gradient
    - ./scripts/gradient.sh eval --no-report
    - ./scripts/gradient.sh eval
    - ./scripts/gradient.sh eval list
    - ./scripts/gradient.sh validate
id: 048-make-evals-explainable-and-portable
labels:
    - evals
    - benchmarks
    - evidence
    - policy
    - harness
lifecycle_stage: Feedback
module: Policy
refs:
    - docs/architecture.md
    - docs/module-contracts.md
    - docs/decision-log.md
    - docs/evals.md
    - docs/evals-and-benchmarks.md
    - docs/feedback-loop.md
    - evals/gradient-quality-fixtures.json
    - schemas/eval-report.schema.json
    - cmd/gradient/main.go
status: done
title: Make Gradient evals explainable and portable
---

# Make Gradient Evals Explainable And Portable

## Goal

Make Gradient eval runs legible enough that an operator can answer: what ran,
what was asserted, what passed or failed, and whether the result applies to
Gradient core or to an initialized target repository.

The next useful outcome is not a bigger benchmark system. It is a trustworthy
eval report that exposes the full run at gear level and creates a clean seam
for later profile-selected target-repo harness eval packs.

## Lifecycle Stage Strengthened

Policy/Eval, with supporting Evidence and Harness impact.

The work strengthens the lifecycle at:

```text
Evidence -> Policy/Eval -> Feedback
```

It should make eval outputs suitable as durable evidence and make failed evals
routeable into feedback or backlog items.

## Public-Safe Boundary And Non-Goals

Keep reports and artifacts public-safe. Do not record private repo names,
customer identifiers, credentials, raw prompts from private deployments, or
unredacted traces.

Non-goals:

- Do not introduce Langfuse, Raindrop, Helicone, promptfoo, or another external
  runner yet.
- Do not build a full hosted benchmark service.
- Do not force Gradient-core evals into every initialized repository.
- Do not create LLM-graded evals until deterministic reporting and red/green
  fixtures are reliable.

## Authority Order

1. `docs/decision-log.md`
2. `docs/architecture.md`
3. `docs/module-contracts.md`
4. `docs/evals.md`
5. `docs/evals-and-benchmarks.md`
6. `schemas/eval-report.schema.json`
7. `evals/gradient-quality-fixtures.json`
8. `cmd/gradient/main.go`

Decisions and module contracts beat current implementation convenience.

## Current Gap

`gradient eval` now runs useful checks and writes durable reports, but the
report only captures named quality gates. Several structural checks and core
regression scripts appear only in stdout. Command artifacts are too terse, so a
reviewer must open shell scripts to understand what was asserted.

This makes the eval system hard to trust, hard to inspect, and hard to extend
to generated harnesses in other repositories.

## Alternatives

### Minimal Viable

Extend the current report writer so every eval check is represented as a
structured result. Preserve existing commands and fixture files. Add one
inspection command or subcommand for human-readable report review.

Failure mode: this can become a nicer transcript without proving eval quality.
Mitigation: include one known-bad red fixture or mutation-style regression.

### Ideal

Create a Policy-owned eval runner abstraction with typed check results,
artifact writers, profile-selected eval packs, target-repo harness eval packs,
external runner adapters, scoring, deltas, and trace references.

Failure mode: this is too much architecture before the first report is
credible. Mitigation: design the report shape so it can grow into this, but
only implement the deterministic local layer now.

### Rejected For Now

Adopt an external eval system immediately.

Failure mode: Gradient would outsource the runner before it has a stable eval
contract. External systems should become adapters after Gradient can explain
its own local eval run.

## Acceptance Criteria

- `gradient eval` writes a durable report that includes every check it runs.
- The report distinguishes `gradient-core` checks from `target-repo` checks.
- Each result records suite, id, module, lifecycle stage, runner, command or
  evaluator, status, duration, summary, artifact reference, and optional score.
- Artifacts include public-safe assertion detail, not just "passed".
- `gradient eval list` remains stable.
- A human can inspect the latest report without reading Go code.
- Documentation explains how future generated-harness eval packs should work:
  profile-selected, repo-grounded, and separate from Gradient-core evals.
- At least one red/green fixture proves a known bad harness-tailoring behavior
  would fail.

## Implementation Sequence

1. Introduce a single internal eval result type used by structural checks,
   quality fixtures, and core regression scripts.
2. Refactor `cmdEval` so every check appends a result instead of printing
   pass-only status as the source of truth.
3. Expand `schemas/eval-report.schema.json` to cover the full result shape.
4. Improve artifact writing for local-command checks so artifacts capture the
   command, assertion summary, stdout/stderr, and exit status.
5. Add a human-readable inspection path such as `gradient eval show <report>`
   or `gradient eval show latest`.
6. Add one red/green regression fixture around overfit repo tailoring.
7. Update `docs/evals-and-benchmarks.md` and `docs/evals.md` to clarify current
   scope and future target-repo harness eval packs.
8. Run the evidence commands and close the item only after the new report is
   itself inspectable.

## Risks And Rollback

Risk: the report schema churns before external consumers exist.
Rollback: keep schema changes additive and preserve `id`, `created_at`,
`runner`, and `results`.

Risk: artifacts accidentally capture private local paths or deployment details.
Rollback: sanitize artifact writers and keep synthetic fixtures for
repo-tailoring checks.

Risk: portable harness eval packs become overprescriptive.
Rollback: document them as profile-selected policy packs that must be grounded
in target repo evidence, never copied from Gradient-core assumptions.
