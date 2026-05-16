---
id: 017-make-backlog-adapter-adopt-existing-markdown
title: Make backlog.d adapter adopt existing Markdown tickets smoothly
status: done
lifecycle_stage: Work Graph
owner: gradient-core
acceptance:
- gradient validate ignores non-ticket Markdown such as backlog.d/README.md.
- gradient init or a dedicated command can add frontmatter to existing numbered tickets
  without changing body content.
- Status values from existing tickets are mapped to Gradient statuses with an explicit
  conversion report.
- Done tickets may remain at top level or are reported clearly if the policy requires
  moving them.
- Add regression coverage for a repo with pre-existing plain Markdown backlog.d tickets.
evidence_required:
- pre-existing Markdown backlog fixture
- adoption command output or init conversion output
- generated frontmatter diff
- validation output
refs:
- scripts/validate.sh
- scripts/work.sh
- schemas/work-item.schema.json
- scripts/init-workspace.sh
---

# Make backlog.d adapter adopt existing Markdown tickets smoothly

## Dogfood Finding

a dogfood workspace already used `backlog.d/` as its source of truth, but its tickets were plain Markdown:

```markdown
# Ship First-Class Shuffle API Contract

Priority: high
Status: done
Estimate: M
```

After Gradient files were installed, `gradient validate` failed immediately:

```text
validation failed: backlog.d/003-ship-first-class-shuffle-api-contract.md missing YAML frontmatter
```

This was accurate for Gradient's schema, but rough as an onboarding experience. The target repo already had a valid human backlog. Gradient had no adoption path, so I manually added YAML frontmatter to existing active and done tickets.

There was a second adapter sharp edge: `validate.sh` originally scanned every `backlog.d/*.md`, which would include `backlog.d/README.md`. I patched the local a dogfood workspace copy to scan only numbered tickets with `[0-9][0-9][0-9]-*.md`.

## Expected Behavior

Repos with existing Markdown tickets should have an explicit adoption path:

```sh
gradient work adopt backlog.d
```

or an init phase:

```text
found existing backlog.d tickets without Gradient frontmatter
adopt 003-ship-first-class-shuffle-api-contract.md: status done -> done, lifecycle_stage Feedback
adopt 005-triage-stale-prs-and-dependency-duplicates.md: status ready -> ready, lifecycle_stage Intent
skip README.md: non-ticket markdown
```

Adoption should preserve body content and add only frontmatter. If status, owner, stage, or acceptance cannot be inferred safely, the command should write a clear placeholder and tell the operator exactly which fields need review.

## Suggested Conversion Rules

- Ticket files match `backlog.d/[0-9][0-9][0-9]-*.md` and `backlog.d/_done/[0-9][0-9][0-9]-*.md`.
- `Status: ready` maps to `ready`.
- `Status: in-progress` maps to `leased`.
- `Status: done` maps to `done`.
- `_done/` implies `status: done` and `lifecycle_stage: Feedback`.
- Top-level done tickets should be allowed during adoption, but reported as closure hygiene debt if the repo policy expects `_done/`.
- `## Oracle` checklist lines map into `acceptance`.
- If no oracle exists, write one acceptance item that says to preserve the existing ticket goal and require operator review.

## Why It Matters

Gradient's Work adapter should reduce ambiguity in existing local backlogs. Requiring hand-authored frontmatter before validation can pass makes the first real repo adoption feel like schema migration work instead of product setup.
