#!/bin/bash
#
# Runs the examples' Go tests against pulsar, in the Docker Compose stack of
# examples/compose.yaml. `make examples` runs it from the repository's root, with
# the version to stamp the image with in PULSAR_VERSION. It needs Docker with
# Compose v2, openssl and Go.
#
# Every run starts from nothing, with a PULSAR_SECRET generated for it and never
# committed. The tests reach pulsar by its issuer, and rotate its signing key
# with `pulsar keys rotate` run in its container, as an operator would. If they
# fail, every service's log is printed; however the run ends, the stack and its
# volumes are removed.
#
# Exit status: 0 if the tests pass; 130 after an interrupt and 143 after SIGTERM;
# otherwise not 0, if they fail or the stack does not start.

set -euo pipefail

# The stack publishes pulsar here: examples/compose.yaml has the same address.
readonly issuer=http://127.0.0.1:9080

readonly compose=(docker compose --file examples/compose.yaml)

# Prints the logs after a failure and removes the stack. It goes on past a failed
# step and ignores a second interrupt, so that it always reaches the removal.
clean_up() {
  local status=$?
  set +e
  trap '' INT TERM
  if [[ ${status} -ne 0 ]]; then
    "${compose[@]}" logs --no-color
  fi
  "${compose[@]}" down --volumes --remove-orphans --timeout 0
}

main() {
  : "${PULSAR_VERSION:?}"
  PULSAR_SECRET=$(openssl rand -base64 32)
  export PULSAR_SECRET PULSAR_VERSION

  "${compose[@]}" down --volumes --remove-orphans --timeout 0
  trap clean_up EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
  "${compose[@]}" up --build --detach
  PULSAR_EXAMPLES_ISSUER="${issuer}" \
    PULSAR_EXAMPLES_ROTATE="docker compose --file '${PWD}/examples/compose.yaml' exec -T pulsar /pulsar keys rotate" \
    go -C examples test -race -count=1 -timeout 10m ./...
}

main "$@"
