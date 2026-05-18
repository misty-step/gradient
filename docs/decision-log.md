# Decision Log

This log captures the product and architecture decisions that should survive
outside the originating conversation.

## 2026-05-14: Use Gradient As The Project Name

Decision: use **Gradient** as the current project name.

Rationale:

- It suggests optimization, adoption curves, and progressive movement from
  local work to production operations.
- It is professional without being generic enterprise sludge.
- It supports the module vocabulary without forcing a mythological metaphor.

Module names:

- Harness;
- Work;
- Fleet;
- Policy;
- Context.

Status: accepted for the scaffold. Revisit only if trademark or positioning
research creates a concrete blocker.

## 2026-05-14: Integrator First

Decision: start Gradient as an integrator over existing assets, not a full
replacement monorepo.

Rationale:

- Spellbook already contains useful Harness primitives.
- Olympus already explores Fleet execution and always-on work.
- A thin product boundary can test contracts faster than a rewrite.
- The real unknowns are interface quality, adoption, feedback, and measurement,
  not whether a new codebase can be created.

Status: accepted. Move to a monorepo/reference implementation only when the
switch criteria in `build-strategy.md` are met.

## 2026-05-14: Profiles And Adapters, Not Forks

Decision: one Gradient system must serve solo, small-team, and enterprise use
through profiles and adapters rather than forks.

Rationale:

- The same operator may use Gradient personally, internally, and with clients.
- Forks make upstream improvement, policy drift, and bug fixes harder.
- Profiles let deployments differ in providers, task sources, policy, memory
  scope, autonomy levels, and approval rules without changing module semantics.

Status: accepted. Any new feature should state whether it belongs in core,
profile config, or a deployment-local adapter.

## 2026-05-14: Context Is A Typed Memory Service

Decision: Context is not "RAG attached to agents." It is a typed memory service
with provenance, freshness, permissions, and retrieval contracts.

Rationale:

- Agent quality depends on discoverable, scoped, cited context.
- Different deployments will have different systems of record.
- The harness, fleet, and user-facing query surface should call the same
  context interface instead of each building bespoke retrieval logic.

Status: accepted. `context-engine.md` owns the design direction.

## 2026-05-14: Policy Includes Feedback And Evals

Decision: Policy is broader than permission checks. It owns approvals, evidence,
telemetry, evals, feedback intake, rollout gates, and governance readouts.

Rationale:

- Without feedback, failures become anecdotes instead of system improvements.
- Without evals, harness and model changes are vibes.
- Without rollout gates, a good solo workflow can become enterprise risk.

Status: accepted. Feedback records must route to a responsible module.

## 2026-05-14: Public-Safe Core, Private Deployment Context Elsewhere

Decision: this repository should contain reusable public-safe context, not
customer-specific or secret operational details.

Rationale:

- The product should be publishable.
- company/client-specific knowledge is useful for shaping but should not leak
  into the reusable core.
- Deployment profiles can live in private repos or ignored local files.

Status: accepted. `private-context.md` defines the boundary.

## 2026-05-14: First-Pass Module Sources

Decision: the first Gradient implementation should pull from three existing
source systems:

- Harness from Spellbook;
- Work from Orbital, including environments where the repo is still named
  `work-adapter-prototype`;
- Fleet from Olympus.

Rationale:

- These systems already contain the strongest local implementation evidence.
- Gradient's job is to define the stable product boundary and contracts, not to
  pretend the implementation starts from scratch.
- Naming the sources prevents a fresh checkout from treating Harness, Work, and
  Fleet as purely abstract placeholders.

Status: accepted. `source-dependencies.md` is the cold-start map.

Important qualifier: these are first-pass bindings, not final architectural
commitments. Work should quickly support local `backlog.d/` directories and
GitHub Issues. Fleet and/or Work should investigate OpenAI Symphony-style
orchestration. Harness may use Spellbook as a reference while Gradient develops
a more opinionated native Harness.

## 2026-05-15: Gradient Native Harness Is The Default

Decision: Gradient's default HARNESS is `gradient-native`, backed by the bundled
`gradient-default` primitive library. Spellbook remains a reference system and a
valid external primitive library, but a clean machine must not need a Spellbook
checkout to install Gradient, initialize a repository, resolve harness guidance,
or run the solo loop.

Rationale:

- Gradient's product boundary is the HARNESS contract, not a dependency on one
  local primitive library.
- Solo onboarding and team adoption need deterministic bundled defaults.
- Teams and organizations still need overridable libraries that satisfy the same
  contract.
- Keeping external libraries behind `primitive_library` preserves the ability to
  use Spellbook, org standards, or future registry-backed packs without changing
  module semantics.

Status: accepted. Default profiles should use `implementation:
gradient-native`; Spellbook must be explicitly selected as an external library.

## 2026-05-18: Supply-Chain Delay Is A Policy Contract

Decision: model minimum dependency release age as a package-ecosystem-neutral
Policy/Eval contract, not as a Bun, npm, or JavaScript-specific harness rule.

Rationale:

- The useful security heuristic is "avoid immediately resolving freshly
  published dependency versions," not the syntax of one package manager.
- Different ecosystems enforce the delay through different adapters: version-age
  filtering, registry quarantine, mirror promotion, allowlist approval, or
  deployment-local review gates.
- Harness guidance should tell agents to use the configured adapter and evidence
  contract; it should not guess install commands from package manifests.
- Evidence needs the adapter mapping, locked dependency graph, frozen install
  proof, and exception log so reviewers can evaluate whether the control was
  actually in force.

Status: accepted. `security-defaults` profiles and standards manifests must
declare release-delay posture and exception requirements without hard-coding a
single tech stack.

## 2026-05-18: System Init Writes A Terse Machine Brief

Decision: `gradient init system` should write a terse, machine-wide managed
`AGENTS.md` block that makes Gradient discoverable without making Gradient the
default workflow for every project or chat.

Rationale:

- Machine-level guidance applies across software work, research, writing,
  operations, and general problem solving, so it must contain only durable
  defaults.
- AGENTS.md conventions work best when always-loaded instructions stay concise,
  source-of-truth ordered, and scoped to non-obvious rules.
- Gradient is one useful local control surface among other discovery, research,
  and review tools. It should be easy to find when a repository opts in, but it
  should not be initialized or invoked merely because it exists.
- Rerunning system initialization should refresh the managed brief and active
  `core_root` while preserving user-authored text and unrelated config keys.

Status: accepted. Global init should preserve the managed-block model and keep
repo-specific workflow, policy, and product gates in local repo guidance.
