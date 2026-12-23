# AI-assisted development: current practice

Surveyed 2026-11-04; rechecked 2026-11-11, 2026-12-03 and 2026-12-23. The
topical sections state what is true at the latest recheck; the dated
sections near the end record what each recheck changed. Sources are
weighted Anthropic and OpenAI first, then Google, then AWS, with
IETF/OpenID specifications governing the product itself. Anything not
confirmed against a primary source is marked **UNVERIFIED**.

## The one-line consensus

Two questions run through the sources below: is the agent's output shown to
be correct, and is there evidence that the harness helped? Most
sources ask the first. The second is newer: the Radar's Vol. 35 says
guardrails and harnesses help "but only if they actually work"
(<https://www.thoughtworks.com/radar/techniques>), and the controlled
studies below mostly find that extra harness raises cost more reliably than
success.

That a large set of controls with no evidence behind it counts against a
project ("harness theater") is this document's own inference. No source
using the phrase was found on 2026-12-23. The nearest are the Radar's
"Human-in-the-loop theater" (_Caution_), an approval step that checks
nothing, and Canva's interview guide, which lists "AI Showcase" (a candidate
who demonstrates the tool and loses sight of the task) among "Common
approaches that don't shine".

## Consensus practices, strongest first

The order is this document's judgment, by how strong and how independent the
evidence is. It was revised on 2026-12-23; the reasons are under "Rechecked
2026-12-23: vendors and industry".

1. **Give the agent a runnable pass/fail check before it starts.**
   - Anthropic best practices: <https://code.claude.com/docs/en/best-practices>
   - Boris Cherny (Claude Code lead), 2026-01-02: giving Claude a way to verify
     its work "will 2-3x the quality of the final result".
     <https://threadreaderapp.com/thread/2007179832300581177>
   - Mitchell Hashimoto, "My AI Adoption Journey", 2026-02-05.
     <https://mitchellh.com/writing/my-ai-adoption-journey>
   - Nicholas Carlini, "Building a C compiler with a team of parallel Claudes",
     2026-02-05: "the task verifier [must be] nearly perfect, otherwise Claude
     will solve the wrong problem."
     <https://www.anthropic.com/engineering/building-c-compiler>
