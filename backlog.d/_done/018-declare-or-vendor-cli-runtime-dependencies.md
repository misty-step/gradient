---
id: 018-declare-or-vendor-cli-runtime-dependencies
title: Declare Gradient CLI runtime dependencies
status: done
lifecycle_stage: Feedback
owner: gradient-core
acceptance:
  - The repo declares the dependencies required by Gradient CLI commands.
  - A fresh checkout has one documented command path for validation.
  - Missing runtime dependencies fail with operator-readable guidance.
evidence_required:
  - README bootstrap section
  - gradient validate output
  - gradient eval output
refs:
  - README.md
  - go.mod
  - scripts/gradient.sh
---

# Declare Gradient CLI runtime dependencies

The original issue was that Gradient validation depended on undeclared ambient
machine state. That is closed by the native Go module: `go.mod` declares the
command dependency surface, and all operator scripts dispatch through the same
Go CLI.

Current validation path:

```sh
./scripts/gradient.sh validate
./scripts/gradient.sh eval
```
