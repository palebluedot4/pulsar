#!/bin/bash
#
# Runs go-mutesting on those of the given package directories that the branch
# changes since MUTATION_BASE, or on those in MUTATION_PACKAGES if it is not
# empty. `make mutation` runs it from the repository's root, with the
# security-critical packages. docs/mutation-testing.md says why, and what the
# scores mean.
#
# The mutants are written over the source, so they run in a working tree of their
# own, checked out at HEAD and removed afterward, with a link to node_modules,
# whose Node.js a test needs; and one at a time, since nothing else may use the
# test database meanwhile. The suite runs once unmutated first: mutation-exec.sh
# counts any failure as a kill, so a suite that fails without a mutant would
# count every mutant killed.
#
# Each package's report and log go to mutation/, and its counts to stdout, from
# the report: go-mutesting's own score counts mutants that did not compile as
# killed.
#
# Exit status: 0 if every package was measured, or none is to be; 130 after an
# interrupt and 143 after SIGTERM; otherwise not 0, if the tests fail without a
# mutant or a step fails.
#
# usage: MUTATION_BASE=<base> mutation.sh <package-directory>...

set -euo pipefail

packages=${MUTATION_PACKAGES:-}
if [[ -z ${packages} ]]; then
  packages=$("${BASH_SOURCE[0]%/*}/changed-packages.sh" "${MUTATION_BASE:?}" "$@")
fi
if [[ -z ${packages} ]]; then
  echo "no security-critical package changed since ${MUTATION_BASE}; make mutation-all runs them all"
  exit 0
fi

# mutation-exec.sh runs the go first on PATH, so the one on PATH goes first, with
# its GOROOT, which a GOROOT set for another release, as gvm sets one, would
# override.
GOROOT=$(go env GOROOT)
PATH="${GOROOT}/bin:${PATH}"
export GOROOT PATH

readonly out="${PWD}/mutation"
mkdir -p "${out}"
tree=$(mktemp -d "${TMPDIR:-/tmp}/pulsar-mutation.XXXXXX")
readonly tree
trap 'git worktree remove --force "${tree}"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
git worktree add --quiet --detach "${tree}" HEAD
ln -s "${PWD}/node_modules" "${tree}/node_modules"

commit=$(git rev-parse --short HEAD)
echo "mutating ${commit}"
if ! (cd "${tree}" && go test -count=1 ./... >"${out}/baseline.log" 2>&1); then
  echo "the tests fail without a mutant; see mutation/baseline.log" >&2
  exit 1
fi

for package in ${packages}; do
  name=${package##*/}
  now=$(date +%H:%M)
  echo "${now} go-mutesting ${package}"
  if ! (cd "${tree}" \
    && go tool -modfile=tools/go.mod go-mutesting --config=scripts/go-mutesting.yml \
      --exec=scripts/mutation-exec.sh "./${package}" >"${out}/${name}.log" 2>&1 \
    && mv -- report.json "${out}/${name}.json"); then
    echo "go-mutesting failed on ${package}; the end of mutation/${name}.log:" >&2
    tail -n 20 "${out}/${name}.log" >&2
    exit 1
  fi
  jq -r '.stats | "killed \(.killedCount), lived \(.escapedCount), did not compile \(.skippedCount), not decided \(.errorCount)"' \
    "${out}/${name}.json"
done
now=$(date +%H:%M)
echo "${now} done"
