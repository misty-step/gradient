# Triad Loop

Use this pattern when a skill has enough uncertainty that one agent should not
both invent the plan and grade its own work.

## When To Use It

Use the triad for:

- new or materially changed skills, agents, repo guidance, profiles, schemas,
  policy packs, context contracts, and repo-tailoring flows;
- implementation work with real design choices or cross-module impact;
- changes that need a reviewer to challenge correctness, simplicity, evidence,
  or operator intent.

Do not use it for:

- one-command questions;
- mechanical formatting or typo fixes;
- read-only lookups with an obvious source of truth;
- work where the extra coordination costs more than the risk being reduced.

## Roles

| Role | Responsibility | Must Not Do |
|---|---|---|
| planner | Write the context packet: objective, non-goals, constraints, authority order, repo anchors, sequence, risks, and evidence oracle. | Implement or hide uncertainty. |
| executor | Build or patch only the scoped surface. In this repo the default named agent is `builder`; other runtimes may call it worker, implementer, or coder. | Redesign the plan without handing back a blocker. |
| critic | Attack the output against the context packet, correctness, depth, simplicity, craft, and evidence. | Rewrite the work or approve without checking evidence. |
| lead/operator | Integrate the result, resolve disagreements, decide whether to loop, ship, or stop. | Outsource final judgment to the subagents. |

## Skill Template

When a skill opts into the triad, include a short section like this:

```markdown
## Triad Use

Use the planner/executor/critic triad when the requested change affects the
skill contract, generated harness artifacts, policy/context/work/fleet module
boundaries, or any user-facing workflow.

Planner must produce:

- goal and non-goals;
- repo anchors and authority order;
- executor ownership boundary;
- executable evidence oracle.

Executor must:

- stay inside the ownership boundary;
- use the repo's normal edit/test workflow;
- report changed files and evidence.

Critic must:

- review cold against the planner packet;
- fail on missing evidence, module-boundary drift, unnecessary complexity, or
  unapproved scope growth;
- give concrete fixes for every blocker.

The lead agent/operator decides whether to accept, loop, or stop.
```

## Public-Safe Example

For a repo-initialization skill:

1. Planner reads the target repo guidance, manifests, tests, and existing
   harness files, then writes a context packet naming source-backed repo facts,
   project gate evidence, harness roots, and evidence required for safe
   initialization. Stack labels are descriptive facts, not permission to infer
   commands or doctrine.
2. Executor writes only the generated harness artifacts and `gradient.yaml`,
   preserving existing guidance and avoiding private local paths.
3. Critic compares the generated harness to the context packet and fails if it
   replaces the repo's real gate with Gradient's gate, duplicates richer local
   guidance, guesses a product gate from a package manifest alone, hardcodes a
   private path, or lacks validation output.
4. Lead agent/operator decides whether to commit the generated harness, loop on
   critique, or leave a work item for deeper adoption.

The loop ends only when the critic has no blockers and the requested executable
evidence has been gathered.
