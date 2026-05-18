# Adoption Ladder Readout

Work item: `036-clarify-adoption-ladder-and-assurance-lite`

## Harness-Only Repo

Before this change, the onboarding guidance said to start at Harness, but the
next useful rung was ambiguous: Work and Evidence appeared as separate ordered
steps, so a team with good existing issue tracking could reasonably think it had
to adopt `backlog.d` before Gradient could help review quality.

After this change, the operator path is:

1. Run `gradient init repo --profile solo-frontier /path/to/repo`.
2. Commit the generated harness and profile artifacts.
3. Stay at Harness while shared agent guidance is enough.
4. Move to Assurance only when reviewers need reproducible proof.

The repo does not need local work records, policy packs, richer context, or
fleet orchestration until those layers remove real coordination cost.

## Evidence-Seeking Repo

Before this change, the evidence path implied Work first and Context/Fleet
later, even though the evidence contract already needed work, run, context, and
policy references. That made the ladder look simpler than the evidence packet
actually was.

After this change, the operator path is:

1. Keep the existing tracker if it is already useful.
2. Create Assurance evidence against an external work reference.
3. Include a lightweight run ledger record, cited context note, validation
   transcript, risks, unverified claims, and policy sufficiency verdict.
4. Adopt local Work only when durable local acceptance criteria are missing.
5. Adopt richer Context, Run Ledger history, or Fleet execution only when the
   workflow needs them.

The important distinction is that Assurance does not skip the evidence
contract. It uses the smallest valid records and references needed to make that
contract true.

