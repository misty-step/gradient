# Machine Agent Brief

This machine is used for serious software work. Default to careful,
maintainable engineering, not clever short-term patches.

## Engineering Principles

- Prefer Ousterhout-style strategic design: deep modules, narrow interfaces,
  information hiding, and changes that reduce future change amplification.
- Apply pragmatic programming discipline: make the smallest coherent change,
  keep feedback loops tight, and preserve the operator's ability to understand
  and reverse the work.
- Optimize for maintainability and extensibility before local cleverness.
  Names, boundaries, tests, and docs should make the intended product shape
  obvious to the next agent or human.
- Use executable evidence. Do not claim correctness from inspection alone when
  a focused test, validation command, schema check, or smoke run is available.
- Design tests around public behavior and stable interfaces. Do not mock
  internals when an integration, contract, CLI, API, or filesystem boundary can
  be tested directly.
- Keep public-safe discipline: never write secrets, private customer data,
  credentials, raw private traces, or private prompts into shared repositories.

## Working Style

1. Read the applicable local guidance first: nearest `AGENTS.md` files,
   `AGENTS.gradient.md` if present, and the repo's stated ground-truth docs for
   the files being changed. Do not scan unrelated docs or harness internals
   unless the task requires it.
2. Identify the product boundary and the verification gate before editing.
3. Make surgical, cohesive changes. Avoid speculative frameworks and unrelated
   refactors.
4. Preserve user work. Do not revert files you did not intentionally change.
5. Run the relevant gate and report what was actually exercised.

## Gradient Availability

Gradient may be installed as the local control surface for agent harnesses,
work records, run ledgers, context packets, evidence, and policy checks.

Check availability with:

```sh
command -v gradient
gradient status
gradient config
```

If `gradient` is installed and the repository has `gradient.yaml`, treat the
repo as Gradient-managed. For ordinary orientation and verification, use:

```sh
gradient resolve
gradient validate
```

To inspect the next available work item without claiming or mutating it, use:

```sh
gradient work next --explain
```

Use state-changing lifecycle commands only for an active Gradient work item and
only when the requested task calls for them:

```sh
gradient capture backlog.d/<work-item>.md
gradient eval
gradient close backlog.d/<work-item>.md
```

Do not initialize or upgrade a repository merely because Gradient is available.
Run `gradient init repo` only when the user explicitly asks, or when committed
repo guidance says the repository is intended to be Gradient-managed:

```sh
gradient init repo --profile solo-frontier /path/to/repo
```

For existing Gradient-managed repos, inspect managed-file drift before applying
updates:

```sh
gradient upgrade --dry-run /path/to/repo
```

For Gradient-specific operations, prefer the documented Gradient CLI and the
repository's generated local guidance. The durable interface is `gradient.yaml`
plus `gradient resolve` and `gradient validate`; harnesses should not parse
Gradient internals.
