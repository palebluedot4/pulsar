#!/bin/bash
#
# Checks that the Dockerfile's golang image and each of the given go.mod files
# name the Go release <release>. `make dockerfile-check` runs it from the
# repository's root, with the release that go.mod names.
#
# Exit status: 0 if they do; otherwise 1, with the first that does not on
# stderr, or why one could not be read.
#
# usage: check-go-release.sh <release> <go.mod>...

set -euo pipefail

readonly release="${1:?usage: check-go-release.sh <release> <go.mod>...}"
shift

if ! grep -q "^FROM golang:${release}-" Dockerfile; then
  echo "Dockerfile: the golang image must be Go ${release}, the release go.mod names" >&2
  exit 1
fi
for module in "$@"; do
  found=$(awk '$1 == "go" { print $2 }' <"${module}")
  if [[ ${found} != "${release}" ]]; then
    echo "${module}: the go line must be ${release}, the release go.mod names" >&2
    exit 1
  fi
done
