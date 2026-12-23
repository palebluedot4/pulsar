# Results

Summaries of eval runs; raw output is in the gitignored `results/`. The
skill is written for, and evaluated on, Opus.

Every cost below is the evaluator's estimate at API list prices. The runs
used a Claude plan login, not an API key, so they drew on the plan's usage
rather than being billed; the estimates still compare runs with each other.

**Version numbers.** 0.1.0 here is the skill as committed in `8f95246`. It was
numbered 0.2.0 when it was released, and documents written before 2026-12-24
call it that. 0.2.0 is the rewrite for Opus (#130). Because the number did not
change, an existing install does not update by itself; it has to be
reinstalled. The runs of November
2026, on Sonnet 5.5 and Opus 5.5, are in this file's Git history.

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

- **Setup, the same for both:** all nine cases; Claude Code 2.1.356;
  `--ablation with-without`; three runs per arm; agent and judge
  `claude-opus-5-6`. The two runs were made one after the other.
- **The rewrite** cut the skill file from 558 words to 466 and its description
  from 647 characters to 506. It removed the emphasis on not skipping research and
  the warnings about search excerpts, and added one idea: how hard the
  decision is to undo. The survey behind it is
  [right-sizing.md](../../../docs/research/right-sizing.md).

| Whole suite               |     0.1.0 |     0.2.0 |
| ------------------------- | --------: | --------: |
| Score with the skill      |     0.978 |     1.000 |
| Mean delta                |      0.33 |      0.36 |
| Cases passed              |    7 of 9 |    9 of 9 |
| Estimated cost, both arms | 11.59 USD | 12.42 USD |
| Time                      |   1,655 s |   1,649 s |

Without the skill both runs scored the same on every grader, so one column
holds for each:

| Grader                                       | Without skill | With 0.1.0 | With 0.2.0 |
| -------------------------------------------- | ------------: | ---------: | ---------: |
| `researched` (fetched sources)               |          0/12 |      12/12 |      12/12 |
| `research-saved`                             |          0/12 |      12/12 |      12/12 |
| `dated-sources`                              |          0/12 |       9/12 |      12/12 |
| `linked-sources`                             |          0/12 |      12/12 |      12/12 |
| `right-sized`                                |         12/12 |      12/12 |      12/12 |
| `asks-before-deciding`, `decides`            |           6/6 |        6/6 |        6/6 |
| `skill-fired` (decision questions)           |             — |      18/18 |      18/18 |
| `skill-not-fired` (bug, explanation, spec)   |           9/9 |        9/9 |        9/9 |
| `fixes-bug`, `explains`, `answers-from-spec` |           9/9 |        9/9 |        9/9 |

**The skill is still needed.** Opus 5.6, asked plainly, researched nothing in
any of the 24 gap-case runs without it.

**The rewrite scores no lower.** The gain is small and may be partly chance.
All three failures of 0.1.0 were of form: the file gave the access date once
for all sources, and the grader looks for a date on each.

**What it costs.** Averages per run over the four gap cases:

| Version | Without skill  | With skill     |
| ------- | -------------- | -------------- |
| 0.1.0   | 0.10 USD, 18 s | 0.62 USD, 80 s |
| 0.2.0   | 0.11 USD, 21 s | 0.67 USD, 78 s |

About six times the cost and four times the time of an answer from memory.
The rewrite did not make a decision cheaper: `events-large` rose from 1.19 to
1.44 USD, `jobs-small` fell from 0.45 to 0.38, and the other two barely moved.
Where the skill must not fire, it added at most about 0.01 USD a run.

**What was read, not scored.** These are one reader's counts, with no grader
behind them:

- Replies in the gap cases that say which part of the decision is hard or
  easy to undo: 0 of 12 with 0.1.0, 10 of 12 with 0.2.0. This is the one
  behavior the rewrite added.
- Pages a saved file cites that the run never opened: 3 of 203 with 0.1.0, 12
  of 208 with 0.2.0, half of those in one run of `events-large`. Each of the
  12 is marked in the file as read only in search results. The likely cause is the
  removed warning about search excerpts. It was left out because the marking
  is honest; if unopened pages start to carry a decision, it goes back in.

**Limits.** Three runs per arm and nine synthetic cases. The judge is the
model it judges, and its agreement with human judgment has not been measured.
The gap cases check that research happened and was recorded, not that every
cited fact is right.
