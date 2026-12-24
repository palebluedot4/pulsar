---
paths:
  - ".claude/hooks/**"
  - ".githooks/**"
  - "scripts/**"
  - "internal/harness/**"
  - "conformance/runner/**"
  - ".github/workflows/**"
  - "Makefile"
---

# Harness scripts and their tests

- A script opens with what it does, who calls it and what its exit statuses
  mean. macOS runs it with Bash 3.2: no associative arrays or `mapfile`, and
  under `set -u` an array that may be empty expands as
  `${a[@]+"${a[@]}"}`.
- Assign a command's output before looping over it. In `for x in $(cmd)` a
  `cmd` that fails leaves an empty list, and the check passes.
- A hook that must be heard exits 2 with the reason on stderr; any other
  failure lets the action through. A `Stop` hook also writes to stdout, or
  Claude Code can take its failure for a missing script.
- Logic in a workflow or the Makefile that can be wrong goes in a script,
  where a test reaches it. Untrusted text reaches a script through the
  environment or a file.
- Every script has a test in `internal/harness/`, in Go, or its section of
  `docs/harness.md` says why it has none. The test runs it with
  `scriptCommand`, by its path and in an environment built from nothing,
  with fakes first on `PATH` for the tools it calls. Test the failure of
  each step as well as its success.
