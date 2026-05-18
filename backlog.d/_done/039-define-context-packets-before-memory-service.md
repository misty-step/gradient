---
acceptance:
    - Context docs distinguish early ContextBundle packets from later memory extraction, indexing, retrieval, and retention.
    - Context items carry provenance, permission labels, freshness, and citations in a shape agents can inspect.
    - Repo docs, daybook-style local notes, support docs, chats, and external systems are classified as source adapters, not hardcoded core behavior.
    - Policy requirements decide whether a source is allowed for a run.
    - A solo local context adapter path is shaped without committing private data.
evidence_required:
    - docs diff
    - synthetic context fixture
    - validation output
id: 039-define-context-packets-before-memory-service
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - docs/context-engine.md
    - docs/module-contracts.md
    - schemas/context-bundle.schema.json
    - cmd/gradient/main.go
status: done
title: Define Context Packets before memory service
---

# Define Context Packets before memory service

## Goal

Make CONTEXT useful immediately without pretending Gradient has a full memory
platform. The early product should produce cited context packets; the later
product can add extraction, ranking, retention, and retrieval adapters.

## Problem

If Context is too small, it collapses into Harness. If it is too ambitious, it
becomes speculative RAG infrastructure. The distinction that matters now is:
Harness tells the agent how to work; Context tells the agent what source-backed
facts it is allowed to rely on for this run.

## Shape

1. Define ContextBundle as the early contract.
2. Treat memory service capabilities as optional later maturity.
3. Document source adapters for repo docs, local notes, chat/email/docs, support
   systems, and evidence history.
4. Add policy hooks for permission labels, source freshness, and citation
   requirements.

## Non-Goals

- Do not ingest the user's daybook into this public repo.
- Do not build vector search until a concrete workflow proves it is needed.
- Do not let Harness own source permissions or citation policy.

