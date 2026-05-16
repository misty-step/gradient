---
id: 028-evaluate-native-gradient-core
title: Evaluate and migrate to a native Gradient core
status: done
lifecycle_stage: Policy/Eval
owner: gradient-core
acceptance:
  - Compare Go, Rust, Zig, and the prior interpreted command layer against Gradient's CLI, schema, distribution, and embedding needs.
  - Move Gradient command behavior into a native Go CLI while preserving initialized workspace compatibility and managed upgrade behavior.
  - Keep scripts as thin compatibility shims only.
  - Remove the old runtime dependency surface from active implementation and onboarding docs.
evidence_required:
  - go test ./cmd/gradient
  - ./scripts/gradient.sh validate
  - ./scripts/gradient.sh eval
refs:
  - scripts/gradient.sh
  - cmd/gradient/main.go
  - schemas/gradient.schema.json
  - docs/build-strategy.md
---

# Evaluate and migrate to a native Gradient core

Gradient now uses a Go CLI as the product implementation. The shell files under
`scripts/` remain as stable operator entrypoints and compatibility shims.

Decision: use Go for the current native core because it gives simple single
binary distribution, strong enough typing for schemas/artifacts, fast startup,
and a small standard operational footprint. Rust and Zig remain plausible later
only if Gradient needs stronger compile-time modeling or tighter binary/runtime
control than Go provides.
