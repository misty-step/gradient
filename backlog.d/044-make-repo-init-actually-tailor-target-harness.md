---
id: 044-make-repo-init-actually-tailor-target-harness
title: Make repo init actually tailor the target harness
status: ready
lifecycle_stage: Harness
module: Harness
labels:
  - init
  - tailoring
  - harness
  - readiness
dependencies:
  - 031-rebuild-repo-init-as-tailor-quality-harness-synthesis
  - 033-model-gradient-as-progressive-disclosure-ladder
  - 041-simplify-harness-primitive-inventory
acceptance:
  - "`gradient init --profile solo-frontier <repo>` detects common target-repo
    signals including `mix.exs`, nested package manifests, `dagger.json`,
    existing `bin/validate`, existing AGENTS/CLAUDE guidance, and repo-local
    harness roots."
  - Generated repo guidance names the target repository's actual stack,
    verification gate, critical invariants, module boundaries, and narrow test
    idioms when those are already documented in the repo.
  - Init does not replace a target repo's documented product gate with
    `gradient validate`; Gradient validation is layered as the Gradient harness
    gate, not advertised as the product correctness gate.
  - Init does not vendor Gradient implementation source, schemas, profiles,
    eval fixtures, or Go module files into a target repo unless the selected
    adoption level explicitly requires that payload and the operator confirms
    it.
  - When a target repo already has a richer harness than Gradient can synthesize,
    init preserves it, projects only minimal Gradient discovery glue, and files
    a remediation item instead of generating shallow duplicate guidance.
  - Existing backlog items, especially archived/done items, are not mass-mutated
    with frontmatter during a default harness init unless the operator explicitly
    asks to adopt the backlog adapter.
  - A regression fixture proves that a Phoenix/Elixir service with Dagger,
    `bin/validate`, existing AGENTS guidance, and repo-local skills receives a
    materially bespoke scaffold rather than a generic Gradient default.
evidence_required:
  - failing before-fix init transcript against a synthetic external repo
  - generated `AGENTS.gradient.md` or equivalent after-fix diff
  - generated repo-scan artifact showing detected languages, manifests, and
    commands
  - ThinkTank fixture or transcript showing an existing `.agent/skills` harness
    is adopted instead of shadowed by generic `.agents/skills` content
  - diff proving default init avoids vendoring Gradient core payloads
  - validation output
  - regression fixture output
refs:
  - cmd/gradient/init.go
  - scripts/init-workspace.sh
  - scripts/upgrade-workspace.sh
  - docs/harness-engineering.md
  - docs/onboarding-playbook.md
  - profiles/solo-frontier.yaml
  - schemas/harness-resolution.schema.json
---

# Make repo init actually tailor the target harness

## Goal

Make `gradient init` produce a repository-specific harness that helps agents
work in the target repository, instead of mostly copying Gradient-native
defaults and adding shallow discovery text.

## Problem

After the global CLI compile failure was fixed, `gradient init --profile
solo-frontier <repo>` ran successfully against a real external service
repository. The command completed and `gradient validate` passed, but the
result did not look like a bespoke harness for that repository.

The target repository already had strong agent guidance and repo-local skills.
Its docs clearly described:

- a Phoenix/Elixir core service;
- SQLite operational constraints;
- a Dagger-backed `./bin/validate` gate;
- narrow `mix test ... --trace --max-failures 3` workflows;
- API contract files and router/auth boundaries;
- critical invariants such as single-writer DB access, pure state-machine
  transitions, RFC 9457 error responses, scoped API keys, and stable webhook
  payloads;
- deployment and monitoring surfaces.

A separate ThinkTank field report showed the same class of failure against an
Elixir CLI repository with an existing mature harness. That target already had:

- an Elixir application with `mix.exs` and `mix.lock`;
- an escript CLI and bench launcher;
- a Dagger-backed merge-readiness gate at
  `./scripts/with-colima.sh dagger call check`;
- repo-local skills under `.agent/skills`;
- bridge symlinks from `.claude/skills`, `.codex/skills`, and `.pi/skills`;
- documented module boundaries for CLI, bench resolution, Pi subprocess
  execution, artifacts, trace logs, and review planning/replay.

Init completed and `gradient validate` passed, but the generated scaffold was
not semantically fit:

- `AGENTS.gradient.md` reported `Languages: -`.
- `.gradient/init/repo-scan.json` had `"languages": null`,
  `"package_manifests": null`, and `"commands": null`.
- The generated `repo-guide` repeated `languages: -` and omitted `mix`,
  Dagger, Pi, benches, artifacts, and the thin-launcher boundary.
- Generated `.agents/skills/ci`, `.agents/skills/qa`, `.agents/skills/demo`,
  `.agents/skills/implement`, and `.agents/skills/code-review` content
  described Gradient's own docs/schema/profile repository rather than
  ThinkTank's Elixir CLI.
- The init created a second `.agents/skills` root while the existing bridges for
  core skills still pointed at `.agent/skills`, leaving the harness split
  instead of intentionally adopted.
- Existing backlog items were given placeholder Gradient frontmatter instead of
  preserving or deriving meaningful acceptance criteria.

This ThinkTank case is important because the target already had high-quality
agent guidance. In that situation, Gradient should prefer a minimal projection
and a remediation item over duplicating lower-fidelity guidance.

Gradient init preserved many existing files, but the generated Gradient-specific
scaffold mostly failed to ingest or restate that knowledge.

## Observed Behavior

The generated repo scan reported only high-level signals:

