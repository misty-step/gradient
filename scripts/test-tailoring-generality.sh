#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_ROOT="${TMPDIR:-/tmp}/gradient-tailoring-generality-test-$$"

cleanup() {
  rm -rf "$TMP_ROOT"
}
trap cleanup EXIT

go build -o "$TMP_ROOT/gradient" "$ROOT/cmd/gradient"

mkdir -p "$TMP_ROOT/documented/bin" "$TMP_ROOT/documented/.agent/skills/existing"
git -C "$TMP_ROOT/documented" init >/dev/null
printf '{"scripts":{"test":"must-not-be-guessed"}}\n' > "$TMP_ROOT/documented/package.json"
printf '#!/usr/bin/env bash\necho ok\n' > "$TMP_ROOT/documented/bin/validate"
chmod +x "$TMP_ROOT/documented/bin/validate"
printf '%s\n' \
  '---' \
  'name: existing' \
  'description: Existing mature repo skill.' \
  '---' \
  '# Existing Skill' > "$TMP_ROOT/documented/.agent/skills/existing/SKILL.md"
cat > "$TMP_ROOT/documented/AGENTS.md" <<'EOF'
# Target Harness

## Verification

The product gate is `vendor/tool run --profile ci`.

## Constraints

- The importer must preserve ledger ordering.
- Runtime secrets must never be written to committed files.

## Architecture

- Adapter modules own external protocol translation.
- Core modules own durable business rules.
EOF

"$TMP_ROOT/gradient" init repo --profile solo-frontier "$TMP_ROOT/documented" >/dev/null

grep -q 'vendor/tool run --profile ci' "$TMP_ROOT/documented/AGENTS.gradient.md"
grep -q 'preserve ledger ordering' "$TMP_ROOT/documented/AGENTS.gradient.md"
grep -q 'Adapter modules own external protocol translation' "$TMP_ROOT/documented/AGENTS.gradient.md"
grep -q '"path": ".agent/skills"' "$TMP_ROOT/documented/.gradient/harness/resolution.json"
! grep -q 'npm test' "$TMP_ROOT/documented/AGENTS.gradient.md"
! grep -q 'must-not-be-guessed' "$TMP_ROOT/documented/AGENTS.gradient.md"

mkdir -p "$TMP_ROOT/sparse"
git -C "$TMP_ROOT/sparse" init >/dev/null
printf '{"scripts":{"test":"npm test"}}\n' > "$TMP_ROOT/sparse/package.json"
cat > "$TMP_ROOT/sparse/AGENTS.md" <<'EOF'
# Sparse Guidance

Product gate must be selected by the release owner.
EOF
"$TMP_ROOT/gradient" init repo --profile solo-frontier "$TMP_ROOT/sparse" >/dev/null

grep -q 'No product verification command detected' "$TMP_ROOT/sparse/AGENTS.gradient.md"
! grep -q 'npm test' "$TMP_ROOT/sparse/AGENTS.gradient.md"
! grep -q 'Product gate must be selected by the release owner' "$TMP_ROOT/sparse/AGENTS.gradient.md"
! grep -q 'gradient validate` as the product gate' "$TMP_ROOT/sparse/AGENTS.gradient.md"

echo "tailoring generality regression passed"
