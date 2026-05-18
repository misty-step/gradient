---
acceptance:
    - '`gradient eval` writes a durable public-safe report when run in the Gradient core checkout.'
    - '`gradient eval --no-report` preserves a side-effect-free mode.'
    - '`gradient eval list` shows durable eval reports.'
    - Validation recognizes committed eval report artifacts.
    - Docs explain where eval run reports live.
evidence_required:
    - go test ./cmd/gradient
    - ./scripts/gradient.sh eval --no-report
    - ./scripts/gradient.sh eval
    - ./scripts/gradient.sh eval list
    - ./scripts/gradient.sh validate
id: 047-make-eval-runs-durable
labels:
    - evals
    - evidence
    - policy
lifecycle_stage: Feedback
module: Policy
status: done
title: Make Gradient eval runs durable by default
---

# Make Gradient Eval Runs Durable By Default

## Goal

Make Gradient's own eval runs inspectable after the terminal output scrolls
away. Reports should be durable Policy artifacts by default in the Gradient core
checkout, with an explicit no-report mode for fast clean runs.
