#!/bin/bash
#
# Tests one mutant for go-mutesting, which runs it with the mutant's file in
# MUTATE_CHANGED, the file it replaces in MUTATE_ORIGINAL and its package in
# MUTATE_PACKAGE (docs/mutation-testing.md). Unlike go-mutesting's own exec,
# it runs every package's tests, not only the mutated package's: most of
# internal/oidc is tested only by internal/server, over HTTP.
# Packages the mutant cannot reach keep their cached results.
#
# Exit status, as go-mutesting reads it: 0 the tests failed, so the mutant
# is killed; 1 they passed, so it lived; 2 it did not compile, so it is
# skipped. Three more, which go-mutesting counts as errors and this script
# names on its output, are neither killed nor lived: 3 a test timed out, 4
# a test found PostgreSQL out of connections (SQLSTATE 53300), because
# something else used the test database meanwhile, 5 the mutant could not be
# put in place, so nothing was tested. Any other failure of the tests counts
# as a kill, so make mutation first runs the suite once unmutated: a suite
# that fails without a mutant, for want of a database for instance, would
# count every mutant killed.
#
# The mutant is written over the source file and the original put back on
# exit, so make mutation runs it in a working tree of its own.
# MUTATION_TEST_TIMEOUT bounds each run of a package's tests.

# No -e: this script reads the statuses of what it runs.
set -uo pipefail

if [[ -z ${MUTATE_CHANGED:-} || -z ${MUTATE_ORIGINAL:-} || -z ${MUTATE_PACKAGE:-} ]]; then
  echo "NOT TESTED: MUTATE_CHANGED, MUTATE_ORIGINAL and MUTATE_PACKAGE must be set"
  exit 5
fi

backup="${MUTATE_ORIGINAL}.mutation-original"
if ! mv -- "${MUTATE_ORIGINAL}" "${backup}"; then
  echo "NOT TESTED ${MUTATE_ORIGINAL}: it could not be set aside"
  exit 5
fi
trap 'mv -- "${backup}" "${MUTATE_ORIGINAL}"' EXIT
if ! cp -- "${MUTATE_CHANGED}" "${MUTATE_ORIGINAL}"; then
  echo "NOT TESTED ${MUTATE_ORIGINAL}: the mutant could not be put in its place"
  exit 5
fi

diff=$(diff -u --label original --label mutant -- "${backup}" "${MUTATE_ORIGINAL}")

if ! go build "${MUTATE_PACKAGE}" 2>/dev/null; then
  exit 2
fi

output=$(go test -vet=off -timeout "${MUTATION_TEST_TIMEOUT:-90s}" ./... 2>&1)
status=$?

if [[ ${status} -eq 0 ]]; then
  printf 'LIVED %s\n%s\n' "${MUTATE_ORIGINAL}" "${diff}"
  exit 1
fi
if grep -q 'SQLSTATE 53300' <<<"${output}"; then
  printf 'DATABASE FULL %s\n%s\n' "${MUTATE_ORIGINAL}" "${diff}"
  exit 4
fi
if grep -q '^panic: test timed out' <<<"${output}"; then
  printf 'TIMED OUT %s\n%s\n' "${MUTATE_ORIGINAL}" "${diff}"
  exit 3
fi
exit 0
