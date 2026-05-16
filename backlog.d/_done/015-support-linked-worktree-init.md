---
id: 015-support-linked-worktree-init
title: Support gradient init in linked git worktrees
status: done
lifecycle_stage: Work Graph
owner: gradient-core
acceptance:
- gradient init accepts a valid Git worktree whose .git entry is a file.
- Repository root detection uses git rev-parse instead of requiring .git to be a directory.
- Initialization still rejects non-Git directories with a clear error.
- Add a regression test or fixture for a linked worktree created by git worktree add.
- gradient init, gradient resolve, and gradient validate pass from the linked worktree
  path.
evidence_required:
- linked-worktree reproduction before fix
- linked-worktree init output after fix
- validation output
- regression test output
refs:
- scripts/init-workspace.sh
- scripts/gradient.sh
---

# Support gradient init in linked git worktrees

## Dogfood Finding

During setup in `<dogfood-workspace>`, `gradient init --profile solo-frontier <dogfood-workspace>` failed with:

```text
target must be a git repository: <dogfood-workspace>
```

The target was a valid Git repository from the operator's point of view:

```text
git rev-parse --show-toplevel
<dogfood-workspace>
git rev-parse --git-dir
<dogfood-workspace-gitdir>
```

The failure came from `scripts/init-workspace.sh` checking `[ -d "$TARGET_ROOT/.git" ]`. In a linked worktree, `.git` is a file that points at the real git dir. Codex commonly works from linked worktrees, so this blocks the exact target environment where Gradient is likely to be dogfooded.

## Expected Behavior

`gradient init` should accept any path where `git -C "$TARGET_ROOT" rev-parse --show-toplevel` succeeds and resolves to the target root or a child root that can be made explicit in the output. It should reject only paths that Git itself does not recognize as a worktree.

The command should print the resolved worktree root it is initializing. If the provided path is inside a repo rather than the root, it should either initialize the resolved root or fail with a precise message that names both paths.

## Implementation Notes

Replace the `.git` directory check with Git-native discovery:

```sh
if ! git_root="$(git -C "$TARGET_ROOT" rev-parse --show-toplevel 2>/dev/null)"; then
  echo "target must be a git repository: $TARGET_ROOT" >&2
  exit 65
fi
TARGET_ROOT="$(cd "$git_root" && pwd)"
```

Also ensure any later logic that assumes `.git` is a directory uses Git commands instead of filesystem shape.

## Why It Matters

This was the first command a user would reasonably run. The error was technically false and forced manual initialization. That makes the setup feel brittle even though the rest of the local Gradient loop worked once files were in place.
