---
acceptance:
    - gradient status, gradient config, and gradient init run from an external repository without Go compile errors.
    - Global shim dispatch preserves the contract that init, install-global, config, and help are served by the core Gradient checkout.
    - gradient init --profile solo-frontier either initializes the target repo or returns an actionable runtime error after the CLI binary starts.
    - The regression is covered by a fast command smoke test that catches unused imports or equivalent build failures before install.
    - The smoke test includes at least one external-repo invocation so the global install path is exercised, not only ./scripts/gradient.sh from the Gradient repo root.
evidence_required:
    - failing transcript before fix
    - passing gradient status transcript from an external repo
    - passing gradient config transcript from an external repo
    - passing or intentionally bounded gradient init --profile solo-frontier transcript against a fixture repo
    - validation output
id: 034-fix-global-gradient-cli-compile-failure
lifecycle_stage: Feedback
owner: gradient-core
refs:
    - bin/gradient
    - scripts/gradient.sh
    - cmd/gradient/main.go
    - cmd/gradient/readiness.go
    - cmd/gradient/init.go
    - scripts/test-progressive-init.sh
    - scripts/test-readiness-report.sh
status: done
title: Fix global Gradient CLI compile failure
---

# Fix global Gradient CLI compile failure

## Goal

Restore the global Gradient CLI so agents can discover Gradient availability,
inspect configuration, and initialize repositories from outside the Gradient
checkout.

## Problem

The installed global `gradient` command is currently present on `PATH`, but
basic commands fail before Gradient can do any useful work. This breaks the
machine brief contract for downstream repositories, where agents are told to
start with:

```sh
command -v gradient
gradient status
gradient config
```

In an external repository that does not yet have `gradient.yaml`, the command is
found, but `status`, `config`, and `init` all fail at Go compile time:

```text
# github.com/misty-step/gradient/cmd/gradient
cmd/gradient/readiness.go:8:2: "os/exec" imported and not used
cmd/gradient/readiness.go:818:16: undefined: docsContaining
cmd/gradient/readiness.go:832:16: undefined: repoFilesContaining
cmd/gradient/readiness.go:855:16: undefined: docsContaining
cmd/gradient/readiness.go:869:16: undefined: repoFilesContaining
cmd/gradient/main.go:10:2: "math" imported and not used
```

Because the CLI does not start, repository initialization cannot create
`gradient.yaml`, cannot emit an actionable init diagnostic, and cannot validate
whether the target repo should become Gradient-managed.

## Observed Behavior

Reproduction from a non-Gradient repository:

```sh
command -v gradient
gradient status
gradient config
gradient init --profile solo-frontier <target-repo>
```

Observed results:

- `command -v gradient` succeeds.
- `gradient status` exits non-zero with the unused-import compile error.
- `gradient config` exits non-zero with the same compile and undefined-symbol
  errors.
- `gradient init --profile solo-frontier <target-repo>` exits non-zero with the
  same compile and undefined-symbol errors.
- No `gradient.yaml` is written to the target repo.

Concrete field report from an external, non-Gradient-managed worktree:

```sh
command -v gradient
# <global-gradient-shim>

gradient status
gradient config
gradient init --profile solo-frontier <external-target-repo>
```

All three Gradient subcommands failed before startup with the same package build
failure shown above. A follow-up check confirmed the target repo still had no
`gradient.yaml`, and `git status --short` in the target repo remained clean.

The global command is a shim to the Gradient checkout. For `init`,
`install-global`, `config`, and `help`, the shim dispatches directly to the core
Gradient checkout rather than a workspace-local script. That makes this a core
CLI/startup regression, not a target repository problem.

## Expected Behavior

The first Gradient availability checks should be boring and reliable:

- `gradient status` should report whether the current repo is initialized or
  explain what is missing.
- `gradient config` should print the active global/core configuration.
- `gradient init --profile solo-frontier <target-repo>` should initialize the
  target repo or fail after startup with a clear runtime error.

Compile errors in the core checkout should be caught by Gradient's own fast
validation before a global install can become the agent-discovered command.

## Likely Cause

Recent CLI work added imports that are not used:

- `math` in `cmd/gradient/main.go`
- `os/exec` in `cmd/gradient/readiness.go`

Recent readiness-report work also references helper functions that are not
defined in the package:

- `docsContaining`
- `repoFilesContaining`

This may be a small integration issue in the current readiness-report work, but
its blast radius is large because Go refuses to build packages with unused
imports or unresolved symbols and the global shim executes the source-backed
Gradient command path.

## Shape

Fix the immediate build failure, then add a smoke test that exercises the same
entrypoints agents use from non-Gradient repos.

The test should cover:

1. Global or shimmed command startup from outside the Gradient repo.
2. `gradient status`.
3. `gradient config`.
4. `gradient init --profile solo-frontier <fixture-repo>`.

The fixture should prove that `init` reaches Gradient runtime behavior. It does
not need to assert the full Tailor-quality init output from item #031.

## Non-Goals

- Do not redesign repository initialization here.
- Do not resolve the broader readiness-report work in item #032.
- Do not change the progressive-disclosure product model in item #033.
- Do not hide compile failures by suppressing Go's unused-import checks.

## Risks

- A source-backed global install can point at a dirty checkout and break every
  downstream repo at discovery time.
- Agents may incorrectly conclude Gradient is unavailable or that the target
  repo is invalid.
- Init failures that happen before runtime are hard to distinguish from target
  repo setup problems unless the smoke test covers external invocation.

## Implementation Notes

Start with the minimal fix: remove the unused imports or use the intended
symbols if the current work in progress actually needs them. Then run the
existing validation script and add a small smoke test that fails on package
build errors before any repo mutation is attempted.
