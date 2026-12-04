# Security policy

pulsar is a reference implementation of an OpenID Provider. It is not
intended for production use, but its security behavior is meant to be
correct.

## Reporting a vulnerability

Development is paused, and the repository is archived until it resumes; until
then, reports are not answered and no fix is released.

Once development resumes, report a vulnerability privately through
[GitHub's private vulnerability reporting](https://github.com/palebluedot4/pulsar/security/advisories/new),
not in a public issue. Include the affected endpoint or package, the steps to
reproduce, and, where it applies, the specification clause (for example
RFC 9700 §2.1) the behavior violates. A report is answered within 3 working
days. A confirmed vulnerability gets a GitHub Security Advisory, and the
project follows a 90-day disclosure timeline.

## Conformance test files

The files in `conformance/` run the OpenID conformance suite against a throwaway
pulsar on a Docker network that `make conformance` creates and removes. Any
credential committed there is for that testing only and is published
deliberately: never use one anywhere else. These are the Client secrets and the
End-User password in `config-basic.json`, `config-formpost.json` and
`config-logout.json`, and their Argon2id hashes in `registry.json`. The TLS key
and `PULSAR_SECRET` of each run are generated for it and never committed. The
suite runs in its development mode, whose API needs no authentication, so the
stack publishes no port to the host.

## Example credentials

`examples/registry.json` registers an End-User whose password,
`examples-password`, is published in `examples/README.md`,
`examples/examples_test.go` and `internal/registry/registry_test.go`, and the
web app example's Client, whose secret is published in `examples/README.md`,
`examples/webapp_test.go` and `internal/registry/registry_test.go`, with its
Argon2id hash in the registry, and the worker example's Client, whose private
key is published in `examples/worker-key.json`, with its public key in the
registry. They are for the throwaway pulsar that `make examples` runs, and for
that testing only: never use them, or that registry, anywhere else. The
`PULSAR_SECRET` of each run is generated for it and never committed. The stack
publishes pulsar's port on the host's loopback interface alone.

## Supported versions

None while the repository is archived; once development resumes, only the
`main` branch.
