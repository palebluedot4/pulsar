#!/usr/bin/env bash
#
# Checks a pull request's title and each of its commits with
# scripts/check-commit-msg.sh, as what would land on main. Run by
# .github/workflows/commits.yml from the repository's root, with the title
# in TITLE, the head of the branch it would merge into in BASE_SHA and the
# login of whoever opened it in OPENER.
#
# A pull request that dependabot[bot] opened is checked with --dependabot,
# which allows its case and length; the opener's login is GitHub's to set,
# not the pull request's.
#
# Exit status: 0 if every header passes; otherwise not, with the reason on
# stderr, be it a header refused or a variable or commit that is missing.

set -euo pipefail

: "${TITLE?}" "${BASE_SHA:?}" "${OPENER:?}"

options=(--final)
if [[ ${OPENER} == "dependabot[bot]" ]]; then
	options+=(--dependabot)
fi
readonly options

message=$(mktemp "${TMPDIR:-/tmp}/pull-request-message.XXXXXX")
readonly message
trap 'rm -f "${message}"' EXIT

printf '%s\n' "${TITLE}" >"${message}"
scripts/check-commit-msg.sh "${options[@]}" "${message}"

# HEAD in CI is GitHub's merge of the pull request into its base, which
# never lands. The list is assigned first, so that a git that fails, for
# want of the base commit for instance, fails the check: in the for loop's
# own command substitution it would only leave nothing to check.
commits=$(git rev-list --no-merges "${BASE_SHA}..HEAD")
readonly commits
for sha in ${commits}; do
	git log -1 --format=%B "${sha}" >"${message}"
	scripts/check-commit-msg.sh "${options[@]}" "${message}"
done
