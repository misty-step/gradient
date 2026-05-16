# Context Engine

Gradient's Context module is memory as a service, not RAG as a product.

Generic RAG is insufficient because it treats policies, logs, decisions, task
records, incidents, transcripts, and canonical documentation as equivalent text
chunks. Gradient needs typed memory, provenance, permissions, freshness, and
retrieval feedback.

## Pipeline

```text
source adapters -> normalized records -> memory extraction -> indexes/views -> retrieval API -> context packets
```

Source adapters are where deployment-specific complexity lives. Everything after
normalization should be standard.

## Source Adapters

Potential adapters:

- GitHub / GitLab;
- Jira / Linear / Apollo / GitHub Issues / Markdown;
- Slack / Teams;
- Notion / Google Docs / SharePoint;
- Monologue / meeting transcripts;
- code repositories;
- CI systems;
- observability systems;
- CRM and customer systems.

Adapters own auth, pagination, rate limits, dedupe, and mapping to canonical
records.

For personal deployments, private source adapters must be local-first and
profile-selected. A personal knowledge vault should be read through a bounded
query adapter that returns short cited items, not raw pages. The public Gradient
repo may define the adapter contract and synthetic examples, but real vault
paths, query bindings, people context, journal entries, tasks, and generated
private bundles belong in ignored local files or private profile repos.

## Typed Memory

Memory should have durable kinds, not raw chunks:

- `fact`;
- `decision`;
- `requirement`;
- `incident`;
- `task`;
- `artifact`;
- `entity_profile`;
- `conversation_snippet`;
- `policy`;
- `procedure`;
- `evidence`.

Each record should include:

- stable ID;
- namespace/tenant/project scope;
- schema-validated payload;
- retrieval text;
- relations;
- source reference;
- trust profile;
- freshness/TTL policy;
- provenance/citation;
- sensitivity and access policy.

## Retrieval Interface

Agent-facing retrieval should answer practical questions:

- What should I know before working on this repo/ticket/person/customer?
- What recent decisions affect this work?
- What similar work happened before, and what went wrong?
- What standards or procedures apply?
- What evidence proves the current state?

Interface sketch:

```ts
retrieveContext({
  consumer,
  query,
  kinds,
  entityIds,
  timeWindow,
  mode,
  budget,
  explain
}): ContextBundle
```

Modes:

- `assist` — helpful context for an agent/user;
- `authoritative` — stricter freshness/trust thresholds;
- `forensics` — trace-heavy incident/audit retrieval;
- `chat` — search/chat UI mode.

## Indexing

Use multiple indexes:

- vector index for semantic recall;
- keyword/BM25 for exactness;
- property/graph index for relations and structured constraints;
- freshness index for time-sensitive ranking.

The query planner fuses results and applies policy before return.

## Policy And Citations

Every returned context item should carry:

- citation/source URI;
- source record ID and version/checksum;
- extraction timestamp;
- freshness/trust scores;
- redaction status.

Access control must happen at record and field level. Retrieval should fail
closed or return redacted fields, never leak unauthorized context.

## Retrieval Feedback

Retrieval failures are product signals.

Feedback classes:

- miss;
- irrelevant;
- stale;
- insufficient context;
- permission block;
- wrong source priority;
- bad citation.

Feedback should feed adapter health, query planner tuning, schema changes,
re-ingestion, and eval cases.
