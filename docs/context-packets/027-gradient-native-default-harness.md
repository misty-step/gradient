# Context Packet: Gradient Native Default Harness

## Goal

Make Gradient usable on a clean machine with no Spellbook checkout by making
Gradient's bundled HARNESS the default implementation. Spellbook and team/org
harness libraries remain valid overrides when they satisfy the Gradient HARNESS
contract.

The user outcome is: `gradient install-global`, `gradient init <repo>`,
`gradient resolve`, `gradient validate`, `gradient capture`, and `gradient eval`
work without `/path/to/spellbook` or any other private
primitive library.

## Lifecycle Stage Strengthened

- **Harness:** Gradient owns the default resolved operating contract.
- **Intent:** onboarding no longer depends on an unstated local checkout.
- **Policy/Eval:** validation can distinguish bundled harnesses from missing
  external harness libraries.

## Non-Goals And Public-Safe Boundary

- Do not build a plugin marketplace.
- Do not make Spellbook a runtime dependency.
- Do not import private Spellbook-only material into the public-safe Gradient
  core.
- Do not fork Harness semantics per provider or customer.
- Do not move all skills into a new tree in this pass; preserve current managed
  workspace upgrade behavior unless a migration becomes necessary.

## Authority Order

1. `docs/decision-log.md`: first-pass sources are not final commitments.
2. `docs/architecture.md`: Harness owns model/provider/tool/skill/runtime
   operating contracts.
3. `docs/module-contracts.md`: callers consume a stable `HarnessContract`;
   library quirks stay behind resolution.
4. `schemas/gradient.schema.json`: profile shape for bundled and external
   harness libraries.
5. `gradient.yaml`, `profiles/*.yaml`: default implementation values.

## Design

Gradient owns two separate concepts:

- **Harness library:** a source of primitives such as skills, agents, bridge
  snippets, and defaults. Examples: `gradient-default`, `spellbook`,
  `org-standard-harness`.
- **Harness resolution:** the repo-local operating contract generated from a
  profile and installed into `.gradient/harness/resolution.json`.

Default profiles use:

```yaml
harness:
  implementation: gradient-native
  primitive_library:
    name: gradient-default
    type: bundled
    version: 0.1.0
    path: .agents/skills
```

External overrides use:

```yaml
harness:
  implementation: external-library
  primitive_library:
    name: spellbook
    type: local-path
    path: /path/to/spellbook
```

Validation must pass for bundled Gradient defaults and fail clearly for a
configured missing external library.

## Alternatives

### Minimal Viable: Rename The Default Library Boundary

Keep the current repo-local skill tree and managed upgrade behavior, but make
the profile/schema/validation semantics say `gradient-native` and
`gradient-default`.

Failure mode: the physical `.spellbook` markers in copied skills remain
historical residue.

Mitigation: validate `SKILL.md` and treat `.spellbook` only as legacy provenance,
not the native contract.

### Ideal: First-Class `harness/default/` Artifact Store

Move skills, agents, bridge snippets, and manifests under a dedicated
`harness/default/` tree and generate `.agents/.claude/.codex/.pi` material from
that source.

Failure mode: broad migration touches every managed workspace and skill path
before the boundary is proven.

Mitigation: defer physical relocation until the native contract has regression
coverage and upgrade migration rules.

### Rejected: Keep Spellbook As Default

This matches the origin story but makes Gradient fail the clean-machine test.

Conclusion: reject. Spellbook remains a valid override and upstream reference,
not the default runtime dependency.

## Acceptance Criteria

- Default profiles identify the harness implementation as `gradient-native`, not
  `spellbook`.
- `primitive_library` supports `bundled` and `local-path` libraries.
- `gradient install-global` writes a config without a hard-coded Spellbook path.
- `gradient init` on a clean fixture repo succeeds without Spellbook.
- `gradient validate` accepts the bundled default library and rejects a missing
  external local-path library with a clear diagnostic.
- `gradient upgrade` continues to manage the bundled default skills.
- Documentation explains Gradient native default first, external libraries
  second.

## Evidence

- Updated schema/profile/docs.
- Regression fixture for clean-machine init without Spellbook.
- Regression fixture for missing external harness library failure.
- `./scripts/gradient.sh validate`
- `./scripts/gradient.sh eval`

## Risks And Rollback

- Risk: existing workspaces still say `spellbook` until upgraded. Rollback by
  treating `spellbook` as a legacy alias during one upgrade cycle.
- Risk: physical marker names confuse future contributors. Rollback by adding a
  later migration to replace `.spellbook` provenance markers with a
  Gradient-native manifest.
- Risk: org override needs more metadata. Rollback by adding optional fields to
  `primitive_library` while preserving the current required core.
