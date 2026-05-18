# Gradient

[![CI](https://github.com/misty-step/gradient/actions/workflows/ci.yml/badge.svg)](https://github.com/misty-step/gradient/actions/workflows/ci.yml)

Gradient is an opinionated operating package for governed AI-assisted work.

It defines a stable interface across five swappable modules:

- **Harness** — models, providers, tools, skills, prompts, and runtime defaults.
- **Work** — task sources, issue trackers, backlogs, queues, and work graphs.
- **Fleet** — mandatory run ledgers first; optional local, hosted, scheduled,
  and headless orchestration later.
- **Policy** — approvals, permissions, evidence, evals, telemetry, and feedback.
- **Context** — cited context packets, systems-of-record ingest, typed memory,
  retrieval, and freshness.

The goal is one package that can serve a solo operator, a small engineering team,
and a large enterprise without forking the system. Deployments vary by profile and
adapter, not by changing module semantics.

## Current Status

This repository is a public-safe scaffold with a first functional solo loop.
It intentionally contains no company-specific, customer-specific, or secret
material.

Validate the current workspace with:

```sh
./scripts/gradient.sh validate
```

Gradient's command surface is implemented in Go. The shell files under
`scripts/` are compatibility shims that dispatch to `cmd/gradient`.

The validation gate checks profile YAML, JSON schemas, harness bridges, and one
golden workflow that links Work, Harness, Fleet, Context, Evidence, Policy/Eval,
and Feedback.

## Solo MVP Loop

Gradient is configured to work on itself through the committed
`gradient.yaml` and committed repo-local harness. This repository is the
dogfood example: Gradient's initialized `.agents`, `.claude`, `.codex`, `.pi`,
`harness`, and `.gradient/harness` artifacts are shared project infrastructure,
not user-local scratch state. The self-profile uses the Gradient-native harness
layer, `backlog.d` Work adapter, local supervised Fleet records, repo-doc
Context bundles, structural evals, and `.gradient` evidence/policy/feedback
artifacts.

Resolve the harness from the self-profile with:

```sh
./scripts/gradient.sh resolve
```

Gradient can be used for a local solo workflow backed by `backlog.d` and
`.gradient` artifacts:

```sh
./scripts/gradient.sh validate
./scripts/gradient.sh work next --explain
./scripts/gradient.sh work claim <id> local-operator
./scripts/gradient.sh readiness
./scripts/gradient.sh capture backlog.d/<work-item>.md
./scripts/gradient.sh eval
./scripts/gradient.sh close backlog.d/<work-item>.md
```

`backlog.d` items are plain Markdown with frontmatter for status, lifecycle
stage, acceptance criteria, required evidence, optional module/labels,
dependencies, owner, and source reference. Local `backlog.d` items are
authoritative for the solo loop. When a GitHub Issue, Orbital item, or other
tracker owns the work, Gradient records that external source for context and
evidence, but it does not mutate source-tracker status through the local
Markdown adapter. Unknown non-Gradient `source.type` values are treated as
external by default.

Report dogfood friction before it is shaped work:

```sh
./scripts/gradient.sh feedback report \
  --module Work \
  --classification work-adapter \
  --severity high \
  --summary "gradient init rejects linked worktrees" \
  --expected "init accepts any valid git worktree" \
  --actual "init checked .git as a directory" \
  --evidence "command output captured locally" \
  --route backlog
```

The loop records a local supervised run, cited context bundle, evidence packet,
policy verdict, and feedback item. Closing a work item is refused unless linked
evidence exists, policy passes, and the validation gate passes.

`gradient readiness --route backlog` produces a public-safe readiness report for
the current repository and can route remediation work into `backlog.d/` without
directly modifying product code.

To start another git repository with the smallest useful Gradient harness:

```sh
gradient init repo --profile solo-frontier /path/to/repo
```

That default is intentionally harness-only. It inspects the repository, writes
`.gradient/init/repo-scan.json`, preserves existing `AGENTS.md` by writing
`AGENTS.gradient.md` when needed, commits the native harness projections, and
records `harness.adoption_level: harness` in `gradient.yaml`. Use this when the
team mostly needs Codex/Claude plus consistent repo guidance.

To seed the fuller solo loop with `backlog.d`, evidence capture, eval fixtures,
and close rules:

```sh
gradient init repo --profile solo-frontier --level evidence /path/to/repo
```

The legacy command `gradient init --profile solo-frontier /path/to/repo` remains
an alias for the evidence-level solo loop. Generated harness and profile files
are meant to be committed so every contributor's agent sees the same contract.
Local-only bindings stay limited to private source config, demo output, and
other ignored deployment-specific artifacts. Spellbook is optional: teams can
select it or another primitive library explicitly when it satisfies the Gradient
HARNESS contract.

## Adoption Ladder

Gradient uses progressive disclosure so it can be useful before it becomes a
control plane. The architecture lifecycle is stable, but it is not the adoption
order.

- **Harness**: committed `AGENTS` guidance, `.agents` skills/agents, bridges,
  `gradient.yaml`, harness resolution, and repo scan.
- **Assurance**: adds a reviewer-ready evidence packet with external work
  reference, lightweight run record, cited context note, validation transcript,
  risks, unverified claims, and policy sufficiency verdict.
- **Work**: adds `backlog.d` work records or normalized external work items
  with acceptance criteria.
- **Policy**: adds readiness, eval gates, feedback routing, standards, and
  evidence sufficiency checks.
- **Context**: adds cited run-specific source material with provenance,
  freshness, and permission labels.
- **Run Ledger**: adds local Fleet run records, artifacts, status, trace
  references, and operator metadata without requiring managed dispatch.
- **Fleet**: adds managed local, hosted, scheduled, or headless agent execution.
- **Org Control Plane**: adds profile repositories, policy packs, adapters,
  dashboards, and rollout governance.

The practical rule: stay at Codex or Claude plus a committed harness when shared
agent guidance is enough. Use Gradient when the repo needs reproducible
evidence, acceptance-linked closure, policy gates, a way to compare harness
changes, reusable run context, or managed multi-agent execution. Ratchet upward
when the next layer removes more coordination cost than it adds.

To update an already initialized repository from the current Gradient checkout:

```sh
gradient upgrade --dry-run /path/to/repo
gradient upgrade --apply /path/to/repo
```

Upgrade is manifest-managed. It updates only Gradient-owned scripts, schemas,
profiles, standards, evals, and copied harness skills whose target files have
not changed since the last manifest. Repo-owned state such as `gradient.yaml`,
`backlog.d`, private context config, evidence, policy, and run artifacts is
preserved. Local edits to managed files are reported as conflicts instead of
being overwritten.

Install the global command with:

```sh
./scripts/gradient.sh install-global
```

That creates `~/.local/bin/gradient` and `~/.gradient/config.yaml`. From an
initialized repo, `gradient resolve`, `gradient validate`, `gradient capture`,
`gradient eval`, and `gradient close` operate on the current repo. `gradient
init`, `gradient install-global`, and `gradient config` operate from the core
Gradient checkout.

The global install also refreshes a managed block in `~/.gradient/AGENTS.md`
from `docs/gradient-machine-brief.md`. That brief is general machine guidance
for coding agents, with Gradient discovery included as one tool on the machine.
User-authored text outside the managed block is preserved. Check that state with:

```sh
gradient status --check
```

## Design Doctrine

Gradient follows one lifecycle:

```text
Intent -> Work Graph -> Fleet Run -> Evidence -> Policy/Eval -> Feedback
```

Every module should have complex internals and a simple interface. A caller
should be able to swap a task system, agent runtime, vector store, model
provider, or observability backend without learning that backend's private
shape.

## Repository Shape

```text
docs/
  architecture.md       # module boundaries and lifecycle
  background.md         # why this exists, local and external evidence
  build-strategy.md     # integrator-now plan and monorepo switch criteria
  context-engine.md     # typed memory / retrieval design
  decision-log.md       # accepted product and architecture decisions
  evals.md              # benchmarks and promotion gates
  experimentation-roadmap.md # provisional bindings and eval-driven next steps
  feedback-loop.md      # issue and feedback intake/routing
  harness-engineering.md # native default HARNESS structure
  module-contracts.md   # stable module responsibilities and data contracts
  naming.md             # naming rationale and alternatives
  onboarding-playbook.md # first internal and enterprise rollout path
  policy-evidence-reference.md # policy/evidence/trace/secrets adapters
  ownership.md          # publication and IP guidance
  reference-systems.md  # Spellbook, Olympus, Ramp, and external references
  source-dependencies.md # initial source repos for Harness, Work, and Fleet
profiles/
  base.yaml             # public-safe base profile
  solo-frontier.yaml    # local power-user profile
  org-engineering.yaml  # small-team profile
  enterprise.yaml       # stricter enterprise profile
backlog.d/
  001-gradient-tracer-bullet.md # first Work fixture
.gradient/
  harness/              # committed repo-specific Harness resolution
  context/              # Context bundle fixture
  runs/                 # local supervised Fleet run fixture
  evidence/             # Evidence packet fixture
  policy/               # Policy/Eval outcome fixture
  feedback/             # Feedback item fixture
schemas/
  gradient.schema.json  # profile schema
  *.schema.json         # tracer-bullet module schemas
scripts/
  validate.sh           # load-bearing validation gate
  resolve-harness.sh    # derive harness resolution from gradient.yaml
  gradient.sh           # local solo workflow wrapper
  install-global.sh     # install the global gradient command and user config
  status.sh             # report global install and harness discovery state
  capture-evidence.sh   # generate run/context/evidence/policy/feedback
  eval-gradient.sh      # structural evals and benchmarks
  close-work.sh         # close passing work into backlog.d/_done/
  init-workspace.sh     # seed another git repo with the solo loop
  upgrade-workspace.sh  # update managed assets in an initialized repo
gradient.yaml.example   # minimal full profile example
gradient.yaml           # Gradient's self-profile
```

## Naming

Gradient is the current codename. The module names are deliberately plain and
weighted: Harness, Work, Fleet, Policy, Context.

## Source Context

This repo is intended to be self-contained for public-safe product and
architecture context. Private deployment context, customer-specific configs, and
real telemetry belong outside this repository.

For a cold start, read in this order:

1. `docs/background.md`
2. `docs/decision-log.md`
3. `docs/architecture.md`
4. `docs/module-contracts.md`
5. `docs/build-strategy.md`
6. `docs/source-dependencies.md`
7. `docs/experimentation-roadmap.md`
