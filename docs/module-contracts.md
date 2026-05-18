# Module Contracts

Gradient modules hide messy implementation details behind stable contracts.
These contracts are intentionally small; adapters can be complicated, callers
should not be.

## Shared Principles

- The lifecycle is always:

```text
Intent -> Work Graph -> Fleet Run -> Evidence -> Policy/Eval -> Feedback
```

- Profiles select adapters and defaults.
- Adapters translate external systems into Gradient records.
- Evidence is first-class and travels with the work.
- Every module emits events that Policy can inspect.
- Every user-facing action can be traced to work, context, fleet, and policy
  state.
- Profiles may select versioned standards manifests. A standards manifest is a
  public-safe declaration of baseline standards, policy packs, harness packs,
  evidence contracts, and exception fields. It is not an orchestration engine.

## Evidence, Traces, Policy, And Evals

Gradient separates proof from judgment:

- **Raw trace:** a chronological record of agent/model/tool activity. It may
  include prompts, tool calls, retries, errors, token/cost data, timings, and
  replay handles. Trace backends are profile-selected sources such as local
  files, Raindrop Workshop, Langfuse, Helicone, or OTLP.
- **Evidence packet:** the curated case file for a work item and run. It links
  Work, Harness, Fleet, Context, verification artifacts, trace references,
  unverified claims, reviewer risks, and the Policy outcome.
- **Eval result:** a measured quality or safety finding used by Policy. Evals
  are not the evidence packet; they are artifacts and inputs inside it.
- **Policy outcome:** the governance judgment over the packet: whether evidence
  is sufficient, what is missing, whether risks are accepted, and whether the
  work may proceed.

For a supervised local code change, the minimum evidence packet should include:

- work item or external work reference;
- harness resolution;
- fleet run;
- context bundle;
- git status or diff artifact;
- validation output;
- policy outcome;
- feedback route;
- explicit unverified claims;
- reviewer risks.

Assurance-level evidence may use an external work reference and lightweight
run/context/policy records. It does not require a local `backlog.d` adapter, a
memory service, or a fleet orchestration backend.

Trace references are required only when agent behavior, replay, debugging,
cost, retry behavior, or model/tool choice is under review. Otherwise they are
optional linked artifacts.

Trace references use the Evidence/Fleet shape:

```ts
type TraceRef = {
  backend: string
  trace_id: string
  uri?: string
  artifact_path?: string
  redaction: "synthetic" | "redacted" | "redacted-export" | "public-safe"
  summary: string
}
```

Supply-chain release delay is a Policy/Eval contract, not a package-manager
feature flag. Policy declares minimum age, scope, exception requirements, and
required evidence. Harness may expose guidance so agents know the configured
adapter must be used. Package-manager, registry, or mirror adapters own
ecosystem-specific mechanics such as Bun `minimumReleaseAge`, registry
quarantine, mirror promotion delay, allowlist approvals, or lockfile review.
Evidence records the resolved adapter mapping, locked dependency graph, frozen
install proof, and exception log. This keeps a useful JavaScript/Bun heuristic
from leaking into core module semantics.

Gradient validation also checks repo truth claims, because well-formed evidence
is not useful if the harness lies about the repo. The authority order is:

1. `gradient.yaml`
2. active `AGENTS.md` / `AGENTS.gradient.md` guidance
3. `.spellbook/repo-brief.md`
4. installed skill instructions

The first check is intentionally heuristic and narrow. It extracts only
load-bearing claims: work tracker, base branch, package manager, gate command,
closure rule, and public/private evidence boundary. Work tracker, closure rule,
and evidence-boundary drift are blocking because they can make capture and close
write the wrong proof. Base-branch, package-manager, and gate-command drift are
warning-level until a repository marks them as required evidence.

Repository ship gates are recorded separately from Gradient structural
validation. `./scripts/validate.sh` proves that Gradient artifacts are coherent;
the configured repo gate proves that the target product's own checks ran. Policy
keeps those verdicts distinct through `repo_gate_verdict` and
`acceptance_verdict`.

## Harness

Harness answers: "What AI work environment is this run allowed to use?"

Owns:

- model/provider defaults;
- harness runtime choices;
- skill, agent, and prompt bundles;
- tool access;
- budgets;
- compatibility and validation rules.

Does not own:

- task source truth;
- long-running execution state;
- approval policy;
- memory storage.

Minimum contract:

```ts
type HarnessContract = {
  id: string
  runtime: string
  models: ModelPolicy[]
  skills: SkillRef[]
  agents: AgentId[]
  tools: ToolPolicy[]
  budgets: BudgetPolicy
  constraints: Constraint[]
}
```

