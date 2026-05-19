#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_ROOT="${TMPDIR:-/tmp}/gradient-target-repo-eval-pack-test-$$"

cleanup() {
  rm -rf "$TMP_ROOT"
}
trap cleanup EXIT

go build -o "$TMP_ROOT/gradient" "$ROOT/cmd/gradient"

mkdir -p "$TMP_ROOT/target/scripts"
git -C "$TMP_ROOT/target" init >/dev/null
cat > "$TMP_ROOT/target/README.md" <<'DOC'
# Target Fixture

Run `./scripts/validate` before merging product changes.
DOC
cat > "$TMP_ROOT/target/scripts/validate" <<'SCRIPT'
#!/usr/bin/env bash
echo product gate ok
SCRIPT
chmod +x "$TMP_ROOT/target/scripts/validate"

"$TMP_ROOT/gradient" init --profile solo-frontier "$TMP_ROOT/target" >/dev/null

(
  cd "$TMP_ROOT/target"
  "$TMP_ROOT/gradient" capture backlog.d/001-gradient-onboarding.md >/dev/null
  "$TMP_ROOT/gradient" eval --no-report > "$TMP_ROOT/target-eval.out"
)

grep -q "PASS target repo eval repo-specific-harness/guidance-grounded-in-scan" "$TMP_ROOT/target-eval.out"
grep -q "PASS target repo eval repo-specific-harness/product-gate-source" "$TMP_ROOT/target-eval.out"
grep -q "PASS target repo eval repo-specific-harness/gradient-product-gate-separation" "$TMP_ROOT/target-eval.out"
grep -q "PASS target repo eval repo-specific-harness/subagent-iteration-contract" "$TMP_ROOT/target-eval.out"
grep -q '"state": "draft"' "$TMP_ROOT/target/.gradient/evals/target-harness.json"
grep -q '"id": "eval-critic"' "$TMP_ROOT/target/.gradient/evals/target-harness.json"
grep -q '"failure_classes"' "$TMP_ROOT/target/.gradient/evals/target-harness.json"

perl -0pi -e 's#./scripts/validate#./scripts/missing#g' "$TMP_ROOT/target/AGENTS.md"
if (
  cd "$TMP_ROOT/target"
  "$TMP_ROOT/gradient" eval --no-report > "$TMP_ROOT/tampered-eval.out" 2>&1
); then
  echo "tampered target guidance unexpectedly passed"
  exit 1
fi
grep -q "product-gate-source failed" "$TMP_ROOT/tampered-eval.out"

echo "target repo eval pack regression passed"
