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
   `SKILL.md`. Gradient workflow procedures live under `.agent/skills/` and are
   projected into harness-specific skill directories.
3. **Subagents for isolated judgment contexts.** Claude Code subagents run in
   separate context windows with focused prompts and tool permissions. Gradient
   keeps recurring design, implementation, and review roles as named agents so
   broad exploration and adversarial critique do not pollute the lead agent's
   context.

Sources:

- Anthropic Claude Code subagents documentation:
  https://docs.anthropic.com/en/docs/claude-code/sub-agents
- Anthropic Claude Code skills documentation:
  https://docs.claude.com/en/docs/claude-code/skills
- Claude Code overview, customization, and agent teams:
  https://code.claude.com/docs
- OpenAI Codex CLI documentation:
  https://developers.openai.com/codex/cli

## Gradient Mapping

| Harness Layer | Gradient Default | Belongs Here | Does Not Belong Here |
|---|---|---|---|
| Persistent guidance | `AGENTS.md`, `docs/gradient-machine-brief.md` | Public-safe boundaries, module vocabulary, source-of-truth order, gate commands, cold-start commands | Long procedures, role prompts, private deployment details |
| Skills | `.agent/skills/*/SKILL.md` | Repeatable SDLC workflows, checks, receipts, scripts, examples | Facts that must be read every session; agent personalities |
| Agents | `.agent/agents/*.md` | Planner, builder, critic, and philosophy-bench roles with focused tool boundaries | One-off tasks, mechanical transformations, broad repo policy |
| Projections | `.claude/*`, `.codex/skills`, `.pi/skills` | Harness-specific views generated from the native shared layer | Source-of-truth edits |
| Resolution | `.gradient/harness/resolution.json` | The materialized contract for the current repo/profile | Private local paths or missing external libraries |

Initialized harness artifacts are repo-owned by default. When Gradient tailors a
repository, the committed contract should include `gradient.yaml`, `.agent/`,
`.claude/`, `.codex/`, `.pi/`, `harness/`, `.gradient/harness/`, and any
intentionally installed repo-local skill roots such as `.agents/`. Contributors
should clone the same agent contract instead of regenerating private variants.
Only deployment-private bindings, local demos, raw traces, and machine-specific
source configuration belong in ignored files.

## Default HARNESS Shape

The native bundled library is `gradient-default`.

Source roots:

- skills: `.agent/skills/`
- agents: `.agent/agents/`
- harness manifest: `harness/default/manifest.json`

Projections:

- Claude skills: `.claude/skills/`
- Codex skills: `.codex/skills/`
- Pi skills: `.pi/skills/`
- Claude agents: `.claude/agents/`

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
root, but the resolved default profile should list only the skills required for
Gradient's normal solo loop.

## Agent Set

Gradient's default subagent definitions are:

- `planner`: produces context packets and does not implement.
- `builder`: implements shaped specs with tests/evidence.
- `critic`: reviews output against correctness, depth, simplicity, and craft.
- `ousterhout`: evaluates module depth and information hiding.
- `carmack`: checks shippability and removes speculative scope.
- `beck`: enforces small-step TDD and simple design.
- `cooper`: reviews test boundaries and rejects internal mocks.
- `grug`: hunts unnecessary complexity.

The default set intentionally separates planning, building, and critique. That
preserves fresh context for judgment-heavy work and keeps the lead agent's
conversation smaller.

## Rules

- The default HARNESS must work without Spellbook.
- External primitive libraries may override the default only by satisfying the
  same `primitive_library` and harness resolution contract.
- Every profile-resolved skill must have `SKILL.md`.
- Every profile-resolved agent must have a native `.agent/agents/<name>.md`
  source file.
- Harness-specific directories are generated projections or compatibility
  bridges.
- Repo guidance must stay public-safe and must not include private source paths,
  secrets, client names, raw traces, or deployment-private prompts.
