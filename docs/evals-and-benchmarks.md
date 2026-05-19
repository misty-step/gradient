# Evals And Benchmarks

Gradient's eval system starts as deterministic local QA and should grow into
the Policy module's reusable benchmark surface.

## Design Direction

Gradient should evaluate the system it actually ships:

- **Structural tests** prove schemas, profiles, work records, harness
  projections, and public-safe artifacts are coherent.
- **Quality fixtures** encode product promises as deterministic cases with a
  named module, rationale, runner, and pass/fail result.
- **Evidence and policy checks** prove that work cannot close without recorded
  proof and a passing policy outcome.
- **Trace-backed evals** come later, when agent behavior itself is under review.
  The trace backend is an adapter; Gradient stores redacted trace references and
  eval results.
- **External runners** such as promptfoo, OpenAI evals, Langfuse, LangSmith, or
  Raindrop belong behind Policy runners or profile bindings, not in core module
  semantics.

The first durable rule is to prefer code-graded fixtures whenever the claim can
be made deterministic. LLM-graded evals are useful for harness quality and
semantic judgment, but they should be introduced only with explicit rubrics,
calibration examples, and recorded grader versions.

## Current Implementation

`gradient eval` runs:

1. public-safe scanning;
2. existing structural fixtures for security, trace requirements, readiness,
   context provenance, policy verdicts, and harness resolution;
3. quality gates from `evals/gradient-quality-fixtures.json`;
4. core workspace regression scripts when running inside the Gradient checkout.

The quality fixture format is intentionally small:

```json
{
  "suites": [
    {
      "id": "harness-tailoring",
      "module": "Harness",
      "policy_stage": "Policy/Eval",
      "rationale": "Why this suite matters",
      "cases": [
        {
          "id": "source-backed-product-gates",
          "runner": "local-command",
          "command": "scripts/test-tailoring-generality.sh",
          "summary": "What this proves"
        }
      ]
    }
  ]
}
```

Supported first-pass runners:

- `local-command`: runs a deterministic local command.
- `internal-readiness-fixtures`: runs Gradient's readiness fixture evaluator.

When run in the Gradient core checkout, `gradient eval` writes a public-safe
durable report under `.gradient/evals/reports/` and command artifacts beside
that report. `gradient eval --report <path>` writes to a caller-selected path.
`gradient eval --no-report` keeps the run side-effect free. `gradient eval
list` shows prior durable reports. `gradient eval show latest` prints a
human-readable view of the newest report.

Eval reports should be the source of truth for what ran. Each result records
the suite, case ID, module, lifecycle stage, scope, runner, command or internal
evaluator, status, duration, summary, and artifact reference when one exists.
The current scopes are:

- `current-repo`: structural checks over the repository where the command runs;
- `gradient-core`: Gradient's own quality gates and core regression scripts.

Command artifacts should include the command, assertion summary, exit status,
and captured output so a reviewer can understand the evaluated behavior without
reading the implementation first.

## Initial Benchmark Themes

The first suites measure the mistakes Gradient has already made:

- **Harness tailoring:** repo init must be specific when target evidence is
  specific and conservative when target evidence is weak.
- **Agent readiness:** Gradient must distinguish low-readiness repos from repos
  prepared for governed agent work.
- **Evidence policy loop:** Gradient must record required evidence and block
  closure unless policy proves acceptance.

Future suites should add:

- harness guidance length, specificity, and source-grounding checks;
- generated harness comparison against golden synthetic repositories;
- trace-backed agent-behavior evals for planning, tool use, and closure;
- cost, latency, and run-length benchmarks for local fleet workflows;
- policy-pack evals for secrets, approvals, trace retention, and redaction.

## Target-Repo Harness Evals

Generated harness evals should be profile-selected Policy packs, not a copy of
Gradient core's own evals. A target repository harness eval should test the
promises Gradient made while initializing that repository:

- generated guidance is grounded in target repo evidence;
- product gates come from executable scripts or explicit repo guidance;
- Gradient does not invent commands from sparse manifests or prose;
- `gradient resolve` and `gradient validate` pass in the target repo;
- the repository's own selected verification command remains distinct from
  Gradient structural validation;
- evidence capture and close policy work for a minimal local or external work
  reference.

This keeps Gradient useful for arbitrary stacks without making every initialized
repo inherit Gradient-specific assumptions.

`gradient init` writes a first-pass target-repo eval pack to
`.gradient/evals/target-harness.json`. The pack is deliberately draft-state:
subagents may design, implement, run, critique, and iterate on repo-specific
evals, but Policy and reviewer approval promote them. The generated pack records:

- source anchors from the repo scan;
- failure classes for each case, including generic scaffold and guessed-command
  failures;
- bounded subagent lanes for designer, implementer, tester, and critic roles;
- deterministic internal checks that generated guidance is source-grounded,
  product gates are not guessed, and `gradient validate` remains distinct from
  the target product gate.

This is a Fleet-ready contract, not a core orchestration backend. Fleet may later
dispatch those lanes through a selected local or hosted adapter; Policy still
owns eval requirements, sufficiency, promotion, and feedback routing.

## Research Basis

- OpenAI recommends starting agent workflow evaluation with traces while
  debugging, then moving to datasets and eval runs once "good" is repeatable.
- OpenAI trace grading frames traces as end-to-end records of model calls, tool
  calls, guardrails, and handoffs that can be graded for regressions.
- Anthropic's eval guidance recommends task-specific evals, automated grading
  when possible, and code-based grading as the fastest and most reliable method.
- Claude Code best practices emphasize giving agents verification criteria such
  as tests, screenshots, or expected outputs.
- Promptfoo's coding-agent eval guidance stresses that coding agents must be
  evaluated as systems, including intermediate steps, tool access, side effects,
  cost, latency, and harness architecture.

Sources:

- https://developers.openai.com/api/docs/guides/agent-evals
- https://developers.openai.com/api/docs/guides/trace-grading
- https://platform.claude.com/docs/en/test-and-evaluate/develop-tests
- https://code.claude.com/docs/en/best-practices
- https://www.promptfoo.dev/docs/guides/evaluate-coding-agents/