```ts
type AgentId = string
```

Gradient distinguishes a **Harness Library** from a **Harness Resolution**:

- Harness Library: the source of primitives, such as skills, agents, bridge
  snippets, model defaults, and runtime guidance.
- Harness Resolution: the repo-local operating contract generated from a profile
  and used by agents during work.

Agents are first-class Harness primitives when their IDs are named in a profile
or resolution. The ID resolves to a native agent definition file, and that file
owns runtime-specific role, instruction, tool, and model metadata. This keeps
the resolution small while still validating that named agents have canonical
sources and bridge projections. One-off research lanes and review lenses should
remain skill-owned prompts or ad hoc subagent invocations unless reuse proves
they need a stable name.

The default library is Gradient native:

```yaml
primitive_library:
  name: gradient-default
  type: bundled
  version: 0.1.0
  path: .agents/skills
```

Spellbook, team libraries, and org libraries are optional external libraries.
They satisfy the same Harness contract through `primitive_library.type:
local-path` or a future registry/git type. A missing external library is a
validation failure; a missing Spellbook checkout is not a failure when the
profile selects the bundled default.

## Work

Work answers: "What needs to happen, in what order, with what acceptance
criteria?"

First-pass source: local `backlog.d`, with GitHub Issues and Orbital as early
adapters. Orbital may still be checked out as `work-adapter-prototype` in some
environments.

Owns:

- normalized issue/task/backlog records;
- dependencies;
- leases;
- status transitions;
- acceptance criteria;
- links back to source systems.

Does not own:

- how agents execute tasks;
- which memories are retrieved;
- policy decisions beyond work-state validity.

Minimum contract:

```ts
type WorkItem = {
  id: string
  source: SourceRef
  title: string
  body: string
  acceptance: AcceptanceCriterion[]
  evidenceRequired: EvidenceRequirement[]
  dependencies: string[]
  labels: string[]
  module?: "Harness" | "Work" | "Fleet" | "Policy" | "Context"
  status: "ready" | "leased" | "blocked" | "done" | "failed"
}
```

`backlog.d` is the local Markdown adapter. Its frontmatter is intentionally
small: `id`, `title`, `status`, `lifecycle_stage`, `acceptance`,
`evidence_required`, optional `module`, optional `labels`, optional
`dependencies`, optional `owner`, and optional `source`. Local `backlog.d` items
are authoritative for the solo loop. External trackers remain source of truth
when `source.type` is `github`, `orbital`, `linear`, `jira`, or another adapter,
so the local Markdown adapter treats those items as read-only context/evidence
projections until a real source adapter owns synchronization. Unknown non-empty
`source.type` values are external by default; only empty source and
Gradient-owned routing sources are local-authoritative.

## Fleet

Fleet answers: "Where is the work running, and what happened?"

Fleet has two maturity layers:

- **Run Ledger:** the early required record of a supervised or manual run.
- **Orchestration Backend:** the later adapter that dispatches, schedules,
  retries, aborts, and monitors agents.

Owns:

- run ledger records;
- run status and policy-relevant events;
- artifacts;
- trace references produced or linked during execution;
- agent dispatch, run logs, retries, aborts, dead letters, schedules, and health
  only when an orchestration backend is selected.

Does not own:

- deciding whether an action is allowed;
- task semantics;
- long-term memory extraction.

Minimum contract:

```ts
type RunLedgerRecord = {
  id: string
  layer: "run-ledger"
  backend: string
  workItemIds: string[]
  harnessId: string
  contextBundleId?: string
  status: "queued" | "running" | "waiting" | "succeeded" | "failed" | "aborted"
  artifacts: ArtifactRef[]
  events: EventRef[]
  traceRefs: TraceRef[]
}

type FleetOrchestrationRun = RunLedgerRecord & {
  layer: "orchestration"
  orchestration: {
    adapter: string
    leaseId?: string
    retryCount?: number
    scheduleRef?: string
    deadLetterRef?: string
  }
}
```

Run ledger records are mandatory for evidence because they answer who or what
ran, under which harness, with which context, and what artifacts resulted.
Managed dispatch is optional and adapter-backed: Codex local sessions, Claude
Code, Olympus, Symphony-style orchestrators, hosted cloud agents, scheduled
jobs, and future runtimes all plug in behind the same run record.

## Policy

Policy answers: "Was this allowed, was it good, what changed, and what should
happen next?"

Owns:

- approval rules;
- autonomy levels;
- evidence requirements;
- eval suites;
- telemetry;
- audit records;
- feedback intake;
- rollout and rollback gates.
- trace sufficiency requirements and verdicts;
- secret references and access evidence, but never secret values.

Does not own:

