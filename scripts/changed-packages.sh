#!/usr/bin/env bash
#
# Prints those of the given package directories that hold a file changed
# between the merge base of <base> and HEAD, and HEAD: the packages a branch
# touches. make mutation runs on those. Changes not committed do not count,
# since it measures the commit checked out.
#
# Exit status: 0, also when it prints none; otherwise git failed, for want of
# <base> for instance, or no <base> was given.
#
# usage: changed-packages.sh <base> <package-directory>...

set -euo pipefail

readonly base="${1:?usage: changed-packages.sh <base> <package-directory>...}"
shift

for package in "$@"; do
	# Assigned first, so that a git that fails, for want of <base> for
	# instance, is an error and not a package without changes.
	changed=$(git diff --name-only "${base}...HEAD" -- "${package}/")
	if [[ -n ${changed} ]]; then
		printf '%s\n' "${package}"
	fi
done
