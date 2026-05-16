# Experimentation Roadmap

Gradient should reach measurable experiments quickly. The first bindings are
useful starting points, not final architecture.

## Goal

Implement enough of Harness, Work, Fleet, Context, and Policy to compare design
choices against real workflows.

The standard is not "does the abstraction look clean?" The standard is:

- does work move faster;
- does review get easier;
- does quality stay high or improve;
- do failures become easier to diagnose;
- can a change be evaluated before promotion.

## Near-Term Sequence

### 1. Harness V0

Build a small Gradient-owned Harness contract and adapter.

Inputs:

- Spellbook as reference implementation;
- repo-local skill bundles;
- model/provider defaults;
- approved workflow gates.

Experiment:

- Gradient-native harness, with Spellbook as an optional external primitive
  library;
- Gradient-opinionated harness generated from profile config;
- hybrid approach where Spellbook remains the primitive library but Gradient
  owns the profile and promotion rules.

Success:

- one workflow can resolve a reproducible harness contract;
- changing a skill/model/profile produces an eval delta.

### 2. Work V0

Build Work adapters for at least two sources so the interface is not overfit.

Initial targets:

- Orbital / `work-adapter-prototype`;
- local `backlog.d/` directories;
- GitHub Issues.

Possible later targets:

- Linear;
- Jira;
- Markdown task files;
- OpenAI Symphony-style work graphs or task orchestration.

Success:

- the same Gradient workflow can lease, run, and complete work from two sources;
- acceptance criteria and evidence requirements survive source translation.

### 3. Fleet V0

Build Fleet around a stable run record before optimizing execution.

Initial targets:

- Olympus;
- local supervised agents;
- scheduled/headless local work;
- OpenAI Symphony-style orchestration as a reference or backend if it proves
  useful.

Success:

- run status, artifacts, retries, and operator interventions are normalized;
- one run can be replayed as evidence regardless of backend.

### 4. Context V0

Build a small typed context packet, not a full memory platform.

Initial targets:

- repo files;
- docs directories;
- prior run evidence;
- selected systems of record through adapters.

Success:

- every context item has provenance, freshness, permissions, and citations;
- retrieval failures can become eval cases.

### 5. Policy V0

Implement Policy soon enough to steer the other modules.

Minimum:

- evidence packet schema;
- feedback taxonomy;
- eval result record;
- change gate record;
- weekly readout template.

Success:

- a Harness, Work, Fleet, or Context change cannot be promoted without a before
  and after signal;
- feedback routes to a module owner instead of becoming chat residue.

## Experiment Backlog

- Compare the Gradient-native Harness against optional external primitive
  libraries such as Spellbook.
- Compare Orbital Work adapter against local `backlog.d/` parsing.
- Compare Orbital Work adapter against GitHub Issues.
- Compare Olympus Fleet against a local supervised runner.
- Investigate whether OpenAI Symphony should inform Work graphs, Fleet runs, or
  both.
- Test whether Context can remain a small packet contract before a memory
  service exists.
- Define the first five golden workflows and run them before/after harness
  changes.

## Decision Rule

Treat a source as default only after it wins on evidence:

- fewer adapter leaks;
- clearer evidence packets;
- lower review time;
- lower defect/rework rate;
- better operator experience;
- simpler deployment story.

Until then, every binding is provisional.
