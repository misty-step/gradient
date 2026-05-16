# Ownership And Publication

Gradient should remain public-safe by default.

## Recommended Repository Strategy

Start local until the first implementation boundary is clearer. When publishing:

- use a public repository only for generic schemas, interfaces, docs, and example
  adapters;
- keep deployment profiles that mention real customers in private repos;
- keep customer telemetry, backlogs, transcripts, and configs outside this repo.

## Organization Decision

A founder/product organization is the cleaner long-term home if Gradient is a
reusable product or open-source primitive.

A work organization is the cleaner home if Gradient becomes primarily work
product for managed client deployments.

Current recommendation:

1. Keep this repo local during shaping.
2. Keep it public-safe.
3. Publish under the founder/product organization once it is generic enough.
4. Store company/customer deployment profiles privately, either in internal repos
   or customer-specific private repos.

## Public-Safe Rule

If a file would reveal how a specific company or customer works, it does not
belong in this repository.
