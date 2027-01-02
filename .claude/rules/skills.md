---
paths:
  - "**/.claude/skills/**"
---

# Skills

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

Why, and how to test one, is in the template's
[survey](https://github.com/palebluedot4/nebula/blob/main/docs/research/writing-skills.md).

- **SK-1. Show the gap first.** Write two or three requests as a user would type them,
  and see what goes wrong without the skill. Only that goes in. An eval is paid for: ask.
- **SK-2. Draft a new skill with `skill-creator`,** Anthropic's own, if the session has
  it, from facts that the user gave. Stop after the draft: cases are folders for
  `claude plugin eval`, not `evals.json`, and its description loop is not used.
- **SK-3. The description** says what the skill does, then when to use it in a user's
  words, then the nearest thing it is not for. Change it after a request that failed, not
  on a guess.
- **SK-4. The body** has one default, the exact command where a slip does harm, and a
  short reason where Claude must judge. Cut each line that changes nothing.
- **SK-5. A skill used in several projects has evals:** with and without it, one request
  that does not name the task, and one near miss.
