# Source Dependencies

Gradient is a product boundary over existing systems. A fresh checkout should
know which repos provide the first-pass references and adapters, while keeping
clear that these are not final architecture bets.

## First-Pass Bindings

| Module | First-pass source | Current role |
|---|---|---|
| Harness | Gradient native default, with Spellbook as reference/optional external library | Skills, agents, repo tailoring, harness defaults, QA/review workflow primitives. |
| Work | Orbital, currently also known as `work-adapter-prototype` during transition | Work items, priorities, governance, tech-debt ledger, Apollo/Orbital MCP tools. |
| Fleet | Olympus | Agent lanes, always-on/headless execution, run ledger, retries, operator surface. |
| Policy | Gradient core first | Evidence model, eval gates, feedback routing, rollout rules. |
| Context | Gradient core first | Typed memory/retrieval contract over deployment systems of record. |

These bindings answer "where do we start?" They do not answer "what is the
permanent implementation?"

## Dependency Rules

- Source repos are references and adapter targets, not code to copy wholesale.
- Gradient owns the stable contracts between modules.
- Source repos own their native implementation details.
- Adapters translate source repo behavior into Gradient records.
- A deployment may swap a source, but it must still satisfy the same module
  contract.
- Defaults are earned by benchmark evidence, not assumed from local familiarity.

## Local Checkout Convention

Do not hard-code private local paths in committed files. Use environment
variables or an ignored local source file.

Expected environment variables:

```text
GRADIENT_SPELLBOOK_PATH=/path/to/spellbook # optional external harness library
GRADIENT_ORBITAL_PATH=/path/to/orbital-or-work-adapter-prototype
GRADIENT_OLYMPUS_PATH=/path/to/olympus
```

Ignored local file option:

```yaml
# .gradient/sources.local.yaml
sources:
  harness:
    kind: local_repo
    name: spellbook
    path: /path/to/spellbook
  work:
    kind: local_repo
    name: orbital
    aliases: [work-adapter-prototype]
    path: /path/to/work-adapter-prototype
  fleet:
    kind: local_repo
    name: olympus
    path: /path/to/olympus
```

The committed repo may document names and contracts. Real deployment paths,
customer scopes, and credentials stay outside the repo.

## Adapter Priorities

### Harness: Gradient Native Default

The default adapter reads Gradient's bundled primitive library and generates:

- skill bundle references;
- repo tailoring/seeding inputs;
- model/provider defaults;
- QA/review workflow gates;
- harness eval cases.

Spellbook remains a reference and optional external primitive library. Selecting
it should be explicit through `primitive_library.type: local-path`; missing
Spellbook must not break the bundled default.

### Work: Orbital

First adapter should normalize:

- tasks;
- bugs;
- epics/stories;
- governance decisions/questions;
- weekly priorities;
- tech-debt ledger items.

The transition name `work-adapter-prototype` matters because the source repo may still
be checked out under that name.

Other Work adapters should be implemented early enough to avoid overfitting:

- local `backlog.d/` directories;
- GitHub Issues;
- Markdown task files;
- Linear/Jira later if a deployment needs them.

### Fleet: Olympus

First adapter should normalize:

- lanes;
- runs;
- run status;
- artifacts;
- retries/dead letters;
- operator interventions.

Fleet should also evaluate:

- local supervised runners;
- scheduled/headless local agents;
- hosted cloud agent backends;
- OpenAI Symphony-style orchestration, either as inspiration or a backend.

Symphony may also influence Work if its task graph model is stronger than the
local alternatives.
