# Private Context Boundary

This file documents what context exists but should not be committed here in raw
form if Gradient becomes public.

## Keep Out Of This Repo

- customer names and deployment details unless explicitly public-safe;
- real customer backlogs or tickets;
- real telemetry and traces;
- transcripts from private meetings;
- proprietary prompts copied from customer systems;
- secrets, tokens, credentials, access patterns;
- private repo rosters;
- customer-specific profiles.

## Where Private Context Belongs

- private deployment profile repos;
- customer-owned repositories;
- internal company repositories;
- local ignored files during experimentation.

## Personal Context V0

Gradient may use private personal sources during a local deployment, but the
public repo must only contain the generic adapter contract.

For a personal knowledge vault, use a read-only bounded-query adapter:

```text
local search service -> short cited snippets -> ContextBundle
```

The adapter should return schema-valid `ContextBundle` items with private
permission labels, source provenance, freshness, and local citations. It should
not copy raw vault pages, journal entries, people notes, tasks, or transcripts
into committed Gradient files.

Use `.gradient/sources.local.yaml` for real local bindings. That file is
ignored. Public examples should use synthetic source names only.

## Public-Safe Summaries Allowed

This repository may contain abstracted lessons:

- "large legacy enterprise";
- "small engineering org";
- "solo frontier operator";
- "Jira-like task adapter";
- "customer-specific context source";
- "enterprise approval policy".

It should not contain enough detail to reveal a customer's systems or operating
model.
