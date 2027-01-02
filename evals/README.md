# Evals

Evidence that a skill or subagent written here helps, rather than merely
exists.
The method follows Anthropic's guidance
(<https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents>,
<https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices>):

1. **Scenarios first.** Write at least three scenarios, drawn from real
   tasks or failures, before writing the skill or subagent they test.
2. **Baseline.** Run the scenarios without it. A result
   only means something next to its baseline.
3. **Grade outcomes, not paths.** Each scenario states what a good result
   contains, checkably.
4. **Repeat.** Agents are not deterministic; run each scenario several times
   and report how many of the runs passed, from which pass@k (any run
   passed) and pass^k (every run passed) can be read.
5. **Ablate.** For a skill or subagent already in place, remove it and
   rerun; one that changes nothing is a candidate for removal.
6. **Read the transcripts.** A pass for the wrong reason is a failure.
7. **Judge with another model** than the one under test: judges favor models
   related to them (<https://arxiv.org/abs/2502.01534>). A judge of the same
   family reduces that and does not remove it.

A `results.md` holds the latest run only: why it was made, the hashes of the skill and
its cases, the exact command, counts for each kind of case, and the decision. Git has the
earlier ones. The form is that of `eval-records.md` in the template's
[surveys](https://github.com/palebluedot4/nebula/tree/main/docs/research). `make eval`
pins the models and turns Claude Code's auto-updates off for the run.

## Where evals live

- **Skills** written here are in `.claude/skills/`, and their cases in the
  `evals/` beside each `SKILL.md`. `make eval SKILL=<name>` runs them with and
  without the skill, with pinned models and a cost ceiling. Raw runs land in the
  gitignored `evals/results/`; `results.md` beside the cases records the latest. A tag
  says what a case is for: `gap` where a model without the skill falls short, `guard`
  where the skill must not make things worse, and `no-trigger` where it must not fire. A
  case that needs files to start from has a `fixture.sh`, which `--scaffold` runs. The
  cases of the template's skills, `release` and `review-change`, are in the template.
- **Repository controls** (`AGENTS.md`, hooks, gates) cannot be evaluated
  that way, since the evaluator loads no project configuration. They are not
  evaluated at all: each names other evidence in `docs/harness.md`, as the
  maintainer decided after `docs/research/evals.md`.
