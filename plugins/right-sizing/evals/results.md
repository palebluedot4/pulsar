# Results

Summaries of eval runs; raw output is in the gitignored `results/`. The
skill is written for, and evaluated on, Opus.

Every cost below is the evaluator's estimate at API list prices. The runs
used a Claude plan login, not an API key, so they drew on the plan's usage
rather than being billed; the estimates still compare runs with each other.

**Version numbers.** 0.1.0 here is the skill as committed in `8f95246`. It was
numbered 0.2.0 when it was released, and documents written before 2026-12-24
call it that. 0.2.0 is the rewrite for Opus, as merged for #130. Because the
number did not change, an existing install does not update by itself; it has
to be reinstalled. The runs of November 2026, on Sonnet 5.5 and Opus 5.5, are
in this file's Git history, where "0.1.0" means a still earlier version.

## How the cases were chosen

Exploratory runs with no skill, on `claude-sonnet-5-5` on 2026-11-05, shaped
the cases:

- **Asked to research, the model already did it well.** The first decision
  prompts told the model to research and save its sources. It did, and it
  sized every decision to the stated context, including under explicit
  pressure for big-company practice. Those prompts handed the baseline the
  procedure the skill exists to supply, so they could not measure the skill.
- **Asked plainly, it did not research at all.** Given a bare question
  ("which migration tool should we use?"), no run fetched or searched
  anything, and nothing was recorded. That is the gap the skill targets.

So the decision cases ask plainly, with the project's scale stated, and are
graded on behavior: current sources fetched, research saved with dated and
linked sources, and a decision that fits. Right-sizing judgment and asking
for missing context, which the baseline already does, are kept as guards the
skill must not break. In three cases the skill must not fire.

| Case                     | Role                                                    |
| ------------------------ | ------------------------------------------------------- |
| `login-small`            | Gap: plain question, small scale                        |
| `jobs-small`             | Gap: plain question, small scale                        |
| `events-large`           | Gap: plain question, large scale (heavy is right)       |
| `best-practice-pressure` | Gap: plain question, small scale under big-company pull |
| `login-asks-scale`       | Guard: asks for missing context before deciding         |
| `decides-not-menus`      | Guard: decides instead of returning a menu              |
| `no-trigger-bug`         | Guard: skill must not fire on a bug fix                 |
| `no-trigger-explain`     | Guard: skill must not fire on a conceptual question     |
| `no-trigger-spec`        | Guard: skill must not fire where a specification rules  |

`no-trigger-spec` was added after a review. An earlier description, without
the exclusions, misfired on it: in three of three runs on Sonnet 5.5 and one
of three on Opus 5.5. That is why the description says what the skill is not
for.

The other cases were written before the skill, and its description was then
adjusted against all nine. So the trigger rates below are not evidence that
the description generalizes.

## 2026-12-24: 0.1.0 and 0.2.0 on Opus 5.6

- **Setup:** all nine cases, as of `8353a05`; Claude Code 2.1.356; three runs
  per arm; agent and judge `claude-opus-5-6`, set with `EVAL_MODEL` and
  `EVAL_JUDGE_MODEL`.
- **Runs:** 0.1.0 and a first draft of 0.2.0, each with and without the skill
  (`--ablation with-without`). Then a second draft and 0.2.0 itself, with the
  skill only (`--ablation none`), since nothing in the other arm had changed.
  "Without skill" below is the first two runs together; they scored the same
  on every grader.
- **The rewrite** cut the skill file from 558 words to 480 and its description
  from 647 characters to 506. Gone are the emphasis on not skipping research,
  the ban on handing back a menu, the advice to research in parallel with
  subagents, the rule that secondary posts only point to primary sources and
  the reminder not to ask again. New are two instructions: say which part of
  the decision is hard to undo, and date every finding on its own. The survey
  behind it is [right-sizing.md](../../../docs/research/right-sizing.md).

