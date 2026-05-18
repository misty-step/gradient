# Security Defaults

Gradient's public repo must never contain secrets, customer data, private
prompts, raw telemetry from real client runs, or deployment-specific configs.

## Secrets

Team and org deployments should use a dedicated secret manager such as
Infisical or an equivalent platform. Gradient artifacts should record secret
access by reference to external audit logs, never by copying secret values or
raw secret-access logs into this repo.

Profile fields:

- `secret_manager`;
- `secret_access_log`;
- `rotation_required`;
- `machine_identity_required`;
- `secret_values_logged: forbidden`.

The default posture is:

- solo/public-safe baseline: external secret manager expected when secrets
  exist, with deployment-defined rotation and machine identity;
- team profile: dedicated secret manager, required rotation, machine identities
  for automation, and external audit-log references;
- enterprise profile: Infisical or equivalent, machine identities for all
  automation, required rotation, and external audit-log references.

Infisical is a good reference system because its platform documents secret
management, machine identities, and audit logs. Gradient should not copy those
logs. It should record stable references to the external audit trail and keep
raw secret values out of Work, Fleet, Context, Evidence, Policy, and Feedback
artifacts.

## Dependency Safety

When Gradient governs a repository with external dependency resolution, require
a lockfile or equivalent locked dependency graph, frozen installs in CI when CI
exists, and a release-delay control unless an explicit package exemption is
documented. Bun's `minimumReleaseAge` is a reference implementation, not the
contract.

The Gradient contract is package-ecosystem neutral:

- **Policy** declares the minimum age, scope, exceptions, and required evidence.
- **Harness** gives agents the repo-local instruction to use the configured
  package-manager adapter rather than guessing from a manifest.
- **Adapters** translate the delay into the local ecosystem: version-age
  filtering, registry quarantine, mirror promotion delay, package allowlist
  approval, or another deployment-owned control.
- **Evidence** records the locked dependency graph, frozen install proof,
  adapter/enforcement mapping, and any time-bounded exception log.

Team and enterprise profiles now expose:

- `package_manager`;
- `lockfile`;
- `frozen_installs`;
- `lifecycle_scripts`;
- `minimum_release_age_seconds`;
- `release_age_exceptions`.

The `security-defaults` policy pack also appears in the standards manifest as a
release-delay policy. Use at least three days (`259200`) for team profiles and
one week (`604800`) for enterprise profiles unless a policy pack justifies a
different value. Exemptions must name the package or dependency set, owner,
reason, expiry, approver, risk, and compensating control.

Do not infer the enforcement command from a package manifest alone. Sparse
repositories without a documented package-manager adapter should produce
readiness work, not a guessed npm, Bun, pip, Cargo, Maven, Go, or container
registry rule.

## Evidence

Run and evidence records should include IDs, artifact paths, approval decisions,
policy outcomes, timestamps, and redaction status. They should not include
secret values, token substrings, private repo URLs, customer identifiers, or raw
private transcripts.

Policy/Eval gates should reject public-safe artifacts that contain raw API keys,
GitHub tokens, private keys, AWS secret assignments, or other credential-shaped
strings. Red fixtures should be generated or split so the repository can test
the scanner without committing a live-looking secret.

## Sources

- <https://infisical.com/docs/documentation/platform/audit-logs>
- <https://infisical.com/docs/documentation/platform/organization>
- <https://bun.com/docs/cli/install>
