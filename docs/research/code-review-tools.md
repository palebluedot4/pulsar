# Code review tools: which review runs, and how each one updates

Surveyed 2026-11-09 for step 3 of "Before a pull request" in `AGENTS.md`,
after the maintainer found that the `code-review` plugin the step then named
had not been loading, and rechecked on 2026-12-23. It answers four
questions. Which code reviews can someone working on pulsar run, and what
does each do? Which plugins load on a fresh machine, and why did two not
load here? Which review does Anthropic recommend, and which options update
themselves? What should pulsar change? How often to repeat a review, and in
what order, is `docs/research/review-loop.md`.

Sources, read on 2026-12-23 unless a date is given: Claude Code's
documentation at code.claude.com/docs and its changelog (latest entry
2.1.357, 2026-12-23), the Claude Code 2.1.356 binary, the
`anthropics/claude-plugins-official` marketplace at `c9308d8f85c0`
(2026-12-18), `mattpocock/skills` at `9ea1c1c10c8c` (2026-12-23), and
Anthropic's posts at claude.dev. Local evidence from November is Claude Code
2.1.319 on the maintainer's machine, its `~/.claude/plugins/` and 45 session
transcripts. Anything not confirmed is marked **UNVERIFIED**, and an absence
that could not be confirmed is marked "(UNVERIFIED absence)".

## The options

