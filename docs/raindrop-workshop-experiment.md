# Raindrop Workshop Experiment

Status: researched, not installed.

## Finding

Raindrop Workshop is a strong first trace-backend experiment for Gradient's
personal control-plane path. It is local-first, open source, coding-agent
oriented, and explicitly aimed at live traces, replay, and eval loops.

As of the checked public docs, Workshop:

- runs locally with a browser UI;
- can stream token, tool-call, timing, input/output, and error traces;
- supports replay against local code;
- advertises compatibility with Claude Code, Codex, Cursor, OpenCode, and other
  coding agents;
- supports SDK integrations and OTLP JSON transport at `/v1/traces`;
- stores local state in a SQLite database by default.

## Adapter Recommendation

Workshop should be a **trace backend adapter**, not a Gradient module.

Gradient owns:

- evidence packet schema;
- trace reference shape;
- required evidence classes;
- policy evidence verdicts;
- eval interpretation and rollout gates.

Raindrop owns:

- raw local trace capture;
- live trace UI;
- replay tooling;
- trace inspection ergonomics;
- trace storage.

The adapter boundary is:

```yaml
policy:
  evidence:
    trace_backend: raindrop
```

Evidence packets should link Workshop traces through `trace_refs[]` with
`backend: raindrop`, a stable trace ID, a URI or exported artifact path,
redaction status, and a short summary. Policy decides whether that trace was
required and whether it was sufficient.

## Gradient Adapter Commands

Gradient treats Workshop as an optional local trace backend:

```sh
gradient trace status
gradient trace attach --latest \
  --backend raindrop \
  --trace-id synthetic-raindrop-trace-001 \
  --uri http://localhost:5899/traces/synthetic-raindrop-trace-001 \
  --redaction synthetic \
  --summary "Synthetic Workshop trace reference; no raw payload committed."
```

`trace status` detects whether the `raindrop` CLI is installed and asks
`raindrop workshop status` whether Workshop is running. It does not install
Raindrop or start Workshop.

`trace attach` mutates only the selected Gradient evidence packet. It stores a
reference to a trace, never the trace payload.

## Public-Safe Trace Boundary

Committed Gradient evidence may contain:

- synthetic trace references;
- redacted trace export references;
- localhost Workshop URIs that identify a trace without embedding payloads;
- short public-safe summaries.

Committed Gradient evidence must not contain:

- `raindrop_workshop.db`;
- SQLite Workshop databases;
- unredacted token/tool payloads;
- private local trace stores under `.gradient/private`;
- file URIs pointing at raw local trace files.

The validation and eval gates enforce this distinction structurally. They do
not prove that an operator's external trace store is safe; they prove that the
public Gradient artifact is a reference boundary, not a raw trace dump.

## Why Not Install During This Pass

`raindrop` is not currently installed on this machine. The documented install
path uses a remote shell installer:

```sh
curl -fsSL https://raindrop.sh/install | bash
```

That is a reasonable operator action, but not something this public-safe
contract pass should perform unattended. The safer first step is to make
Gradient's trace contract explicit, then install Workshop deliberately for a
local personal experiment.

## Next Experiment

Run Workshop locally against one synthetic or public-safe agent trace and prove
that Gradient can:

1. detect the local Workshop status;
2. link a trace into `trace_refs[]`;
3. include the trace in a human-readable report;
4. run an eval that distinguishes "required trace missing" from "trace present
   but risky";
5. preserve local/private trace data outside committed files.

## Sources

- <https://www.raindrop.ai/docs/workshop/overview/>
- <https://github.com/raindrop-ai/workshop>
