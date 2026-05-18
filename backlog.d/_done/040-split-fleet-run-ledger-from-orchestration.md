---
acceptance:
    - Fleet docs distinguish mandatory early run records from later managed dispatch/orchestration.
    - Run ledger records are sufficient for evidence packets before Gradient can run autonomous fleets.
    - Fleet orchestration remains adapter-backed for Codex, Claude Code, Olympus, cloud agents, scheduled jobs, and local supervised runs.
    - The adoption ladder no longer implies teams need Fleet orchestration before Policy and Context are useful.
    - Future automation/cron/workflow concepts are assigned to Fleet orchestration unless a better module boundary is proven.
evidence_required:
    - docs diff
    - schema or fixture diff if needed
    - validation output
id: 040-split-fleet-run-ledger-from-orchestration
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - docs/architecture.md
    - docs/module-contracts.md
    - schemas/fleet-run.schema.json
    - cmd/gradient/main.go
status: done
title: Split Fleet run ledger from orchestration
---

# Split Fleet run ledger from orchestration

## Goal

Avoid making FLEET feel like an autonomous software factory before the user
needs one. Gradient should record what happened early, and orchestrate agents
only when policy, context, and evidence are ready to support longer-running
work.

## Problem

The lifecycle needs a run record for evidence. The product vision also needs
dispatch, retries, scheduling, hosted workers, local supervision, and multi-agent
management. Those are not the same maturity level. Keeping them under one
undifferentiated Fleet concept makes adoption feel heavier than it is.

## Shape

Define two layers:

- Run Ledger: run id, work ids, harness id, context bundle id, operator, status,
  timestamps, artifacts, trace refs, and policy-relevant events.
- Fleet Orchestration: execution backend adapters, leases, scheduling, retries,
  aborts, dead letters, health, and operator surfaces.

## Non-Goals

- Do not build Olympus or Symphony parity in this item.
- Do not schedule background agents by default.
- Do not make trace backends a Fleet concern; Fleet links trace refs while
  Policy/Evidence decide requirements.

