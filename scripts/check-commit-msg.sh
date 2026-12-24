#!/usr/bin/env bash
#
# Checks a commit message header against Conventional Commits 1.0.0: a known
# type, an optional scope, an optional "!", a description that does not open
# with a capitalized word (an acronym such as JWKS is fine) and has no
# trailing period, and at most 72 characters. Used by the commit-msg hook
# and, through scripts/check-pull-request.sh, by CI, so the rule has one
# definition.
#
# The hook reads a message Git may not have finished with: it skips the
# comment lines, and lets through the headers Git writes itself, among them
# the fixup! commits an autosquash rebase will fold away. With --final, which
# CI passes for what would land on main, neither is excused: the first line
# is the header, whatever it starts with.
#
# With --dependabot, which CI passes only for pull requests that
# dependabot[bot] opened, the description may open with a capitalized word
# and the header may be longer: Dependabot writes "build: Bump <module> from
# <version> to <version>", and neither its case nor its length can be
# configured (docs/harness.md). The type and the trailing period are still
# checked.
#
# Exit status: 0 if the header passes, 1 if it does not, 2 for an option it
# does not know.

set -euo pipefail

dependabot=false
final=false
while [[ ${1:-} == --* ]]; do
	case "$1" in
	--dependabot) dependabot=true ;;
	--final) final=true ;;
	*)
		echo "check-commit-msg.sh: unknown option $1" >&2
		exit 2
		;;
	esac
	shift
done
readonly dependabot final
readonly message_file="${1:?usage: check-commit-msg.sh [--final] [--dependabot] <path-to-commit-message>}"
readonly max_header=72
readonly types='build|chore|ci|docs|feat|fix|perf|refactor|revert|style|test'

# The first line that is not blank nor, unless --final, a comment.
if ${final}; then
	header=$(awk 'NF { print; exit }' "${message_file}")
else
	header=$(awk '!/^#/ && NF { print; exit }' "${message_file}")
fi

if [[ -z ${header} ]]; then
	echo "The commit message is empty." >&2
	exit 1
fi

# Git writes these itself.
if ! ${final}; then
	case "${header}" in
	Merge\ * | Revert\ * | fixup!\ * | squash!\ * | amend!\ *) exit 0 ;;
	esac
fi

fail() {
	{
		echo "$1"
		echo
		echo "  got: ${header}"
		echo
		echo "Expected: <type>[(scope)][!]: <description>"
		echo "Types:    ${types//|/, }"
	} >&2
	exit 1
}

if ! [[ ${header} =~ ^(${types})(\([a-z0-9./_-]+\))?!?:\ (.+)$ ]]; then
	fail "The header does not follow Conventional Commits."
fi
description=${BASH_REMATCH[3]}

if ! ${dependabot} && [[ ${description} =~ ^[A-Z]([^A-Z0-9]|$) ]]; then
	fail "The description starts with a capitalized word."
fi
if [[ ${description} == *. ]]; then
	fail "The description ends with a period."
fi
if ! ${dependabot} && ((${#header} > max_header)); then
	fail "The header is ${#header} characters; the limit is ${max_header}."
fi
