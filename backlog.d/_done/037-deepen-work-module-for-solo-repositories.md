---
acceptance:
    - WORK v1 has a documented local contract for backlog.d, GitHub Issues, and future Orbital adapters.
    - backlog.d items support dependencies, acceptance criteria, evidence requirements, labels/module, and lifecycle stage without becoming verbose.
    - '`gradient work next`, `claim`, `show`, and status transitions are useful enough for daily solo use.'
    - Work closure explains how existing external trackers remain source of truth when backlog.d is not.
    - Readiness and feedback routing create shaped items with enough context for an agent to execute.
evidence_required:
    - docs diff
    - CLI transcript for listing, showing, claiming, routing, and closing a fixture item
    - validation output
id: 037-deepen-work-module-for-solo-repositories
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - docs/module-contracts.md
    - README.md
    - cmd/gradient/main.go
    - backlog.d/_done/017-make-backlog-adapter-adopt-existing-markdown.md
    - backlog.d/_done/019-add-gradient-native-feedback-intake.md
status: done
title: Deepen WORK module for solo repository use
---

# Deepen WORK module for solo repository use

## Goal

Make WORK useful for the user's current solo projects without prematurely
building a full task-system integration layer.

## Problem

`backlog.d` is a good v0, but the current CLI is still closer to structured file
management than a daily control surface. Gradient needs enough work semantics
to help an agent choose, shape, execute, and close work while leaving room for
GitHub Issues, Orbital, Linear, Jira, and other adapters.

## Shape

1. Define a minimal WorkItem v1 frontmatter shape.
2. Make `gradient work next` ranking explicit and inspectable.
3. Ensure routed readiness/feedback items include context, source evidence, and
   acceptance criteria that are agent-executable.
4. Document how repo-specific work sources map into Gradient records.

## Non-Goals

- Do not build the Orbital adapter yet.
- Do not make `backlog.d` mandatory for every initialized repo.
- Do not add hidden state that makes markdown items stop being directly useful.
