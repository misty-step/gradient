# Security Policy

Gradient is a public-safe control-plane scaffold. Treat any leak of secrets,
private deployment details, customer data, raw traces, or private prompts as a
security issue.

## Reporting

Please report vulnerabilities through GitHub private vulnerability reporting
when available for this repository. If that is not available, open a minimal
public issue that says a private report is needed, without including exploit
details or sensitive data.

## Supported Versions

Gradient is pre-1.0. Security fixes target the default branch until release
channels exist.

## Expected Boundaries

- Public examples must be synthetic.
- Private context belongs in ignored local files or private profile repos.
- Evidence may reference redacted trace summaries, not raw trace stores.
- CI must never require secrets for the public validation path.
