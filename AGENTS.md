# AGENTS

Gradient is the local control plane for governed AI-assisted work. This repo is
the public Gradient product scaffold and dogfood workspace.

## Core Contract

Gradient defines five swappable modules:

- **Harness**: models, providers, tools, skills, agents, prompts, runtime defaults.
- **Work**: task sources, work graphs, leases, acceptance criteria.
- **Fleet**: run ledger, agent execution, artifacts, retries, orchestration.
- **Policy**: approvals, evidence requirements, evals, telemetry, feedback.
- **Context**: context packets, typed memory, provenance, freshness, permissions,
  citations.

Lifecycle invariant:

```text
Intent -> Work Graph -> Fleet Run -> Evidence -> Policy/Eval -> Feedback
```

Every feature should name the lifecycle stage it strengthens.

## Public-Safe Boundary

This repo may contain generic schemas, public-safe profiles, architecture docs,
adapter interfaces, repo-local harness assets, and synthetic fixtures.

This repo must not contain customer names, private repo names, credentials,
access tokens, meeting transcripts, proprietary implementation details,
company-specific configs, real customer backlogs, private prompts copied from
customer systems, secrets, or raw telemetry from real client runs.

Deployment-specific details belong in private profile repositories or ignored
local files such as `.gradient/sources.local.yaml`.

Consumer repositories should receive their own profile and policy guidance.
Do not copy this repo's public-safe product boundary into generated harnesses
unless the selected policy pack requires it.

## Ground Truth

- [README.md](README.md): repository overview and cold-start read order.
- [docs/decision-log.md](docs/decision-log.md): accepted product and
  architecture decisions.
- [docs/architecture.md](docs/architecture.md): lifecycle and module boundary.
- [docs/module-contracts.md](docs/module-contracts.md): stable module
  responsibilities and minimum contracts.
- [schemas/gradient.schema.json](schemas/gradient.schema.json): profile schema.
- [profiles/](profiles/): public-safe deployment profiles.
- [gradient.yaml](gradient.yaml): this repo's self-profile.
- [docs/harness-engineering.md](docs/harness-engineering.md): native default
  HARNESS structure and best practices.

When these conflict, accepted decisions and explicit schemas beat exploratory
docs. Do not silently change lifecycle semantics without updating
`docs/decision-log.md`.

## Invariants

- Base branch is `master`.
- Keep the repo public-safe unless an explicit decision changes that.
- Deployments vary by profiles, adapters, and policy packs; do not fork module
  semantics per customer.
- Prefer schemas, interfaces, and adapters over deployment-specific logic.
- Keep provider, task-system, runtime, telemetry, and retrieval quirks behind
  module adapters.
- Telemetry and evidence must share run IDs across the lifecycle.
- Do not hard-code private local paths in committed files.
- Any future implementation should deepen one lifecycle stage without collapsing
  the module boundary into a pass-through wrapper.

## Gate Contract

The load-bearing ship gate is `./scripts/validate.sh`, plus reviewer judgment
for lifecycle semantics in `docs/architecture.md` and `docs/module-contracts.md`
when docs change.

Do not claim tests, CI, deployment, or runtime verification exists unless the
exact command or artifact was actually exercised.

## Local Commands

Use these for local work:

```sh
./scripts/gradient.sh validate
./scripts/gradient.sh resolve
./scripts/gradient.sh capture backlog.d/<work-item>.md
./scripts/gradient.sh eval
./scripts/gradient.sh close backlog.d/<work-item>.md
./scripts/gradient.sh status --check
./scripts/gradient.sh init --profile solo-frontier /path/to/repo
./scripts/gradient.sh install-global
```

Harness inventory lives in `harness/default/manifest.json` and
`docs/harness-engineering.md`, not in this always-loaded file.
