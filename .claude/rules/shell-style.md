---
paths:
  - "**/*.sh"
  - ".githooks/*"
---

# Shell style

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

## Authorities

Where they disagree, the higher one wins.

1. The Bash manual, as far as Bash 3.2 has it: macOS ships that version.
2. ShellCheck.
3. Google's Shell Style Guide, laid out by shfmt. Two departures: file names use
   hyphens, and errors carry no timestamp.
4. Wooledge's BashPitfalls.

## Rules no tool checks

- **SH-1** Shell only calls other programs. Past 100 lines, or to parse data, use
  a structured language.
- **SH-2** Open with what the script does, who calls it and what its exit
  statuses mean.
- **SH-3** Bash 3.2 only: no `declare -A`, `mapfile`, `${x,,}` or `|&`. ShellCheck
  accepts them, and Bash on Linux runs them.
- **SH-4** Under `set -u`, an array that may be empty expands as
  `${a[@]+"${a[@]}"}`: Bash 3.2 fails otherwise.
- **SH-5** Never leave `[[ ]]` or `(( ))` alone as a check. Use `if`, or
  `|| exit`.
- **SH-6** Assign a command's output before looping over it, so that its failure
  shows. Never `for x in $(cmd)`.
- **SH-7** Start with `set -euo pipefail`, without `-e` if the script reports
  failures itself.
- **SH-8** A hook that cannot do its check exits 2 and says why, never 0 in
  silence.
- **SH-9** Put `--` before a file name that is not an absolute path.
- **SH-10** Functions come first, then `main "$@"` on the last line, once there is
  a function.
- **SH-11** A recipe line in a Makefile is one command; logic goes in a script.
- **SH-12** Every script has a test that runs it by path and covers each failure.
- **SH-13** A function that is not both obvious and short has a header: what it
  does, then those of Globals, Arguments, Outputs and Returns that apply.
- **SH-14** The reason for a `# shellcheck disable=` goes on the line above, or
  after a second `#`. ShellCheck does not ask for one.
