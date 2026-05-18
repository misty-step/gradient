# Context Engine

Gradient's Context module answers one question:

```text
What source-backed facts is this run allowed to rely on?
```

The first useful Context product is not a memory platform. It is a cited
`ContextBundle` packet that a worker, reviewer, and policy check can inspect.
Memory extraction, ranking, retention, and retrieval services can grow behind
that packet later.

## Maturity Layers

### Layer 1: ContextBundle Packets

The early contract is a run-scoped packet:

- a query or reason for retrieval;
- cited context items;
- source adapter identity;
- provenance and source version;
- permission labels and redaction status;
- freshness state;
- policy-readable citation metadata.

This keeps Context distinct from Harness. Harness tells the agent how to work.
Context tells the agent what source-backed facts it may use for this run.

### Layer 2: Source Adapters

Source adapters are pluggable collectors. They own auth, pagination, query
syntax, rate limits, and conversion into ContextBundle items.

Useful adapter classes:

- repo docs and codebase metadata;
- local notes such as a private daybook or knowledge vault;
- support docs and runbooks;
- chats, email, and meeting systems;
- issue trackers and work systems;
- evidence history and policy outcomes;
- observability and incident systems.

Private adapters must be configured outside the public Gradient repo. A solo
deployment can use `.gradient/sources.local.yaml` to point at a local vault, but
real paths, credentials, people context, journal entries, and generated private
bundles stay ignored or in private profile repositories.

### Layer 3: Memory Service

A later memory service may add:

- extraction into typed records;
- semantic, keyword, graph, and freshness indexes;
- retrieval planning and result fusion;
- time decay and retention;
- feedback-driven tuning;
- tenant isolation and field-level redaction.

Those capabilities are valuable only if they still emit the same inspectable
ContextBundle contract.

## Context Item Shape

Every item should make trust inspectable:

- `source.adapter`: which adapter produced it;
- `source.kind`: repo doc, local note, chat, support doc, evidence, or external
  system;
- `source.uri`: the cited location, never a secret value;
- `provenance.collected_at`: when Gradient collected or generated the item;
- `provenance.collected_by`: Gradient, a named adapter, or an external source;
- `permission_labels`: the policy-readable access labels;
- `redaction_status`: whether content was returned whole, redacted, or blocked;
- `freshness.status`: current, stale, unknown, or policy-blocked;
- `citations`: one or more human-checkable references.

Policy decides whether a source, permission label, freshness state, and citation
quality are acceptable for a run. Context packages the facts and metadata;
Policy renders the verdict.

## Local Solo Path

The solo adapter path is deliberately small:

1. `gradient context repo <query>` emits a bundle from repo-local public-safe
   docs and work records.
2. `gradient context private-smoke <query>` emits only synthetic private-source
   shape, proving the contract without reading private data.
3. A user can copy `examples/sources.local.example.yaml` to
   `.gradient/sources.local.yaml` and wire local sources later.
4. `gradient capture <work-item>` links the context bundle into the run,
   evidence packet, and policy outcome.

This is enough for agent workflows to cite what they relied on without shipping
a speculative RAG stack.

## Retrieval Feedback

Context failures are product signals:

- missing source;
- irrelevant context;
- stale context;
- insufficient citation;
- permission block;
- overbroad private source;
- wrong source priority.

Feedback should become Work items or Policy requirements before becoming
retrieval infrastructure.
