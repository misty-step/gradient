---
id: 020-make-capture-context-target-repo-aware
title: Make capture context target-repo aware
status: done
lifecycle_stage: Evidence
owner: gradient-core
acceptance:
- Capture context uses source URIs that exist in the initialized target repository.
- The default context bundle cites target repo files, not Gradient core docs copied
  by assumption.
- Validation fails when a context citation points to a missing local artifact unless
  explicitly marked external.
- Init or capture records the target repo's canonical architecture and module docs
  when present.
- Add a fixture for a repo with ARCHITECTURE.md but no docs/architecture.md.
evidence_required:
- failing context citation reproduction
- context generation diff
- validation output
- fixture output
refs:
- scripts/capture-evidence.sh
- scripts/validate.sh
- schemas/context-bundle.schema.json
---

# Make capture context target-repo aware

## Dogfood Finding

After initializing Gradient in a dogfood workspace, `gradient capture` generated a context bundle that cited:

```text
docs/architecture.md#lifecycle
docs/module-contracts.md#shared-principles
```

Those paths are Gradient-core docs, not a dogfood workspace docs. a dogfood workspace has `ARCHITECTURE.md` at the repo root and app-level architecture docs, but no `docs/architecture.md` or `docs/module-contracts.md`.

`gradient validate` still passed because it validates context record shape, not whether local citations resolve.

## Expected Behavior

Capture should generate context from the target repo's configured context sources. For a dogfood workspace, that should mean the work item, `AGENTS.md`, `ARCHITECTURE.md`, app-level docs, and possibly `.gradient/harness/resolution.json`, not hard-coded Gradient-core documentation paths.

If a context item cites a repo-local path, validation should assert the path exists. External citations can be allowed, but they need an explicit external marker.

## Why It Matters

Context is supposed to answer why the worker should trust retrieved knowledge. Missing citations turn Context into plausible metadata rather than evidence.
