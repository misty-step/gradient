---
acceptance:
    - Gradient can produce a public-safe readiness report for an initialized repo.
    - The report grades agent-readiness across tests, CI, setup automation, observability, documentation, modularity, harness quality, security, and evidence workflow.
    - The report explains concrete remediation items and routes them to `backlog.d` without changing product code.
    - The scoring model cites its rubric and distinguishes required basics from optional maturity improvements.
    - Validation/eval fixtures cover at least one low-readiness and one high-readiness synthetic repo.
evidence_required:
    - readiness report fixture
    - generated remediation backlog items
    - validation output
    - eval output
id: 032-add-agent-readiness-report
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - docs/harness-engineering.md
    - docs/evals.md
    - docs/onboarding-playbook.md
    - schemas/work-item.schema.json
    - cmd/gradient/main.go
status: done
title: Add repository agent-readiness report
---

# Add repository agent-readiness report

## Goal

Give Gradient an agent-readiness workflow comparable to Factory's Droid
readiness concept, but local-first and harness-neutral. Operators should be
able to ask, "How ready is this repo for high-quality agent work?" and get a
specific, actionable answer.

## Public Reference

Factory documents an Agent Readiness model with a `/readiness-report` command,
CLI/dashboard/API surfaces, and maturity levels from Functional through
Autonomous. Their example criteria include README, linter, type checker, unit
tests, AGENTS.md, devcontainer, pre-commit hooks, branch protection,
integration tests, secret scanning, distributed tracing, metrics, CI feedback
speed, deployment frequency, flaky-test detection, and self-improving systems.

Sources:

- https://docs.factory.ai/web/agent-readiness/overview
- https://docs.factory.ai/cli/features/readiness-report
- https://factory.ai/news/agent-readiness

## Shape

Add a Gradient-native readiness report that scores:

- setup reproducibility;
- tests and quality gates;
- CI and automation;
- documentation and onboarding;
- harness presence and correctness;
- work tracking and acceptance criteria;
- observability and debugging affordances;
- security and secret hygiene;
- code modularity and interface clarity;
- evidence, policy, and feedback workflow.

The output should be a report plus routed remediation work. It should not
directly refactor the target codebase.

## Non-Goals

- Do not clone Factory's proprietary implementation.
- Do not require Factory, Droid, or a cloud service.
- Do not pretend readiness scoring is objective beyond the declared rubric.
- Do not block simple harness-only adoption on readiness completion.

## Alternatives

Minimal viable: a deterministic repo scanner with a short rubric and generated
Markdown report. This is simple and useful but shallow.

Ideal: fan out read-only agents to inspect tests, CI, docs, modularity,
observability, and harness quality, then synthesize a scored report with
evidence. This is richer but slower.

## Risks

- Scores become theater if they are not tied to observable repo artifacts.
- Teams may optimize for the score instead of agent outcomes.
- Readiness checks may push Gradient toward broad platform bloat.

## Implementation Notes

Make this a Policy/Eval artifact, not a mandatory init step. It should be
available during repo init as an optional lane and later as `gradient readiness`
or `gradient eval readiness`.
