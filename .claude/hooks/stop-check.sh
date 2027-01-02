#!/bin/bash
#
# From the template; changes belong there.
#
# Stop: runs `make check` before Claude may finish. -k reports every check that
# fails, not only the first. One after the other, since a project's checks may not run
# side by side, as two of golangci-lint do not, and the end of the output stays readable.
#
# The result is kept with a hash of the working tree, untracked files included.
# A tree that passed is not checked again, and a failure is reported once per
# tree: if Claude stops again without changing anything, it is let go rather
# than trapped, and the failure stays in the transcript. Any edit makes the
# next stop check again. If the tree cannot be hashed, nothing is kept, and
# Claude Code's own loop guard, stop_hook_active, lets Claude go.
#
# Shell, not TypeScript, because it must work when node_modules does not.
#
# Exit status: 0 lets Claude stop; 2, with the reason on stderr, which Claude
# is shown, does not.

# No -e: this script reads the statuses of what it runs.
set -uo pipefail

# Prints the hash of the working tree, through a throwaway index beside the real
# one, and of the tools' stamps. $1 is the git directory. The copy keeps the real
# index's time (-p), by which git notices an edit in the second of a `git add`.
hash_tree() (
  index=$(mktemp "$1/stop-check.index.XXXXXX") || exit 1
  trap 'rm -f "${index}"' EXIT
  if [[ -e "$1/index" ]]; then
    cp -p "$1/index" "${index}" || exit 1
  else
    # There is none before the first `git add`, and an empty one is not valid.
    rm -f "${index}"
  fi
  export GIT_INDEX_FILE="${index}"
  git add -A >/dev/null && git write-tree || exit 1
  (cat {bin,node_modules,.venv}/.pins 2>/dev/null || true) | git hash-object --stdin
)

# Prints the git directory that the worktrees of the repository of $1 share.
shared() {
  git -C "$1" rev-parse --path-format=absolute --git-common-dir
}

# Reports why Claude may not stop yet. Something must go to stdout too: when it
# is blank and stderr holds "No such file", which a failing check can print,
# Claude Code takes the hook for missing and lets Claude stop.
block() {
  echo "The stop check failed; the reason is on stderr."
  echo "$1" >&2
  exit 2
}

main() {
  local input stopped_before=false
  input=$(cat)
  # Inside a string the quotes would be escaped, so this matches only the field.
  if [[ ${input} =~ \"stop_hook_active\"[[:space:]]*:[[:space:]]*true ]]; then
    stopped_before=true
  fi

  # CLAUDE_PROJECT_DIR does not follow Claude into a linked worktree; cwd does.
  local root="${CLAUDE_PROJECT_DIR:-}" ours theirs worktree git_dir
  if [[ ${input} =~ \"cwd\"[[:space:]]*:[[:space:]]*\"([^\"\\]+)\" ]] \
    && ours=$(shared "${root}") && theirs=$(shared "${BASH_REMATCH[1]}") \
    && [[ ${ours} == "${theirs}" ]] \
    && worktree=$(git -C "${BASH_REMATCH[1]}" rev-parse --show-toplevel); then
    root=${worktree}
  fi
  if ! cd "${root}" || ! git_dir=$(git rev-parse --absolute-git-dir); then
    [[ ${stopped_before} == true ]] && exit 0
    block "The stop check cannot find the repository, so nothing was checked."
  fi

  local state_file="${git_dir}/stop-check" tree previous=""
  tree=$(hash_tree "${git_dir}" 2>/dev/null) || tree=""
  if [[ -n ${tree} ]]; then
    [[ -f ${state_file} ]] && previous=$(<"${state_file}")
    if [[ ${previous} == "pass ${tree}" || ${previous} == "fail ${tree}" ]]; then
      exit 0
    fi
  elif [[ ${stopped_before} == true ]]; then
    exit 0
  fi

  local output result=pass
  output=$(make -k check 2>&1) || result=fail
  [[ -n ${tree} ]] && echo "${result} ${tree}" >"${state_file}"
  [[ ${result} == pass ]] && exit 0

  # Claude may not install a tool, so this asks for no fix.
  [[ $(make installed 2>&1 || true) == *"make setup"* ]] \
    && block "Nothing was checked: a pinned tool is missing, or is another version. Do not install it. Tell the user that this work is unchecked until they run: make setup

${output}"

  # make's own line for each check that failed, then the end of the output,
  # which may hold only the last one's.
  block "make check failed. Fix the cause, or say why it cannot be fixed; this is reported once for this tree.

$(grep '^make: \*\*\*' <<<"${output}" || true)

$(tail -n 100 <<<"${output}" || true)"
}

main "$@"
