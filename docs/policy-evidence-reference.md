# Policy, Evidence, Trace, And Secrets Reference

Gradient's Policy module is the assurance boundary. It decides whether a run was
allowed, whether the evidence is sufficient, what evals passed or failed, which
risks remain, and what feedback should happen next.

Policy should not become a tracing product, eval platform, or secret manager.
Those are adapters. Gradient owns stable records and gates.

## Decision Matrix

| Concern | Default Solo Path | Team/Org Path | Gradient Ownership |
| --- | --- | --- | --- |
| Evidence packet | `.gradient/evidence/*.json` plus validation transcript | Same contract, retained per policy | Core contract |
| Policy outcome | `.gradient/policy/*.json` with required evidence, verdicts, and eval results | Profile-selected policy packs and approval refs | Core contract |
| Local agent traces | Public-safe `TraceRef` to a local artifact or Raindrop Workshop trace | Trace adapter selected by profile | Adapter |
| Production observability | None by default | Langfuse, LangSmith, Helicone, OTLP, or deployment backend | Profile/private binding |
| Harness regression evals | `gradient eval` plus local fixtures | CI gate with datasets and promotion deltas | Core contract plus adapter |
| Red-team/security evals | Synthetic fixtures and optional promptfoo run | promptfoo or equivalent in CI | Policy pack |
| Secrets | No secret values in Gradient; local env only by operator choice | Infisical or equivalent, machine identities, audit refs | Private binding plus `SecretRef` |
| Audit retention | Git history plus committed public-safe evidence | External audit log and retention policy | Policy pack |
| Approvals | Local operator review | Ticket, PR, IAM, or change-management approval refs | Adapter |

## Tool Roles

| Tool | Strong Fit | Classification | Gradient Stance |
| --- | --- | --- | --- |
| [Raindrop Workshop](https://www.raindrop.ai/docs/workshop/overview/) | Local coding-agent trace debugging, replay, and eval loops. | Adapter; solo profile preference. | Preferred solo/local trace adapter when installed. Store only redacted refs in Gradient. |
| [Langfuse](https://langfuse.com/docs/) | Self-hostable LLM tracing, prompt management, datasets, experiments, evals, and user feedback. | Adapter; profile/private binding. | Good team/org observability adapter. Keep deployment credentials outside Gradient. |
| [LangSmith](https://docs.langchain.com/langsmith/evaluation) | Offline/online evals over datasets, production trace monitoring, human/code/LLM evaluators. | Adapter; profile/private binding. | Good adapter for LangChain/LangGraph-heavy teams. |
| [promptfoo](https://www.promptfoo.dev/docs/usage/command-line/) | Portable CLI/CI evals and red-team runs. | Policy pack runner. | Good runner for harness, prompt, and safety regression gates. |
| [OpenTelemetry](https://opentelemetry.io/docs/reference/specification/overview/) | Vendor-neutral trace, metric, log collection and export. | Adapter vocabulary. | Useful for cross-system trace references, not sufficient by itself for agent-quality evals. |
| [Helicone](https://www.helicone.ai/) | LLM gateway, request logging, cost/latency analytics, debugging, routing. | Adapter; profile/private binding. | Good gateway/observability adapter when teams want low-friction provider instrumentation. |
| [Infisical](https://infisical.com/docs/documentation/platform/identities/overview) | Secret storage, machine identities, least-privilege access, and audit-log references. | Private deployment binding plus `SecretRef`. | Strong enterprise secret binding. Gradient stores references, never values. |

## Minimum Subcontracts

### EvidenceRequirement

Names proof required before work can close.

```ts
type EvidenceRequirement = {
  id: string
  kind: "work-item" | "repo-gate" | "test" | "trace" | "review" | "approval" | "secret-access" | "rollback"
  required_for: "close" | "merge" | "promote" | "run" | "exception"
  description: string
  satisfied_by?: string[]
}
```

### TraceRef

Points to trace material without committing raw traces or private payloads.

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

### EvalResult

Records what was measured and where the evaluator output lives.

```ts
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
```

### PolicyOutcome

The gate verdict for a run.

```ts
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

### FeedbackRoute

Turns observations into next action without losing provenance.

```ts
type FeedbackRoute = {
  source: "policy" | "evidence" | "eval" | "trace" | "review" | "operator"
  classification: "bug" | "policy-gap" | "context-gap" | "harness-gap" | "workflow-gap" | "security"
  severity: "low" | "medium" | "high" | "critical"
  route: "backlog" | "profile" | "policy-pack" | "adapter" | "ignore"
  linked_work_item?: string
}
```

### SecretRef

Documents secret access without exposing secret values.

```ts
type SecretRef = {
  provider: string
  ref: string
  purpose: string
  identity_ref?: string
  audit_ref?: string
  redaction: "value-never-recorded" | "synthetic"
}
```

## Default Local Policy Path

Solo Gradient should work without SaaS:

1. `gradient capture <work-item>` writes a local run, context bundle, evidence
   packet, policy outcome, and feedback item.
2. `gradient eval` runs structural checks and synthetic fixtures.
3. `gradient trace status` detects local trace tooling such as Raindrop
   Workshop, but absence of a trace backend does not block simple work.
4. `gradient trace attach <evidence> <backend> <trace-id>` records a redacted
   `TraceRef` when traces matter.
5. `gradient close <work-item>` refuses closure until evidence exists and policy
   has enough proof.

`evals/gradient-quality-fixtures.json` is the first Policy-owned quality suite
for Gradient itself. It names the module, rationale, runner, command, and
summary for each deterministic quality gate. This keeps ad hoc regression
scripts inside a reusable Policy/Eval contract while leaving room for later
trace-backed, dataset-backed, or external-runner benchmarks.

This is intentionally filesystem-first. It gives an individual useful evidence
discipline before they adopt a hosted trace store, eval service, or secret
manager.

## Enterprise Path

Enterprise profiles should bind adapters instead of changing core semantics:

- secrets: Infisical or equivalent, machine identities, least-privilege scopes,
  rotation policy, audit log refs, and no secret values in Gradient;
- access control: profile-selected approval adapters and policy packs;
- audit logs: external immutable log refs linked from `PolicyOutcome.secret_refs`
  or deployment approval refs;
- trace retention: trace backend plus retention/redaction policy;
- eval gates: promptfoo/Langfuse/LangSmith/OpenAI/custom runners recorded as
  `EvalResult` entries;
- approvals: PR, ticket, change-management, or IAM approval refs;
- rollout: promotion rings, rollback trigger, and exception expiry.

The enterprise value is standardization without lock-in: every team produces the
same Gradient evidence and policy records while the organization chooses the
trace, eval, approval, and secret systems that satisfy its controls.
