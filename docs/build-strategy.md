# Build Strategy

The serious architecture choice is:

1. Gradient as an integrator over existing systems.
2. Gradient as a new monorepo/reference implementation.

The current decision is **integrator now, build Gradient-owned contracts
quickly, monorepo only if evidence forces it**.

## Integrator Now

Gradient should start as a thin product/package boundary over:

- Spellbook for Harness;
- Orbital for Work;
- Olympus for Fleet;
- a new Context contract;
- Policy schemas and feedback routing.

Early Gradient should contain profiles, schemas, architecture docs, feedback
contracts, readout templates, and small glue scripts. It should implement thin
Gradient-owned contracts for Harness, Work, Fleet, Context, and Policy quickly,
then decide whether source repos remain backends, references, or get replaced.

## First Three Milestones

### Milestone 1: Integration Contract

Timebox: one week.

Define only the minimum stable contracts:

- Harness profile;
- Work graph;
- Fleet run/status;
- Context packet;
- Evidence/feedback record.

Success: one workflow runs end to end for one repo with trace artifacts.

This milestone should include at least one non-Orbital Work source, such as
`backlog.d/` or GitHub Issues, so the Work contract does not collapse into a
single source system.

### Milestone 2: Internal Pilot Slice

Timebox: two weeks.

Implement exactly two workflows:

- new engineer to first merged PR;
- bugfix/small feature to merge-ready PR.

Instrument:

- lead time;
- review minutes;
- rework rate;
- post-merge defects;
- exception count.

Success: weekly readout with baseline and next changes.

### Milestone 3: Governance And Release Gate

Timebox: two to three weeks.

Add change control for skills, playbooks, models, and policies:

- changelog;
- eval delta;
- rollout ring;
- rollback trigger;
- owner.

Success: at least one harness/profile change promoted through the gate with
measurable improvement.

Policy should arrive early enough to steer design. It is not a late enterprise
feature; it is how Gradient learns whether Harness, Work, Fleet, and Context
changes are better.

## Two-Week Pilot Path

The first pilot should produce value before the whole platform exists.

Week 1:

- choose one internal repository;
- define a base profile and one org-engineering profile;
- connect one Work adapter, even if it is only GitHub Issues or a Markdown
  backlog;
- run one manually supervised Fleet workflow;
- require evidence: branch, diff, tests, review notes, and exception log.

Week 2:

- repeat the same workflow with two more tasks;
- capture review minutes, rework, defects, and exceptions;
- file feedback against Harness, Work, Fleet, Policy, Context, or training;
- make one profile/harness change;
- run an eval or benchmark before and after that change.

The pilot is successful if it creates a weekly readout that changes behavior.
It does not need a polished UI.

## Switch Criteria: Integrator -> Monorepo

Move toward a new monorepo/reference implementation only if at least two of
these are true for two consecutive sprints:

- more than 30% of engineering time is cross-repo glue churn;
- a critical Gradient release is blocked more than 10 business days by upstream
  coupling;
- tenant isolation or compliance cannot be added cleanly in the split;
- the same boundary bug class repeats three or more times;
- pilot KPIs miss because architecture boundaries, not process quality, are the
  bottleneck.

If those are not true, keep hardening interfaces.

## Anti-Goals

- Do not fork Spellbook/Olympus per deployment.
- Do not assume Spellbook, Orbital, or Olympus are final simply because they are
  the first references.
- Do not create temporary abstractions without at least two real consumers.
- Do not build a client-facing UI beyond what is needed to inspect runs,
  evidence, and readouts.
- Do not let Gradient become a pass-through wrapper over provider quirks.
