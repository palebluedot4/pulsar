---
paths:
  - ".prettierignore"
  - ".prettierrc.yaml"
  - "**/.markdownlint.jsonc"
  - "project.mk"
  - ".golangci.yml"
---

# Exceptions to the checks

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

A check can be wrong for this project, for example where somebody else decides a name.
Then say which exception you would make, and make it once the user agrees. Keep it
narrow: one line before one directory, and that before the whole project. Write the
reason beside it. For one line, use the comment that the tool has for it, naming the
rule. For more, an update keeps what is in these places:

- Go: `.golangci.yml`, where its examples are.
- Markdown: a `.markdownlint.jsonc` in the directory, which extends the one at the root.
- Formatting: `.prettierignore`, or `.prettierrc.yaml` for an option of your own
  files, but not for Go, Python, Terraform and shell, which Prettier does not format.
- A whole check, for every language: `project.mk`, as in
  `CHECKS := $(filter-out markdown-lint,$(CHECKS))`. The format hook does not read this,
  and still runs its tools on each file that Claude edits. Nor does CI for `workflow-lint`.
