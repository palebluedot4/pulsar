---
paths:
  - "docs/research/**"
---

# Research

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

A survey records what was found on one day, and why a choice was made. What
applies now is in the code, the configuration and the rules. Where a survey
differs from them, they win, and one of the two needs a correction: say so.

- **RES-1. Look first**, in this folder and then in the
  [template's surveys](https://github.com/palebluedot4/nebula/tree/main/docs/research):
  the question may be answered. One subject is one file, named after it, with no date
  or number, which would go wrong at the first correction. Only what matters to this
  project alone goes here. What other projects need too belongs in the template, which
  everyone can read: show the user the text of an issue for it, with no private name
  and no fact about this project, its users or its data, and open it only when they
  agree.
- **RES-2. Start with a header.** `checked` and `decides` are always there:

  ```yaml
  ---
  checked: 2027-01-31
  look_by: 2027-07-01
  decides:
    - vite.config.ts
  watches: vite, vitest
  ---
  ```

  - `checked`: the day on which every source behind the answer was last opened. An
    edit alone never moves it.
  - `decides`: the files that carry the answer, so that both change together. Write
    `decides: []` while the question is open, and when the answer is to leave
    something out. The text says which, and what would change that.
  - `look_by`: when to look again. Leave it out if the subject is settled.
  - `watches`: the tools whose next major version is a reason to look.

- **RES-3. Put the answer first.** Then the evidence, each rejected alternative in
  a line, and what would change the answer.
- **RES-4. Open each source now**, the primary one: memory and an older survey are
  only a start. Link it beside the claim and quote it exactly. Name the version in
  the sentence, since a search shows one line without the header. Mark what no
  source confirmed as **UNVERIFIED**, and your own judgment as that.
- **RES-5. Correct it in place** when the answer changes, with a line on what it
  said before and why that changed. Change the files in `decides` with it. An
  "Update" at the end leaves a wrong answer at the top.
- **RES-6. Delete a survey on which nothing rests**, because its choice was dropped
  or replaced. Say so in the commit message; Git keeps the text. A "no" or a "not
  yet" does rest on its survey: keep that one, or the question is researched again.
