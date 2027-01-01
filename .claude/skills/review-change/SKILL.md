---
name: review-change
description: Decides how much review a finished change needs, from none to three rounds, and runs it. Use before calling any change to code, configuration or infrastructure finished, however small it looks, before opening a pull request, when the user asks which review a change needs, and when a review has reported findings to deal with. Not for reviewing prose, or for explaining what a change does.
argument-hint: "[trivial | ordinary | important]"
---

# Review a change

This skill belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

**REV-1. Pick the level from the diff, without asking.** What the change touches
decides, not its size or what anyone calls it: one line can open a door. If the
user names a level, use that one. If unsure, take the higher one.

- **Trivial, no review:** wording, comments, formatting, generated files, and
  minor or patch version updates that pass the checks.
- **Important:** the diff touches any of these:
  - login, permissions, sessions, cryptography, secrets or personal data
  - outside input that reaches a query, a shell, a file path, a URL or HTML
  - a migration, or code that deletes or rewrites stored data
  - locks, transactions or state shared between threads or processes
  - an interface others use, changed or removed: exported API, route, command
    flag, configuration or file format
  - infrastructure that is destroyed or replaced, or its access rules, network
    or state
  - the checks themselves: CI, hooks, permissions, gate scripts, lint settings
  - what `AGENTS.md` adds
- **Ordinary:** everything else.

**REV-2. Checks first.** Run the project's checks before a review, because a
reviewer's time is wasted on what a tool finds. Commit first too, because
`mattpocock-skills:code-review` reads only commits. If you may not commit
without asking, do not commit for a review: leave that skill out, here and below,
and use `/code-review high`, which reads uncommitted work.

**REV-3. Ordinary: one pass.** Run `mattpocock-skills:code-review` on the
commits; if it is not installed, run `/code-review high`. Fix, run the checks,
and stop.

**REV-4. Important: up to three rounds.** A round is one run of
`/code-review high`; steps 1 and 2 happen once and do not count.

1. Run `mattpocock-skills:code-review` if it is installed, and fix.
2. If login, secrets, permissions or outside input are involved, run
   `/security-review`.
3. Run `/code-review high`. If it reports an Important finding and you change
   something for it, run it again on the whole change, committed first if you
   may.
4. Stop when a round reports nothing Important. If the third still does, do not
   fix that finding: three rounds of fixes that each leave a new problem point at
   the design. Ask the user. Say what is open, why the fixes did not settle it,
   and whether you recommend another approach, accepting it, or one more round.

A finding with no label is Important. `/security-review` needs commits and an
`origin` remote: without either, have a fresh subagent look for vulnerabilities
instead. Without `origin`, give `/code-review` a commit range.

**REV-5. A finding is a claim.** Before fixing it, reproduce it, with a failing
test if possible, or name the line that proves it. Fix the cause everywhere it
occurs and nothing else. Reject a wrong finding with one line of reason.

**REV-6. Report briefly,** in the pull request or the final reply: the level
and why, the rounds run, findings not fixed and why, new dependencies, and for
an important change the `file:line` places a person should read.