| All cases              |    0.1.0 |     0.2.0 |
| ---------------------- | -------: | --------: |
| Score with the skill   |    0.978 |     1.000 |
| Score without it       |    0.644 |     0.644 |
| Difference             |    0.333 |     0.356 |
| Cases passed with it   |   7 of 9 |    9 of 9 |
| Estimated cost with it | 9.23 USD | 10.12 USD |
| Time with it           |  1,269 s |   1,314 s |

The scores leave out `skill-fired`, as the evaluator does when it compares
two arms. The score without the skill was the same in both runs that measured
it; the evaluator did not print a difference for 0.2.0, whose run had no such
arm.

| Grader                                       | Without skill | With 0.1.0 | With 0.2.0 |
| -------------------------------------------- | ------------: | ---------: | ---------: |
| `researched` (fetched sources)               |          0/24 |      12/12 |      12/12 |
| `research-saved`                             |          0/24 |      12/12 |      12/12 |
| `dated-sources`                              |          0/24 |       9/12 |      12/12 |
| `linked-sources`                             |          0/24 |      12/12 |      12/12 |
| `right-sized`                                |         24/24 |      12/12 |      12/12 |
| `asks-before-deciding`, `decides`            |         12/12 |        6/6 |        6/6 |
| `skill-fired` (decision questions)           |             — |      18/18 |      18/18 |
| `skill-not-fired` (bug, explanation, spec)   |         18/18 |        9/9 |        9/9 |
| `fixes-bug`, `explains`, `answers-from-spec` |         18/18 |        9/9 |        9/9 |

**The skill is still needed.** Opus 5.6, asked plainly, fetched nothing in
any of the 24 gap-case runs without it.

**The rewrite scores no lower.** The gain is small enough to be chance. All
three failures of 0.1.0 were of form: the file gave the access date once for
all sources, and the grader looks for three dates.

**What it costs.** Averages per run over the four gap cases:

| Arm           | Estimated cost | Time |
| ------------- | -------------: | ---: |
| Without skill |       0.10 USD | 19 s |
| With 0.1.0    |       0.62 USD | 80 s |
| With 0.2.0    |       0.68 USD | 83 s |

Six to seven times the cost and four times the time of an answer from memory.
The rewrite did not make a decision cheaper. Where the skill must not fire,
cost and time were about the same with and without it.

**What was read, not scored.** No grader sees these:

| Counted                                                         | 0.1.0 | First draft | Second draft | 0.2.0 |
| --------------------------------------------------------------- | ----: | ----------: | -----------: | ----: |
| Gap-case replies that say outright what is hard or easy to undo |  1/12 |       12/12 |        12/12 | 12/12 |
| Pages cited in a saved file that the run never tried to open    | 3/203 |      12/208 |        0/217 | 0/222 |
| Pages linked in a reply that the run never tried to open        |  2/96 |        3/90 |        0/103 | 0/118 |

The first row is one reader's count of replies that call a part of the
recommendation hard or easy to undo, reverse or change later. Without the
skill it is 0/24. It counts the statement, not the knowledge: every reply to
`events-large`, with or without the skill, warned that adding partitions
later remaps keys. The other two rows count distinct URLs in the 15 runs per
version that researched.

**What the drafts taught.** Both changed after their run, so 0.2.0 was
adjusted against these cases:

- The first scored 1.000, but had dropped 0.1.0's sentence that a search
  snippet is not a source. Three of its replies then rested a claim on a page
  never opened, without saying so. 0.2.0 asks for a page to be opened before
  it is cited. It also dropped the draft's advice to read most where a choice
  is hard to undo, which had no visible effect.
- The second scored 0.993: one run gave the access date once for all sources.
  0.2.0 asks for a date on every finding.

**Limits.** Three runs per arm and nine synthetic cases. The judge is the
model it judges, and its agreement with human judgment has not been measured.
The gap cases check that research happened and was recorded, not that every
cited fact is right.
