# Context Packet: Gradient Solo MVP

## Goal

Make Gradient usable for one solo developer by turning the validated tracer
bullet into a repo-local governed work loop: choose a `backlog.d` item, capture
the local supervised run, produce Context/Evidence/Policy/Feedback artifacts,
run structural evals, and close work only when the gate passes.

## Lifecycle Stage Strengthened

This strengthens the full loop:

```text
Intent -> Work Graph -> Fleet Run -> Evidence -> Policy/Eval -> Feedback
```

The direct product step is moving from static fixture to repeatable local
workflow.

## Non-Goals

- Do not build a hosted service, dashboard, queue, scheduler, or TUI.
- Do not integrate GitHub Issues, Linear/Jira, Orbital, Olympus, Langfuse, or
  Promptfoo yet.
- Do not parse private agent transcripts.
- Do not claim the local supervised run record is an execution platform.
- Do not add private deployment context.

## Public-Safe Boundary

Generated artifacts must remain public-safe. They may record local repo paths,
git status/diff summaries, validation command output, and synthetic feedback.
They must not capture secrets, customer data, private transcripts, or raw model
conversation logs.

## Authority Order

1. `docs/decision-log.md`
2. `docs/architecture.md`
3. `docs/module-contracts.md`
4. `schemas/*.schema.json`
5. `AGENTS.md`
6. Current fixtures under `.gradient/`

## Alternatives

Minimal viable: command-line scripts over `backlog.d` and `.gradient` files.
This is lowest friction and enough for solo use.

Ideal: `gradient` CLI with interactive onboarding, plugin adapters, persistent
run capture, evaluator registry, and team/org profile promotion. This is too
large before the solo loop works.

Inverted assumption: collapse everything into Harness and keep only skills plus
AGENTS files. This is simpler but loses durable Work/Fleet/Policy/Context
records needed for governance and team rollout.

## Acceptance Criteria

- `scripts/capture-evidence.sh <backlog-item>` creates linked Fleet, Context,
  Evidence, Policy, and Feedback artifacts for a real work item.
- `scripts/eval-gradient.sh` runs structural evals for public-safe boundaries,
  evidence completeness, and context provenance.
- `scripts/close-work.sh <backlog-item>` moves a work item to
  `backlog.d/_done/` only when linked evidence and policy pass.
- `scripts/gradient.sh` exposes a small CLI wrapper for `validate`, `capture`,
  `eval`, and `close`.
- `./scripts/validate.sh` remains the load-bearing gate and validates the
  golden tracer bullet plus any generated artifacts.

## Delivered Commands

```sh
./scripts/gradient.sh validate
./scripts/gradient.sh capture backlog.d/002-gradient-solo-mvp.md
./scripts/gradient.sh eval
./scripts/gradient.sh close backlog.d/002-gradient-solo-mvp.md
```

The MVP work item has been captured, evaluated, and closed into
`backlog.d/_done/`.

## Evidence

- `./scripts/validate.sh` passes.
- A newly shaped MVP work item has generated evidence and policy artifacts.
- The docs name the commands a solo user can run.

## Implementation Sequence

1. Add this context packet and a `backlog.d` item for the solo MVP.
2. Generalize validation to discover all `.gradient` artifacts.
3. Add capture, eval, close, and CLI wrapper scripts.
4. Add red/green eval fixtures or structural eval output.
5. Run the gate and update README/AGENTS with usable commands.

## Risks And Rollback

Main risk: scripts become a premature platform. Keep them file-based and
replaceable. Rollback is deleting the scripts and generated artifacts while
retaining the schemas and tracer fixture.