| Option                                          | What it does                                                                                                                                | Who can use it                                                                                          | Version today                                                       |
| ----------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------- |
| Bundled `/code-review` (alias `/review`)        | Correctness bugs, and from `medium` up broken `CLAUDE.md` rules, in a branch, pull request, path or range                                   | "Anyone, on any plan"                                                                                   | Claude Code's, 2.1.356 installed                                    |
| Bundled `/simplify`                             | Four agents look for reuse, simplification, efficiency and level of abstraction, and apply fixes; "doesn't look for correctness bugs"       | Any plan                                                                                                | Claude Code's                                                       |
| Bundled `/security-review`                      | Vulnerabilities in the committed changes of the branch; see `docs/research/review-loop.md`                                                  | Any plan                                                                                                | Claude Code's                                                       |
| `mattpocock-skills:code-review`                 | Two subagents: Standards (the repository's documented rules and a list of code smells) and Spec (the diff against the issue)                | Anyone who installs the plugin                                                                          | 1.3.1 installed; 1.3.2 released 2026-10-29                          |
| `code-review@claude-plugins-official`           | Four reviewers on a pull request, each bug validated by its own subagent                                                                    | Anyone                                                                                                  | 1.0.1, unchanged since 2026-10-26                                   |
| `/ship`, then a watch; `/steward`, the watch    | Opens the pull request, runs `/code-review` once at `high` by default, then pushes fixes for findings, checks and comments for up to 7 days | Any plan; `/ship` needs 2.1.333 or later on GitHub                                                      | Claude Code's                                                       |
| Ultrareview, `/code-review ultra`               | A multi-agent review in a cloud sandbox, "5 to 15 minutes"                                                                                  | A claude.ai sign-in; three free runs per account, then "typically \$5 to \$25"                          | —                                                                   |
| Claude Ship: Code Review, PR Steward, Approvals | Managed review of every pull request, an agent that pushes fixes, and an approval policy as a check                                         | Team and Enterprise plans, billed in usage credits. Code Review is generally available, the others beta | —                                                                   |
| Claude in your own CI (`claude-code-action`)    | The documented review workflow installs `code-review@claude-plugins-official`                                                               | Anyone with an API key                                                                                  | v1.0.298; pulsar pins it since #121, in a workflow that is off (#1) |

Code Review's `@claude review`, PR Steward and Claude Approvals need a Team
or Enterprise plan, and an approval policy has nothing to add where one
person merges everything. `/ship` runs on any plan, but does not fit pulsar
as it is: "The repository is public: `/ship` doesn't commit your changes",
its own commit and push run outside the sandbox, it can push past an `ask`
rule on `git push`, and its watch pushes fixes and resolves threads under
the maintainer's name. It also reviews once, where pulsar wants the findings
of each run recorded.

Sources: <https://code.claude.com/docs/en/code-review>,
<https://code.claude.com/docs/en/code-review-local>,
<https://code.claude.com/docs/en/commands>,
<https://code.claude.com/docs/en/claude-ship>,
<https://code.claude.com/docs/en/ship-command>,
<https://code.claude.com/docs/en/ultrareview>,
<https://code.claude.com/docs/en/github-actions>.

## The bundled `/code-review`

It is "a bundled skill: its instructions are built into Claude Code", so it
changes only when Claude Code does, and it has changed often. What matters
in 2.1.356:

- **Target.** With none, "your branch's commits ahead of your `origin`
  remote's default branch, plus your uncommitted changes to tracked files".
  A pull request number is read with `gh pr diff` (2.1.329), so only what
  has been pushed is reviewed. A revision range such as `HEAD~3..HEAD`
  reviews those commits alone. `--stack` reviews a stack of branches
  (2.1.352).
- **Level.** "At `low`, the review reports the findings it's most confident
  in"; "From `medium` through `max`, the review broadens coverage." With no
  level it reuses the last one typed, "even in an earlier session", so a
  written procedure should name one.
- **What it shows.** On Claude Opus 5.5 or later and on Fable, below `max`,
  it "hides pre-existing bugs and minor issues called nits by default":
  since 2.1.348 in the terminal and 2.1.352 in VS Code, by the changelog.
  `--include-nits` and `--include-pre-existing` show them. A hidden finding
  is not posted by `--comment` either: the prompt in the binary says "Do not
  post, fix, count or mention the others". A security problem, or a breach
  of `REVIEW.md`, is shown whatever its severity. Since a broken `CLAUDE.md`
  rule is graded a nit, breaches of `AGENTS.md` are now hidden unless
  `--include-nits` is passed.
- **Labels.** Since 2.1.347, "'Important' is gone, because any finding with
  no label is important". The documentation's table of severities still
  lists Important, Pre-existing and Nit.
- **`--comment`** posts findings as inline comments when the target is a
  pull request, and is ignored for any other target. `--fix` applies them to
  the working tree. `--max-findings` changes the limit.
- **`REVIEW.md`.** Since 2.1.333 it follows the root `REVIEW.md` "from your
  `origin` remote's default branch, as of your last fetch", and since
  2.1.334 those in subdirectories when the target is a range or none.
- **`/eval-builder`** (beta, paid plans; 2.1.346 by its page, 2.1.347 by the
  changelog) replays `/code-review` on past pull requests that introduced a
  known bug and on healthy ones, and reports recall and noise. Its advice is
  at least 20 of each before comparing two versions of a `REVIEW.md`.

A project or personal skill named `code-review` would replace the bundled
command; a plugin's cannot, because plugin skills are namespaced.

Sources: <https://code.claude.com/docs/en/code-review-local>,
<https://code.claude.com/docs/en/code-review-customize>,
<https://code.claude.com/docs/en/eval-builder>,
<https://code.claude.com/docs/en/changelog>.

## The plugins

### `mattpocock-skills`

The official marketplace pins the plugin to commit `49dd158d` of
`mattpocock/skills`, whose manifest says 1.3.1. That is still the pin on
`main` today, so the frozen copy here is what a fresh install gets, although
upstream has released 1.3.2 and is 76 commits past the pin. Two of the
changes since matter to step 1 of "Before a pull request":

- **The installed version reviews committed changes only.** Its diff is
  `git diff <fixed-point>...HEAD`. Reviewing uncommitted work was added
  upstream on 2026-12-03 (`793bb190af80`) and is in no release. `AGENTS.md`
  runs the skill in step 1 and says "Commit" in step 2, so an agent that
  follows the steps literally gives it an empty or partial diff.
- **The installed version caps each report at 400 words**, which "silently
  cuts the review short" on a large diff
  ([#1594](https://github.com/mattpocock/skills/issues/1594)). Removed
  upstream on 2026-12-14 (`665a2d04a818`), also unreleased.

Its `pr` skill, a template for a pull request's body (Summary, Evidence,
Merge Danger), is the same at the pin and on `main`; it reviews nothing.

### `code-review@claude-plugins-official`

Anthropic moved it to the official marketplace on 2026-10-26 with a version,
1.0.1, and has not changed it since. It reviews only a pull request, skips
one that is closed, a draft, trivial, or already commented on by Claude, and
has no levels. The GitHub Actions page still installs it. No Anthropic
statement found says the bundled skill replaces it (UNVERIFIED absence). Its
README describes scoring each issue from 0 to 100, which its command does
not do: the command validates each finding with a subagent.

Sources:
<https://github.com/anthropics/claude-plugins-official/blob/c9308d8f85c0/.claude-plugin/marketplace.json>,
<https://github.com/anthropics/claude-plugins-official/tree/c9308d8f85c0/plugins/code-review>,
<https://github.com/mattpocock/skills/blob/49dd158d1076134a641b33efb035946536778336/skills/engineering/code-review/SKILL.md>,
<https://github.com/mattpocock/skills/commit/793bb190af80>,
<https://github.com/mattpocock/skills/commit/665a2d04a818>,
<https://github.com/mattpocock/skills/blob/main/CHANGELOG.md>.

## Loading and updating a repository's plugins

### An enabled plugin must be installed

A plugin enabled only in the repository's `.claude/settings.json` "doesn't
load at session start until you install it on your machine", with `claude
plugin install <name>@<marketplace> --scope project`. For one listed by a
relative path in a git marketplace, as `right-sizing@pulsar` is,
`/reload-plugins` loads it "for the current session only". This is what the
maintainer's machine showed in November, when the page still said such a
plugin needed no install record. The page now matches, and 2.1.349
(2026-12-16) "Changed interactive sessions to stop loading uninstalled
plugins from a project's `enabledPlugins`". `make setup` installs both, so
nothing here changes.

### What updates itself

| Option                                        | Updates itself?                                                                                                                                                                        | How it is held still                                                                                                          |
| --------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| The bundled reviews                           | With Claude Code. Native installations update in the background; "Homebrew, WinGet, apt, dnf, and apk installations do not auto-update by default", and the maintainer's is Homebrew's | Do not upgrade; for a native installation, `DISABLE_AUTOUPDATER` or `DISABLE_UPDATES`                                         |
| A plugin from a marketplace with `autoUpdate` | Yes, in the background after an interactive session's first message, unless its manifest's `version` is unchanged                                                                      | `"autoUpdate": false` on the marketplace, which is on by default for `claude-plugins-official`                                |
| A plugin from a marketplace without it        | No, but `claude plugin install name@marketplace` refreshes the marketplace first, "doesn't depend on the marketplace's auto-update setting or on `DISABLE_AUTOUPDATER`"                | `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC`, which skips that refresh and is documented                                        |
| `code-review` inside the GitHub action        | The action installs it from the marketplace's Git URL on each run, so it gets what `main` then holds (inference; **UNVERIFIED**)                                                       | Not by `plugin_marketplaces`, whose URL check has no field for a ref; check the marketplace out at a commit and pass its path |

`docs/harness.md` (Versions) freezes the official marketplace so that its
plugins change only on purpose. The bundled reviews are outside that freeze:
their version is Claude Code's, which pulsar records with each eval, and on
Homebrew it moves when the maintainer upgrades.

### Checked on this repository, 2026-11-10, Claude Code 2.1.319

These runs are the evidence for `scripts/setup-plugins.sh`, and were not
repeated on 2026-12-23.

- **#68.** Before an install, `right-sizing:right-sizing` was missing from
  every new session's skill listing. After `claude plugin install
right-sizing@pulsar --scope project` the next session listed it. The
  install rewrote `.claude/settings.json`, reordering keys and reformatting
  arrays with the content unchanged, which Prettier then rejects.
- **#92**, in fresh clones with an empty `HOME`:
  - Trusting the folder did not register the declared marketplaces for the
    `claude plugin` commands, and an install failed with `Plugin
"right-sizing" not found in marketplace "pulsar"`. Whether opening a
    session first would make it succeed is **UNVERIFIED**.
  - `claude plugin marketplace add <owner/repo> --scope project` cloned a
    declared marketplace, after which both installs succeeded. On a machine
    that has it, it reported `already on disk` and moved nothing. It drops
    both `autoUpdate` keys from `.claude/settings.json`.
  - An install moved the frozen official marketplace to the head of `main`,
    `autoUpdate: false` notwithstanding. It still did under
    `DISABLE_AUTOUPDATER=1` and `DISABLE_UPDATES=1`, and did not under
    `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`. An explicit `claude plugin
marketplace update` works under that variable.

So `make setup` runs `scripts/setup-plugins.sh` with that variable set. The
script adds every declared marketplace, updates those with `"autoUpdate":
true` explicitly, takes a digest of each other marketplace's copy, installs
the enabled plugins and fails if a digest changed, then restores
`.claude/settings.json` byte for byte. It accepts only GitHub sources given
as `owner/repo`, and `internal/harness/setupplugins_test.go` checks each step
against a fake `claude`. Run against the real one:

| Machine                                                                             | Result                                                                                                                         |
| ----------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| Fresh clone, empty `HOME`                                                           | Exit 0; both marketplaces cloned, `pulsar` updated, both plugins installed at project scope, `.claude/settings.json` unchanged |
| Both installed, each marketplace's copy one commit behind, `lastUpdated` a week old | Exit 0; the official copy stayed at `c131608`, the `pulsar` copy moved to `dfbfa19`, its `main`                                |
| The same, with the script's variable removed                                        | Exit 1 with `an install changed a marketplace with autoUpdate off: claude-plugins-official`; the copy had moved to `dceb15d`   |

One consequence was not run (**UNVERIFIED**): a plugin newly enabled from the
official marketplace that a frozen copy does not yet list would fail to
install until that marketplace is updated on purpose.

Sources: <https://code.claude.com/docs/en/plugins/loading>,
<https://code.claude.com/docs/en/plugins/org>,
<https://code.claude.com/docs/en/setup>,
<https://code.claude.com/docs/en/changelog>.

## What actually ran, 2026-11-04 to 2026-11-09

Until 2026-11-09 step 3 named the plugin, `/code-review:code-review
--comment`. The transcripts show that the plugin was missing from every
session's initial listing, and that the third review of 27 pull requests was
the bundled `/code-review --comment`: #10, #25–#28, #32–#34, #36, #37, #40,
#42, #44–#46, #48, #54–#58, #60 and #62–#66. The plugin ran once, on #29,
after the maintainer typed `/reload-plugins`; it found nothing. No code
review was found for #6–#9, #38, #43, or Dependabot's #30 and #31. The
descriptions of #27, #42, #45 and #46 credit the plugin with threads the
bundled skill opened; they were left as they are, and `docs/harness.md`
records the correction.

## What Anthropic recommends

The Code Review page compares the options by who can use them, not by team
size, and no recommendation for a solo developer as such was found
(UNVERIFIED absence). Its posts since say what its own team does and
suggests to others:

- "Run `/code-review` and `/security-review` locally, or a fresh-context
  subagent review" before the pull request; "Add a `REVIEW.md`, and move
  repeated review comments into it" ("How the Claude Code team does code
  review", 2026-10-15).
- "We don't try to improve reviews by stacking on more reviewers. Adding a
  second, more expensive, reviewer on top of the primary one is often a
  worse approach than tuning the primary." ("How the Claude Code team thinks
  about verification", 2026-11-16).
- "If you only do one thing from this post, review your branch before you
  push it", with `/code-review` ("The work after you open a PR",
  2026-11-24). The same post says the local review does not read `REVIEW.md`,
  which stopped being true six days later.

Sources: <https://claude.dev/blog/solving-code-review-at-anthropic/>,
<https://claude.dev/blog/how-the-claude-code-team-thinks-about-verification/>,
<https://claude.dev/blog/the-work-after-you-open-a-pr/>.

## What pulsar takes from this

**Decided on 2026-11-09:** the maintainer follows Anthropic's documented
practice. Step 3 names `/code-review high --comment <number>`; the plugin
left `enabledPlugins`; `right-sizing` got an issue, #68; #1 decides which
review CI runs; and `docs/harness.md` records which review ran.

The recheck supports that decision, and proposes, for the maintainer to
decide:

1. **Commit before step 1**, because the installed
   `mattpocock-skills:code-review` reads only commits. Updating the plugin
   would not fix this until the marketplace moves its pin past a release that
   has the change.
2. **Decide whether breaches of `AGENTS.md` should be shown.** The bundled
   review now hides them. The Standards axis of step 1 already checks the
   documented rules, so the default is the better fit; `--include-nits` in
   step 3 would restore what the reviews before 2.1.348 reported.
3. **Do not add `/ship`, `/simplify`, the plugin or ultrareview to the
   procedure.** Each is another reviewer or an agent that pushes on its own,
   and nothing recorded calls for one.
4. **CI (#1), unchanged:** when #1 turns the workflow on, try the bundled
   `/code-review high --comment` there first, so that CI and local review are
   one tool. That it can post inline comments inside the action is
   **UNVERIFIED**. #125 wrote the workflow so, still off: in 2.1.356 the
   bundled `--comment` asks for `mcp__github_inline_comment__create_inline_comment`,
   the tool the action provides.

## Rechecked 2026-12-23

Changed, old -> new:

- Plugin loading: a relative-path plugin "needs no install record", cause of
  the failure unverified -> an enabled plugin must be installed, documented
  and enforced since 2.1.349 (plugin loading page; changelog).
- The bundled review: reports nits and pre-existing bugs, does not read
  `REVIEW.md` -> hides both by default on Opus 5.5 or later (2.1.348,
  2.1.352), follows `REVIEW.md` (2.1.333, 2.1.334), and no longer labels a
  finding Important (2.1.347) (changelog; local review page).
- `mattpocock-skills:code-review`, not described before -> version 1.3.1
  installed and still the marketplace's pin; it reviews committed changes
  only and caps its reports at 400 words, both changed upstream but
  unreleased (`mattpocock/skills`).
- Code Review: "generally average $15–25" -> the costs page now says it has
  "no flat per-review price"; the launch post still prints the old figure
  (<https://code.claude.com/docs/en/code-review-costs>,
  <https://claude.com/blog/code-review>).
- New since the survey: `/ship`, `/steward`, `/eval-builder`, and Claude Ship
  with PR Steward and Claude Approvals (documentation).
- Cut: the bundled review's changelog before 2.1.319, the plugin records of
  2026-11-09 and the hypotheses they supported, and proposals since adopted.
  Git history has them.

Confirmed unchanged: the `code-review` plugin at 1.0.1, the GitHub Actions
page's workflow, the default of `autoUpdate` for the official marketplace,
the refresh before a `name@marketplace` install and what skips it, and
Homebrew's not updating by default.

Not checked: the November runs of `make setup`, which were not repeated with
2.1.356, and the bundled `--comment` inside `claude-code-action`.
