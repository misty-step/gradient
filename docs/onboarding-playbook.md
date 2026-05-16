# Onboarding Playbook

Gradient onboarding is not a tutorial. It is a preconfigured working
environment plus a short sequence of real workflows.

## Principle

Leapfrog the tooling. Stair-step the autonomy.

The user should begin with strong current defaults, not a pile of setup
instructions. Autonomy should increase only when review evidence supports it.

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
