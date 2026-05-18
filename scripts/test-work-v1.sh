#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_ROOT="${TMPDIR:-/tmp}/gradient-work-v1-test-$$"

cleanup() {
  rm -rf "$TMP_ROOT"
}
trap cleanup EXIT

mkdir -p "$TMP_ROOT/target/backlog.d/_done" "$TMP_ROOT/target/.gradient/feedback"
git -C "$TMP_ROOT/target" init >/dev/null

cat > "$TMP_ROOT/target/backlog.d/001-foundation.md" <<'ITEM'
---
id: 001-foundation
title: Foundation task
status: done
lifecycle_stage: Intent
module: Work
labels:
  - fixture
acceptance:
  - Foundation task exists.
evidence_required:
  - gradient work show 001-foundation
---

# Foundation
ITEM

cat > "$TMP_ROOT/target/backlog.d/002-dependent.md" <<'ITEM'
---
id: 002-dependent
title: Dependent task
status: ready
lifecycle_stage: Work Graph
module: Work
labels:
  - fixture
dependencies:
  - 001-foundation
source:
  type: github
  id: GH-2
  url: https://example.test/issues/2
acceptance:
  - Dependent task can be selected.
evidence_required:
  - gradient work show 002-dependent
---

# Dependent
ITEM

cat > "$TMP_ROOT/target/backlog.d/003-blocked.md" <<'ITEM'
---
id: 003-blocked
title: Blocked task
status: ready
lifecycle_stage: Work Graph
module: Work
labels:
  - fixture
dependencies:
  - 999-missing
acceptance:
  - Blocked task is not selected.
evidence_required:
  - gradient work show 003-blocked
---

# Blocked
ITEM

cat > "$TMP_ROOT/target/backlog.d/004-local-claim.md" <<'ITEM'
---
id: 004-local-claim
title: Local claim task
status: ready
lifecycle_stage: Fleet Run
module: Work
labels:
  - fixture
acceptance:
  - Local task can be claimed and closed.
evidence_required:
  - gradient capture backlog.d/004-local-claim.md
---

# Local Claim
ITEM

cat > "$TMP_ROOT/target/backlog.d/005-unknown-external.md" <<'ITEM'
---
id: 005-unknown-external
title: Unknown external adapter task
status: ready
lifecycle_stage: Fleet Run
module: Work
source:
  type: asana
  id: ASANA-5
acceptance:
  - Unknown external source is read-only by default.
evidence_required:
  - gradient work show 005-unknown-external
---

# Unknown External
ITEM

cp -R "$ROOT/scripts" "$TMP_ROOT/target/scripts"
cp -R "$ROOT/cmd" "$TMP_ROOT/target/cmd"
cp "$ROOT/go.mod" "$ROOT/go.sum" "$TMP_ROOT/target/"
cp -R "$ROOT/schemas" "$TMP_ROOT/target/schemas"
cp -R "$ROOT/profiles" "$TMP_ROOT/target/profiles"
cp -R "$ROOT/standards" "$TMP_ROOT/target/standards"
cp -R "$ROOT/.agents" "$TMP_ROOT/target/.agents"
cp -R "$ROOT/.claude" "$TMP_ROOT/target/.claude"
cp -R "$ROOT/.codex" "$TMP_ROOT/target/.codex"
cp -R "$ROOT/.pi" "$TMP_ROOT/target/.pi"
cp -R "$ROOT/harness" "$TMP_ROOT/target/harness"
cp "$ROOT/gradient.yaml" "$TMP_ROOT/target/gradient.yaml"

(
  cd "$TMP_ROOT/target"
  ./scripts/gradient.sh resolve >/dev/null
  ./scripts/gradient.sh work list --status ready > work-list.txt
  ./scripts/gradient.sh work next --explain > work-next.txt
  ./scripts/gradient.sh work show 002-dependent > work-show.txt
  if ./scripts/gradient.sh work claim 002-dependent tester > external-claim.txt 2>&1; then
    echo "external claim unexpectedly succeeded"
    exit 1
  fi
  for mutation in ready block fail; do
    if ./scripts/gradient.sh work "$mutation" 002-dependent > "external-$mutation.txt" 2>&1; then
      echo "external $mutation unexpectedly succeeded"
      exit 1
    fi
  done
  if ./scripts/gradient.sh close backlog.d/002-dependent.md > external-close.txt 2>&1; then
    echo "external close unexpectedly succeeded"
    exit 1
  fi
  if ./scripts/gradient.sh work claim 003-blocked tester > blocked-claim.txt 2>&1; then
    echo "blocked claim unexpectedly succeeded"
    exit 1
  fi
  if ./scripts/gradient.sh work claim 005-unknown-external tester > unknown-external-claim.txt 2>&1; then
    echo "unknown external claim unexpectedly succeeded"
    exit 1
  fi
  ./scripts/gradient.sh work claim 004-local-claim tester > work-claim.txt
  ./scripts/gradient.sh capture backlog.d/004-local-claim.md >/dev/null
  ./scripts/gradient.sh close backlog.d/004-local-claim.md > work-close.txt
  if ./scripts/gradient.sh feedback report \
    --module Work \
    --classification bug \
    --severity high \
    --summary "fixture under-specified feedback" \
    --expected "feedback becomes actionable work" \
    --actual "fixture actual" \
    --route backlog > feedback-invalid-route.txt 2>&1; then
    echo "under-specified feedback route unexpectedly succeeded"
    exit 1
  fi
  ./scripts/gradient.sh feedback report \
    --module Work \
    --classification bug \
    --severity high \
    --summary "fixture routed feedback" \
    --expected "feedback becomes actionable work" \
    --actual "fixture actual" \
    --evidence "fixture command output" \
    --route backlog > feedback-route.txt

  grep -q $'002-dependent\tready\tWork Graph\tWork' work-list.txt
  grep -q $'003-blocked\tready\tWork Graph\tWork\t-\t999-missing' work-list.txt
  grep -q '004-local-claim' work-next.txt
  grep -q 'reason: first ready item after dependency filtering' work-next.txt
  grep -q 'source: type=github id=GH-2 url=https://example.test/issues/2' work-show.txt
  grep -q 'sourced from github' external-claim.txt
  grep -q 'sourced from github' external-ready.txt
  grep -q 'sourced from github' external-block.txt
  grep -q 'sourced from github' external-fail.txt
  grep -q 'sourced from github' external-close.txt
  grep -q 'blocked by dependencies: 999-missing' blocked-claim.txt
  grep -q 'sourced from asana' unknown-external-claim.txt
  grep -q 'backlog.d/004-local-claim.md' work-claim.txt
  grep -q 'backlog.d/_done/004-local-claim.md' work-close.txt
  test ! -e backlog.d/004-local-claim.md
  grep -q '^status: done$' backlog.d/_done/004-local-claim.md
  grep -q '^lifecycle_stage: Feedback$' backlog.d/_done/004-local-claim.md
  grep -q 'requires at least one --evidence' feedback-invalid-route.txt
  grep -q 'fixture routed feedback' backlog.d/006-fixture-routed-feedback.md
  grep -q 'The reported friction is either fixed' backlog.d/006-fixture-routed-feedback.md
)

echo "work v1 regression passed"
