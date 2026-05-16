---
id: 007-zero-tech-debt-skill
title: Add zero-tech-debt skill to the harness primitive library
status: done
lifecycle_stage: Feedback
owner: gradient-core
acceptance:
- Decide whether zero-tech-debt belongs in Spellbook, Gradient harness, or both.
- Add the skill in the selected primitive library.
- Add an eval seed proving it deletes dead compatibility paths rather than polishing
  them.
evidence_required:
- skill file
- eval seed
- validation output
refs:
- .agents/skills/refactor/SKILL.md
---

# Add zero-tech-debt skill to the harness primitive library

Rework changes from the intended end state, deleting compatibility cruft and
accidental complexity when real callers do not justify preserving them.
