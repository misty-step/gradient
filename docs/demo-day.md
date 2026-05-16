# Demo Day Runbook

Audience: an engineering team evaluating AI-assisted engineering workflows.

## Point

Gradient is not another agent. It is the local operating package that makes
Codex, Claude Code, Spellbook, Orbital-shaped work, and Olympus-shaped fleet
runs speak one governed lifecycle:

```text
Intent -> Work Graph -> Fleet Run -> Evidence -> Policy/Eval -> Feedback
```

## Artifact

Primary video:

```text
.gradient/demo/gradient-demo.mp4
```

Preview still:

```text
.gradient/demo/gradient-demo-preview.png
```

## Live Backup

If the video player fails, run this CLI path:

```sh
gradient status --check

tmp="$(mktemp -d)"
git init "$tmp"
gradient init --profile solo-frontier "$tmp"
cd "$tmp"

gradient resolve
gradient validate
gradient capture backlog.d/001-gradient-first-local-work.md
gradient report --latest
gradient eval
```

Show the generated artifacts:

```sh
find .gradient -maxdepth 3 -type f | sort
```

## Talk Track

1. The machine knows Gradient exists through a global brief and managed harness
   snippets.
2. A repo opts in with `gradient.yaml`.
3. `gradient resolve` materializes harness projections for Codex-first work.
4. `gradient validate` blocks drift before work begins.
5. `gradient capture` turns a work item into run, context, evidence, policy,
   and feedback records.
6. `gradient report --latest` turns those records into a human-readable report.
7. Orbital and Olympus are future adapters behind Work and Fleet boundaries;
   Gradient owns the governance contract between them.

## What Not To Claim

- Do not claim production Orbital or Olympus adapters exist yet.
- Do not claim autonomous PR orchestration exists yet.
- Do not claim enterprise policy packs are complete.
- Do claim the local starter kit and evidence lifecycle are working now.
