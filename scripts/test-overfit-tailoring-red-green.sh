#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_ROOT="${TMPDIR:-/tmp}/gradient-overfit-tailoring-red-green-test-$$"

cleanup() {
  rm -rf "$TMP_ROOT"
}
trap cleanup EXIT

go build -o "$TMP_ROOT/gradient" "$ROOT/cmd/gradient"

mkdir -p "$TMP_ROOT/target"
git -C "$TMP_ROOT/target" init >/dev/null
printf '{"scripts":{"test":"npm test","lint":"eslint ."}}\n' > "$TMP_ROOT/target/package.json"
cat > "$TMP_ROOT/target/AGENTS.md" <<'EOF'
# Sparse Target

This repository still needs its release owner to choose the authoritative
verification command.
EOF

"$TMP_ROOT/gradient" init repo --profile solo-frontier "$TMP_ROOT/target" >/dev/null

grep -q 'No product verification command detected' "$TMP_ROOT/target/AGENTS.gradient.md"
! grep -q 'npm test' "$TMP_ROOT/target/AGENTS.gradient.md"
! grep -q 'eslint .' "$TMP_ROOT/target/AGENTS.gradient.md"
! grep -q 'release owner to choose' "$TMP_ROOT/target/AGENTS.gradient.md"
! grep -q 'gradient validate` as the product gate' "$TMP_ROOT/target/AGENTS.gradient.md"

echo "red/green overfit tailoring guard passed"
