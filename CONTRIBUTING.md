# Contributing

Gradient is early and opinionated. Contributions should preserve the public-safe
boundary and the lifecycle:

```text
Intent -> Work Graph -> Fleet Run -> Evidence -> Policy/Eval -> Feedback
```

## Before You Change Code

1. Read `README.md`, `docs/architecture.md`, and `docs/module-contracts.md`.
2. Pick or create a `backlog.d` work item with acceptance criteria.
3. Keep deployment-specific details out of this repository.

## Local Checks

Run:

```sh
go test ./...
./scripts/gradient.sh resolve
./scripts/gradient.sh validate
./scripts/gradient.sh eval
```

If you change harness resolution, commit the regenerated
`.gradient/harness/resolution.json`.

## Public-Safe Rules

Do not commit:

- customer names or private repo names;
- credentials, tokens, private keys, or secret values;
- raw traces, transcripts, telemetry, or meeting notes;
- deployment-specific profile files;
- private source adapter configuration.

Use synthetic fixtures and public-safe summaries.
