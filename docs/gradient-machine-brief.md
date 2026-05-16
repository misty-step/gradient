# Gradient Machine Brief

Gradient is the local control surface for governed AI-assisted work. It owns the
profile, harness resolution, work records, evidence, policy checks, and feedback
loop for repositories that opt in.

## Check Availability

Use these commands first:

```sh
command -v gradient
gradient status
gradient config
```

If `gradient` is unavailable, install it from the Gradient checkout:

```sh
./scripts/gradient.sh install-global
```

## In A Repository

If the repo has `gradient.yaml`, treat it as Gradient-managed:

```sh
gradient resolve
gradient validate
gradient capture backlog.d/<work-item>.md
gradient eval
gradient close backlog.d/<work-item>.md
```

If the repo should be Gradient-managed but has no `gradient.yaml`, initialize it:

```sh
gradient init --profile solo-frontier /path/to/repo
```

## Harness Contract

Harnesses should not parse Gradient internals. The durable interface is:

1. `gradient.yaml` declares the repo profile.
2. `gradient resolve` materializes runtime-specific harness projections.
3. `gradient validate` verifies the projections and lifecycle artifacts.

Repo-specific harness guidance may add details, but this machine brief is the
fallback instruction every local agent should know.
