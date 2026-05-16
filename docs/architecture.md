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

Fleet runs agents. A fleet backend may be a local always-on Mac, Fly.io Sprites,
Olympus, Codex cloud tasks, Google Jules, GitHub Copilot coding agent, or another
runtime.

Interface sketch:

```ts
startRun(graphId, contextRef): RunId
authorize(runId, actionId, policyCtx): Decision
dispatch(runId, approvedActions): DispatchReport
abortRun(runId, reason): void
getRunStatus(runId): RunStatus
```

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

Context provides typed memory over systems of record. It is not generic RAG.

Pipeline:

```text
source adapters -> normalized records -> memory extraction -> indexes/views -> retrieval API -> context packets
```

Interface sketch:

```ts
writeMemory(scope, record): MemoryRef
retrieveContext(query, scope, budget): ContextBundle
linkRunArtifacts(runId, artifactRefs): void
applyRetention(scope, policy): RetentionReport
```

Memory types:

- semantic: facts, standards, architecture, people, projects;
- episodic: runs, meetings, incidents, decisions, failures;
- procedural: workflows, skills, runbooks, success/failure history;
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