```json
{
  "ci": [".github/workflows"],
  "commands": null,
  "docs": ["README.md", "AGENTS.md", "CLAUDE.md", "docs"],
  "harness": [".agents", ".claude", ".codex"],
  "languages": null,
  "package_manifests": null,
  "readiness_hints": ["Declare test, lint, or validation commands."]
}
```

This was wrong or incomplete. The target repo had obvious local signals such as:

- root `mix.exs`;
- nested SDK `mix.exs`;
- `dagger.json`;
- nested Dagger `package.json`;
- root `./bin/validate`;
- existing AGENTS/CLAUDE instructions that name the real gate and stack.

The generated repo guidance then described:

- repository name;
- a generic docs list;
- `gradient validate` as the verification command;
- no detected languages;
- no package manifests;
- no target-specific product invariants.

The generated repo-workflow skill was similarly generic:

- read docs;
- run `gradient resolve`;
- run `gradient validate`;
- log improvements as work items.

That is useful Gradient discovery glue, but it is not tailored enough for an
agent to work safely in a mature target repo.

## Over-Broad Scaffold

Default init also created a large amount of Gradient-native payload in the
target repository:

- Gradient CLI source under `cmd/gradient`;
- `go.mod` and `go.sum` for Gradient;
- schemas;
- profiles;
- standards;
- eval fixtures;
- harness defaults;
- scripts;
- `.gradient` runtime artifacts;
- bridge skills and agents;
- a local `bin/gradient`.

For a repo that already has a strong harness and an unrelated product stack,
this feels like vendoring Gradient into the target repo, not initializing a
small governed harness layer.

The payload may be appropriate for a high adoption level, but it is too much for
default `solo-frontier` repo initialization unless the product contract says
that level explicitly commits Gradient's core runtime into every target repo.

## Backlog Mutation Concern

Init also adopted existing backlog Markdown by adding Gradient frontmatter to
active and archived work items. That may be appropriate for an explicit
`gradient enable work` or `gradient adopt backlog` operation, but it is risky as
part of default harness initialization:

- archived work becomes noisy;
- historical artifacts are mutated even though no product work changed;
- the init diff becomes large and harder to review;
- the operator cannot easily separate "install discovery harness" from "adopt
  Gradient's work adapter."

## Expected Behavior

For default repo init, Gradient should first produce a small, accurate,
repo-specific harness projection:

1. Detect target language and package manifests.
2. Detect documented verification commands and preserve their hierarchy.
3. Read existing AGENTS/CLAUDE guidance deeply enough to extract critical
   invariants, module boundaries, and testing idioms.
4. Generate repo guidance that points agents to the existing product gate first
   and Gradient's harness validation second.
5. Preserve existing high-quality harness assets rather than duplicating them
   with shallow generic skills.
6. Keep Work/Evidence/Policy adoption separate unless the chosen adoption level
   explicitly includes those modules.

If Gradient cannot confidently tailor the target repo, it should say so and
write a focused remediation item instead of producing a generic scaffold that
looks authoritative.

## Concrete Product Rule

Gradient should distinguish these outputs:

- **Discovery glue:** minimal files that tell agents Gradient exists and how to
  run `gradient status`, `gradient resolve`, and `gradient validate`.
- **Tailored harness:** repo-specific AGENTS guidance, skills, agents, and
  bridges grounded in target evidence.
- **Managed Gradient runtime:** scripts, schemas, profiles, eval fixtures, Go
  command source, and policy/evidence machinery.
- **Work adoption:** frontmatter migration, backlog adapter metadata, capture,
  close, and evidence requirements.

Default init should not blur all four into one large write.

## Fixture Shape

Add a synthetic external repo fixture with:

- `mix.exs`;
- nested `sdk/mix.exs`;
- `dagger.json`;
- nested CI package manifest;
- `bin/validate`;
- `.github/workflows`;
- existing `AGENTS.md` and `CLAUDE.md` containing a stack overview, hard
  invariants, gate contract, and narrow test commands;
- existing `.agents/skills`, `.claude/skills`, and `.codex/skills` bridges;
- active and archived `backlog.d` items.

The assertion should not require the exact words from the fixture docs, but it
should prove that generated guidance mentions the detected stack, product gate,
and at least several documented invariants. It should also prove that default
init does not mass-mutate archived backlog items or vendor Gradient core runtime
payload unless that behavior is explicitly selected.

## Non-Goals

- Do not remove Gradient's ability to initialize a full native control-plane
  repo.
- Do not block simple repos from getting a useful default harness.
- Do not require an LLM call for every init if deterministic detection is enough.
- Do not mutate product code during init.

## Risks

- Shallow generated guidance can be worse than no generated guidance because
  agents may trust it over richer existing repo instructions.
- Over-broad init diffs make Gradient feel invasive and hard to adopt.
- Replacing the product gate with `gradient validate` can create false
  confidence: the harness validates while the target application remains
  untested.
- Mass backlog adoption during init makes it hard to review or revert the
  actual harness change.

## Implementation Notes

Start by tightening deterministic repo scanning. The missed signals in this
case are simple filesystem facts, not deep semantic inference:

- walk at least two levels for package manifests;
- detect executable `bin/validate` and common `bin/*` gate wrappers;
- parse existing AGENTS/CLAUDE headings for stack, gates, invariants, and
  workflow skills;
- classify existing harness quality before writing duplicate skills.

Then split init into smaller explicit modes or levels. A good default output for
a mature repo might be only:

- `gradient.yaml`;
- minimal Gradient discovery guidance;
- `.gradient/harness/resolution.json`;
- one remediation backlog item if tailoring confidence is low.

Full Gradient runtime vendoring and backlog adoption should be opt-in or tied to
an explicit adoption level with a clear preflight diff.
