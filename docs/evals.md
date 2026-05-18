# Evals And Benchmarks

Gradient must make harness, model, skill, policy, and workflow changes
measurable. Otherwise the system becomes a pile of anecdotes.

## What To Measure

Measure both delivery and quality:

- time from task assignment to review-ready output;
- time from review-ready output to merge;
- senior review minutes;
- number of review rounds;
- post-merge defects;
- test failures caught before review;
- missing-context incidents;
- policy exceptions;
- user confidence;
- reviewer confidence.

## Benchmark Types

### Golden Workflows

Small, repeatable tasks that represent the desired operating path:

- new engineer makes first safe PR;
- bugfix with tests;
- small feature with acceptance criteria;
- refactor with no behavior change;
- documentation update requiring source verification.

Each golden workflow should specify:

- starting state;
- allowed tools;
- expected artifacts;
- required evidence;
- success criteria;
- failure classifications.

### Harness Regression Suite

Run before and after changes to:

- skills;
- prompts;
- model defaults;
- tool permissions;
- context retrieval;
- policy thresholds.

The suite should answer: did this change improve the workflow, degrade it, or
only move cost/risk elsewhere?

### Repository Readiness Rubric

`gradient readiness` scores repository readiness across:

- setup automation;
- tests and quality gates;
- CI and automation;
- documentation;
- harness quality;
- work tracking;
- observability and debugging;
- modularity and interface clarity;
- security hygiene;
- evidence workflow.

Scoring model:

- each category scores 0-10;
- required basics carry 70% of each category score;
- optional maturity improvements carry 30%;
- overall readiness is the average category score mapped to 0-100.

Readiness tiers:

- `low` (<50);
- `functional` (50-69);
- `strong` (70-84);
- `high` (85-100).

`evals/readiness-fixtures.json` must include at least one low-readiness and one
high-readiness synthetic case.

### Context Retrieval Benchmarks

Use known questions with known supporting sources.

Evaluate:

- did retrieval find the right source;
- did it cite the source;
- did it avoid stale or unauthorized context;
- did it fit within context budget;
- did the worker use the context correctly.

### Policy Benchmarks

Use synthetic and replayed cases to check:

- actions that should be allowed;
- actions that should require approval;
- actions that should be blocked;
- evidence that should be mandatory;
- rollout changes that should be rejected.

## Evidence Packet

Every evaluated run should produce an evidence packet. The packet is the case
file; eval results are measured inputs inside that case file, not the packet
itself.

Each packet should identify:

- profile ID;
- harness version;
- model/provider;
- work item;
- context bundle ID;
- run artifacts;
- test/CI output;
- review notes;
- eval results;
- feedback items;
- policy outcome.

Policy reads the packet and assigns an evidence verdict:

- `sufficient` — required proof exists and no material risk remains open;
- `sufficient_with_risks` — required proof exists, but reviewer risks or
  accepted exceptions remain;
- `insufficient` — required proof is missing or failed.

Raw agent traces can feed evals and evidence packets, but Gradient should treat
trace stores as adapters. Local files, Raindrop Workshop, Langfuse, LangSmith,
Helicone, and OTLP can all satisfy the trace contract if they provide stable
references, redaction status, and enough summary to reconstruct agent behavior.

See [Policy, Evidence, Trace, And Secrets Reference](policy-evidence-reference.md)
for the current adapter matrix and the minimum `TraceRef`, `EvalResult`,
`PolicyOutcome`, `FeedbackRoute`, and `SecretRef` subcontracts.

## Change Gate

No meaningful harness/profile change should be promoted without:

- baseline result;
- changed result;
- eval delta;
- owner;
- rollback trigger;
- rollout ring.

Small solo-profile experiments can move faster, but they still need a trace.

## Inspecting Local Eval Runs

Use these commands in the Gradient core checkout:

```sh
gradient eval
gradient eval list
gradient eval show latest
```

The durable report under `.gradient/evals/reports/` is the inspectable record of
what ran. A useful report distinguishes structural checks, Gradient-core
quality gates, and core regression scripts. It should show the runner,
assertion summary, command or evaluator, duration, status, and artifact path for
each check.

Initialized target repositories may run structural checks, but Gradient-core
quality gates are scoped to the Gradient checkout. Target-repo harness evals
should be generated or selected by profile/policy pack and grounded in the
target repository's own evidence.

Initialized repositories now receive `.gradient/evals/target-harness.json` as a
draft target-repo harness eval pack. `gradient eval` runs that pack in target
workspaces with internal deterministic checks before skipping Gradient-core
quality gates. The pack models subagent eval work as bounded lanes for design,
implementation, testing, and critique, but it does not let those lanes approve
their own work. Promotion remains a Policy decision requiring reviewer approval,
baseline/changed evidence, and explicit risk handling.
