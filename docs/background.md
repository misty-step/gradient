# Background

Gradient comes from a practical AI operations problem: organizations are being
told to "use AI," but users have radically different levels of fluency. Without
standards and review loops, powerful tools let inexperienced users produce more
low-quality output faster. The bottleneck moves to senior review, context
quality, workflow discipline, and governance.

The opportunity is not prompt training. The opportunity is a repeatable
operating system for moving teams from ad hoc or no AI use to governed,
reviewable, measurable AI-assisted work.

## Working Thesis

Gradient should provide a packaged AI work environment with strong defaults,
taught through real workflows, measured by evidence, and adapted through
feedback.

The wedge:

- install the operating discipline that keeps AI acceleration from becoming
  output sludge;
- make the first useful action easy;
- gradually increase autonomy only when evidence supports it.

## Adoption Hypotheses

Two hypotheses should both be tested:

1. **Stair-step hypothesis:** teams must move level by level because the human
   role, review muscle, and trust calibration have to change gradually.
2. **Leapfrog hypothesis:** teams without legacy AI habits can skip the messy
   early tooling phase if handed a polished environment with good defaults.

The synthesis:

```text
Leapfrog the tooling. Stair-step the autonomy.
```

Give people strong current defaults immediately. Increase what agents may do
without senior review only when the evidence warrants it.

## Engineering-First Pilot

Start narrow:

- one engineering pod or repo cluster;
- two workflows:
  - new engineer onboarding to first merged PR;
  - bugfix or small feature to reviewed merge-ready PR;
- weekly instrumentation review, exception triage, profile tightening, and
  trust-gate adjustment.

Useful proof metrics:

- time-to-first-merged PR;
- senior review minutes per merged PR;
- review rework rate;
- post-merge defects;
- percentage of work using approved paths;
- engineer/reviewer confidence score.

## What Not To Build Yet

- No cross-department platform before engineering produces real metrics.
- No custom UI or marketplace clone before repo-native assets prove value.
- No client-specific forks.
- No deep integrations unless tied to a measured bottleneck.
- No autonomy claims that outrun senior review capacity.
