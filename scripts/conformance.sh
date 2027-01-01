#!/bin/bash
#
# Runs the OpenID conformance suite against pulsar, in the Docker Compose stack
# of conformance/compose.yaml, which says what runs. `make conformance` runs it
# from the repository's root, with the version to stamp the image with in
# PULSAR_VERSION. It needs Docker with Compose v2, openssl and jq.
#
# Every run starts from nothing: a self-signed certificate for the name pulsar,
# valid for a day, and a PULSAR_SECRET are generated for it and never committed.
# When the run ends, on success, an error or an interrupt, the log of every
# service but the runner, whose output is this script's own, is saved beside the
# exported results in conformance/results, and the stack and its volumes are
# removed.
#
# Exit status: the runner's, 0 if every result is as expected; 130 after an
# interrupt and 143 after SIGTERM; otherwise not 0, if an expected-results file
# is not valid or a step before the runner fails.

set -euo pipefail

readonly compose=(docker compose --file conformance/compose.yaml)

# Checks an expected-results file: each entry has every field the suite's runner
# reads (it fails with a KeyError, after running the whole plan, on one that is
# missing), the file's own result, and a reason. A skip entry names a module, not
# a condition: the runner reads only the module's fields in it, so it may carry
# nothing else but its reason, lest a condition there make it look narrower than
# it is.
# Arguments: the one result that the file's entries may accept, and the file.
check_expected() {
  local result="$1" file="$2"
  if ! jq -e --arg result "${result}" '
    type == "array" and all(.[];
      (["test-name", "variant", "configuration-filename"] - keys) == []
      and (.comment | type) == "string" and .comment != ""
      and if $result == "skip" then
        (keys - ["test-name", "variant", "configuration-filename", "comment"]) == []
      else
        (["current-block", "condition"] - keys) == [] and .["expected-result"] == $result
      end)
  ' <"${file}" >/dev/null; then
    echo "${file}: must be a JSON array of ${result} entries, each with every field the runner reads and its reason in \"comment\"" >&2
    exit 1
  fi
}

# Saves the services' logs and removes the stack. It goes on past a failed step
# and ignores a second interrupt, so that it always reaches the removal.
clean_up() {
  set +e
  trap '' INT TERM
  local services service
  services=$("${compose[@]}" config --services)
  for service in ${services}; do
    if [[ ${service} != runner ]]; then
      "${compose[@]}" logs --no-color "${service}" >"conformance/results/${service}.log" 2>&1
    fi
  done
  "${compose[@]}" down --volumes --remove-orphans --timeout 0
}

main() {
  : "${PULSAR_VERSION:?}"
  check_expected failure conformance/expected-failures.json
  check_expected warning conformance/expected-warnings.json
  check_expected skip conformance/expected-skips.json

  rm -rf -- conformance/tls conformance/results
  mkdir -p -- conformance/tls conformance/results
  if ! openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=pulsar \
    -addext subjectAltName=DNS:pulsar \
    -keyout conformance/tls/key.pem -out conformance/tls/cert.pem 2>/dev/null; then
    echo "conformance.sh: openssl could not make pulsar's certificate" >&2
    exit 1
  fi

  local uid gid
  uid=$(id -u)
  gid=$(id -g)
  CONFORMANCE_USER="${uid}:${gid}"
  PULSAR_SECRET=$(openssl rand -base64 32)
  export CONFORMANCE_USER PULSAR_SECRET PULSAR_VERSION

  "${compose[@]}" down --volumes --remove-orphans --timeout 0
  trap clean_up EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
  "${compose[@]}" build
  "${compose[@]}" run --rm runner
}

main "$@"
