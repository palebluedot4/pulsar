#!/bin/bash
#
# Checks a pull request's title, in TITLE, as the header of the commit that a
# squash merge would make of it, so with the " (#123)" that GitHub adds.
# .github/workflows/commits.yml runs it from the repository's root, with the
# Node.js that package.json pins.
#
# The rules are those of scripts/harness/check-commit-msg.ts, but for the headers
# that Git writes itself: that lets them through, and as a title each would land
# on main. It trims the header first, so a title that starts with a space is
# refused too, before it can hide one of them.
#
# Exit status: 0 if the title passes; otherwise not, with the reason on stderr.

set -euo pipefail

: "${TITLE?}"

case "${TITLE}" in
  [[:space:]]* | Merge\ * | Revert\ * | Reapply\ * | fixup!\ * | squash!\ * | amend!\ *)
    echo "The title was refused: ${TITLE}" >&2
    echo "It is not \"<type>: <description>\", and would land on main." >&2
    exit 1
    ;;
  *) ;;
esac

message=$(mktemp "${TMPDIR:-/tmp}/title.XXXXXX")
readonly message
trap 'rm -f "${message}"' EXIT
printf '%s\n' "${TITLE}" >"${message}"
node scripts/harness/check-commit-msg.ts "${message}"
