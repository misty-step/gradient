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

When Gradient adds a JavaScript or Bun runtime, require a lockfile, frozen
installs in CI, and a release-age delay such as Bun's `minimumReleaseAge`
unless an explicit package exemption is documented.

Team and enterprise profiles now expose:

- `package_manager`;
- `lockfile`;
- `frozen_installs`;
- `lifecycle_scripts`;
- `minimum_release_age_seconds`;
- `release_age_exceptions`.

Bun documents `minimumReleaseAge` as an install safety control that filters out
new package versions until they are older than a configured number of seconds.
Use at least three days (`259200`) for team profiles and one week (`604800`) for
enterprise profiles unless a policy pack justifies a different value.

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
