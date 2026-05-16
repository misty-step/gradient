# Feedback Loop

Gradient must include feedback and issue filing as a first-class governance
surface. Raw GitHub issues in an upstream repo are useful during dogfood, but
they do not scale as the only intake path.

## Feedback Record

Every feedback item should capture:

- reporter;
- deployment/profile;
- customer/project/repo scope;
- module: Harness, Work, Fleet, Policy, Context;
- workflow stage;
- expected behavior;
- actual friction/failure;
- evidence links;
- severity;
- classification;
- routing decision;
- owner;
- resolution status.

## Classifications

- `bug`;
- `missing-standard`;
- `new-skill`;
- `eval-case`;
- `training-gap`;
- `context-miss`;
- `retrieval-stale`;
- `policy-gap`;
- `fleet-runtime`;
- `work-adapter`;
- `client-specific-config`.

## Routing

- **Harness issue:** reusable skill, prompt, model/provider, gate, or harness
  improvement. Usually routes to Spellbook.
- **Work issue:** task adapter, workflow graph, queue, lease, or status
  semantics. Often routes to Orbital.
- **Fleet issue:** execution runtime, headless agent, run ledger, retries,
  dead letters, secrets, or observability. Often routes to Olympus.
- **Context issue:** source adapter, memory extraction, permissions, stale data,
  citation, or retrieval failure.
- **Policy issue:** approval rule, eval, telemetry, evidence, release gate, or
  autonomy threshold.
- **Training issue:** user did not know the approved path.
- **Deployment-local config:** should stay in the private profile, not upstream.

## Dogfood Examples

Recent enterprise-user dogfood surfaced four reusable harness issues:

- world-class PR preparation workflow;
- mergeability and external-status preflight;
- multi-PR subagent orchestration;
- durable session-to-work-log capture.

Those likely belong upstream in the harness library. Gradient should own the
classification and routing process that decides that.

## Weekly Review

Run a short weekly exception review:

- What confused users?
- What slowed them down?
- What did agents get wrong?
- What evidence was missing?
- What should become a standard, skill, eval, adapter fix, or profile change?

Every complaint should become one of:

- benchmark/eval case;
- standard/profile change;
- upstream issue;
- training/onboarding update;
- rejected proposal with rationale.

## Local Feedback CLI

Use feedback intake when an operator sees friction but has not yet shaped the
work. Use direct `backlog.d` work creation when the desired fix, acceptance
criteria, and evidence are already clear.

```sh
gradient feedback report \
  --module Work \
  --classification work-adapter \
  --severity high \
  --summary "gradient init rejects linked worktrees" \
  --expected "init accepts any valid git worktree" \
  --actual "init checked .git as a directory" \
  --evidence "command output captured locally" \
  --route backlog
```

The command writes `.gradient/feedback/<id>.json`. Routing to `backlog` creates
a shaped numbered `backlog.d` work item and links the feedback record to it.
