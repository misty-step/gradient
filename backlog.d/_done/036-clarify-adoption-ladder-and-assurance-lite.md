---
acceptance:
    - Docs distinguish Gradient's module taxonomy from the practical adoption ladder.
    - The ladder supports Harness -> Assurance Lite without requiring Work first.
    - Fleet is split conceptually into early run ledger and later orchestration backend.
    - Context is split conceptually into early context packet and later memory/retrieval service.
    - README includes a crisp rule for when Gradient beats Codex plus AGENTS.md.
evidence_required:
    - docs diff
    - validation output
    - before/after onboarding readout for a harness-only repo and an evidence-seeking repo
id: 036-clarify-adoption-ladder-and-assurance-lite
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - README.md
    - docs/architecture.md
    - docs/onboarding-playbook.md
    - docs/module-contracts.md
    - backlog.d/_done/033-model-gradient-as-progressive-disclosure-ladder.md
status: done
title: Clarify adoption ladder and add Assurance Lite
---

# Clarify adoption ladder and add Assurance Lite

## Goal

Keep Gradient simple at first contact while preserving the enterprise-grade
control-plane story. Users should understand when to stay at harness-only, when
to add evidence, and when heavier modules earn their complexity.

## Problem

The lifecycle taxonomy is stable, but the docs sometimes present module order
as adoption order. That creates confusion around whether Work must always come
before Evidence, whether Policy and Context should come before Fleet, and why a
small team should use Gradient instead of "Codex plus a good AGENTS.md."

## Shape

Define two distinct sequences:

```text
Architecture lifecycle:
Intent -> Work Graph -> Fleet Run -> Evidence -> Policy/Eval -> Feedback

Adoption ladder:
Harness Kit -> Assurance Lite -> Work Lite -> Policy/Eval -> Context Packet ->
Run Ledger -> Fleet Orchestration -> Org Control Plane
```

Assurance Lite is the missing rung: validation transcript, changed-files
summary, known risks, unverified claims, and a reviewer-ready evidence packet
for repos that already have adequate task tracking.

## Non-Goals

- Do not rename the five modules yet.
- Do not require every repo to adopt `backlog.d`.
- Do not turn Assurance Lite into a dashboard or SaaS product.

## Decision Rule

Stay at Codex/Claude plus a harness when the repo only needs shared agent
guidance. Use Gradient when the repo needs one or more of: reproducible
evidence, acceptance-linked closure, policy gates, trace-backed improvement,
cross-run context, or managed multi-agent execution.

