# Context Packet: a dogfood workspace Init Hardening

## Goal

Make `gradient init` credible on an existing real repository, including Codex
linked worktrees, existing cross-harness skill topology, existing Markdown
backlogs, missing runtime dependencies, and first-class feedback intake.

The user outcome is: an operator can point Gradient at a dogfood workspace or a similar
repo, initialize it without topology debt, adopt existing work, report dogfood
friction through Gradient itself, and validate the result from a clean
environment.

## Lifecycle Stage Strengthened

- **Intent:** feedback intake turns observed friction into durable Gradient
  records.
- **Work Graph:** backlog adoption converts existing Markdown tickets into
  Gradient work without losing human-authored content.
- **Harness:** init extends the repo's existing harness topology instead of
  imposing `.agents/skills`.
- **Policy/Eval:** dependency bootstrap and regression fixtures make the gates
  trustworthy outside the author's machine.
- **Feedback:** feedback reports route to backlog, eval, docs, standards, or
  rejection.

## Non-Goals And Public-Safe Boundary

- Do not build a hosted installer, hosted feedback service, or remote sync.
- Do not require GitHub Issues, Linear, Orbital, or dogfood-workspace-specific code.
- Do not copy private dogfood workspace tickets, transcripts, repo internals, secrets, or
  raw telemetry into Gradient.
- Do not fork module semantics for a dogfood workspace. Use generic fixtures that reproduce
  the same shapes.
- Do not add a broad migration framework. Add the smallest durable adoption
  surface for numbered Markdown backlog tickets.

## Authority Order

1. `docs/decision-log.md`: profiles/adapters, not forks; public-safe core;
   first-pass local `backlog.d` support.
2. `docs/architecture.md`: lifecycle and stable module boundaries.
3. `docs/module-contracts.md`: Harness/Work/Policy/Feedback responsibilities.
4. `docs/feedback-loop.md`: feedback record shape and routing.
5. `schemas/*.schema.json`: profile, work item, feedback item, evidence packet.
6. `scripts/*.sh`: current local CLI implementation.
7. a dogfood workspace dogfood notes in `backlog.d/015` through `019`.

## Repo Anchors

- `scripts/init-workspace.sh`
- `scripts/resolve-harness.sh`
- `scripts/validate.sh`
- `scripts/work.sh`
- `scripts/gradient.sh`
- `schemas/feedback-item.schema.json`
- `schemas/work-item.schema.json`
- `docs/feedback-loop.md`
- `README.md`
- `backlog.d/015-support-linked-worktree-init.md`
- `backlog.d/016-tailor-init-to-existing-harness-topology.md`
- `backlog.d/017-make-backlog-adapter-adopt-existing-markdown.md`
- `backlog.d/018-declare-or-vendor-cli-runtime-dependencies.md`
- `backlog.d/019-add-gradient-native-feedback-intake.md`

## Alternatives

### Minimal viable: harden the existing shell CLI

Keep `scripts/gradient.sh` as the product surface. Fix Git root discovery, add
topology detection to `init-workspace.sh`, add `gradient work adopt`, add a
small dependency manifest and friendly dependency error, and add
`gradient feedback report/list/show/route`.

Failure mode: shell plus embedded command logic can become a shallow pile if logic is
duplicated across scripts.

Mitigation: move shared helpers only when a second caller exists. Keep
interfaces narrow: `init`, `work adopt`, `feedback`, `validate`.

### Ideal: extract a native Gradient workspace library

Create a small internal package for repository discovery, harness
topology, backlog parsing/adoption, feedback routing, and validation. Shell
entrypoints become thin wrappers.

Failure mode: premature library design slows down the first dogfood fix and
turns a practical init bug into framework work.

Mitigation: defer until `init`, `work`, and `feedback` share enough duplicated
logic to justify the module boundary.

### Inverted assumption: require greenfield Gradient repos only

