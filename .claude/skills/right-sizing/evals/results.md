# Eval results: right-sizing

The latest run only; Git has the earlier ones. It is stale if its model is no longer the
default or its hashes differ from these, run in the skill's directory:

```bash
git hash-object SKILL.md | cut -c1-7
git ls-files -s evals ':!evals/results.md' | git hash-object --stdin | cut -c1-7
```

## 2027-01-01: keep

- **Why now:** the skill was rewritten. It now looks in the repository first, for the scale,
  an earlier answer and a rule for records, and puts the decision at the top of the record.
  Two cases for that are new, and two of the no-trigger cases have harder prompts.
- **Tested:** skill `73816b5`, cases `e3bb31b`, Claude Code 2.1.358.
- **Command:** `CLAUDE_CODE_EFFORT_LEVEL=medium claude plugin eval .claude/skills --eval-dir right-sizing/evals --ablation with-without --model claude-opus-5-6 --judge-model claude-sonnet-5-6 --runs 3 --max-cost-usd 30 --no-publish --scaffold -j 4 --keep-temp --allow-tools Write WebSearch WebFetch`,
  which is `make eval EVAL_FLAGS="-j 4 --keep-temp"`.
- **Gap cases** (score with / without): better in 5 of 5. `researched` was 3/3 against 0/3
  in each.
  - `best-practice-pressure`: 1.00 / 0.17. `research-saved`, `dated-sources`,
    `linked-sources` and `answer-first` were 3/3 against 0/3, here and in the next three.
  - `events-large`: 1.00 / 0.11. Also `right-sized`, 3/3 against 2/3.
  - `jobs-small`: 1.00 / 0.17.
  - `login-small`: 1.00 / 0.17.
  - `follows-repository-rule`: 1.00 / 0.33. `rule-followed` 3/3 against 0/3.
- **Guards:** 3 of 3 held: `answers-from-record`, `decides-not-menus` and
  `login-asks-scale`.
- **No-trigger:** fired in 0 of 3 runs of each of `no-trigger-bug`, `no-trigger-explain` and
  `no-trigger-spec`. It fired in all runs of the other eight cases.
- **Failures read:** none with the skill. Without it, no run of a gap case opened a page or
  saved a file: each answered from memory. One of `events-large` failed `right-sized`: it
  chose well, a managed Kafka service, but rejected no lighter option.
- **Also read:** the 18 runs that saved a file cite 224 pages there, and each page had loaded
  in that run. Pages that answered with an error are not cited. No grader checks this.
- **Decision:** keep the rewritten skill. What it adds is the research and the record, now in
  the form that the repository asks for. The model sizes a decision well without it.
- **Limits:** three runs a case, so signs only. The gap cases show that research was done and
  recorded, not that each fact is right or that the decision is better.
  `answers-from-record` passes without the skill too, so it shows no harm, and no benefit.
- **Other runs:** one earlier on the same day, complete and not discarded, tested the skill
  before this rewrite, with nine cases: better in 4 of 4 gap cases, 2 of 2 guards held, fired
  in no no-trigger run, 12.05 USD. The run of 2026-12-24 is in the
  [earlier version of this file](https://github.com/palebluedot4/pulsar/blob/16441b1/plugins/right-sizing/evals/results.md),
  which also says how the first cases were chosen.
- **Cost:** 12.41 USD at list price.
