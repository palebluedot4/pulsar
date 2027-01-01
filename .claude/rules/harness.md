---
paths:
  - "scripts/*.sh"
  - "internal/harness/**"
  - "conformance/runner/**"
  - ".github/workflows/**"
  - "project.mk"
---

# pulsar's own scripts and their tests

`.claude/rules/shell-style.md` has the rules on writing one. These are what it
leaves to the project.

- Logic that can be wrong goes in a script, where a test reaches it, and not in
  a workflow or `project.mk`.
- Text from outside, such as a pull request's title, reaches a script through
  the environment or a file, never as part of a command.
- The test is in `internal/harness/`, in Go. It runs the script with
  `scriptCommand`: by its path, in an environment built from nothing, with fakes
  first on `PATH` for the tools it calls.
- Test the failure of each step as well as its success: a step that fails in
  silence looks like one that passed.
- A script without a test says why in `docs/harness.md`.
- The scripts of the template, in `scripts/harness/`, `.claude/hooks/` and
  `.githooks/`, are tested there and not here.
