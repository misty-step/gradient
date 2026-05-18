---
acceptance:
    - '`gradient init repo` distinguishes system setup from repository initialization.'
    - Repository initialization inspects the target repo with bounded fanout before writing harness artifacts.
    - The generated harness includes repo-specific persistent guidance, workflow skills, bridge projections, and agent definitions grounded in repo evidence.
    - Init preserves existing harness topology and writes planned improvements as work items instead of silently changing product code.
    - A synthetic fixture proves that the generated harness is repo-specific, not a static copy of the Gradient default harness.
evidence_required:
    - init transcript against a fixture repo
    - generated harness diff
    - validation output
    - eval output
id: 031-rebuild-repo-init-as-tailor-quality-harness-synthesis
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - README.md
    - docs/harness-engineering.md
    - docs/onboarding-playbook.md
    - cmd/gradient/main.go
    - harness/default/manifest.json
status: done
title: Rebuild repo init as Tailor-quality harness synthesis
---

# Rebuild repo init as Tailor-quality harness synthesis

## Goal

Replace static repository seeding with an agent-friendly initialization flow
that meets or exceeds the old Spellbook Tailor quality bar. A repository should
come out of `gradient init repo` with a harness that understands that repo's
actual architecture, commands, workflows, risks, and documentation.

## Problem

Gradient is replacing Spellbook as the operating surface for harness
engineering. The current `gradient init` flow seeds a useful static harness and
managed files, but it does not yet perform the Tailor job: study the repository,
fan out focused investigations, synthesize repo-specific guidance, choose or
generate relevant skills, and leave concrete improvement work behind.

## Shape

Split initialization into two product surfaces:

- `gradient init system`: install or refresh the machine-level Gradient command,
  global discovery guidance, and user/team/org defaults.
- `gradient init repo`: initialize the current repository with a tailored,
  committed harness and optional Gradient modules.

Repository initialization should run a bounded research plan:

1. Read repo docs and existing harness files.
2. Detect languages, package managers, test/build/lint commands, deployment
   surfaces, module boundaries, and work-tracking conventions.
3. Fan out read-only investigations for architecture, testing/CI, docs/onboarding,
   code organization, and agent-readiness risks.
4. Synthesize `AGENTS.md` or `AGENTS.gradient.md`, `.agents/skills`, agent
   definitions, harness bridges, and `gradient.yaml`.
5. Log non-harness product/codebase improvements as `backlog.d` work items.

## Non-Goals

- Do not require external Spellbook.
- Do not make repository init edit product code beyond committed harness and
  Gradient scaffolding.
- Do not hide generated harness decisions in private local state.
- Do not require teams to adopt Work/Fleet/Policy/Context on day one.

## Alternatives

Minimal viable: make `gradient init repo` a two-pass static analyzer plus one
lead-agent synthesis step. This is simple and deterministic, but may miss deep
repo nuance.

Ideal: run a managed multi-agent Tailor flow with explicit research lanes,
evidence packets, and operator review before writing. This gives higher quality
but risks making first setup feel heavy.

KISS fallback: provide `gradient harness seed` as the static opinionated starter
kit for users who only want Codex plus a good harness.

## Risks

- Init becomes slow and intimidating.
- Generated guidance overfits a single snapshot of the repo.
- Fanout produces plausible but wrong claims.
- Teams mistake readiness recommendations for authorized code changes.

## Implementation Notes

Use progressive disclosure. Default to a fast, harness-only init. Offer deeper
analysis as `--tailor`, `--readiness`, or an interactive/agent-guided upgrade
step.
