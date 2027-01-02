---
paths:
  - ".github/**"
  - "**/.claude/**"
  - "AGENTS.md"
  - ".gitignore"
  - "project.mk"
  - "**/Dockerfile*"
  - "**/compose*.yaml"
---

# Surveys that all projects share

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

Projects made from the template do the same thing in the same way. What was found, and
why it was decided so, is in the template's surveys:
`https://raw.githubusercontent.com/palebluedot4/nebula/main/docs/research/<name>.md`

- **SUR-1** Before you add one of the things below, or change how it works, read the answer
  at the top of its survey, and the section that your change is about. A typo, a version
  or a change that a rule here already settles needs neither.
- **SUR-2** A survey in this project's own `docs/research/` comes first, then the rules and
  files here, then the template's survey, which can be newer than they are. Where they
  differ, say so.
- **SUR-3** If you cannot open a survey, say so, and do not guess what it says. If none
  answers the question: `.claude/rules/research.md`.

Before you work on:

- CI, and when it runs: `ci`
- Dependabot, and how versions are kept up to date: `dependency-updates`
- A skill or plugin from someone else, a hook: `ai-harness`
- Permissions and the sandbox: `sandbox`
- `AGENTS.md`, a rule, or what belongs in a skill instead: `rules-and-research`
- A skill of your own, new or changed: `writing-skills`
- A skill's evals, and the record of their results: `eval-records`
- How a change is reviewed: `code-review`
- How much to build: `right-sizing`
- A survey of this project: `research-lifecycle`
- A README: `writing-readmes`
- The description, topics and website on GitHub: `github-about`
- A release and its notes: `release-notes`
- `.gitignore`: `gitignore`
- A container image, or Compose: `docker`
- Comments, messages and test names: `comments`
- A shell script: `shell-style`
- Go: style, build, mutation tests: `go-style`, `go-build`, `mutation-testing`
- SQL and PostgreSQL: `sql-style`
