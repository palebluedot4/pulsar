---
name: right-sizing
description: Decides which technology, tool, library, architecture or practice fits a project at its real scale, from primary sources opened now, and records the research. Use when the user must choose between real options, asks for the best practice or the industry standard, or is starting a project. Not for what a specification, a standard or the existing code already settles, such as protocol behavior, an error code or a bug's fix, nor for explaining or comparing how things work.
---

# Right-sizing

Training data goes stale, and a best practice is best only at some scale.
Decide from what is true now, for this project's size.

Where a specification, a standard or the existing code settles a part of the
question, cite it for that part, and decide only the rest.

## 1. Look in the repository

- **The scale**, which `AGENTS.md` or `README.md` may state. What the user says
  now wins.
- **An earlier answer**, in `docs/research/`, `docs/adr/` or wherever the
  repository keeps them. If one answers this question, and neither the scale nor
  anything else it rests on has changed, reply with it, its date and its link,
  and stop here. If something has changed, correct that record in step 5.
- **A rule for such records**, such as `.claude/rules/research.md`.

## 2. Establish the context

The decision turns on scale and constraints: load, team, budget, existing
stack, compliance, timeline. For each that is still missing:

- If it would change the answer, ask before recommending: everything in one
  round, each question with a default the user can accept with a word.
- Otherwise assume it, and say so.

## 3. Research

Find the primary sources and open each page the decision rests on: official
documentation, specifications, project repositories and release notes, vendor
pricing. A search excerpt only shows where to look.

- Where sources disagree, specifications and official documentation outrank
  maintainers and vendors, who outrank other practitioners, unless the
  repository names its own order.
- For each practice, note who uses it and at what size.

This step is done when each claim the decision rests on has a page you opened,
or is marked UNVERIFIED.

## 4. Decide

- Keep what fits the context. Reject each alternative with a reason tied to
  that context, whether it is too heavy or too light. When asked for the
  industry standard, say which size of organization it is standard for.
- Decide wherever evidence decides. Ask the user only about taste or values,
  with one recommendation each.
- Say which part is hard to undo, and which change in scale would reopen the
  decision.

## 5. Record

Write the record before the reply, where the repository keeps research and as
its rule says. Without a rule, write `docs/research/<topic>.md` like this:

```markdown
---
checked: <YYYY-MM-DD, the day on which the sources were opened>
---

# <Topic>

<The scale and constraints decided on, and which of them were assumed.>

## Decision

<What, and why it fits. What was rejected, a line each. Which part is hard to
undo. The change in scale at which to decide again.>

## Findings

- <Claim>. [<Source title>](url), <the date or version it gives, if any>.
- <Claim that no source confirmed>. UNVERIFIED.
```

Open the reply with the decision and its reasons, and link the record. If the
repository keeps ADRs and the decision is hard to undo, say that it merits one.
