---
id: 019-add-gradient-native-feedback-intake
title: Add Gradient-native feedback intake
status: done
lifecycle_stage: Feedback
owner: gradient-core
acceptance:
- Add a Gradient CLI path for reporting operator dogfood feedback without hand-writing
  backlog files.
- The command writes a structured feedback record and routes it to a work item, eval
  case, standard/profile change, or rejected proposal.
- The feedback record captures module, classification, severity, expected behavior,
  actual behavior, evidence, route, owner, and status.
- Feedback can be promoted into backlog.d with generated frontmatter and a shaped
  body.
- Documentation explains when to use feedback intake versus direct work creation.
- Add a smoke test or fixture that reports feedback and verifies the generated feedback
  and backlog artifacts.
evidence_required:
- feedback command transcript
- generated feedback JSON
- generated or linked backlog item
- validation output
- documentation update
refs:
- docs/feedback-loop.md
- docs/module-contracts.md
- schemas/feedback-item.schema.json
- scripts/gradient.sh
- scripts/work.sh
---

# Add Gradient-native feedback intake

## Goal

Gradient should provide a native way for operators and agents to report dogfood friction at the moment it happens. The current path is too manual: identify a product issue, decide it belongs upstream, create a backlog item by hand, and hope the feedback record is consistent with the Feedback module contract.

The desired operator motion is closer to:

```sh
gradient feedback report \
  --module Work \
  --classification work-adapter \
  --severity high \
  --summary "gradient init rejects linked worktrees" \
  --expected "init accepts any valid git worktree" \
  --actual "init checks .git as a directory and fails in Codex worktrees" \
  --evidence "command output: target must be a git repository" \
  --route backlog
```

The command should produce a durable Feedback record and, when routed to backlog, a shaped `backlog.d/<id>-<slug>.md` item with acceptance criteria and evidence requirements.

## Non-Goals

- Do not build a hosted feedback service.
- Do not require GitHub Issues.
- Do not introduce a semantic workflow DSL around feedback routing.
- Do not replace `gradient capture`; feedback intake records friction, while capture records evidence for a work item and run.
- Do not store private transcripts or secrets in public-safe artifacts.

## Product Surface

Add a CLI surface under the existing global command:

```sh
gradient feedback report [flags]
gradient feedback list [--status open|routed|resolved|rejected|all]
gradient feedback show <id>
gradient feedback route <id> --to backlog|eval|docs|standard|reject
```

The first implementation can be intentionally small. A non-interactive command with required flags is enough; interactive prompting can come later.

## Required Record Shape

The existing `schemas/feedback-item.schema.json` is too thin for high-quality dogfood intake. Extend it or add a companion detail artifact so each report captures:

- reporter;
- timestamp;
- repo or deployment scope;
- profile;
- module: Harness, Work, Fleet, Policy, Context, Training, Deployment;
- lifecycle stage;
- classification;
- severity;
- expected behavior;
- actual behavior;
- reproduction steps;
- evidence links or snippets;
- public-safe redaction status;
- route;
- owner;
- status;
- linked work item, eval, docs page, or rejection rationale.

Keep the existing lightweight fields useful for reports and dashboards, but do not force the operator to compress the entire issue into a one-line `summary`.

## Routing Rules

`gradient feedback route <id> --to backlog` should create a `backlog.d` item with:

- a stable numeric ID;
- title from the feedback summary;
- `status: ready`;
- lifecycle stage inferred from module, with override support;
- acceptance criteria derived from expected behavior;
- evidence requirements derived from reproduction and route;
- a body containing Goal, Non-Goals, Oracle, Likely Files, Evidence, and Residual Risk.

Other routes can be simpler in the first slice:

- `eval`: create or append a fixture note under `evals/`.
- `docs`: point to the target doc and keep the feedback status `routed`.
- `standard`: point to a standards manifest or profile follow-up.
- `reject`: require a rationale and mark status `rejected`.

## Oracle

- A dogfood issue can be recorded through `gradient feedback report` without opening an editor.
- The generated feedback artifact validates against schema.
- Routing the feedback to backlog creates a readable, shaped backlog item.
- `gradient feedback list` shows the item and route.
- `gradient validate` includes feedback artifacts and linked backlog work without hand edits.
- Public-safe scanning still covers generated feedback text and evidence snippets.

## Likely Files

- `scripts/gradient.sh`
- `scripts/feedback.sh`
- `schemas/feedback-item.schema.json`
- `schemas/work-item.schema.json` only if work linking needs schema support
- `scripts/validate.sh`
- `docs/feedback-loop.md`
- `README.md`
- `evals/gradient-contracts.md`

## Why Now

This came directly from dogfooding Gradient while setting it up in a dogfood workspace. The operator asked whether the experience was clear and smooth, then had to instruct the agent to write discovered issues to the Gradient backlog. That instruction should not be bespoke. Gradient should make feedback reporting a first-class loop:

```text
Friction -> Feedback record -> Route -> Work/Eval/Docs/Standard -> Evidence -> Closure
```

Without a native intake path, the Feedback module exists mostly as an artifact emitted by evidence capture rather than a daily operator tool.

## Residual Risk

The first implementation should bias toward a boring local-file adapter. A polished interactive form, remote sync, or cross-repo feedback inbox would be useful later, but the immediate gap is the missing primitive: one command to report feedback and route it into durable Gradient work.
