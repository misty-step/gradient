# Harness Engineering

Gradient's default HARNESS follows three public patterns from current agentic
coding tools:

1. **Repo guidance for persistent facts.** Anthropic documents `CLAUDE.md` as
   the place for coding standards, architecture decisions, preferred libraries,
   and review checklists read at session start. Codex uses `AGENTS.md` for the
   same class of repository guidance. Gradient keeps this layer small,
   factual, and authority-ordered.
2. **Skills for repeatable procedures.** Claude Code skills are loaded only
   when relevant, and Anthropic recommends moving repeated checklists or
   multi-step procedures out of the always-loaded context file and into
   `SKILL.md`. Gradient workflow procedures live under `.agents/skills/` and are
   projected into harness-specific skill directories.
3. **Subagents for isolated judgment contexts.** Claude Code subagents run in
   separate context windows with focused prompts and tool permissions. Gradient
   keeps recurring planning, building, and review roles as named agents. Skills
   should summon ad hoc reviewers for one-off lenses instead of expanding the
   default agent set indefinitely.
4. **Hooks for hard guardrails.** If a rule must happen the same way every time,
   encode it as a hook, script, schema, or gate before relying on prose.

Sources:

- Anthropic Claude Code subagents documentation:
  https://docs.anthropic.com/en/docs/claude-code/sub-agents
- Anthropic Claude Code skills documentation:
  https://docs.claude.com/en/docs/claude-code/skills
- Claude Code overview, customization, and agent teams:
  https://code.claude.com/docs
- OpenAI Codex AGENTS.md documentation:
  https://developers.openai.com/codex/guides/agents-md
- Rich Sutton, The Bitter Lesson:
  https://bitterlesson.ai/

## Gradient Mapping

| Harness Layer | Gradient Default | Belongs Here | Does Not Belong Here |
|---|---|---|---|
| Persistent guidance | `AGENTS.md`, `docs/gradient-machine-brief.md` | Repo invariants, module vocabulary, source-of-truth order, gate commands, cold-start commands | Long procedures, skill inventories, role prompts, private deployment details |
| Skills | `.agents/skills/*/SKILL.md` | Repeatable SDLC workflows, checks, receipts, scripts, examples | Facts that must be read every session; agent personalities |
| Agents | `.agents/agents/*.md` | Stable recurring roles with isolated context and focused tool boundaries | One-off tasks, mechanical transformations, broad repo policy |
| Hooks/scripts/schemas | runtime-specific hooks, `scripts/`, `schemas/` | Deterministic guardrails and validation | Judgment-heavy review or repo-specific policy prose |
| MCP/connectors | profile-selected servers/tools | External system access and data retrieval | Static guidance or durable repo facts |
| Projections | `.claude/*`, `.codex/skills`, `.pi/skills` | Harness-specific views generated from the native shared layer | Source-of-truth edits |
| Resolution | `.gradient/harness/resolution.json` | The materialized contract for the current repo/profile | Private local paths or missing external libraries |

Initialized harness artifacts are repo-owned by default. When Gradient tailors a
repository, the committed contract should include `gradient.yaml`, `.agents/`,
`.claude/`, `.codex/`, `.pi/`, `harness/`, and `.gradient/harness/`.
Contributors should clone the same agent contract instead of regenerating
private variants. Only deployment-private bindings, local demos, raw traces, and
machine-specific source configuration belong in ignored files.

## Default HARNESS Shape

The native bundled library is `gradient-default`.

Source roots:

- skills: `.agents/skills/`
- agents: `.agents/agents/`
- harness manifest: `harness/default/manifest.json`

Ordinary profiles should select the native inventory with:

```yaml
harness:
  inventory_manifest: harness/default/manifest.json
```

The manifest is the source of the default primitive inventory. It may contain
required skills, optional projected skills, source-only local skills, agents,
and bridge targets. `gradient resolve` expands that manifest into
`.gradient/harness/resolution.json`; validation reads the resolved buckets, not
the author-facing profile. Profile authors only need to name `skills`,
`optional_skills`, or `local_skills` when they are intentionally extending or
overriding the selected inventory.

Projections:

- Claude skills: `.claude/skills/`
- Codex skills: `.codex/skills/`
- Pi skills: `.pi/skills/`
- Claude agents: `.claude/agents/`
- Codex agents: `.codex/agents/`

The source roots are canonical. Projection directories are compatibility
targets for individual harnesses and must not be treated as the default source
of truth.

## SDLC Skill Set

Gradient's default workflow skills map to the repo lifecycle:

- discover and triage: `research`, `groom`, `diagnose`, `monitor`
- shape and build: `shape`, `implement`, `gradient-contracts`, `harness`
- verify and explain: `qa`, `demo`, `code-review`, `ci`
- finish work: `deliver`, `settle`, `ship`, `yeet`, `flywheel`
- simplify: `refactor`, `zero-tech-debt`
- readiness: `agent-readiness`

