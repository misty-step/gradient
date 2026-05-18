#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_ROOT="${TMPDIR:-/tmp}/gradient-tailored-init-test-$$"

cleanup() {
  rm -rf "$TMP_ROOT"
}
trap cleanup EXIT

mkdir -p \
  "$TMP_ROOT/target/bin" \
  "$TMP_ROOT/target/sdk" \
  "$TMP_ROOT/target/dagger" \
  "$TMP_ROOT/target/.github/workflows" \
  "$TMP_ROOT/target/.agent/skills/existing" \
  "$TMP_ROOT/target/.claude/skills" \
  "$TMP_ROOT/target/.claude/skills-empty" \
  "$TMP_ROOT/target/.codex/skills" \
  "$TMP_ROOT/target/.pi/skills" \
  "$TMP_ROOT/target/backlog.d/_done"

git -C "$TMP_ROOT/target" init >/dev/null
printf 'defmodule Tailored.MixProject do\nend\n' > "$TMP_ROOT/target/mix.exs"
printf 'defmodule Tailored.SDK.MixProject do\nend\n' > "$TMP_ROOT/target/sdk/mix.exs"
printf '{"name":"tailored-dagger"}\n' > "$TMP_ROOT/target/dagger.json"
printf '{"scripts":{"check":"dagger call check"}}\n' > "$TMP_ROOT/target/dagger/package.json"
printf '#!/usr/bin/env bash\necho validate\n' > "$TMP_ROOT/target/bin/validate"
chmod +x "$TMP_ROOT/target/bin/validate"
printf 'name: ci\n' > "$TMP_ROOT/target/.github/workflows/ci.yml"
printf '%s\n' \
  '---' \
  'name: existing' \
  'description: Existing mature repo skill.' \
  '---' \
  '# Existing Skill' > "$TMP_ROOT/target/.agent/skills/existing/SKILL.md"
ln -s ../../.agent/skills/existing "$TMP_ROOT/target/.claude/skills/existing"
ln -s ../../.agent/skills/existing "$TMP_ROOT/target/.codex/skills/existing"
ln -s ../../.agent/skills/existing "$TMP_ROOT/target/.pi/skills/existing"

cat > "$TMP_ROOT/target/AGENTS.md" <<'EOF'
# Target Harness

## Stack

This is a Phoenix/Elixir core service with SQLite operational constraints.

## Gate Contract

The product merge gate is `./bin/validate`. Dagger coverage is available with
`dagger call check`. Narrow tests should use `mix test test/path_test.exs --trace --max-failures 3`.

## Critical Invariants

- The database must use single-writer SQLite access.
- State-machine transitions must stay pure.
- API errors must use RFC 9457 responses.
- Scoped API keys must never leak across tenants.
- Webhook payloads must remain stable.

## Module Boundaries

- Router and auth boundaries protect API ingress.
- State machine modules own transitions.
- Webhook modules own payload compatibility.
EOF

printf '# Done\n\nHistorical item.\n' > "$TMP_ROOT/target/backlog.d/_done/001-old.md"

go build -o "$TMP_ROOT/gradient" "$ROOT/cmd/gradient"
"$TMP_ROOT/gradient" init repo --profile solo-frontier "$TMP_ROOT/target" > "$TMP_ROOT/init.out"

test -f "$TMP_ROOT/target/AGENTS.gradient.md"
test -f "$TMP_ROOT/target/.gradient/init/repo-scan.json"
test -f "$TMP_ROOT/target/.agent/skills/repo-workflow/SKILL.md"
test -f "$TMP_ROOT/target/.agent/skills/existing/SKILL.md"
test ! -d "$TMP_ROOT/target/.agents/skills"
test ! -d "$TMP_ROOT/target/schemas"
test ! -d "$TMP_ROOT/target/profiles"
test ! -d "$TMP_ROOT/target/cmd/gradient"
test ! -f "$TMP_ROOT/target/go.mod"
test ! -f "$TMP_ROOT/target/backlog.d/001-gradient-onboarding.md"
! grep -q '^---$' "$TMP_ROOT/target/backlog.d/_done/001-old.md"

grep -q '"harness_strategy": "adopt-existing"' "$TMP_ROOT/target/.gradient/init/repo-scan.json"
grep -q '"mix.exs"' "$TMP_ROOT/target/.gradient/init/repo-scan.json"
grep -q '"sdk/mix.exs"' "$TMP_ROOT/target/.gradient/init/repo-scan.json"
grep -q '"dagger.json"' "$TMP_ROOT/target/.gradient/init/repo-scan.json"
grep -q '"dagger/package.json"' "$TMP_ROOT/target/.gradient/init/repo-scan.json"
grep -q '"./bin/validate"' "$TMP_ROOT/target/.gradient/init/repo-scan.json"
grep -q '"path": ".agent/skills"' "$TMP_ROOT/target/.gradient/harness/resolution.json"
grep -q '"type": "repo-local"' "$TMP_ROOT/target/.gradient/harness/resolution.json"
test -e "$TMP_ROOT/target/.claude/skills/existing"
test -e "$TMP_ROOT/target/.claude/skills/repo-workflow"

grep -q 'elixir' "$TMP_ROOT/target/AGENTS.gradient.md"
grep -q './bin/validate' "$TMP_ROOT/target/AGENTS.gradient.md"
grep -q 'single-writer SQLite access' "$TMP_ROOT/target/AGENTS.gradient.md"
grep -q 'RFC 9457 responses' "$TMP_ROOT/target/AGENTS.gradient.md"
grep -q 'Router and auth boundaries' "$TMP_ROOT/target/AGENTS.gradient.md"
grep -q 'mix test test/path_test.exs --trace --max-failures 3' "$TMP_ROOT/target/AGENTS.gradient.md"
grep -q 'not a substitute for the product gate' "$TMP_ROOT/target/AGENTS.gradient.md"

(
  cd "$TMP_ROOT/target"
  "$TMP_ROOT/gradient" resolve >/dev/null
  "$TMP_ROOT/gradient" validate >/dev/null
)

echo "tailored repo init regression passed"
