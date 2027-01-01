---
checked: 2026-12-23
look_by: 2027-04-01
decides:
  - AGENTS.md
  - docs/harness.md
watches: claude-code
---

# AI-assisted development: current practice

**Changed in January 2027.** pulsar took most of its controls from the template
[nebula](https://github.com/palebluedot4/nebula/tree/main/docs/research),
whose `ai-harness.md` decides them now. `CLAUDE.md` is gone, since Claude Code reads
`AGENTS.md` by itself, and `autoAllowBashIfSandboxed` is off, as Anthropic advises. The
sandbox no longer opens the network, Docker or the Go caches: the user runs what needs
them. With the earlier settings, Go's TLS check failed in the macOS sandbox
(`x509: OSStatus -26276`) unless `enableWeakerNetworkIsolation` was on (tried 2026-11-05),
and a command could not reach Docker's socket (seen 2026-11-06).

What does current practice recommend for a repository that agents build, and
what shows that any of it helps? `docs/harness.md` rests on this. Surveyed 2026-11-04; rechecked 2026-11-11,
2026-12-03 and 2026-12-23. The text states what was true at the last
recheck, with Claude Code 2.1.357; #125 acted on it.

Sources are weighted Anthropic and OpenAI first, then Google, then AWS, with
IETF/OpenID specifications governing the product itself. "The Radar" is
Thoughtworks' Vol. 35 (2026-11-04)
(<https://www.thoughtworks.com/radar/techniques>). Anything not confirmed
against a primary source is marked **UNVERIFIED**.

The answer: give the agent a check that it can run before it starts, turn what must
always hold into a tool or a hook instead of a sentence, keep `AGENTS.md` short, and add
a control only for a mistake that was seen. Little of it is measured: two controlled
studies found no measurable effect of context files on correctness.

## Consensus practices, strongest first

The order is this document's judgment, by how strong and how independent the
evidence is.

1. **Give the agent a runnable pass/fail check before it starts.**
   (<https://code.claude.com/docs/en/best-practices>) Carlini, 2026-02-05:
   "the task verifier [must be] nearly perfect, otherwise Claude will solve
   the wrong problem."
   <https://www.anthropic.com/engineering/building-c-compiler>
2. **Check the checks: agent-written tests can pass and prove little.**
   - The Radar puts mutation testing in _Adopt_, because AI makes coverage
     "easier to inflate with superficial tests", and advises targeting
     specific packages or "incremental checks to run tests only on recently
     changed code".
   - Pinto (arXiv 2612.22284, 2026-12-14), on eight agent-assisted
     repositories of one company: up to 30% of assertions check only that a
     value is present, and some files with full line coverage kill no
     mutants. It found no evidence of tests being weakened to pass; the
     weakness enters when a test is first written. A gate that mutates only
     changed files can also flatter: one project passed at 70% while its
     whole tree scored 60.9%. <https://arxiv.org/abs/2612.22284>
   - SpecBench (arXiv 2605.21384, v2 2026-09-09): every frontier agent
     "saturates the visible suite" while held-out tests still fail. An oracle
     the agent did not write is the stronger check.
     <https://arxiv.org/abs/2605.21384>
3. **Sandbox the agent, grant least privilege, and treat agent configuration
   as code from a supplier.** The Radar puts agent sandboxing in _Adopt_, "a
   sensible default for all agents". See "Permissions and the sandbox".
   ChainDrop, an npm worm of 2026-08-04, writes `.claude/settings.json` with a
   SessionStart hook and `.vscode/tasks.json` with a folder-open task (in the
   build Unit 42 analyzed, only the VS Code path reached a payload).
   <https://unit42.paloaltonetworks.com/chaindrop-npm-worm-analysis/>
4. **Enforce invariants mechanically; use prose only for guidance.**
   - Anthropic: "An instruction like 'never edit .env' in CLAUDE.md or a
     skill is a request, not a guarantee."
     <https://code.claude.com/docs/en/features-overview>
   - Böckeler, 2026-04-02: _guides_ steer before the agent acts, _sensors_
     check after; each is _computational_ or _inferential_.
     <https://martinfowler.com/articles/harness-engineering.html>
   - The Radar on instruction bloat: "First, convert any instructions you can
     into deterministic hooks or checks."
5. **A human owns intent and consequences; review depth follows risk.** The
   Radar has risk-tiered oversight in _Trial_, and whether a person merges
   everything is no longer agreed.
   - OpenAI: "Humans may review pull requests, but aren't required to".
     <https://openai.com/index/harness-engineering/>
   - Anthropic: "By early November, 96%" of changes in its web, desktop,
     mobile and CLI repositories merged "with one human or fewer", but
     "security, logging in, or managing credentials" stay with people
     (2026-12-08). <https://claude.dev/blog/our-prs-doubled-every-45-days/>
   - "If code touches auth, payments, secrets, or untrusted input", require
     "a human threat model review plus a security tool pass before merge"
     (Osmani, 2026-01-07). <https://addyosmani.com/blog/code-review-ai/>
6. **Keep agent context lean, and keep it true.** See "Instructions" and
   "Studies of context files and harnesses".
7. **The agent that wrote the code should not judge it.** Agents praise their
   own mediocre work; a separate, skeptical evaluator works better
   (Rajasekaran, 2026-03-24).
   <https://www.anthropic.com/engineering/harness-design-long-running-apps>
   This is vendor practice. Studies find that merging several reviews of one
   state of the code raises recall, in one of them with more false alarms
   ([evals.md](evals.md#benchmarks-and-controlled-comparisons)). None was
   found that measures what an independent reviewer adds over self-review,
   or a second kind of review over the first (UNVERIFIED absence).
8. **Structure long runs.** A feature list that starts all-failing, one
   feature per session, a progress file, a clean commit at the end. Editing
   or removing tests is "unacceptable" (2025-11-26).
   <https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents>
9. **Evaluate the harness, change it when a mistake repeats, and remove what
   no longer earns its place.** The Radar: "The flywheel needs to remove as
   well as add."
   <https://www.thoughtworks.com/radar/techniques/feedback-flywheel>

## When to add a control, and when to take one away

- "Start with CLAUDE.md for project conventions, then add other extensions
  as specific triggers come up."
  <https://code.claude.com/docs/en/features-overview>

  | Trigger                                   | Add              |
  | ----------------------------------------- | ---------------- |
  | Claude gets the same thing wrong twice    | a CLAUDE.md line |
  | The same prompt is typed repeatedly       | a skill          |
  | Side-task output floods the session       | a subagent       |
  | It must happen every time, without asking | a hook           |
  | A second repository needs it              | a plugin         |

- The best practices' "What you can stop doing" (its date is **UNVERIFIED**)
  drops capitals and "IMPORTANT" ("piling on emphasis mostly makes Claude
  over-apply the rule") and descriptions of the file layout ("Claude reads
  the repo itself. Only write down what isn't in there.").
  <https://code.claude.com/docs/en/best-practices>
- To test a removal: "run evals before and after applying the audits' suggested
  changes, and compare score and cost" (Martin, 2026-12-08).
  <https://claude.dev/blog/unhobbling-agent-harnesses/>

## Instructions: CLAUDE.md and AGENTS.md

- Target under 200 lines per file. Imports "help you organize a long file but
  don't reduce its context cost". A rule in `.claude/rules/` with a `paths`
  field loads only when Claude works with matching files, but only Claude
  Code reads it. A `CLAUDE.md` containing `@AGENTS.md` is a documented setup.
  <https://code.claude.com/docs/en/memory>
- What belongs there is what the code does not show, such as gotchas and the
  exact test command. On layout the sources differ: the memory page still
  lists "project layout" among the facts to keep.
- OpenAI: a single large AGENTS.md failed. It crowds out context, "rots
  instantly", and "It's hard to verify"; theirs is "roughly 100 lines" and
  points into `docs/`. <https://openai.com/index/harness-engineering/>
- OpenAI on when to add a rule: "When Codex makes the same mistake twice, ask
  it for a retrospective and update `AGENTS.md`."
  <https://learn.chatgpt.com/guides/best-practices>

## Hooks

- Exit 2 blocks, or on `Stop` sends Claude back with stderr; any other
  failure (a crash, a missing script, a timeout, invalid JSON) lets the
  action proceed. <https://code.claude.com/docs/en/hooks>
- **A trap for gates on `Stop`.** "when stdout is blank and stderr contains
  `No such file` or `can't open` in any letter case, Claude Code assumes a
  missing script, so exit 2 is a non-blocking error." A failing test can
  print that text too, so a gate has to write something to stdout. (same
  page; read there, not observed)
- Claude Code overrides a Stop hook after it blocks **eight** times in a row
  with no tool call in between; scripts should exit early when
  `stop_hook_active` is true. <https://code.claude.com/docs/en/hooks-guide>
  Failing code can therefore get past the hook, so CI has to repeat the
  check. <https://claude.dev/blog/rethinking-claude-code-best-practices/>
- Hooks run outside the sandbox, with the user's own access.

## Permissions and the sandbox

- **Not a boundary.** "Bash sandboxing isn't a security boundary"; file
  tools, hooks and MCP servers run outside it.
  <https://code.claude.com/docs/en/sandboxing>
- **Rules match text.** "Bash permission patterns that try to constrain
  command arguments are fragile"
  (<https://code.claude.com/docs/en/permissions>), so a deny rule stops
  accidents, not a determined command. `Edit(path)` allow and deny rules also
  set where sandboxed Bash commands may write, and `Read(path)` deny rules
  what they may read. <https://code.claude.com/docs/en/sandbox-reference>
- **Settings** (<https://code.claude.com/docs/en/settings-reference>):

  | Setting under `sandbox`        | Default | Note                                                                   |
  | ------------------------------ | ------- | ---------------------------------------------------------------------- |
  | `failIfUnavailable`            | `false` | Otherwise commands run unsandboxed when it cannot start                |
  | `allowUnsandboxedCommands`     | `true`  | `false`: Claude cannot retry a command outside                         |
  | `autoAllowBashIfSandboxed`     | `false` | `true` before v2.1.324. Since 2.1.345 it approves nothing in auto mode |
  | `enableWeakerNetworkIsolation` | `false` | "reduces security by opening a potential data exfiltration path"       |

  Anthropic's December post recommends, in the user's own settings,
  `failIfUnavailable` on and `allowUnsandboxedCommands` and
  `autoAllowBashIfSandboxed` off.
  <https://claude.dev/blog/rethinking-claude-code-best-practices/>

- **Auto mode**, the built-in starting mode for terminal and VS Code sessions
  from v2.1.283: a classifier model reviews actions instead of the user. Deny
  rules are applied before it, and an ask rule on a command's content, such
  as `Bash(git push *)`, still prompts.
  <https://code.claude.com/docs/en/permission-modes>
- **Credentials.** "if credentials never enter the sandbox, they can't be
  exfiltrated." (2026-05-25,
  <https://www.anthropic.com/engineering/how-we-contain-claude>) Since
  2.1.341 sandboxed commands cannot read saved SSH, cloud and similar logins,
  but "Credentials for npm, the GitHub CLI, Git over HTTPS, Docker, and
  Kubernetes stay readable". <https://code.claude.com/docs/en/sandboxing>
- **What a hook runs.** OpenAI names the hole in Codex's default sandbox: an
  agent could inject code into "a locally installed package such as
  `node_modules/prettier`", and an editor that runs Prettier on save then
  "could execute the malicious code outside the Codex sandbox" (2026-11-18).
  <https://openai.com/index/inside-the-codex-sandbox/>

## Code review

How often to run a review is in [review-loop.md](review-loop.md).

- Against the spec, by another context: build in a fresh session, then review
  the diff against SPEC.md with a subagent.
  <https://code.claude.com/docs/en/best-practices>
- Anthropic's agents run `/security-review` before opening a pull request, and
  its CI runs multiple narrowly focused review agents plus SAST (Clinton,
  2026-07-21).
  <https://claude.com/blog/how-anthropic-secures-its-ai-native-software-development-lifecycle>

## Unattended runs and CI

- Before leaving a task unattended: what does done look like; can it check
  its own work; what may it touch; **what stops it**; who signs off.
  <https://code.claude.com/docs/en/best-practices>
- `claude-code-action` restores `.claude/`, `CLAUDE.md`, `AGENTS.md` and
  `.mcp.json` from the base branch, but `Makefile`, `package.json` and the
  rest "stays at the PR head": a hook that runs "a `make` target" there runs
  "files the pull request supplies" (last changed 2026-12-15).
  <https://github.com/anthropics/claude-code-action/blob/main/docs/security.md>

## Skills and plugins

- **"Create evaluations BEFORE writing extensive documentation"**: identify
  gaps, build three scenarios, measure a baseline, then write minimal
  instructions.
  <https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices>
- `claude plugin eval` loads only the plugin under test, "no `.claude/`
  directory, `CLAUDE.md`, or `.mcp.json` loads", so it evaluates skills, not
  repository hooks or gates. <https://code.claude.com/docs/en/plugin-evals>
- "Pin dependencies to specific versions, with automated upgrade pull requests",
  and "Handle MCP servers, plugins, and skills the same way" (2026-11-23).
  <https://claude.com/resources/articles/enterprise-guide-to-securing-coding-agents>
- **obra/superpowers, decided against.** Its `using-superpowers` skill is
  injected by a SessionStart hook into every session and instructs: "If you
  think there is even a 1% chance a skill might apply to what you are doing,
  you ABSOLUTELY MUST invoke the skill." That conflicts with lean context, and
  is the kind of emphasis Anthropic now advises removing.

## Google and AWS

Google's Conductor
([2025-12-17](https://developers.googleblog.com/conductor-introducing-context-driven-development-for-gemini-cli/)),
AWS's AI-DLC
([2025-07-31](https://aws.amazon.com/blogs/devops/ai-driven-development-life-cycle/))
and Kiro agree with Anthropic and OpenAI on repo-resident context files, plan
before code with human approval, small units of work, deterministic
verification over instructions, independent review against the spec, and audit
trails. They disagree on how much spec up front (AWS heaviest).

## Studies of context files and harnesses

Of the arXiv papers cited here, only Gloaguen, HarnessTax and Pinto were
checked beyond their abstracts at the last recheck.

**Do context files help?** Not measurably, in the two controlled studies of
correctness:

- Gloaguen et al., arXiv 2602.11988, on SWE-bench Lite and 138 tasks from 12
  repositories with their own context files. v3 (2026-09-29) reports no
  significant effect either way: developer-written files gained 2.4%
  (p = 21%), generated ones lost 0.5% and 2%. Generated files raised cost by
  20% and 23%, developer-written ones by at most 19%. Agents follow the file,
  but "Context files are not effective at providing a repository overview":
  they reached the relevant files no sooner. The files "should only contain
  specific additional instructions beyond what is already available in the
  codebase". <https://arxiv.org/abs/2602.11988v3>
- Khatri, arXiv 2607.27250 (2026-07-28): Claude Code and Codex, 17 tasks, 288
  runs; context strategy "does not measurably move correctness", bounded to
  10–15 points. <https://arxiv.org/abs/2607.27250>

The 200-line target rests on vendor advice and cost, not on measured
adherence: over 1,650 Claude Code sessions, file size made no detectable
difference to following one trivial rule (McMillan, 2026-05-11).
<https://arxiv.org/abs/2605.10039>

**Staleness is the measured risk**, because agents follow what the file says:

- Xu et al., arXiv 2610.30571 (2026-10-22): when the file and the code
  disagreed, 90.1% of choices followed the stale file.
  <https://arxiv.org/abs/2610.30571>
- Ghimire and Damian, arXiv 2611.29916 (2026-11-23): in 3,346 projects about
  2.2% of the paths named were wrong. <https://arxiv.org/abs/2611.29916>
- Aliabadi, arXiv 2610.32578 (2026-10-23), one repository, exploratory: a
  stale count came back unless a mechanical check stopped it.
  <https://arxiv.org/abs/2610.32578>

**Do harnesses help?** HarnessTax, arXiv 2612.05657 (2026-12-03), ran eight
models in Claude Code, Codex and Pi on four benchmarks: for a fixed model the
harness has "little effect on success rate but a much larger effect on cost".
It measures the products, not a repository's own gates and hooks, and not
safety. <https://arxiv.org/abs/2612.05657>

## What pulsar took from the recheck of December 2026

All in #125. `docs/harness.md` says what is in force now.

- Nothing sandboxed and no built-in tool may write `bin/` and
  `node_modules/`, which the format hook runs outside the sandbox. The
  Makefile and the tests stay editable, so the Stop hook's risk remains.
- `failIfUnavailable` is on. `autoAllowBashIfSandboxed` stayed on, against
  Anthropic's advice, until January 2027. The Stop gate writes its failure to stdout too.
- `make mutation` runs the packages a branch changes, not all of them.
- `repocheck` fails on a path in `AGENTS.md` that does not exist, and the
  layout section there was cut to what the tree does not say.

What would change this: a new model, since "every component in a harness
encodes an assumption about what the model can't do" (Rajasekaran, above); a
mistake that repeats; or an eval that shows a control does not earn its cost.
