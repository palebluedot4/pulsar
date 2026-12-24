# Configuration

pulsar reads its configuration from the environment, and the Clients,
End-Users and Resource Servers it knows from a registry file. It refuses to
start if either is invalid.

## Environment

| Variable              | Required      | Meaning                                                                                                                                                                                      |
| --------------------- | ------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `PULSAR_ISSUER`       | Yes           | The Issuer Identifier: an `https` URL, or `http` on a loopback host, with no query, fragment or trailing slash, in canonical form (OpenID Connect Discovery 1.0 §3)                          |
| `PULSAR_DATABASE_URL` | Yes           | A PostgreSQL connection string, as a URL or in keyword/value form, for a database that already exists                                                                                        |
| `PULSAR_SECRET`       | Yes           | 32 random bytes in standard, padded base64, as `openssl rand -base64 32` prints, from which two keys are derived ([below](#the-secret)). Every start against a database needs the same value |
| `PULSAR_REGISTRY`     | Yes           | The path of the registry file                                                                                                                                                                |
| `PULSAR_ADDR`         | No; `:8080`   | The TCP address to listen on                                                                                                                                                                 |
| `PULSAR_TLS_CERT`     | With the key  | A PEM certificate chain, to serve TLS without a proxy. `PULSAR_ISSUER` must then be `https`                                                                                                  |
| `PULSAR_TLS_KEY`      | With the cert | The certificate's PEM private key                                                                                                                                                            |

What `PULSAR_DATABASE_URL` leaves out, pgx takes, as libpq does, from the
`PG*` environment variables it supports (`PGHOST`, `PGUSER`, `PGPASSWORD`,
`PGSSLMODE` and others), from the service file `PGSERVICE` names, and a
password from the password file.

### The connection pool

`PULSAR_DATABASE_URL` also takes the `pool_*` parameters of
[pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool#ParseConfig), such
as `?pool_max_conns=20` at the end of a URL. pulsar sets one default of its
own: each replica opens at most 10 connections, where pgxpool would follow the
host's CPU count, from 4 up. The rest are pgxpool's.

Choose `pool_max_conns` so that the replicas' pools together stay below
PostgreSQL's `max_connections`, 100 by default, less the connections it
reserves, 3 by default. Leave room for the extra replicas of a rolling update
and for other clients, `pulsar keys rotate` among them. A replica whose
connections all stay busy for two seconds answers 503 at `/readyz`.

### The secret

pulsar derives two keys from `PULSAR_SECRET`, and uses it for nothing else:

- the key that encrypts the private signing keys in the database
  ([ADR 0003](adr/0003-signing-keys-generated-and-stored-encrypted.md));
- the key of the HMAC that stands, in the counts of failed logins, for the
  End-User or username they are counted against
  ([ADR 0005](adr/0005-logins-throttled-per-end-user-by-delay.md)).

With another `PULSAR_SECRET`, pulsar cannot decrypt its signing keys, so it
never becomes ready: it answers `/livez` until it has tried, and then exits
with an error. [operations.md](operations.md#replacing-pulsar_secret) says how
to replace the secret.

## The registry

Resource Servers, Clients and End-Users are listed in a JSON document, read
at startup. The comment of
[internal/registry](../internal/registry/registry.go) describes its form;
[conformance/registry.json](../conformance/registry.json) and
[examples/registry.json](../examples/registry.json) are examples
([ADR 0001](adr/0001-clients-and-end-users-from-a-static-file.md)).

- Client secrets and passwords appear in it only as hashes: a secret's is
  SHA-256, as `sha256:` and 64 lowercase hexadecimal digits, and a
  password's is Argon2id, in the PHC string format
  ([ADR 0008](adr/0008-client-secrets-hashed-with-sha-256.md)).
  [operations.md](operations.md) says how to make them.
- A Client authenticates only with a secret of the form `pulsar client-secret`
  gives one, whatever hash is registered.
- A Resource Server is registered by its identifier, an absolute URI
  without a fragment that is not the issuer, with at least one scope, each
  with a description. None of its scopes may be one of OpenID Connect's or
  another Resource Server's.
- Each Client lists the Resource Servers it may request.
- A redirect URI or post-logout redirect URI is an absolute URI without a
  fragment, of one of three kinds: `https`; `http` on a loopback host, which
  is `localhost`, an address in 127.0.0.0/8 or `[::1]`; or a private-use
  scheme with a period in its name, such as `com.example.app:/callback`.
  pulsar refuses to start on any other. Allowing a loopback host to every
  Client is a departure from RFC 9700 §2.6, which excepts native apps only
  ([rfc9700.md](requirements/rfc9700.md)).
- A Client acts for End-Users, through the authorization code flow, unless
  its `grant_types` lists `client_credentials` alone. It is then a machine
  Client, which acts for itself.
- A machine Client is confidential and registers no redirect URIs. It lists
  in `scope` the scopes it may be granted, each of a Resource Server it may
  request; with no End-User to consent, the registry is what authorizes
  them.
- A machine Client's `client_id` is the `sub` of its access tokens, so no
  Client's `client_id` may be a UUID, the form of every End-User's Subject
  ([ADR 0007](adr/0007-a-machine-clients-sub-is-its-client-id.md)).
- Register a machine Client for `private_key_jwt`, as RFC 9700 §2.5
  recommends asymmetric client authentication: the private key never leaves
  the Client, no secret is shared with pulsar or sent in a request, and
  each assertion is accepted once.

How pulsar treats tokens when an entry is removed is in
[behavior.md](behavior.md#registry-changes).
