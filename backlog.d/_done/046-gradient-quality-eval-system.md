---
acceptance:
    - Gradient has a documented first-pass eval and benchmark architecture for its own quality gates.
    - '`gradient eval` runs reusable quality fixtures for harness tailoring, readiness calibration, and the evidence/policy loop.'
    - '`gradient eval --report <path>` emits a public-safe report without making default eval runs dirty the worktree.'
    - The quality fixture format is module-aware and can evolve into Policy-owned trace-backed or external-runner benchmarks.
    - The existing anti-overfit repo-init regression is represented as a reusable quality gate, not only as an ad hoc script.
evidence_required:
    - go test ./cmd/gradient
    - ./scripts/gradient.sh eval
    - ./scripts/gradient.sh eval --report /tmp/gradient-eval-report.json
    - ./scripts/gradient.sh validate
id: 046-gradient-quality-eval-system
labels:
    - evals
    - benchmarks
    - policy
    - harness
lifecycle_stage: Feedback
module: Policy
refs:
    - evals/gradient-quality-fixtures.json
    - docs/evals-and-benchmarks.md
    - docs/policy-evidence-reference.md
    - schemas/eval-report.schema.json
    - cmd/gradient/main.go
status: done
title: Add reusable Gradient quality eval system
---

# Add Reusable Gradient Quality Eval System

## Goal

Give Gradient a first reusable QA/eval/benchmark surface for itself. Start with
deterministic local fixtures and make the shape explicitly Policy-owned so it
can grow into trace-backed, dataset-backed, and external-runner benchmarks.

## Shape

Add a small quality fixture file under `evals/` with named suites, modules,
rationales, runners, commands, and summaries. Wire it into `gradient eval`.
Document how this differs from raw tests and how it maps into Policy outcomes,
evidence packets, traces, and future external runners.
