# Onboarding Playbook

Gradient onboarding is not a tutorial. It is a preconfigured working
environment plus a short sequence of real workflows.

## Principle

Leapfrog the tooling. Stair-step the autonomy.

The user should begin with strong current defaults, not a pile of setup
instructions. Autonomy should increase only when review evidence supports it.

## Progressive Disclosure

Gradient should be useful at the first rung and explicit about every rung after
that:

| Level | Use When | Committed Surface |
|---|---|---|
| Harness | The team needs a shared agent harness before process machinery. | `gradient.yaml`, `.agents`, runtime bridges, repo scan, `AGENTS.md` or `AGENTS.gradient.md`. |
| Work | The team needs durable task records and acceptance criteria. | Harness plus `backlog.d`. |
| Evidence | Reviewers need reproducible proof before closing work. | Work plus `.gradient` evidence, policy outcomes, eval fixtures, and close rules. |
| Policy | The team needs standards and readiness gates. | Evidence plus readiness reports, feedback routing, standards, and eval policy. |
| Context/Fleet | The team is ready for richer context and supervised multi-run execution. | Policy plus context sources, trace references, fleet runs, and adapters. |
| Org Control Plane | Multiple teams need the same contracts with local variation. | Profile repositories, policy packs, standards manifests, and governed adapter configuration. |

The default repository init is Harness. The legacy solo loop and explicit
`--level evidence` init remain available for operators who already want the
full local Work/Evidence/Policy loop.

## Internal Team V1

Audience: a small engineering-heavy team adopting a shared AI operating
discipline.

Week 0 setup:

- install the base profile;
- connect one work source;
- connect one repo;
- define one approved harness;
- define one evidence packet;
- choose one fleet backend;
- create a feedback intake path.

First session:

- walk through the approved workflow;
- run one task with human supervision;
- inspect the evidence packet;
- file one feedback item;
- explain what would block higher autonomy.

First week:

- run three real tasks through the workflow;
- compare review effort against baseline;
- classify every exception;
- make exactly one harness/profile improvement;
- run the before/after eval.

## Enterprise Pilot

Audience: a larger organization with more bureaucracy, access control, and
heterogeneous systems.

Start narrower than the whole org:

- one engineering pod;
- one repo or repo family;
- one task system adapter;
- one approved context scope;
- one policy pack;
- one weekly readout.

Enterprise users need:

- clear access boundaries;
- auditability;
- evidence packets;
- escalation paths;
- training that explains the workflow, not generic prompting;
- a way to file friction without knowing which module is responsible.

## Workflow Ladder

Level 1: assistant helps draft plans, tests, and PR descriptions.

Level 2: assistant makes small supervised changes with required evidence.

Level 3: assistant runs longer tasks in Fleet with approval gates.

Level 4: assistant handles scheduled or headless maintenance tasks.

Level 5: assistant proposes harness/profile improvements from observed
feedback, but changes still pass eval and rollout gates.

## First Workflows

Start with workflows where the evidence is legible:

- first merged PR;
- bugfix with regression test;
- small feature with acceptance criteria;
- stale documentation repair;
- preflight check before opening a PR.

Do not start with ambiguous strategy work or broad refactors.

## Readout

The weekly onboarding readout should answer:

- What work moved through Gradient?
- What got faster?
- What got worse?
- What confused users?
- What did reviewers still have to fix?
- What context was missing?
- What policy blocked useful work?
- What should change next?
