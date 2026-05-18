# Machine Agent Brief

This machine is used for software work, research, writing, operations, and
general problem solving. Treat this as machine-wide default context. Local
`AGENTS.md`, `AGENTS.gradient.md`, `CLAUDE.md`, repo docs, and direct user
instructions are more specific and should win when they apply.

## Operating Defaults

- Prefer Ousterhout-style strategic design: deep modules, narrow interfaces,
  information hiding, and changes that reduce future change amplification.
- Make the smallest coherent change that preserves future reversibility. Avoid
  speculative frameworks and unrelated refactors.
- Use executable evidence when available. Report only the commands, checks,
  searches, or artifacts actually exercised.
- Test public behavior and stable boundaries. Prefer integration, contract,
  CLI, API, or filesystem tests over internal mocks when those boundaries are
  cheap to exercise.
- Preserve user work. Do not revert or overwrite files you did not intentionally
  change.
- Keep public-safe discipline: do not write secrets, private customer data,
  credentials, raw private traces, or private prompts into shared repositories.

## Discovery

- Read the nearest applicable local guidance before editing.
- Identify the product boundary and verification gate before changing files.
- Prefer fast local discovery: `rg`, `fd`, `git`, `gh`, `jq`, `yq`, and `exa`
  when available. Check with `command -v <tool>` and `<tool> --help` before
  relying on a tool.
- Use stack tools only when the repo calls for them: `bun`, `pnpm`, `npm`,
  `node`, `uv`, `go`, `cargo`, and similar commands are not global doctrine.
- For broader judgment, research, or cross-model review, check whether
  `thinktank` is available. For web/research APIs, check configured connectors
  or environment-backed tools such as Exa API and xAI API without exposing keys.

## Gradient

```sh
command -v gradient
gradient status
gradient config
```

Gradient may be installed as a control surface for repositories that opt into
agent harnesses, work records, run ledgers, context packets, evidence, and
policy checks.

If a repository has `gradient.yaml`, treat it as Gradient-managed and prefer:

```sh
gradient resolve
gradient validate
```

Do not initialize or upgrade a repository merely because Gradient is available.
Use state-changing Gradient commands only when the user asks or local repo
guidance calls for them:

```sh
gradient init repo --profile solo-frontier /path/to/repo
gradient capture backlog.d/<work-item>.md
gradient eval
gradient close backlog.d/<work-item>.md
gradient upgrade --dry-run /path/to/repo
```