Make `gradient init` fail unless the target repo has no existing harness or
backlog topology.

Failure mode: this contradicts the integrator-first decision and makes
Gradient unusable for the exact repos it is meant to govern.

Conclusion: reject. Gradient must adopt real repos.

## Acceptance Criteria

- `gradient init --profile solo-frontier <linked-worktree>` accepts a linked Git
  worktree whose `.git` is a file and prints the resolved Git root.
- `gradient init` detects `.agents/skills` plus `.claude/.codex/.pi` bridges and
  adds only missing Gradient-required skills/links.
- `gradient work adopt backlog.d` ignores non-ticket Markdown, adds frontmatter
  to numbered tickets without changing body content, maps common status values,
  and emits a conversion report.
- `gradient validate` ignores non-ticket backlog docs such as
  `backlog.d/README.md`.
- A fresh checkout has a documented bootstrap command for runtime dependencies,
  and missing dependencies fail with an actionable Gradient message instead of
  a traceback.
- `gradient feedback report` writes a structured feedback artifact.
- `gradient feedback route <id> --to backlog` creates a shaped backlog item
  with frontmatter, acceptance criteria, evidence requirements, and a readable
  body.
- `gradient feedback list/show` make reported feedback inspectable.
- `gradient validate` and `gradient eval` pass after the new fixtures are added.

## Evidence

Required evidence packet should include:

- linked-worktree reproduction fixture and passing init transcript;
- existing-harness-topology fixture and generated `gradient.yaml`;
- Markdown backlog adoption fixture, conversion report, and frontmatter diff;
- dependency bootstrap smoke from an isolated environment or clean shell;
- feedback report transcript and generated feedback JSON;
- routed feedback backlog item;
- validation output;
- eval output.

## Implementation Sequence

1. **Dependency bootstrap first.** Add a standard runtime manifest and a
   dependency preflight used by `validate`, `eval`, `work`, and future
   `feedback` commands. Document the bootstrap in `README.md`.
2. **Git root discovery.** Replace `.git` directory checks with
   `git rev-parse --show-toplevel`; print the resolved root.
3. **Harness topology detection.** Teach init to detect shared skill roots and
   bridge directories, then extend rather than duplicate them.
4. **Backlog adoption.** Add `gradient work adopt <dir>` and narrow validation
   to numbered ticket files plus `_done` numbered ticket files.
5. **Feedback intake.** Extend the feedback schema and add `scripts/feedback.sh`
   with report/list/show/route.
6. **Regression fixtures.** Add synthetic fixture repos under `examples/` or
   `tmp`-generated tests that exercise linked worktrees, existing harnesses,
   plain Markdown backlogs, and feedback routing.
7. **Capture and close.** Capture evidence for `015` through `019`, close each
   only after policy and validation pass.

## Risks And Rollback

- Risk: init becomes too clever and hard to reason about. Rollback by keeping
  detection output explicit and requiring no hidden mutation beyond printed
  create/preserve/add-link actions.
- Risk: backlog adoption corrupts human-authored tickets. Rollback by making
  adoption preserve body bytes and by producing a report before/after each file.
- Risk: feedback routing invents a workflow DSL. Rollback by supporting only
  local file routes with explicit command flags.
- Risk: dependency bootstrap increases setup burden. Rollback by documenting
  one standard command and keeping the dependency surface explicit.

## Strategic Read

The deep module here is **Workspace Adoption**: given a repo path, Gradient
discovers Git identity, harness topology, work source shape, and policy gate
readiness, then installs only the missing control-plane pieces. That interface
hides repo-specific mess and keeps callers from learning whether a repo uses a
normal clone, linked worktree, `.agents`, custom skill roots, or plain Markdown
tickets.

`Feedback Intake` is the second deep module: it turns friction into routed,
schema-checked records. It should be independent of init, but this dogfood
cluster proves it is needed immediately because otherwise every adoption
failure becomes hand-written backlog archaeology.
