# Reference Systems

Gradient is not starting from a blank page. It should learn from existing local
systems and public patterns without becoming coupled to any one of them.

## Spellbook

Spellbook is the strongest local reference for the **Harness** module.

Relevant capabilities:

- portable skills and agent primitives;
- AGENTS/CLAUDE instruction patterns;
- repo tailoring and seeding;
- workflow primitives for shaping, implementation, review, QA, delivery;
- evidence and eval backlog items;
- review-score, trace, work-ledger, and merge-gate design direction.

Gradient should not absorb Spellbook wholesale. Spellbook should remain the
harness primitive library unless evidence shows Gradient needs a smaller, more
opinionated native Harness.

## Olympus

Olympus is the strongest local reference for the **Fleet** module.

Relevant capabilities:

- lanes for agentic workflows;
- Fly.io Sprites;
- durable run ledger;
- retries and dead letters;
- operator CLI/UI;
- per-org deployability backlog;
- Infisical/secrets backlog;
- OTLP/Langfuse observability backlog;
- workspace-agent horizon.

Gradient should treat Olympus as the default internal execution-plane reference,
not as the whole product.

## Orbital / work-adapter-prototype

Orbital is the strongest local reference for the **Work** module. The current
source repo may still be named `work-adapter-prototype` during the Apollo/Orbital split.

Relevant capabilities:

- tasks, bugs, epics, stories, PRDs, and debt items;
- governance decisions and questions;
- weekly priorities;
- Apollo/Orbital MCP server for querying and mutating work records;
- `apolloctl` / future `orbitalctl` CLI direction;
- planning and verification docs that can become Work acceptance and evidence
  records.

Gradient should pull Work semantics from Orbital through an adapter. It should
not bake Orbital's internal database or MCP tool names into the core Work
contract.

Other Work references to implement early:

- local `backlog.d/` directories;
- GitHub Issues;
- Markdown task files;
- Linear/Jira where deployments require them.

## Ramp Glass / Inspect

Ramp Glass is the strongest external exemplar for adoption mechanics.

Transferable lessons:

- adoption stalls on environment friction, not model quality;
- users need a preconfigured workspace, not another tutorial;
- skills should be reusable, reviewed, and versioned;
- memory should derive from systems of record;
- scheduled/headless work is part of the product feeling real;
- quality gates, documentation validation, design systems, and defrag-like
  maintenance fight AI-speed entropy.

Ramp Inspect is the strongest external exemplar for engineering execution:
sandboxed full-stack environments, observability integrations, browser
verification, Slack/GitHub/CI integration, and human review gates.

## External Async Agent Pattern

Current external products converge on the same shape:

- async task assignment;
- isolated execution environment;
- PR/evidence output;
- reusable skills/memory;
- human review as trust boundary.

Examples to monitor:

- OpenAI Codex cloud tasks;
- OpenAI Symphony (`https://openai.com/index/open-source-codex-orchestration-symphony/`);
- Google Jules;
- GitHub Copilot coding agent;
- Hermes Agent;
- OpenClaw;
- Devin/Replit-style hosted agents.

Design implication: Gradient must not assume one executor. Fleet should define a
stable run interface and support multiple execution backends.

OpenAI Symphony is especially relevant because it may inform both Work and
Fleet: Work if its graph model is useful, Fleet if its orchestration/execution
model is useful.
