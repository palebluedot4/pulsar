#!/usr/bin/env bash
#
# Stop: runs `make check` before Claude may finish.
#
# The result is keyed to the content of the working tree, including untracked
# files. A tree that already passed is not checked again, and a failure is
# reported only once per tree: if Claude stops again without changing
# anything, it is let go rather than trapped in a loop, and the failure stays
# in the transcript for the human. Any edit makes the next stop check again.
#
# If the tree cannot be fingerprinted, nothing is cached: the check always
# runs, and Claude's own loop guard (stop_hook_active) is what lets it go.
#
# Exit status: 0 lets Claude stop; 2, with the failure on stderr, which
# Claude is shown, does not.

set -uo pipefail

input=$(cat)
cd "${CLAUDE_PROJECT_DIR}" || exit 0
git_dir=$(git rev-parse --absolute-git-dir) || exit 0
state_file="${git_dir}/pulsar-stop-check"

# Hash the working tree through a throwaway index beside the real one, which
# is left untouched. Its name is this run's own: another session stopping in
# the same checkout would otherwise overwrite it before it is hashed. cp -p
# keeps the time of the real one, by which Git tells that a file may have
# changed since without its times or size showing it.
tree=$(
	index=$(mktemp "${git_dir}/pulsar-stop-check.index.XXXXXX") || exit 1
	trap 'rm -f "${index}"' EXIT
	export GIT_INDEX_FILE="${index}"
	cp -p "${git_dir}/index" "${index}" && git add -A >/dev/null && git write-tree
) 2>/dev/null || tree=""

if [[ -n ${tree} ]]; then
	previous=$(cat "${state_file}" 2>/dev/null || true)
	if [[ ${previous} == "pass ${tree}" || ${previous} == "fail ${tree}" ]]; then
		exit 0
	fi
elif [[ $(jq -r '.stop_hook_active // false' <<<"${input}") == true ]]; then
	exit 0
fi

# With -k a check that fails does not keep the others from running, so one
# stop reports more than the first. Within one, make still stops at the first
# command that fails.
if out=$(make -k check 2>&1); then
	[[ -n ${tree} ]] && echo "pass ${tree}" >"${state_file}"
	exit 0
fi

[[ -n ${tree} ]] && echo "fail ${tree}" >"${state_file}"
# With nothing on stdout and "No such file" or "can't open" on stderr, both of
# which a failing test can print, Claude Code takes the hook itself for missing
# and lets Claude stop (https://code.claude.com/docs/en/hooks). So something
# always goes to stdout; Claude reads stderr.
echo "make check failed; the output is on stderr."
{
	echo "make check failed. Fix the cause, or say why it cannot be fixed; this failure is reported once for this tree."
	echo
	# Each check that failed, by make's own line for it, since the end of the
	# output may hold only the last one's.
	grep '^make: \*\*\*' <<<"${out}"
	echo
	echo "The end of the output:"
	tail -n 80 <<<"${out}"
} >&2
exit 2
