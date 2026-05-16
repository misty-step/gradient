---
id: 027-gradient-native-default-harness
title: Make Gradient native HARNESS the default
status: done
lifecycle_stage: Intent
owner: gradient-core
acceptance:
- Default profiles identify the harness implementation as gradient-native, not spellbook.
- primitive_library supports bundled and local-path libraries.
- gradient install-global writes a config without a hard-coded Spellbook path.
- gradient init on a clean fixture repo succeeds without Spellbook.
- gradient validate accepts the bundled default library and rejects a missing external
  local-path library with a clear diagnostic.
- gradient upgrade continues to manage the bundled default skills.
evidence_required:
- schema/profile diff
- clean-machine harness regression output
- missing external library regression output
- validation output
- eval output
refs:
- docs/context-packets/027-gradient-native-default-harness.md
- docs/module-contracts.md
- docs/decision-log.md
- schemas/gradient.schema.json
- scripts/init-workspace.sh
- scripts/install-global.sh
---

# Make Gradient native HARNESS the default

Deliver the shaped Gradient native HARNESS design. Spellbook remains a valid
external primitive library, but Gradient's default onboarding and repo-local loop
must work without a Spellbook checkout.
