# Gradient Architecture

Gradient is one system with five swappable modules.

## Lifecycle

```text
Intent -> Work Graph -> Fleet Run -> Evidence -> Policy/Eval -> Feedback
```

The lifecycle is stable across deployment sizes:

- solo operator;
- small engineering team;
- enterprise deployment.

Deployments change adapters and policy, not module semantics.

## Taxonomy Versus Adoption

The module taxonomy is not the adoption order. Gradient keeps the same lifecycle
for solo, team, and enterprise deployments, but users should adopt only the
next layer that removes more coordination cost than it adds.

Architecture lifecycle:

```text
Intent -> Work Graph -> Fleet Run -> Evidence -> Policy/Eval -> Feedback
```

Practical adoption ladder:

```text
Harness -> Assurance -> Work -> Policy -> Context -> Run Ledger -> Fleet ->
Org Control Plane
```

Assurance is deliberately before Work for repositories that already have
adequate task tracking through PRs, GitHub Issues, Linear, Jira, or another
system. It gives reviewers a changed-files summary, validation transcript,
known risks, unverified claims, and an evidence packet without forcing the repo
to adopt `backlog.d`.

Assurance still obeys the evidence contract. Its packet may use an external
work reference instead of a local `backlog.d` item, but it must still link the
harness resolution, a lightweight run ledger record, a cited context note, and a
policy sufficiency verdict.

Run Ledger is the early Fleet surface required for evidence. Fleet
Orchestration is the later backend surface for scheduled, headless, hosted, or
multi-agent execution.

Context Packet is the early Context surface required for citations. A Memory
Service with extraction, indexing, retention, and retrieval adapters is later
maturity.

## Modules

### Harness

Harness defines the AI operating contract: models, providers, tools, prompts,
skills, harness runtimes, budgets, and compatibility rules.

Interface sketch:

```ts
resolveHarness(profileId): HarnessContract
validateHarness(contract): ValidationReport
planExecution(intent, contract): ExecutionPlan
```

Existing references:

- Spellbook for skills, harness defaults, eval conventions, and workflow
  primitives.

Default implementation:

- `gradient-native`, backed by the bundled `gradient-default` primitive library.
  Spellbook and team/org libraries are optional Harness Library providers, not
  required runtime dependencies.

### Work

Work normalizes task systems into a durable work graph. Jira, Linear, GitHub
Issues, Apollo, Markdown backlogs, and ad hoc files should all be adapters.

Interface sketch:

```ts
createWorkGraph(spec): WorkGraphId
leaseWork(workerCaps): WorkLease
completeWork(leaseId, result): void
failWork(leaseId, error, retryHint): void
getWorkState(graphId): WorkGraphState
```

Existing references:

- Orbital, currently checked out in some environments as `work-adapter-prototype`, for
  tasks, bugs, epics, stories, governance records, weekly priorities, and debt
  ledger semantics.

### Fleet

Fleet records runs before it orchestrates them. The first useful Fleet layer is
a run ledger: run ID, work IDs, harness ID, context bundle ID, operator,
timestamps, status, artifacts, events, and trace references. A later Fleet
backend may run agents through a local always-on Mac, Fly.io Sprites, Olympus,
Codex cloud tasks, Google Jules, GitHub Copilot coding agent, or another
runtime.

Interface sketch:

```ts
recordRun(event): FleetRun
getRunStatus(runId): RunStatus
```

Later orchestration adapters can add:

```ts
leaseExecution(runId, backend): Lease
dispatch(leaseId, approvedActions): DispatchReport
retry(leaseId, reason): RetryReport
abortRun(runId, reason): void
```

Run ledger records are enough for Evidence before Gradient can dispatch agents.
Scheduled jobs, cron-like maintenance, headless workers, retries, and dead
letters belong to orchestration adapters unless a future design proves a better
module boundary.

Existing references:

- Olympus for lanes, Sprites, durable run ledgers, retries, dead letters, and
  operator surfaces.

### Policy

Policy owns approvals, permissions, evidence requirements, evals, telemetry,
feedback, audit, rollout gates, and autonomy levels.

Interface sketch:

```ts
emitEvent(runId, event): void
recordDecision(runId, decision): void
evaluate(runId, evalSuiteId): EvalResult
submitFeedback(runId, feedback): FeedbackRef
computePolicyOutcome(runId): GovernanceReport
```

Policy must include feedback routing. A user complaint, agent failure, or review
miss should route to one of:

- harness primitive;
- work adapter;
- fleet runtime;
- context source/retrieval;
- policy/eval;
- training/onboarding;
- deployment-local config.

### Context

Context provides cited context packets first and typed memory over systems of
record later. It is not generic RAG.

Pipeline:

```text
source adapters -> cited source items -> context packets
```

Interface sketch:

```ts
buildContextBundle(query, scope, budget, policyConstraints): ContextBundle
linkRunArtifacts(runId, artifactRefs): void
```

Every context packet item carries source provenance, permission labels,
freshness metadata, redaction status, and citations. Policy inspects those
fields to decide whether the bundle is allowed and sufficient for the run.

Later memory-service internals can add extraction, indexes, retrieval planning,
feedback loops, and retention behind the same packet contract.

Context item types:

- facts, standards, architecture, and requirements;
- decisions, incidents, and prior run evidence;
- procedures, skills, runbooks, and workflows;
- evidence: traces, screenshots, reviews, CI, artifacts, dashboards.

Every returned context item should carry provenance, permissions, freshness, and
citations.

## Profiles

Profiles configure modules for a deployment. Profiles may tighten constraints,
swap adapters, or set defaults. Profiles must not change the lifecycle or module
semantics.

Initial profile strata:

- `base`;
- `solo-frontier`;
- `org-engineering`;
- `enterprise`.