Universal thinking aids such as `office-hours`, `ceo-review`,
`karpathy-guidelines`, `model-research`, and `reflect` may exist in the skill
root, but the default manifest keeps them in optional inventory so validation
can distinguish intentional bridge projections from drift. Source-only skills
that are not projected, such as demo-specific media skills, live in local
inventory. For example, `remotion-best-practices` is Gradient-repo local demo
inventory, not a consumer default.

## Agent Set

Gradient treats agents as first-class Harness primitives only when a profile or
resolution names them. The default set is:

- `planner`: produces context packets and does not implement.
- `builder`: implements shaped specs with tests/evidence.
- `critic`: reviews output against correctness, depth, simplicity, and craft.
- `ousterhout`: evaluates module depth and information hiding.
- `carmack`: checks shippability and removes speculative scope.
- `beck`: enforces small-step TDD and simple design.
- `cooper`: reviews test boundaries and rejects internal mocks.
- `grug`: hunts unnecessary complexity.

The stable core is planning, building, and critique. Philosophy-bench roles are
useful for high-leverage design reviews, but routine skills should prefer
compact ad hoc reviewer prompts when the lens is not reused often enough to
deserve a named agent.

## Triad Loop

For substantial skill-driven work, Gradient's default quality loop is a
planner -> executor -> critic triad:

1. **Planner** clarifies the objective, non-goals, constraints, authority order,
   repo anchors, implementation sequence, risks, and executable evidence.
2. **Executor** performs the scoped work against that plan. In the default
   harness this is the `builder` agent, but skills should describe the role as
   executor so other runtimes can map it to their own worker primitive.
3. **Critic** reviews the result against the plan, correctness, module depth,
   simplicity, craft, and evidence. Blocking critique loops back into planning
   or execution before closure.
4. **Lead agent/operator** integrates the result and decides whether to ship.
   Subagents advise or execute within bounded ownership; they do not replace
   operator judgment or executable gates.

Use the triad for work with meaningful uncertainty: new skills, repo tailoring,
schema or profile changes, cross-module design, user-visible behavior, policy
or context contracts, and changes where a bad plan would be expensive. Do not
use it for tiny one-command tasks, mechanical formatting, obvious typo fixes,
or read-only questions where a single agent can verify the answer directly.

Skills opt in by naming:

- the planner input and required context packet shape;
- the executor ownership boundary and allowed files or modules;
- the critic rubric and pass/fail threshold;
- the evidence that ends the loop, such as tests, validation transcripts,
  schema checks, screenshots, or policy outcomes.

Keep the pattern runtime-neutral. A repository may implement it with Codex
subagents, Claude Code subagents, OpenCode workers, a local fleet runner, or
manual operator review. The durable contract is role separation plus evidence,
not a provider-specific dispatch API.

## Guidance Placement Rule

- Put a fact in `AGENTS.md` only when every session needs it.
- Put a repeatable procedure or reference in a skill.
- Put broad file reads, parallel investigation, or adversarial review in a
  subagent.
- Put deterministic enforcement in a script, schema, hook, or CI gate.
- Put external access behind MCPs/connectors selected by profile.
- Put customer-specific policy, source bindings, and secrets in private profile
  repositories or ignored local config.

Gradient's public-safe boundary is a repo-specific invariant because this repo
is public. Consumer repositories should receive their own safety boundary from
their profile and policy packs.

## Source-Backed Tailoring Rule

Repository initialization must tailor from target evidence, not from Gradient's
private assumptions about a stack, framework, company, or prior incident.

The repo scan may record low-level facts such as discovered manifests, guidance
files, executable validation scripts, harness roots, and existing skills.
Generated guidance may promote a fact into instructions only when it is backed
by a target source: existing repo guidance, a committed executable gate, a
profile/policy pack selected for that repo, or operator-supplied initialization
input. When evidence is weak, the generated harness should say what is unknown
and log readiness work instead of inventing a likely command or doctrine.

This is the Harness version of the bitter lesson: prefer general discovery,
critique, and evidence loops that improve with stronger models over brittle
domain rules that encode what happened to work in one repository. Concrete
fixture repositories are useful regression tests, but the production rule must
be source provenance, not a hardcoded ecosystem story.

Repo-tailoring changes require:

- at least one fixture with a documented nonstandard product gate;
- at least one sparse fixture proving Gradient does not guess a product gate
  from a package manifest alone;
- a critic check that generated guidance does not replace the repo's product
  gate with `gradient validate`;
- preservation of richer existing harness roots and skills unless the operator
  explicitly chooses replacement.

## Rules

- The default HARNESS must work without Spellbook.
- External primitive libraries may override the default only by satisfying the
  same `primitive_library` and harness resolution contract.
- Every profile-resolved skill must have `SKILL.md`.
- Every profile-resolved agent must have a native `.agents/agents/<name>.md`
  source file.
- Harness-specific directories are generated projections or compatibility
  bridges.
- Repo guidance must stay public-safe and must not include private source paths,
  secrets, client names, raw traces, or deployment-private prompts.