- provider implementation details;
- task tracker implementation details;
- memory extraction internals.

Minimum contract:

```ts
type EvidenceRequirement = {
  id: string
  kind: "work-item" | "repo-gate" | "test" | "trace" | "review" | "approval" | "secret-access" | "rollback"
  required_for: "close" | "merge" | "promote" | "run" | "exception"
  description: string
  satisfied_by?: string[]
}

type EvalResult = {
  id: string
  runner: string
  suite: string
  status: "pass" | "fail" | "unverified"
  metric?: string
  score?: number
  threshold?: number
  artifact_ref?: string
  summary: string
}

type SecretRef = {
  provider: string
  ref: string
  purpose: string
  identity_ref?: string
  audit_ref?: string
  redaction: "value-never-recorded" | "synthetic"
}

type FeedbackRoute = {
  source: "policy" | "evidence" | "eval" | "trace" | "review" | "operator"
  classification: "bug" | "policy-gap" | "context-gap" | "harness-gap" | "workflow-gap" | "security"
  severity: "low" | "medium" | "high" | "critical"
  route: "backlog" | "profile" | "policy-pack" | "adapter" | "ignore"
  linked_work_item?: string
}

type PolicyOutcome = {
  id: string
  work_item_id: string
  fleet_run_id: string
  verdict: "pass" | "needs_review" | "blocked"
  evidence_verdict?: "sufficient" | "sufficient_with_risks" | "insufficient"
  required_evidence?: EvidenceRequirement[]
  missing_evidence?: string[]
  acceptance_verdict?: "proven" | "partially_unverified" | "failed"
  repo_gate_verdict?: "pass" | "fail" | "unverified" | "not_required"
  eval_results: EvalResult[]
  secret_refs?: SecretRef[]
  reasons: string[]
}
```

`schemas/policy-outcome.schema.json` is the canonical machine-readable
`PolicyOutcome` contract. Trace references live in the evidence packet; Policy
judges whether trace evidence is present, redacted, and sufficient. See
[docs/policy-evidence-reference.md](policy-evidence-reference.md) for the tool
decision matrix and default solo/enterprise policy paths.

## Context

Context answers: "What does the worker need to know, and why should it trust
that?"

Context has two maturity layers:

- **Context Packet:** the early cited bundle attached to a run.
- **Memory Service:** the later extraction, indexing, retrieval, freshness, and
  retention machinery behind those packets.

Owns:

- source adapter contracts;
- ContextBundle packet construction;
- source provenance;
- citations;
- freshness metadata;
- permission labels;
- redaction metadata.

Does not own:

- model prompts beyond context packaging;
- task state;
- execution state.
- policy verdicts about whether a source was allowed or sufficient.

May own later, behind the same ContextBundle boundary:

- normalized records;
- typed memories;
- retrieval services;
- indexes;
- retention.

Minimum contract:

```ts
type ContextBundle = {
  schema_version: number
  id: string
  scope: string
  mode: "assist" | "authoritative" | "forensics" | "chat"
  query: string
  budget: ContextBudget
  items: ContextItem[]
}

type ContextItem = {
  id: string
  type: "fact" | "decision" | "requirement" | "procedure" | "evidence" | "conversation_snippet"
  body: string
  source: {
    adapter: string
    kind: "repo_doc" | "work_item" | "local_note" | "support_doc" | "chat" | "email" | "issue_tracker" | "evidence_history" | "external_system" | "synthetic_private_source"
    uri: string
    record_id?: string
    version?: string
    checksum?: string
  }
  provenance: {
    collected_at: string
    collected_by: string
    extraction_method?: string
  }
  freshness: {
    status: "current" | "stale" | "unknown" | "policy_blocked"
    checked_at: string
    ttl?: string
  }
  permission_labels: string[]
  redaction_status: "none" | "redacted" | "blocked"
  citations: {
    label: string
    uri: string
  }[]
}
```

Policy inspects ContextBundle metadata to decide whether required source
classes, citations, freshness, permission labels, and redaction states are
acceptable for a run. Harness consumes the bundle; it does not decide Context
trust.

## Config Versus Code

Put something in profile config when it changes by deployment:

- providers;
- model defaults;
- task systems;
- approval thresholds;
- autonomy rings;
- memory sources;
- telemetry sinks.

Put something in core code when it defines Gradient semantics:

- lifecycle records;
- module interfaces;
- event envelope;
- evidence model;
- feedback taxonomy;
- profile validation.

Put something in an adapter when it is system-specific:

- Linear/Jira/GitHub translation;
- Codex/Olympus/Jules execution;
- Slack/email notification;
- vector database operations;
- customer system-of-record ingestion.
