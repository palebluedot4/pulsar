#!/bin/bash
#
# From the template; changes belong there.
#
# Runs a tool on the files that git tracks or would track. The Makefile calls it:
# not every tool knows what only this clone ignores, in .git/info/exclude, and
# Make cannot hold a file name with a space.
#
#   on-files.sh [--each] [--prefix=<text>] [<pattern>...] -- <tool> [<argument>...]
#
# Without a pattern it takes every file. Each one gets the prefix: "./" unless
# the tool needs another to take a name as it is. With --each, the tool gets one
# file at a time.
#
# Exit status: 0 if the tool accepts the files, or there is none; not 0 if it
# does not, or git cannot list them.

set -euo pipefail

# Prints the files that match the patterns after $1, the prefix, each with a NUL.
# Leaves out a deleted file, and a symlink, which Prettier refuses.
list() {
  local prefix="$1" file
  shift
  git ls-files -z --cached --others --exclude-standard --deduplicate -- "$@" \
    | while IFS= read -r -d '' file; do
      [[ ! -f ${file} || -L ${file} ]] || printf '%s\0' "${prefix}${file}"
    done
}

main() {
  local prefix="./" each=() patterns=()
  while [[ $# -gt 0 && $1 != "--" ]]; do
    case "$1" in
      --each) each=(-n 1) ;;
      --prefix=*) prefix="${1#*=}" ;;
      *) patterns+=("$1") ;;
    esac
    shift
  done
  if [[ $# -lt 2 ]]; then
    echo "usage: on-files.sh [<option>...] [<pattern>...] -- <tool>" >&2
    exit 2
  fi
  shift
  list "${prefix}" ${patterns[@]+"${patterns[@]}"} \
    | xargs -0 -r ${each[@]+"${each[@]}"} "$@"
}

main "$@"
