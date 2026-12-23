---
name: right-sizing
description: Decides which technology, tool, library, architecture or practice a project should adopt, or how to build or run a system, from current primary sources and sized to the project's real scale, and records the research. Use when the user must choose between real options, asks for the best practice or industry standard, or is starting a project. Not for questions a specification, standard or existing code already answers, such as protocol behavior, error codes or a bug's fix, nor for explaining a concept.
---

# Right-sizing

Training data goes stale, and a best practice is best only at some scale.
Decide from what is true now, for this project's size.

When a specification, standard or the existing code settles the question,
answer from it and cite it; there is nothing to decide.

## 1. Establish the context

The decision turns on scale and constraints: users, traffic and data volume;
team size and skills; budget; existing stack; compliance; timeline.

- Where something is missing but would not change the answer, assume it and
  state the assumption.
- Where it would change the answer, ask before recommending: everything in
  one round, each question with a default the user can accept with a word.

## 2. Research current practice

Before answering, find the primary sources and read each page the decision
rests on: official documentation, specifications, project repositories and
release notes, vendor pricing pages.

- A search excerpt only shows where to look. Open a page before citing it, in
  the reply as in the record.
- Where sources disagree, specifications and official documentation outrank
  maintainers and vendors, who outrank other practitioners, unless the
  repository's `AGENTS.md` or `CLAUDE.md` names its own order.
- For each practice, note who uses it and at what size.

## 3. Fit, then decide

- Keep what fits the context. Reject the rest with a reason tied to that
  context, whether it is too heavy or too light. When asked for the industry
  standard, say which size of organization a practice is standard for.
- Decide wherever evidence decides. Ask the user only about taste or values,
  with one recommendation each.

## 4. Record

Save the research to `docs/research/<topic>.md`, or wherever the repository
already keeps research. Give every finding its own date, also when all sources
were read on the same day, so that each can be rechecked alone:

```markdown
# <Topic>

Surveyed <YYYY-MM-DD>. Context: <the scale and constraints decided on>.

## Findings

- <Claim>. [<Source title>](url), <publication or access date, YYYY-MM-DD>,
  <primary or secondary>.
- <Claim that could not be confirmed>. UNVERIFIED.

## Decision

<What, why it fits, what was rejected and why, which part is hard to undo,
and the change in scale at which to decide again.>
```

End the reply with what the Decision section says. If the repository records
decisions as ADRs, name the one that merits an ADR.
