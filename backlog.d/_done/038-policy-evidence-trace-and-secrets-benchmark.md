---
acceptance:
    - Gradient has a decision matrix for Raindrop Workshop, Langfuse, LangSmith, promptfoo, OpenTelemetry, Helicone, and Infisical.
    - The matrix classifies each concern as core contract, adapter, profile, policy pack, or private deployment binding.
    - Policy docs define minimum subcontracts for EvidenceRequirement, EvalResult, PolicyOutcome, FeedbackRoute, TraceRef, and SecretRef.
    - A default local policy path is proposed for solo use without requiring SaaS infrastructure.
    - Enterprise path names how secrets, access control, audit logs, trace retention, redaction, and approval workflows plug in.
evidence_required:
    - research memo with citations
    - docs diff or shaped follow-on context packet
    - validation output if docs or schemas change
id: 038-policy-evidence-trace-and-secrets-benchmark
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - docs/module-contracts.md
    - docs/evals.md
    - schemas/evidence-packet.schema.json
    - schemas/policy-outcome.schema.json
    - profiles/enterprise.yaml
status: done
title: Benchmark policy, evidence, trace, and secrets options
---

# Benchmark policy, evidence, trace, and secrets options

## Goal

Make POLICY the reason Gradient is meaningfully more serious than a good
harness: evidence packets, auditability, eval gates, trace-backed improvement,
secret discipline, and configurable autonomy.

## Problem

Policy currently owns approvals, evidence requirements, evals, telemetry,
feedback, audit, rollout gates, and autonomy levels. That is plausible as an
umbrella, but too broad unless the internal subcontracts are sharp. Tool choices
also need clear boundaries: Gradient should own the evidence and policy shape,
not become Raindrop, Langfuse, promptfoo, or Infisical.

## Shape

Research and shape a policy/evidence reference design:

- Raindrop Workshop: local agent trace debugger, replay, eval loop, coding-agent
  inspection.
- Langfuse/LangSmith/Helicone/OpenTelemetry: trace and observability backends.
- promptfoo/OpenAI eval patterns: local and CI-friendly eval gates, red-team
  probes, skill/harness regression tests.
- Infisical: secret storage, machine identities, access policy, audit logs, and
  approval workflows.

The output should name what belongs in Gradient core versus profile-selected
adapters and private deployment configuration.

## Research Notes

Raindrop Workshop is attractive for solo/local debugging because it runs locally,
streams tool/model timelines, supports replay, and is designed for coding agents
to inspect traces. Langfuse is broader: self-hostable observability, prompt
management, traces, datasets, experiments, and evals. promptfoo is attractive
for portable CLI/CI evals and red-team tests. OpenTelemetry gives a vendor-neutral
trace vocabulary. Infisical is relevant for enterprise secrets and machine
identity control.

## Non-Goals

- Do not commit real traces or secrets.
- Do not select one vendor as mandatory.
- Do not build a tracing UI inside Gradient.