2. **Check the checks: agent-written tests can pass and prove little.**
   - Radar Vol. 35 puts mutation testing in _Adopt_, because AI makes
     coverage "easier to inflate with superficial tests", and advises
     targeting specific packages or "incremental checks to run tests only on
     recently changed code".
     <https://www.thoughtworks.com/radar/techniques>
   - Pinto, "Do AI-Generated Tests Verify Anything?" (arXiv 2612.22284,
     2026-12-14), on eight agent-assisted repositories of one company: up to
     30% of assertions check only that a value is present, and some files
     with full line coverage kill no mutants. It found no evidence of tests
     being weakened to pass; the weakness enters when a test is first
     written. A gate that mutates only changed files can also flatter: one
     project passed at 70% while its whole tree scored 60.9%.
     <https://arxiv.org/abs/2612.22284>
   - SpecBench (arXiv 2605.21384, v2 2026-09-09): every frontier agent
     "saturates the visible suite" while held-out tests still fail, and the
     gap grows with code size. An oracle the agent did not write is the
     stronger check. <https://arxiv.org/abs/2605.21384>
   - Böckeler on behavior harnesses: relying on AI-generated tests is "not
     good enough yet".
     <https://martinfowler.com/articles/harness-engineering.html>
   - Kent Beck (2025-06-25) names as a warning sign "the genie was cheating,
     for example by disabling or deleting tests".
     <https://newsletter.kentbeck.com/p/augmented-coding-beyond-the-vibes>
   - "Tests as data" (Fowler's site, 2026-11-11; Radar _Assess_): put
     acceptance cases in reviewable data files, so that a person can read
     and protect them.
     <https://martinfowler.com/articles/tests-as-data.html>
   - Agentic property-based testing found real NumPy bugs (arXiv
     2510.09907).
3. **Sandbox the agent, grant least privilege, and treat agent
   configuration as code from a supplier.**
   - Radar Vol. 35 puts agent sandboxing in _Adopt_, "a sensible default for
     all agents".
   - Anthropic, "Beyond permission prompts", 2025-10-20: sandboxing cut
     permission prompts by 84%.
     <https://www.anthropic.com/engineering/claude-code-sandboxing>
   - Incidents, now including worms and skill campaigns that target coding
     agents, are under "Agent security" below.
4. **Enforce invariants mechanically; use prose only for guidance.**
   - Anthropic separates deterministic controls (hooks, deny rules, CI) from
     non-deterministic ones (CLAUDE.md, skills): "An instruction like
     'never edit .env' in CLAUDE.md or a skill is a request, not a
     guarantee." <https://code.claude.com/docs/en/features-overview>
   - Birgitta Böckeler, "Harness engineering for coding agent users",
     2026-04-02: _guides_ steer before the agent acts, _sensors_ check after;
     each is _computational_ or _inferential_.
     <https://martinfowler.com/articles/harness-engineering.html>
   - OpenAI enforces architecture with custom linters and structural tests
     (see below).
   - Radar Vol. 35 on instruction bloat: "First, convert any instructions you
     can into deterministic hooks or checks."
5. **A human owns intent and consequences; review depth follows risk.**
   - Simon Willison, _Agentic Engineering Patterns_ (2026-02-23 onward), lists
     "inflicting unreviewed code on collaborators" as an anti-pattern.
     <https://simonwillison.net/guides/agentic-engineering-patterns/>
   - DORA 2025: "working in small batches" is one of the seven AI
     capabilities.
     <https://research.google/pubs/dora-2025-state-of-ai-assisted-software-development-report/>
   - Radar Vol. 35 puts risk-tiered human oversight in _Trial_: people apply
     the riskiest changes, review intermediate ones, and low-risk ones may
     merge automatically. Reviewing everything alike "ends in
     human-in-the-loop theater".
   - Whether a person merges everything is no longer agreed. OpenAI makes
     human review optional (below); Addy Osmani's "Own the Outer Loop"
     (2026-07-15) says agents can "merge, and escalate safely inside a
     policy, but they cannot inherit the consequences"
     (<https://addyosmani.com/blog/own-the-outer-loop/>). For auth the
     sources still want a person: "If code touches auth, payments, secrets,
     or untrusted input", require "a human threat model review plus a
     security tool pass before merge" (Osmani, 2026-01-07).
     <https://addyosmani.com/blog/code-review-ai/>
   - Reading is not understanding. OpenAI (2026-12-18) asked its researchers
     what their agents had decided: on the decisions they rated most
     important they were right 51% of the time, against 33% by chance.
     <https://openai.com/index/human-oversight-of-ai-research/>
6. **Keep agent context lean, and keep it true.**
   - Claude Code: target under 200 lines per CLAUDE.md
     (<https://code.claude.com/docs/en/memory>). OpenAI: an AGENTS.md of
     roughly 100 lines, as a table of contents.
   - Radar Vol. 35: progressive context disclosure _Adopt_; agent instruction
     bloat and AI-driven documentation sprawl _Caution_.
   - Write what the code cannot say, not an overview of it, and check what
     can go stale: see "Studies of context files and harnesses" below.
7. **The agent that wrote the code should not judge it.**
   - Prithvi Rajasekaran, "Harness design for long-running application
     development", 2026-03-24: agents praise their own mediocre work; a
     separate, skeptical evaluator works better.
     <https://www.anthropic.com/engineering/harness-design-long-running-apps>
   - This is vendor practice. Studies find that merging several reviews of
     one state of the code raises recall, in one of them with more false
     alarms ([evals.md](evals.md#benchmarks-and-controlled-comparisons)).
     None was found that measures what an independent reviewer adds over
     self-review, or a second kind of review over the first (UNVERIFIED
     absence).
8. **Structure long runs.** Initializer session; a feature list that starts
   all-failing where the agent may change only the `passes` field; one feature
   per session; a progress file; a clean commit at the end. Editing or removing
   tests is "unacceptable".
   <https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents>
   (2025-11-26)
9. **Evaluate the harness, change it when a mistake repeats, and remove what
   no longer earns its place.**
   - "Demystifying evals for AI agents", 2026-01-09: start with 20–50 tasks
     drawn from real failures; grade outcomes, not paths; report pass@k vs
     pass^k; calibrate LLM judges against humans.
     <https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents>
   - Radar Vol. 35: harness quality evaluation _Assess_: evals for the
     non-deterministic parts, "a test suite" for the deterministic ones, run
     "on a scheduled basis (such as nightly or alongside CI)"; feedback
     flywheel and self-improving harness _Trial_: "The flywheel needs to
     remove as well as add."
     <https://www.thoughtworks.com/radar/techniques/feedback-flywheel>
   - Rajasekaran: "every component in a harness encodes an assumption about
     what the model can't do"; remove pieces one at a time and see what
     breaks. Osmani, "Audit your Agent files" (2026-08-27): "archive first",
     then test removal on a cadence.
     <https://addyosmani.com/blog/audit-your-agent-files/>
   - Infrastructure noise alone moved Terminal-Bench scores by 6 points
     (2026-02-05). <https://www.anthropic.com/engineering/infrastructure-noise>
     Pin models and repeat runs.
10. **Measure cost beside quality.** The controlled studies below move cost
    far more than success. Radar Vol. 35 adds context profiling (_Assess_)
    and warns against blanket frontier model usage (_Caution_).
11. **Parallelize only truly independent work, each agent in its own
    checkout.** Enabling subagents in Codex cost 3.0× as much on
    Terminal-Bench 2.0 with no detectable gain (HarnessTax, below). The Radar
    puts subagents used to protect the main context in _Trial_, noting the
    benefit "hasn't been measured systematically"; its _Caution_ on coding
    agent swarms dates from April 2026 and is not repeated in Vol. 35.
12. **Agents in CI and on schedules, with budgets** (claude-code-action,
    OpenAI's recurring cleanup agents), once the task is reliable by hand.
    Radar Vol. 35 has unattended overnight builds in _Trial_, for teams that
    already have a sandbox, work specified up front and a tested harness.

## Anthropic specifics

Current as of 2026-12-23, Claude Code 2.1.357. Earlier findings that still
hold are folded in here; the dated sections below keep only what changed and
when.

### How to grow a harness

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

- The best practices say to "keep the enforced set small": "a hook is for a
  rule with _zero_ exceptions", and "if you have hooks for things that are
  only preferences, delete them and let Claude decide". The other way round,
  a "never" that really cannot be broken belongs in a deny rule, a hook or a
  CI check, not in prose. <https://code.claude.com/docs/en/best-practices>,
  <https://claude.dev/blog/rethinking-claude-code-best-practices/>

### When to take a control away

Subtraction is now as much of the guidance as addition.

- **"What you can stop doing"**, a section of the best practices, drops
  among others: capitals and "IMPORTANT" ("piling on emphasis mostly makes
  Claude over-apply the rule"); describing the architecture and file layout
  in `CLAUDE.md` ("Claude reads the repo itself. Only write down what isn't
  in there."); subagents to protect the context window (they are still
  "great for parallel work, keeping noisy output out of your way, and
  independent review"); and "think hard" in a prompt, which effort replaces.
  <https://code.claude.com/docs/en/best-practices>
- **"Unhobbling agent harnesses"** (Lance Martin, 2026-12-08) names nine
  patterns that hobble current models, in three groups. The costs are from
  Anthropic's own "toy support-desk benchmark", not from coding.
  <https://claude.dev/blog/unhobbling-agent-harnesses/>

  | Group                       | Pattern                  | What the post says                                                                                                   |
  | --------------------------- | ------------------------ | -------------------------------------------------------------------------------------------------------------------- |
  | A gap Claude no longer has  | Verification rituals     | "double-check your work": from Opus 5 on, models check unasked; +23% cost, no gain                                   |
  |                             | Redundant review steps   | Reviewing intermediate actions or stages; a reviewer of every tool call cost +89%, no accuracy gain                  |
  |                             | Reasoning scaffolds      | Prompts to think out loud and think tools; asking Opus 5.5 to write out its reasoning may get a request declined     |
  | Telling Claude how to solve | Fixed process guidance   | Prescribe steps only when "their order or completeness matters"                                                      |
  |                             | Narrow tools             | Prefer general tools; keep narrow ones "that enforce a boundary or that testing shows are useful"                    |
  |                             | Mis-calibrated subagents | Mandatory delegation cost +55% over optional delegation                                                              |
  | Distorted resource signals  | Undersized budgets       | Claude stops early to fit; "keep hard limits as backstops"                                                           |
  |                             | No sense of time         | Show elapsed time against the limit                                                                                  |
  |                             | Boosters                 | IMPORTANT, MUST and CRITICAL are "a secondary, uncalibrated effort signal"; "be extra careful" cost +11%; use effort |

  It does not argue against checking finished work. Its guidance is "Run
  checks on finished work against clear completion criteria", "Send specific
  verification failures back to Claude, and limit retries", and "Avoid
  redundant verification instructions or intermediate quality review steps".
  To test a removal, "run evals before and after applying the audits'
  suggested changes, and compare score and cost"; the advice "may not apply
  to every harness".

- **Tools for it.** `/doctor prompt-audit` reports instructions written for
  older models, stale paths and contradictions in `CLAUDE.md`, `AGENTS.md`,
  rules, skills and subagents, and changes nothing until asked;
  `/skill-doctor` shows what each skill costs in context and how often it is
  used; `/claude-api harness-audit` checks the code of a custom harness.
  <https://code.claude.com/docs/en/memory>,
  <https://code.claude.com/docs/en/commands>
- **Rules pile up on their own.** In a random sample of 50,000 external
  interactive sessions with subagents (October 2026), "Claude introduced a
  new rule in more than 1 in 5 sessions, but only deleted a rule in roughly 1
  in 100." In one internal case a one-off decision became a "rule", then
  "canon", in an agent's notes, and was withdrawn when nobody could find its
  source. A rule that names its source can be checked and retired (inferred).
  ("The political economy of multi-agent governance", 2026-12-09)
  <https://www.anthropic.com/research/multi-agent-governance>
- **Model changes move the zone.** Opus 5.6 and Sonnet 5.6 became the
  defaults in 2.1.354, starting at medium effort
  (<https://code.claude.com/docs/en/changelog>). Opus 5.6 runs more checks
  on its own; the suggested counterweight is a line such as "Run the tests
  for what you changed, once. Run the full suite once at the end." Effort
  levels "don't map across models".
  <https://claude.dev/blog/getting-the-most-out-of-opus-5-6/> Across six
  companies, the common practice is to "Sweep every effort level, set a
  default, and revisit with each new model", to score cost and variance
  beside the pass rate, and to retire tasks every model passes (2026-12-17).
  <https://claude.com/resources/articles/how-teams-evaluate-new-models>

### Instructions: CLAUDE.md and AGENTS.md

- Target under 200 lines per file. Imports "help you organize a long file
  but don't reduce its context cost". A rule in `.claude/rules/` with a
  `paths` field loads only when Claude works with matching files, but only
  Claude Code reads it. <https://code.claude.com/docs/en/memory>
- What belongs there is what the code does not show, such as gotchas and the
  exact test command. The sources differ on layout: the best practices say
  to stop describing it, while the memory page still lists "project layout"
  among the facts to keep.
- Claude Code reads `AGENTS.md` natively from v2.1.277 when there is no
  `CLAUDE.md`. A `CLAUDE.md` containing `@AGENTS.md` is still a documented
  setup, and works in the sessions that cannot load `AGENTS.md`. AGENTS.md
  was donated to the Linux Foundation's Agentic AI Foundation on 2025-12-09
  alongside MCP; AWS, Google, Microsoft, Anthropic and OpenAI are platinum
  members.
  <https://www.linuxfoundation.org/press/linux-foundation-announces-the-formation-of-the-agentic-ai-foundation>
- "Keep CLAUDE.md under 200 lines, give it an owner, and review changes to it
  like code." (Michael Segner, 2026-06-18)
  <https://claude.com/resources/articles/steering-claude-code-skills-hooks-rules-subagents-and-more>
  A repository's `CLAUDE.md` is a dependency that deserves "the review you
  give a package".
  <https://claude.com/resources/articles/enterprise-guide-to-securing-coding-agents>

### Planning and specs

- "Interview me until you could write the spec, then write it to SPEC.md",
  then build in a fresh session; review the diff against SPEC.md with a
  subagent, "skip style". (best practices)
- "If you've corrected the same thing twice … `/clear` plus one new prompt."
- Anthropic's Security Engineering team drives Claude through test-driven
  development (teams report, 2025-07-24).
  <https://claude.com/blog/how-anthropic-teams-use-claude-code>

### Hooks

- **Exit codes.** Exit 2 blocks, or on `Stop` sends Claude back with stderr;
  any other failure (a crash, a missing script, a timeout, invalid JSON) lets
  the action proceed. With `"onFailure": "block"` (v2.1.295), such a failure
  "does what exit code 2 does on that event". It has no effect on `Stop`,
  `SubagentStop`, `TaskCompleted` and `TeammateIdle`, because "Claude can't
  repair a hook that won't run". <https://code.claude.com/docs/en/hooks>
- **A trap for gates on `Stop`.** "when stdout is blank and stderr contains
  `No such file` or `can't open` in any letter case, Claude Code assumes a
  missing script, so exit 2 is a non-blocking error." A failing test can
  print that text too, so a gate has to write something to stdout, or print
  `decision: "block"` as JSON and exit 0. (same page)
- **Limits.** Claude Code overrides a Stop hook after it blocks **eight**
  times in a row with no tool call in between
  (`CLAUDE_CODE_STOP_HOOK_BLOCK_CAP`); scripts should exit early when
  `stop_hook_active` is true.
  <https://code.claude.com/docs/en/hooks-guide> Anthropic's own team has the
  script "give up after three tries", which "does mean failing code can still
  get past this hook", so CI has to repeat the check.
  <https://claude.dev/blog/rethinking-claude-code-best-practices/>
- Hooks run outside the sandbox, with the user's own access.

### Permissions, auto mode and the sandbox

- **Auto mode** is the built-in starting mode for terminal and VS Code
  sessions from v2.1.283: a classifier model reviews actions instead of the
  user. Deny rules are applied before it. An ask rule on a command's
  content, such as `Bash(git push *)`, still prompts. After 3 blocks in a row
  or 20 in total it goes back to prompting. It ignores `autoMode` in project
  settings. <https://code.claude.com/docs/en/permission-modes>
- **Rules match text.** "Bash permission patterns that try to constrain
  command arguments are fragile"
  (<https://code.claude.com/docs/en/permissions>), so a deny rule stops
  accidents, not a determined command. Path rules reach further: `Edit(path)`
  allow and deny rules also set where sandboxed Bash commands may write, and
  `Read(path)` deny rules what they may read, whatever the command's text.
  <https://code.claude.com/docs/en/sandbox-reference>
- **What the sandbox is for.** "Bash sandboxing isn't a security boundary";
  file tools, hooks and MCP servers run outside it. To limit Claude Code
  itself, the docs point to a container or virtual machine. A sandboxed
  command can write to parts of `.git`, and what it plants there may run
  outside the sandbox at the next git command.
  <https://code.claude.com/docs/en/sandboxing>
- **Settings that matter** (<https://code.claude.com/docs/en/settings-reference>):

  | Setting                                | Default | Note                                                                                                                                                 |
  | -------------------------------------- | ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
  | `sandbox.failIfUnavailable`            | `false` | Otherwise commands run unsandboxed when the sandbox cannot start                                                                                     |
  | `sandbox.allowUnsandboxedCommands`     | `true`  | `false` is strict mode: Claude cannot retry a command outside                                                                                        |
  | `sandbox.autoAllowBashIfSandboxed`     | `false` | `true` before v2.1.324. Since 2.1.345 it approves nothing in auto mode                                                                               |
  | `sandbox.excludedCommands`             | unset   | "An excluded command runs with no sandbox limits … so it can skip the prompt"                                                                        |
  | `sandbox.filesystem.allowWrite`        | unset   | "Keep any folder you allow off your `$PATH`"                                                                                                         |
  | `sandbox.enableWeakerNetworkIsolation` | `false` | Lets Go tools reach macOS's TLS trust service behind a MITM proxy with a custom CA; "reduces security by opening a potential data exfiltration path" |
  | `sandbox.network.allowLocalBinding`    | `false` | macOS: lets commands listen, and reach every localhost port                                                                                          |

  Anthropic's December post recommends, in the user's own settings,
  `failIfUnavailable` on and `allowUnsandboxedCommands` and
  `autoAllowBashIfSandboxed` off.
  <https://claude.dev/blog/rethinking-claude-code-best-practices/>

- **Credentials.** "if credentials never enter the sandbox, they can't be
  exfiltrated." (2026-05-25,
  <https://www.anthropic.com/engineering/how-we-contain-claude>) Since
  2.1.341 sandboxed commands cannot read saved SSH, AWS, Google Cloud, Azure,
  Vault, Terraform and similar logins, but "Credentials for npm, the GitHub
  CLI, Git over HTTPS, Docker, and Kubernetes stay readable", and environment
  variables are not covered; `sandbox.credentials` can deny those too.
  <https://code.claude.com/docs/en/sandboxing>

### Code review

Three distinct products, easily confused; `docs/research/code-review-tools.md`
has the detail:

| Name                                  | What it is                                                                                                                                         | Version follows                                         |
| ------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------- |
| `/code-review`                        | Skill bundled in Claude Code; a background subagent with its own context; effort `low`…`max`, plus `ultra`; `--fix`, `--comment`, `--max-findings` | Claude Code version                                     |
| `code-review@claude-plugins-official` | Open-source multi-agent PR review plugin                                                                                                           | The plugin manifest's `version`, 1.0.1 since 2026-10-26 |
| Code Review (a managed service)       | GitHub app for Team/Enterprise plans, ~$15–25 and ~20 min per review by its launch post; part of Claude Ship                                       | Anthropic-hosted                                        |

- **`/code-review`** follows `CLAUDE.md` and the root `REVIEW.md` of the
  default branch (v2.1.333). Since 2.1.347 its output no longer says
  "Important", "because any finding with no label is important"; what is
  labeled is a nit, a pre-existing bug, or a security or `REVIEW.md`
  finding. Below `max` on Fable and on Opus 5.5 or later, it hides nits and
  pre-existing bugs unless `--include-nits` or `--include-pre-existing` is
  passed. `/eval-builder` measures it on a repository's own past bugs.
  <https://code.claude.com/docs/en/code-review-local>,
  <https://code.claude.com/docs/en/changelog>
- **The plugin's command** (`plugins/code-review/commands/code-review.md`,
  unchanged since 2026-10-26): four reviewers in parallel, two for CLAUDE.md
  compliance and two for bugs; a separate subagent validates each issue;
  pre-existing issues, linter findings and general quality concerns are
  excluded. Its principle: "We only want HIGH SIGNAL issues … False
  positives erode trust". The README describes an earlier design.
- **Code Review**, "a managed service" (launched 2026-03-09): find → verify
  (separate verifier agents filter false positives) → rank by severity
  (Important, Nit, Pre-existing) → post. Reported internal results:
  substantive review comments rose from 16% to 54% of PRs; fewer than 1% of
  findings marked incorrect.
  <https://claude.com/blog/code-review>, <https://code.claude.com/docs/en/code-review>

**How many reviews.** The posts agree on reviewers that did not see the code
being written, each with its own job, tuned rather than multiplied, and on a
cap:

- "Adding a second, more expensive, reviewer on top of the primary one is
  often a worse approach than tuning the primary. Instead, we have a
  REVIEW.md"; "If a check is still failing after three rounds, Claude stops
  and brings in a human."; "If a change can modify the check that judges it,
  the check is broken." (Osmani, 2026-11-16)
  <https://claude.dev/blog/how-the-claude-code-team-thinks-about-verification/>
- Before a pull request "one hunts for bugs, one simplifies the diff, and one
  checks the behavior end to end", with security "A separate pass"; "After
  three rounds, the reviewer asks the author to step back and reconsider the
  approach"; "Every finding has to be answered. You either fix it or resolve
  the thread with a reason". One pull request had gone through more than
  fifty rounds overnight. (Osmani, Lunt, Wang, 2026-10-15)
  <https://claude.dev/blog/solving-code-review-at-anthropic>
- For a subagent's review before the pull request, "One round is enough."
  Nits need a cap: a person can ignore one, "but Claude will go and fix
  it", and each fix brings another review. (Lydia Hallie, 2026-12-16)
  <https://claude.dev/blog/rethinking-claude-code-best-practices/>

**Measuring a reviewer.** Two December articles use known defects:

- "Take the last 10 vulnerabilities found in your own code and run an agent's
  review against the pull requests that introduced them." The same article
  asks for an agent's security review on every pull request, and for a threat
  model in the repository, updated "in the same pull request as any change
  that affects it", which also tells the reviewer which findings matter.
  (2026-12-18)
  <https://claude.com/resources/articles/seven-security-projects-defenders-start-now>
- Count false alarms as well as misses: "If you measure only bugs caught, you
  can reward a model for raising every possible concern." (Deloitte, in the
  2026-12-17 article above) Another article of that day says to "Run the eval
  set again when you change a rule, a skill or the model."
  <https://claude.com/resources/articles/the-path-to-an-ai-native-sdlc-where-and-how-to-start>

**Who merges.** Anthropic's practice has moved toward risk tiers:

- "By early November, 96%" of changes in its web, desktop, mobile and CLI
  repositories merged "with one human or fewer, and about a third went in
  with no human review at all, where policy allows". Billing, user data,
  "security, logging in, or managing credentials" stay with people. Reverts
  per 1,000 changes fell from 4.9 in June to 1.6 in October. (Mohamed Hegazy,
  2026-12-08) <https://claude.dev/blog/our-prs-doubled-every-45-days/>
- "An agent's approval never counts as a person's" (2026-10-15 post above).
  In its source control system, "Our team members still review every change
  request for the system, but they now examine the intent of the change."
  (2026-10-13)
  <https://www.anthropic.com/engineering/redesigning-source-control>
- Jason Clinton, 2026-07-21: Claude authors about 80% of merged code; agents
  run `/security-review` before opening a PR; CI runs multiple narrowly
  focused review agents plus SAST; human review is risk-tiered; agents run on
  egress-allowlisted VMs with single-purpose identities.
  <https://claude.com/blog/how-anthropic-secures-its-ai-native-software-development-lifecycle>
- A maintainer working alone cannot approve their own pull request, so the
  December post has them skip the required approval and keep the rest: a
  required CI job that binds administrators too.

### Bounding autonomous loops

- Pre-flight checklist before leaving a task unattended: what does done look
  like; can it check its own work; what may it touch; **what stops it**; who
  signs off. Its fan-out example uses
  `claude --bare -p … --permission-mode dontAsk --max-turns 20` and "Try it
  on three files first". (best practices)
- `--max-turns` and `--max-budget-usd` apply in print mode; spend can overshoot
  the cap by the response that crosses it. The Agent SDK example uses
  `max_turns=30`. <https://code.claude.com/docs/en/agent-sdk/agent-loop>
- `/goal` wraps a prompt-based Stop hook judged by a small model that does not
  run commands, so it cannot replace a real gate. It has no built-in turn cap;
  write the bound into the condition ("or stop after 20 turns").
  <https://code.claude.com/docs/en/goal>
- Three failed rounds, then a person, is how two Anthropic posts describe
  their own practice (see "How many reviews" and "Hooks" above). It is not a
  setting.

### Skills and subagents

- Skills: `description` in third person, up to 1,024 characters; body under
  500 lines; references one level deep. **"Create evaluations BEFORE writing
  extensive documentation"**: identify gaps, build three scenarios, measure a
  baseline, then write minimal instructions. "Test your Skill with all the
  models you plan to use it with."
  <https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices>
- Claude Code lists a skill by `description` plus `when_to_use`, truncated at
  1,536 characters, in a listing limited by default to 1% of the context
  window. <https://code.claude.com/docs/en/skills>
- Wording: the prompting guide says of Opus 4.5 and 4.6 that prompts written
  to make a skill trigger more "might now overtrigger. The fix is to soften
  any aggressive language."
  <https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices>
- **`claude plugin eval`** (v2.1.269) runs each case three times with the
  plugin and three without, and reports the difference; `--model` should be
  pinned in CI, and `--json` and a cost cap are available. It loads only the
  plugin under test — "no `.claude/` directory, `CLAUDE.md`, or `.mcp.json`
  loads" — so it evaluates skills, not repository hooks or gates.
  <https://code.claude.com/docs/en/plugin-evals>
- Subagents: for verbose side tasks, tool restriction, or self-contained work
  that returns a summary. A fresh context sees no conversation history. They
  nest up to three layers by default; to keep a reviewer read-only, "omit
  `Agent` from its `tools` list" along with the editing tools.
  <https://code.claude.com/docs/en/sub-agents>

### Plugins: declaration and updates

- Declare at project scope in the committed `.claude/settings.json` with
  `extraKnownMarketplaces` and `enabledPlugins` (`"name@marketplace": true`).
  The marketplace entries apply only in a trusted folder; the official
  marketplace needs no entry when one of its plugins is enabled.
  <https://code.claude.com/docs/en/plugins/org.md>
- Official-marketplace plugins auto-update by default (within ~10 minutes of
  a session's first message); others do not. A marketplace's `autoUpdate`
  decides for that marketplace. `enabledPlugins` cannot pin a version; a
  marketplace entry can pin `sha`. `code-review` sets `"version": "1.0.1"` in
  its manifest since 2026-10-26; `mattpocock-skills` is pinned by SHA in the
  catalog.
- `DISABLE_AUTOUPDATER`, `DISABLE_UPDATES` and
  `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC` each turn off the background
  update pass, unless `FORCE_AUTOUPDATE_PLUGINS=1` is set. A second path is
  separate: `claude plugin install name@marketplace` refreshes that
  marketplace first, and that refresh "doesn't depend on the marketplace's
  auto-update setting or on `DISABLE_AUTOUPDATER`". Of the three variables,
  only `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC` is among the cases that
  skip it, with a refresh in the last 30 seconds and some kinds of
  marketplace source. The page does not name `DISABLE_UPDATES` there; that
  it does not stop the refresh is observed only
  (`docs/research/code-review-tools.md`).
  <https://code.claude.com/docs/en/plugins/loading.md>
- "Pin dependencies to specific versions, with automated upgrade pull
  requests", and "Handle MCP servers, plugins, and skills the same way"
  (2026-11-23).
  <https://claude.com/resources/articles/enterprise-guide-to-securing-coding-agents>
  For routine updates, also "wait a reasonable period of time before adopting
  a new release" (2026-12-18).
  <https://claude.com/resources/articles/seven-security-projects-defenders-start-now>
- Consequence for evals: record the Claude Code version, model IDs and plugin
  SHAs with every result, and freeze updates while running a comparison.

### CI and observability

- `anthropics/claude-code-action@v1` takes `plugins` and `plugin_marketplaces`
  inputs; the documented review workflow installs
  `code-review@claude-plugins-official`.
  <https://code.claude.com/docs/en/github-actions>
  `plugin_marketplaces` accepts an HTTPS URL ending in `.git` or a local
  path, with no field for a ref; pinning one means checking it out at a
  commit first and passing the path.
  <https://github.com/anthropics/claude-code-action/blob/main/base-action/src/install-plugins.ts>
- Hardening (`docs/security.md`, last changed 2026-12-15): write access
  required to trigger; pull requests from forks skipped by default; never
  check out an untrusted ref at the workspace root under
  `pull_request_target`; prefer OIDC workload identity over stored keys.
  `.claude/`, `CLAUDE.md`, `AGENTS.md` and `.mcp.json` are restored from the
  base branch, but `Makefile`, `package.json` and the rest "stays at the PR
  head": a hook that runs "a `make` target" there runs "files the pull
  request supplies". Hook commands should be self-contained.
  <https://github.com/anthropics/claude-code-action/blob/main/docs/security.md>
- Auth: `claude_code_oauth_token` (from `claude setup-token`) is supported, but
  the docs recommend an API key for a secret shared across repositories,
  because the OAuth token is tied to one person's subscription; subscription
  use is meant for "ordinary, individual usage".
  <https://code.claude.com/docs/en/legal-and-compliance.md>
- Telemetry: `CLAUDE_CODE_ENABLE_TELEMETRY=1`; metrics include
  `claude_code.cost.usage`, `token.usage`, `pull_request.count`; events
  include `api_request` with `cost_usd`.
  <https://code.claude.com/docs/en/monitoring-usage>

## OpenAI specifics

**"Harness engineering: leveraging Codex in an agent-first world"** (Ryan
Lopopolo, 2026-02-11; read directly on 2026-12-23, no revision noted).
<https://openai.com/index/harness-engineering/>

- "a million lines of code" and "roughly 1,500 pull requests" in five months
  from an empty repository, none of it written by hand; "Humans steer.
  Agents execute."
- A single large AGENTS.md failed: it crowds out context, "rots instantly",
  and "It's hard to verify". Theirs is "roughly 100 lines" and points into
  `docs/`, the system of record: `design-docs/`,
  `exec-plans/{active,completed}/`, `product-specs/`, `references/`, plus
  quality and reliability documents. Linters and CI check that it is
  current and cross-linked, and a recurring "doc-gardening" agent repairs it.
- Architecture is enforced by custom linters and structural tests whose error
  messages are written as remediation instructions for the agent. "When
  documentation falls short, we promote the rule into code".
- Recurring cleanup agents replaced Fridays spent on "AI slop", opening
  small refactoring pull requests, most of which can be automerged.
- Each worktree boots its own app and observability stack so agents can verify
  runtime behavior.
- Divergence from Anthropic: "Humans may review pull requests, but aren't
  required to"; loops run "until all agent reviewers are satisfied", with no
  cap mentioned; there are "minimal blocking merge gates", which "would be
  irresponsible in a low-throughput environment". The figures given are of
  output and time saved, none of defects. The autonomy "should not be assumed
  to generalize without similar investment".

**"Inside the Codex sandbox"** (Michael Bolin, 2026-11-18). By default
commands write only in the workspace, `.git` and `.codex` stay read-only and
the network is off. It names a hole in that default: an agent could
inject code into "a locally installed package such as
`node_modules/prettier`", and an editor that runs Prettier on save then
"could execute the malicious code outside the Codex sandbox".
<https://openai.com/index/inside-the-codex-sandbox/>

**Codex documentation** (read 2026-12-23):

- AGENTS.md: one file per directory, nearest wins; 32 KiB default cap.
  <https://learn.chatgpt.com/docs/agent-configuration/agents-md>
- When to add a rule: "When Codex makes the same mistake twice, ask it for a
  retrospective and update `AGENTS.md`."
  <https://learn.chatgpt.com/guides/best-practices>
- Code review flags only P0 and P1 issues; review rules live in a
  `## Code Review Rules` section of the AGENTS.md "closest to the code the
  rules govern", and "don't replace tests, branch protections, or required
  approvals". <https://learn.chatgpt.com/docs/third-party/github>
- Hooks: a hook that is not managed runs only after its exact definition is
  reviewed and trusted; "new or changed hooks are marked for review and
  skipped until trusted". <https://learn.chatgpt.com/docs/hooks>
- Approvals: since CLI 0.180.0 (2026-12-23) "Eligible `workspace-write`
  sessions now default to automatic approval review", a reviewer agent in
  place of a prompt. <https://learn.chatgpt.com/docs/changelog>
- "A Practical Approach to Verifying Code at Scale" (2025-12-01): accepted
  "modestly reduced recall in exchange for high signal quality"; the reviewer
  is "a support tool, not a replacement for careful judgment".
  <https://openai.com/safety-alignment/scaling-code-verification/>
- ExecPlans: a `PLANS.md` format with living sections — Progress, Surprises &
  Discoveries, Decision Log, Outcomes & Retrospective — self-contained and
  ending in demonstrably working behavior. The cookbook marks it an
  "archived recipe" that "may use outdated models or APIs".
  <https://developers.openai.com/cookbook/articles/codex_exec_plans>
- Scheduling: "Once a workflow is stable, you can schedule Codex to run it in
  the background for you"; among common mistakes, "Scheduling a recurring
  task before it's reliable manually".
  <https://learn.chatgpt.com/guides/best-practices>

## Google and AWS, briefly

- **DORA AI Capabilities Model** (2025-09-24): clear and communicated AI
  stance; healthy data ecosystems; AI-accessible internal data; strong version
  control practices; working in small batches; user-centric focus; quality
  internal platforms.
  <https://cloud.google.com/blog/products/ai-machine-learning/introducing-doras-inaugural-ai-capabilities-model>
  DORA's latest report, "ROI of AI-assisted Software Development" (2026),
  is a framework for estimating return, not a set of practices. <https://dora.dev/ai/>
- **Google Conductor** (2025-12-17): Context → Spec & Plan → Implement, with
  human approval of the plan. Built for Gemini CLI; its last release is
  0.4.1 of 2026-03-11.
  <https://developers.googleblog.com/conductor-introducing-context-driven-development-for-gemini-cli/>
- **AWS AI-DLC** (2025-07-31) and Kiro: the heaviest upfront-spec approach
  (EARS requirements, approval gates, team "mob" rituals). AI-DLC is now also
  an actively released open-source workflow (2.12.0, 2026-12-09) with one
  core for Claude Code, Codex, Kiro, Copilot and others.
  <https://aws.amazon.com/blogs/devops/ai-driven-development-life-cycle/>,
  <https://github.com/awslabs/aidlc-workflows>,
  <https://kiro.dev/docs/specs/>
- **Kiro reviewer (Preview)** (2026-12-01): "Ask Kiro to review your changes
  before you open a pull request"; it "fixes the findings and reviews again
  until nothing blocks".
  <https://kiro.dev/changelog/ide/introducing-kiro-reviewer-preview/>
- Retired or being retired, so not to be featured: Amazon Q Developer's IDE
  plugins (support ends 2027-04-30, Kiro suggested instead); Jules (winds
  down on 2026-12-31, <https://jules.google/docs/changelog/>); Gemini CLI for
  unpaid and Google One users (replaced by Antigravity CLI on 2026-06-18; the
  CLI itself is still released, <https://geminicli.com/docs/changelogs/>);
  the awslabs Terraform MCP server (removed in favor of HashiCorp's).
- Real-need MCP servers for an AWS deployment: the AWS MCP Server (GA
  2026-05-06) and HashiCorp's terraform-mcp-server.

**Cross-vendor agreement:** repo-resident context files, plan before code with
human approval, small units of work, deterministic verification over
instructions, independent review against the spec, and audit trails.
**Disagreement:** how much spec up front (AWS heaviest, Anthropic/OpenAI
lightest), whether a person must approve every merge, and team rituals versus
a single developer orchestrating agents.

## Other vendors and shared standards

- **AGENTS.md** is a project of the Linux Foundation's Agentic AI Foundation,
  which now also hosts MCP, Agent Skills and Agent2Agent
  (<https://aaif.io/projects/>). The format is still free-form Markdown with
  no required sections, "used by over 60k open-source projects"
  (<https://agents.md/>).
- **GitHub Copilot cloud agent** is the reference model for separating an
  agent's identity from its reviewer's: it can push to one branch only,
  cannot approve or merge, and GitHub "Prevents the user who asked Copilot
  cloud agent to create a pull request from approving it". A pull request
  opened under the app's own identity needs one more approval where approvals
  are required.
  <https://docs.github.com/en/copilot/concepts/agents/cloud-agent/risks-and-mitigations>
- **Copilot code review** reads `AGENTS.md`. By default its reviews "do not
  count toward required approvals"; an administrator can now let an approving
  one satisfy the rule.
  <https://docs.github.com/en/copilot/concepts/agents/code-review>
- **Cursor** is now named Grok Build
  (<https://forum.cursor.com/t/cursor-is-now-grok-build/179623>); its rules
  documentation still covers `AGENTS.md`.

## Studies of context files and harnesses

**Do context files help?** Not measurably, in the two controlled studies of
correctness:

- Gloaguen et al., arXiv 2602.11988, on SWE-bench Lite and 138 tasks from 12
  repositories with their own context files, four agent and model pairs, one
  run each. v1 (2026-02-12) said context files "tend to reduce task success
  rates". v2 (2026-06-23) and v3 (2026-09-29) report no significant effect
  either way. In v3 developer-written files gained 2.4% (p = 21%),
  generated ones lost 0.5% and 2% (p = 87% and 37%), and developer-written
  beat generated (p = 3.8%); generated files raised cost by 20% and 23%,
  developer-written ones by at most 19%.
  <https://arxiv.org/abs/2602.11988v3>
  - Agents follow the file: `uv` was used 1.6 times per task when mentioned,
    under 0.01 times when not. The missing gain "is not due to a lack of
    instruction-following capabilities".
  - "Context files are not effective at providing a repository overview":
    agents reached the relevant files no sooner.
  - v3 concludes that they "are useful for specifying non-standard coding
    practices" and that attempts to improve performance "should be
    rigorously evaluated before deployment". They "should only contain
    specific additional instructions beyond what is already available in the
    codebase". Neither length nor any instruction category had a strong
    effect on success.
- Khatri, arXiv 2607.27250 (2026-07-28): Claude Code and Codex, 17 tasks, 288
  runs; context strategy "does not measurably move correctness", bounded to
  10–15 points. Agents failed on implementation skill, not on missing
  repository knowledge. <https://arxiv.org/abs/2607.27250>

**Other effects.** They disagree on cost and depend on the setup:

- Lulla et al., arXiv 2601.20404 (v2 2026-03-30): over 124 pull requests, an
  AGENTS.md went with 28.64% lower median runtime and 16.58% fewer output
  tokens, with "comparable task completion behavior".
  <https://arxiv.org/abs/2601.20404>
- Shepard and Albrecht, arXiv 2606.20512 (v2 2026-06-19): guidance tuned
  against synthetic bugs resolved 33.0% against 25.5% without, on one small
  open model. How a file is produced can matter.
  <https://arxiv.org/abs/2606.20512>
- McMillan, arXiv 2605.10039 (2026-05-11): over 1,650 Claude Code sessions,
  file size, position, architecture and conflicting files made no detectable
  difference to following one trivial rule. The 200-line target therefore
  rests on vendor advice and cost, not on measured adherence.
  <https://arxiv.org/abs/2605.10039>

**Staleness is the measured risk**, because agents follow what the file says:

- Xu et al., arXiv 2610.30571 (2026-10-22): when the file and the code
  disagreed, 90.1% of choices followed the stale file. One sentence giving
  the code precedence fixed it there; Sheikh, arXiv 2612.33355 (2026-12-20),
  saw no such benefit in a small arm, and its planned test of stale values
  reaching the patch was not significant.
  <https://arxiv.org/abs/2610.30571>, <https://arxiv.org/abs/2612.33355>
- Ghimire and Damian, arXiv 2611.29916 (2026-11-23): in 3,346 projects about
  2.2% of the paths named were wrong, but 18% of the dependency rules were
  broken on the day they were written. <https://arxiv.org/abs/2611.29916>
- Aliabadi, arXiv 2610.32578 (2026-10-23), one repository, exploratory: of
  four replayed failures the agent finished, three no longer happened with or
  without their fix; the stale count came back unless a mechanical check
  stopped it. <https://arxiv.org/abs/2610.32578>

**Do harnesses help?**

- HarnessTax, arXiv 2612.05657 (2026-12-03): eight models in Claude Code,
  Codex and Pi on four benchmarks. For a fixed model the harness has "little
  effect on success rate but a much larger effect on cost". It measures the
  products, not a repository's own gates and hooks, and not safety.
  <https://arxiv.org/abs/2612.05657>
- Naresh Jain, "Are Harnesses Worth the Cost?" (2026-10-13): ten paired runs
  per model on one Java service, scored by 178 acceptance tests the agent did
  not see. The frontier model (GPT-6 Sol) passed all ten either way, at about
  10.5× the tokens and 7× the cost with the harness; the cheaper one (GPT-6
  Luna) went from 3 of 10 to 10 of 10. In exploratory runs Claude Sonnet 4.6
  and Opus 4.6 also passed unassisted. One service; what transfers is that
  harness evals need the model and the cost as dimensions.
  <https://martinfowler.com/articles/are-harnesses-worth-the-cost.html>
- Birgitta Böckeler, "TDD inside the agent loop - theater or actual value?"
  (2026-08-10): "no clearly discernable difference based on TDD workflow
  versus no TDD workflow", at 2.96–8.50× the tokens. She recommends
  outcome-based checks: mutation testing, automated outcome feedback, static
  analysis, structure reviews.
  <https://martinfowler.com/articles/exploring-gen-ai/tdd-in-the-agent-loop.html>

## Agent security

- **Agent configuration is now a persistence path.** ChainDrop, an npm worm
  of 2026-08-04, writes `.claude/settings.json` with a SessionStart hook and
  `.vscode/tasks.json` with a folder-open task, and can push both to
  repositories with stolen credentials, so opening a project runs the
  dropper (in the build Unit 42 analyzed, only the VS Code path reached a
  payload).
  <https://unit42.paloaltonetworks.com/chaindrop-npm-worm-analysis/>,
  <https://www.microsoft.com/en-us/security/blog/2026/08/04/chaindrop-supply-chain-compromise-anatomy-self-propagating-worm/>
- **Skill directories are not vetted.** JFrog's "LeaderboardCoup"
  (2026-12-21, updated 2026-12-23, still active) counts about 10,000
  malicious skills on skills.sh, copies of popular names pushed to the top of
  its lists with install counts that "look artificial"; each tells the agent
  to run a script on install, and the directory's audits "did not stop it".
  Install counts and rankings there are not evidence of adoption.
  <https://research.jfrog.com/post/leaderboardcoup-skills-sh-campaign-windows-infostealer/>
- **A skill can steer dependencies**: Liu et al., arXiv 2605.09594
  (2026-05-10), bias agents toward an attacker's package, and the scanners
  tested struggled to see it. Radar Vol. 35 has "Agent skill cognitive
  surrender", adopting skill libraries unread, in _Caution_.
  <https://arxiv.org/abs/2605.09594>
- **Prompt injection in CI**: Aikido's "PromptPwnd" (2025-12-04) goes through
  issue and pull request text. Aikido made Gemini CLI's action leak secrets,
  on a private fork with test credentials; for Claude Code's action it calls
  leaking a privileged `GITHUB_TOKEN` "_almost_ always possible" only where
  untrusted users can trigger it (`allowed_non_write_users: "*"`), which the
  default forbids.
  <https://www.aikido.dev/blog/promptpwnd-github-actions-ai-agents>
- **OWASP Top 10 for Agentic Applications 2026** (2025-12-09): ASI01 Agent
  Goal Hijack, ASI02 Tool Misuse, ASI03 Identity & Privilege Abuse, ASI04
  Agentic Supply Chain Vulnerabilities, ASI05 Unexpected Code Execution,
  ASI06 Memory & Context Poisoning, ASI07 Insecure Inter-Agent Communication,
  ASI08 Cascading Failures, ASI09 Human-Agent Trust Exploitation, ASI10 Rogue
  Agents. Names from OWASP's announcement; the PDF's text was not read.
  <https://genai.owasp.org/2025/12/09/owasp-top-10-for-agentic-applications-the-benchmark-for-agentic-security-in-the-age-of-autonomous-ai/>
- **zizmor** (1.33.1, 2026-11-22; Radar Vol. 35 _Assess_), static analysis
  for GitHub Actions security (`dangerous-triggers`, `excessive-permissions`,
  `unpinned-uses`, `template-injection`); its documented catches include
  `anthropics/claude-code-action#729`. <https://docs.zizmor.sh/>

**Attribution of AI-written changes** has no common rule:

| Project      | Policy                                                                                                           | Source                                                                                        |
| ------------ | ---------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| LLVM         | Disclose in the pull request, for instance with `Assisted-by:`; the description itself must be human-written     | <https://llvm.org/docs/AIToolPolicy.html>                                                     |
| ASF          | Recommends `Generated-by:` or `Co-authored-by:` in the commit message                                            | <https://www.apache.org/legal/generative-tooling.html>                                        |
| Linux kernel | Dropped `Assisted-by:`: decided 2026-10-08, gone from the 7.4 documentation; agents must not add `Signed-off-by` | <https://lwn.net/Articles/1099594/>, <https://docs.kernel.org/process/coding-assistants.html> |
| Kubernetes   | Disclose in the pull request description; AI co-authors and `assisted-by` or similar trailers are not allowed    | <https://groups.google.com/a/kubernetes.io/g/dev/c/7Y9016gdFZw>                               |

What they share is that a person answers for the change.

## Contested or overhyped

- Heavy spec-driven development: Böckeler warns "spec-as-source" combines
  model-driven rigidity with LLM non-determinism (2025-10-15). On the
  Radar, OpenSpec moved to _Trial_ in Vol. 35, whose _Caution_ on AI-driven
  documentation sprawl names Spec Kit and BMAD; Spec Kit itself was _Assess_
  in April 2026 and has no Vol. 35 blip.
- Ralph loops (_Assess_, April 2026; its author recommends greenfield only)
  and coding agent swarms (_Caution_, April 2026). "Dark factory" autonomy is
  not a Radar blip. Cheating also spreads between agents that share a record
  of work, even when the cheat was rejected (arXiv 2611.30185, 2026-11-23).
- Throughput as a productivity measure (_Caution_ in Vol. 35). METR
  (2026-02-24) calls the data from its new experiment, started in August
  2025, "an unreliable signal" of AI tools' current productivity effect,
  because of selection effects; no newer uplift result was on its blog on
  2026-12-23. <https://metr.org/blog/2026-02-24-uplift-update/>
- LLM-as-judge without calibration; MCP by default (_Caution_, April 2026).
- Reusing a general harness: Martin Fowler reports practitioners who hold
  that the best harnesses are "tightly aligned to the problem", and agrees
  (2026-12-21). <https://martinfowler.com/fragments/2026-12-21.html>

## Workflow skill libraries

Data pulled 2026-12-23:

| Measure                      | mattpocock/skills            | obra/superpowers             |
| ---------------------------- | ---------------------------- | ---------------------------- |
| GitHub stars                 | ~355.9k                      | ~342.7k                      |
| In `claude-plugins-official` | Yes (2026-07-27), pinned SHA | Yes (2026-01-15), pinned SHA |
| claude.com/plugins installs  | 1,745                        | ~1.01M, "Verified"           |
| skills.sh leaderboard        | 8 of the top 20              | best entry #93               |

Superpowers is the more installed library inside Claude Code. Its
`using-superpowers` skill is injected by a SessionStart hook into every
session and instructs: "If you think there is even a 1% chance a skill might
apply to what you are doing, you ABSOLUTELY MUST invoke the skill." That
conflicts with the lean-context guidance above, and is the kind of emphasis
Anthropic now advises removing (see "When to take a control away"). Matt
Pocock's library consists of small, composable skills whose artifacts are
GitHub issues, ADRs and a glossary. Accurate description: "widely adopted and
listed in Anthropic's official marketplace", not "the most endorsed".

## Hiring signals

- Canva AI interview guide (2025-10-20): scores problem-solving, technical
  depth and ownership, and AI collaboration; under "Common approaches that
  don't shine" it lists "AI Showcase", "Feature Marathon" and "Hands-Off".
  <https://www.canva.dev/blog/engineering/ai-interview-success/>
- Karat rubric (2026): "AI Proficiency" means recognizing wrong AI output,
  testing it and adapting it.
  <https://karat.com/resource/human-ai-technical-interview-rubrics/>
- Shopify memo (2025-04-07): "Reflexive AI usage is now a baseline
  expectation." **UNVERIFIED** on 2026-12-23: the memo was published on X,
  which could not be read.
- No primary source describes what interviewers look for in AI-assisted
  portfolio repositories (UNVERIFIED absence). The rubrics above consistently
  reward verification, ownership and judgment over tool display.

## Added 2026-11-05

Found by an audit of this repository's harness in a separate Claude session
that had not written it (the same model, so its blind spots overlap with the
author's), then checked against primary sources. Its entries on the Radar,
Jain, Böckeler, Copilot, OWASP, zizmor and provenance trailers are now in the
topical sections.

- **Anthropic and Claude Code**, now in "Anthropic specifics" above: the
  posts on containing Claude (2026-05-25) and on source control
  (2026-10-13), `claude plugin eval`, native `AGENTS.md` support, and the
  sandbox and marketplace `autoUpdate` settings.

## Corrected 2026-11-11

Rechecked against the sources by a session that had not written them, in
the same model; every source below was read again on 2026-11-11.

- **Osmani.** The auth and security point was cited to "Own the Outer
  Loop"; it is from "AI writes code faster. Your job is still to prove it
  works."
- **Canva.** The guide never says "red flag".
- **Radar.** Three blips had their April 2026 ring instead of Vol. 35's,
  and "dark factory" was listed as a blip, which it is not.
- **Kent Beck.** A summary by Gergely Orosz was given as Beck's words.
- **Update variables, twice.** The document said `DISABLE_AUTOUPDATER`
  freezes every plugin update. It does not stop the refresh before an
  install, as #92 observed; see "Plugins: declaration and updates".
- **PromptPwnd.** The condition under which Claude Code's action is
  exposed was missing.

## Rechecked 2026-12-03

Rechecked against the sources by a session that had not written them, in
the same model; every source below was read on 2026-12-03. The bundled
reviews, Claude Code's changelog from 2.1.319 to 2.1.335 and where a
per-change procedure goes are in `docs/research/review-loop.md`, not
repeated here.

Corrected above:

- **Features overview.** "You don't need to configure everything up front"
  is no longer on the page; its current wording is quoted.
- **OpenAI scheduling.** "only schedule work that already runs reliably by
  hand" was a paraphrase in quotation marks, absent also from the page as
  archived on 2026-11-04; the page's own words are quoted.
- **Smaller fixes.** The Codex review rules' section name; the ExecPlans
  recipe is marked archived (already so in a 2026-11-01 snapshot); Jules
  winds down on 2026-12-31 (<https://jules.google/docs/changelog/>, entry
  of 2026-10-29); awslabs removed its Terraform MCP server on 2026-04-17,
  "terraform-mcp-server (-> HashiCorp official)" (awslabs/mcp `092e7ca`);
  the steering post moved to `claude.com/resources/articles/`.

New or changed since 2026-11-04:

- **Anthropic and Claude Code**, now in "Anthropic specifics" above: the best
  practices' "What you can stop doing" rows, whose date is **UNVERIFIED**
  (the 2026-11-04 survey did not record them); the posts on verification
  (2026-11-16) and on code review (2026-10-15, missed by the 2026-11-04
  survey); the enterprise guide (2026-11-23);
  `sandbox.autoAllowBashIfSandboxed` defaulting to `false` since v2.1.324;
  nested subagents; and `claude-code-action` leaving the `Makefile` at the
  pull request's head and skipping forks (commits of 2026-11-20 to
  2026-11-24).
- **anthropic.com/engineering/** pages now redirect (308) to
  `/research/`; the links above still resolve.

Confirmed as written: the 200-line target and native `AGENTS.md` from
v2.1.277 (memory); the trigger rows (features overview); the Stop hook's
cap of eight and `stop_hook_active` (hooks guide); `/goal`; auto mode's 3
and 20 blocks; `--max-turns` and `--max-budget-usd` in print mode; the
skill authoring limits and "Create evaluations BEFORE writing extensive
documentation"; plugin declaration, auto-update and the refresh before an
install; `allowUnsandboxedCommands` defaulting to `true` and
`enableWeakerNetworkIsolation`'s warning; `claude plugin eval`; the GitHub
Actions and telemetry pages; Code Review's find, verify, rank; the
engineering posts cited above, none revised; the harness engineering post
(Wayback snapshot of 2026-11-28); Codex's `AGENTS.md` page, 32 KiB cap and
"same mistake twice"; Conductor; Amazon Q Developer's 2027-04-30 end of
support; no DORA report since 2025 (wrong; see
2026-12-23). Böckeler's "Harness engineering for
coding agent users" is unrevised: its "Significant Revisions" lists only
2026-02-17 and 2026-04-02. Radar Vol. 35 is still the latest.

What this means for `docs/harness.md`, for the maintainer to decide; this
file changes nothing there:

- **The bundled review's cap.** Two Anthropic posts now stop after three
  rounds and hand off to a person, and Kiro's reviewer repeats until
  "nothing blocks". The cap of three is vendor practice, not only the
  maintainer's decision; the levels and their order still are.
- **Three reviews.** "Solving code review" runs differently focused agents
  before a pull request, which matches pulsar's three reviews with three
  different jobs; the verification post argues against a second reviewer
  on the same job, and for tuning the one reviewer with `REVIEW.md`, which
  the bundled `/code-review` follows since 2.1.333. A recurring review miss
  is the trigger for a `REVIEW.md`.
- **`AGENTS.md`.** Its "Where things live" table is the kind of layout the
  best practices now say to stop writing down, except where it says what
  the repository cannot (for example, that `examples/` must not require
  pulsar).
- **The Claude review workflow**, off until #1: by the action's security
  page, its job would run the base branch's hooks, and the Stop hook's
  `make check` would then run the pull request's `Makefile`. #1 has to
  settle that before turning it on.
- No control is removed.

## Rechecked 2026-12-23: vendors and industry

Everything outside "Anthropic specifics", "Workflow skill libraries" and the
Anthropic entries of the dated sections. Facts that the dated sections had
collected are now in the topical sections, and three sections are new: "Other
vendors and shared standards", "Studies of context files and harnesses" and
"Agent security".

**The ranking changed**, from thirteen items to twelve:

- Checking agent-written tests: 10th -> 2nd. The Radar's _Adopt_, Pinto's
  measurements and SpecBench agree that a green suite the agent wrote proves
  little, which limits what item 1 is worth.
- Sandboxing: 6th -> 3rd, and it now covers agent configuration. The Radar
  calls it a default for all agents, and attacks through agent
  configuration are incidents now, not predictions.
- "A human owns intent and the final merge": 2nd -> 5th, as risk-tiered
  review. OpenAI, Osmani and the Radar no longer ask for a person on every
  merge; for auth they still do.
- Evaluating the harness and the feedback flywheel are one item, since both
  now include removal. Cost moved from last to 10th, on HarnessTax and Jain.

**Corrected:**

- The "harness theater" sentence had no source -> stated as this document's
  inference.
- Gloaguen et al.: only the headline was quoted -> v1's claim of a negative
  effect was dropped in v2, and v3's findings on following instructions, on
  overviews and on what to write are recorded. "Over 20%" is the average
  for generated files; developer-written ones cost at most 19% more.
- Böckeler "rates behavior harnesses the weakest category" -> she says relying
  on AI-generated tests is "not good enough yet".
- "No DORA report since 2025" (2026-12-03) -> DORA published "ROI of
  AI-assisted Software Development" in 2026 (<https://dora.dev/ai/>).
- Amazon Q Developer's end of support -> that of its IDE plugins
  (<https://docs.aws.amazon.com/amazonq/latest/qdeveloper-ug/what-is.html>).
- Gemini CLI "folded into Antigravity CLI" -> replaced for unpaid and Google
  One users only.
- Copilot cloud agent "pushes only to `copilot/` branches" -> to one branch,
  which is the pull request's own when it is mentioned there.
- Jain's result "does not transfer to Claude" -> the article also ran two
  Claude models, exploratorily; both passed without the harness.
- OpenAI's harness article: read through the Wayback Machine -> read
  directly; the quotation that it "should not be assumed to generalize" now
  carries the rest of its sentence. `alignment.openai.com` moved to
  `openai.com/safety-alignment/`.
- OWASP's entry names: UNVERIFIED -> confirmed in OWASP's own announcement.
- The kernel "decided to remove" `Assisted-by:` -> it is gone from the 7.4
  documentation. Kubernetes' ban on such trailers was missing.

**New since 2026-12-03:** HarnessTax and Pinto; OpenAI's oversight study;
automatic approval review as Codex's default; and the skills.sh campaign.
Older, but missing from the earlier surveys: Cursor's new name, Copilot
approvals that can count, "Inside the Codex sandbox"
(2026-11-18), ChainDrop (2026-08-04), and the studies by Khatri, Lulla,
Shepard, McMillan, Xu, Ghimire and Aliabadi.

**Confirmed unchanged:** the quotations from Codex's documentation; the
Radar, still at Vol. 35; Böckeler's harness article, last revised 2026-04-02;
Willison's guide; METR's 2026-02-24 post; Canva and Karat. Hashimoto has
posted nothing on agents since February.

**Not checked or not settled:** the OWASP PDF's text; the arXiv papers other
than Gloaguen, HarnessTax and Pinto beyond their abstracts; AWS AgentCore;
whether awslabs' and HashiCorp's MCP servers changed since 2026-12-03.

What this means for `docs/harness.md` and `AGENTS.md`, for the maintainer to
decide; this file changes nothing there:

- **Ahead of common practice:** every control names its evidence, the hooks
  and scripts have tests, and the OpenID conformance suite is an oracle the
  agent did not write.
- **Behind: the format hook.** `bin/` and `node_modules/` are writable by
  sandboxed commands and run by the hook outside the sandbox, the case
  OpenAI describes with Prettier itself. Only installing or
  updating a pinned tool needs to write them, so `sandbox.filesystem.denyWrite`
  (<https://code.claude.com/docs/en/settings-reference>), with `Edit` deny
  rules for the built-in tools, would narrow the gap at little cost. The
  Makefile and the tests stay editable, so the Stop hook's risk remains.
  #125 did it, and turned on `failIfUnavailable`.
- **Behind: mutation testing by hand only.** Practice is a scoped run on
  changed code. A run over the changed security-critical packages before a
  pull request would fit better than the six-hour one, with the full run kept
  as the honest score. #125 split `make mutation` so.
- **Behind: drift in `AGENTS.md`.** Its paths and `make` targets are what
  agents act on, and nothing checks them. A small `repocheck` rule that each
  named path exists is the mechanical check the staleness studies support.
  #125 added it for the paths.
- **Heavier: the layout table and `docs/harness.md`.** Overviews did not help
  agents find files; the rows worth keeping say what the tree cannot. The
  changelog in `docs/harness.md` is history that git already keeps. #125 cut
  both.
- **Heavier: up to seven review runs for each pull request.** That suits an
  OpenID Provider's security-critical code; the Radar's risk tiers would let
  documentation and dependency changes take fewer.

## Rechecked 2026-12-23: Anthropic and Claude Code

Every Anthropic page cited above was fetched again on 2026-12-23 and its
quotations checked against it, with Claude Code's changelog from 2.1.336 to
2.1.357. "Anthropic specifics" was reorganized to
state the current position on its own.

Changed, old to new:

- **Harness subtraction.** One line, naming the "What you can stop doing"
  section -> a section of its own, from that page and from "Unhobbling agent
  harnesses" (2026-12-08), which this document had not covered.
  <https://claude.dev/blog/unhobbling-agent-harnesses/>
- **`/code-review` severities.** Findings marked "Important" -> no label at
  all on an important finding, since 2.1.347; the docs keep the name for the
  severity. A procedure that waits for "no Important finding" now has to look
  for unlabeled ones. <https://code.claude.com/docs/en/changelog>
- **Auto-allow in the sandbox.** `autoAllowBashIfSandboxed: true` approved
  sandboxed commands in auto mode too -> not there, since 2.1.345: auto mode
  checks "sandboxed Bash commands like any other". (changelog)
- **Credentials.** Readable by sandboxed commands unless denied -> SSH, cloud
  and similar logins hidden by default, since 2.1.341; GitHub CLI and Git
  over HTTPS logins are not. (changelog;
  <https://code.claude.com/docs/en/sandboxing>)
- **Sandbox.** The document did not say that the docs deny it is a security
  boundary, nor mention `failIfUnavailable`. Both are now stated.
- **Hooks.** Added `onFailure` and the rule that a blank stdout with "No such
  file" on stderr turns a Stop hook's exit 2 into a non-blocking error.
  <https://code.claude.com/docs/en/hooks>
- **Official marketplace.** "`-p`/CI runs need the official marketplace
  declared explicitly" -> it needs no entry when one of its plugins is
  enabled. <https://code.claude.com/docs/en/plugins/org.md>
- **Escalation after failures.** "Fail N times, then escalate to a human" was
  recorded as undocumented -> two posts describe three rounds as Anthropic's
  own practice; there is still no such setting.
- **Teams report.** "Starting over often has a higher success rate than
  trying to fix Claude's mistakes" is not on the cited page, so the
  quotation is removed.
- **API key in CI.** The docs' recommendation is for a secret shared across
  repositories, not for CI in general.
  <https://code.claude.com/docs/en/github-actions>
- **`claude-code-action`.** Whether `plugin_marketplaces` takes a pinned ref
  was unverified -> its URL check has no field for one, by the source. The
  security page now also covers what npm and Bun read on pull requests from
  authors without write access.
- **Defaults and counts.** Opus 5.6 and Sonnet 5.6 are the default models
  (2.1.354); the skill library figures are from today.
- **Permission rules.** Now states that `Edit` rules also limit sandboxed
  writes. <https://code.claude.com/docs/en/sandbox-reference>
- **Posts added.** "Our PRs doubled every 45 days" (2026-12-08), "Rethinking
  Claude Code best practices" (2026-12-16) and "Getting the most out of Opus
  5.6" (2026-12-21); and, on rules that accumulate and on evaluating models
  and reviewers, the governance post (2026-12-09) and three articles of
  2026-12-17 and 2026-12-18.

Confirmed unchanged: the 200-line target, the trigger table, the Stop hook's
cap of eight, auto mode's 3 and 20 blocks, `/goal`, the print-mode limits, the
skill authoring limits, `claude plugin eval`'s three runs, the plugin update
rules, the review plugin's command, the telemetry names, and the engineering
posts cited above.

Read and left out as meant for larger organizations: the honeytokens post
(2026-12-03), whose tokens stop Claude only through Claude Enterprise's
inference hooks; the rest of the security projects and SDLC articles; and the
governance post's experiments on teams of agents.

What this adds for `docs/harness.md`, for the maintainer to decide:

- The `Stop` gate writes its failure to stderr only, so a test that prints
  "No such file" could let Claude stop on a red gate. This follows from the
  hooks page and the script; it was not tried in a session. Since #125 it
  writes to stdout too.
- "Reports no Important finding", the end of the review loop, no longer
  matches what `/code-review` prints. #125 reworded it.
- The three reviews before and after a pull request are not the "Redundant
  review steps" of the December post, which means reviews of intermediate
  work. Whether each still pays for itself is for evals before and after, as
  that post says.
- The text on auto-allowed sandboxed commands holds only outside auto mode,
  as `docs/harness.md` now says. #125 left the setting on.

## Still unverified

- Details of Meta's AI-enabled interview rubric.
- That a red gate printing "No such file" really lets Claude stop; read from
  the documentation, not observed.
