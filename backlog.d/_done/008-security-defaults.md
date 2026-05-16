---
id: 008-security-defaults
title: Add security defaults for team and org rollout
status: done
lifecycle_stage: Policy/Eval
owner: gradient-core
acceptance:
- Document secret-management defaults for team/org profiles.
- Add profile/schema fields for secret manager posture.
- Expand public-safe scan red fixtures.
- Log Bun minimumReleaseAge as runtime dependency-safety default when JS runtime exists.
evidence_required:
- docs/security-defaults.md
- schema/profile update
- failing and passing eval fixtures
refs:
- https://infisical.com/docs
- https://bun.com/docs/pm/cli/install
---

# Add security defaults for team and org rollout

Use external secret managers such as Infisical for real deployments, keep secret
values out of Gradient artifacts, and require supply-chain delay controls when
a JS/Bun runtime is introduced.
