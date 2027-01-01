---
checked: 2026-12-23
look_by: 2027-07-01
decides:
  - docs/adr/0003-signing-keys-generated-and-stored-encrypted.md
  - docs/scope.md
watches: go-jose
---

# Signing algorithms: ES256, EdDSA and ML-DSA beside RS256

Surveyed 2026-11-10, rechecked 2026-12-23. It asks whether pulsar should sign
ID tokens and access tokens with ES256 and EdDSA as well as RS256, and, since
the recheck, whether the move to post-quantum signatures changes the answer.

## The answer

RS256 alone. The maintainer decided on 2026-11-10 to add neither ES256 nor
EdDSA for now, departing from this survey's recommendation then to add ES256:

- **ES256:** OpenID Connect Core §15.1 and RFC 9068 §2.1 require only RS256,
  and no consumer needs another. Adding it changes key storage and rotation
  for no current user.
- **EdDSA:** the same, and it could only be published under the name RFC 9864
  deprecates, since go-jose can neither sign nor verify `Ed25519`.
- **ML-DSA** was not before the maintainer then; the decision's own test, that
  a consumer needs it, gives the same answer. No specification asks for it,
  RS256 must stay beside it, each token grows by about 3,000 characters or
  more, and go-oidc cannot check its `at_hash`.

`docs/scope.md` records all three. The evidence of
2026-12-23 supports the decision: NIST IR 8547 removes the one argument that
might have favored ES256 or EdDSA on time.

## What was read

OpenID Connect Core 1.0, Discovery 1.0 and Dynamic Client Registration 1.0,
each "incorporating errata set 2"; the OpenID Connect Token Hash Algorithm
Implementer's Guide 1.0, draft 00 (published 2026-09-04); RFC 7518, RFC 8414,
RFC 8725, RFC 9068, RFC 9864 (October 2025) and RFC 9964 (May 2026); and
NIST IR 8547, final (October 2026).

Libraries: `github.com/go-jose/go-jose/v4` v4.1.9, still the latest release on
2026-12-23, and `github.com/coreos/go-oidc/v3` v3.21.0 and v3.22.0, the latter
used by the examples since #121. The OpenID conformance suite: `release-v5.3.4`
and `release-v5.3.6`. Open-source providers, from source at their latest
releases on 2026-12-23: node-oidc-provider v9.16.3, Ory Hydra v26.2.0, Keycloak
26.8.4, Spring Authorization Server in Spring Security 7.2.1, Zitadel v4.23.2,
Authelia v4.39.28 and authentik version/2026.11.1. Managed services: their
documentation, by URL, and Entra's and Google's live discovery documents,
fetched again on 2026-12-23.

## What the specifications say

### RS256 is mandatory, any other algorithm optional

- Core §15.1: "OPs MUST support signing ID Tokens with the RSA SHA-256
  algorithm (an alg value of RS256), unless the OP only supports returning ID
  Tokens from the Token Endpoint (as is the case for the Authorization Code
  Flow) and only allows Clients to register specifying none as the requested
  ID Token signing algorithm."
- Discovery §3, `id_token_signing_alg_values_supported`: "The algorithm RS256
  MUST be included."
- Registration §2, `id_token_signed_response_alg`: "The default, if omitted, is
  RS256." So the specifications' model is that each Client chooses its ID token
  algorithm.
- RFC 9068 §2.1: "Authorization servers and resource servers conforming to this
  specification MUST include RS256 (as defined in [RFC7518]) among their
  supported signature algorithms."
- RFC 9068 §5: resource servers "have to accept signatures performed with any
  of the keys published in AS metadata or OpenID Connect discovery;
  consequently, an attacker just needs to compromise any key among the ones
  published to be able to generate and sign JWTs that will be accepted as valid
  by the resource server." No metadata for the algorithm of access tokens was
  found in RFC 8414 or RFC 9068.
- RFC 8725 §3.1: "each key MUST be used with exactly one algorithm, and this
  MUST be checked when the cryptographic operation is performed." Each
  algorithm added is therefore a key of its own to store, publish and rotate.

Sources: <https://openid.net/specs/openid-connect-core-1_0.html>,
<https://openid.net/specs/openid-connect-discovery-1_0.html>,
<https://openid.net/specs/openid-connect-registration-1_0.html>,
<https://www.rfc-editor.org/rfc/rfc9068>,
<https://www.rfc-editor.org/rfc/rfc8414>,
<https://www.rfc-editor.org/rfc/rfc8725>.

### ES256, and `EdDSA` replaced by `Ed25519`

- RFC 7518 §3.1 lists ES256 as "Recommended+", where "+" "indicates that the
  requirement strength is likely to be increased in a future version"; RS256 is
  "Recommended".
- RFC 9864 (Standards Track, updates RFCs 7518, 8037 and 9053) calls EdDSA
  "polymorphic": "with EdDSA, it is not known which of the curves Ed25519
  and/or Ed448 are supported." §2.2 registers the JOSE algorithm `Ed25519`,
  and §4.1.2 gives `EdDSA` the status "Deprecated".
- §4.4 defines Deprecated: "There is a preferred mechanism to achieve
  functionality similar to that referenced by the identifier; this
  replacement functionality SHOULD be utilized in new deployments in
  preference to the deprecated identifier, unless there exist documented
  operational or regulatory requirements that prevent migration away from
  the deprecated identifier."
- RFC 8725's successor, draft-ietf-oauth-rfc8725bis-10, in the RFC Editor's
  queue, says the same: "New deployments SHOULD prefer fully-specified
  algorithm identifiers (for example, "Ed25519" rather than "EdDSA")", "unless
  backward compatibility requires use of the older polymorphic identifiers."

So `EdDSA` is deprecated, not prohibited, and ES256 is unaffected: it is
already fully specified in JOSE (§2.1).

Sources: <https://www.rfc-editor.org/rfc/rfc7518>,
<https://www.rfc-editor.org/rfc/rfc9864>,
<https://datatracker.ietf.org/doc/draft-ietf-oauth-rfc8725bis/>.

### Post-quantum signatures: RFC 9964 and NIST IR 8547

- **ML-DSA in JOSE is standardized.** RFC 9964 (Standards Track, May 2026)
  registers the algorithms ML-DSA-44, ML-DSA-65 and ML-DSA-87, each
  "Optional", and the key type `AKP`, whose `alg` member is required and
  whose `priv` is the 32-byte seed. It warns that "ML-DSA may not be
  suitable for use cases requiring small keys or signatures."

  | Algorithm | Public key  | Signature   | Signature in base64url |
  | --------- | ----------- | ----------- | ---------------------- |
  | RS256     | 256 bytes   | 256 bytes   | 342 characters         |
  | ES256     | 64 bytes    | 64 bytes    | 86 characters          |
  | ML-DSA-44 | 1,312 bytes | 2,420 bytes | 3,227 characters       |
  | ML-DSA-65 | 1,952 bytes | 3,309 bytes | 4,412 characters       |
  | ML-DSA-87 | 2,592 bytes | 4,627 bytes | 6,170 characters       |

  The first row is an RSA-2048 key's modulus. The last column is
  arithmetic. A signature of that size goes into every ID token, every
  access token in an `Authorization` header, and every `id_token_hint` in
  a URL.

- **NIST's dates do not separate the classical algorithms.** NIST IR 8547,
  final in October 2026, marks ECDSA, EdDSA and RSA signatures alike as
  deprecated after 2030 and disallowed after 2035: "NIST will instead
  deprecate all quantum-vulnerable digital signature algorithms after 2030
  and disallow their use under NIST standards and guidelines after 2035."
  Deprecated means they "may be used, but there is some security risk".
  RSA-2048 falls under it at 112 bits of strength like RSA-3072 at 128; the
  earlier plan of SP 800-57, to disallow 112-bit strength from January 1,
  2031, is what "instead" replaces. So moving to ES256 or Ed25519 gains no
  time against a quantum computer.
- **ASVS 5.0** Appendix C lists RSASSA-PKCS1-v1_5 signatures, which RS256
  is, as disallowed, and 11.2.3 (Level 2) asks for at least 128 bits of
  strength, RSA-3072. OpenID Connect Core §15.1 and RFC 9068 §2.1 require
  RS256 regardless, and the specifications in scope win. The
  key size is pulsar's own choice, in
  [ADR 0003](../adr/0003-signing-keys-generated-and-stored-encrypted.md):
  RSA-3072 would meet 11.2.3 within RS256.
- No guidance specific to OAuth or OpenID Connect on moving to
  post-quantum signatures was found. RFC 9958, "Post-Quantum Cryptography
  for Engineers" (June 2026), does not discuss JWTs. A signature, unlike
  encryption, cannot be harvested now and broken later to any use once the
  key is retired and the token expired; that is why, by this survey's
  reasoning, a provider whose tokens live minutes can wait for its
  Clients' libraries.

Sources: <https://www.rfc-editor.org/rfc/rfc9964>,
<https://www.iana.org/assignments/jose/jose.xhtml>,
<https://csrc.nist.gov/pubs/ir/8547/final>,
<https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x92-Appendix-C_Cryptography.md>,
<https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x20-V11-Cryptography.md>,
<https://www.rfc-editor.org/rfc/rfc9958>.

## What providers offer

| Provider           | ES256     | EdDSA                | `Ed25519` | ML-DSA              | Who chooses                                                                                                                                                                          | Source                                                                                                                                                                   |
| ------------------ | --------- | -------------------- | --------- | ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| node-oidc-provider | Yes       | Yes                  | Yes       | Opt-in              | ID tokens: the Client, by `id_token_signed_response_alg`. Access tokens: the Resource Server, by `jwt.sign.alg` in what `getResourceServerInfo` returns.                             | `lib/helpers/defaults.js` (`enabledJWA.idTokenSigningAlgValues: ['RS256', 'PS256', 'ES256', 'Ed25519', 'EdDSA']`), `lib/models/id_token.js`, `lib/models/formats/jwt.js` |
| Keycloak           | Yes       | Yes                  | No        | No (on `main` only) | The Client (`id.token.signed.response.alg`, `access.token.signed.response.alg`), then the realm's default, then RS256.                                                               | `core/.../crypto/Algorithm.java`, `server-spi-private/.../OIDCConfigAttributes.java`, `services/.../jose/jws/DefaultTokenManager.java`                                   |
| Ory Hydra          | Yes       | Yes                  | No        | No                  | One choice per key set: the first private key of `hydra.openid.id-token` for ID tokens, of `hydra.jwt.access-token` for access tokens. No `id_token_signed_response_alg` on Clients. | `cmd/cmd_create_jwks.go`, `jwk/helper.go`, `client/client.go`, `fosite/handler/openid/helper.go`                                                                         |
| Spring AS          | Yes       | No                   | No        | No                  | ID tokens: the registered Client, by `TokenSettings.idTokenSignatureAlgorithm`. Access tokens: fixed RS256 in `JwtGenerator`. Discovery hard-codes `RS256`.                          | `oauth2-jose/.../jws/SignatureAlgorithm.java`, `token/JwtGenerator.java`, `OidcProviderConfigurationEndpointFilter.java`                                                 |
| Authelia           | Yes       | Accepted as an alias | Yes       | Yes                 | The Client (`id_token_signed_response_alg`), among the keys the operator configures; one RS256 key is required.                                                                      | `internal/oidc/const.go`, `internal/oidc/util.go`, `docs/.../provider.md`                                                                                                |
| authentik          | Yes       | Yes                  | No        | Yes                 | The type of the signing key chosen for the provider, one provider per application; HS256 without a key.                                                                              | `authentik/providers/oauth2/models.py`                                                                                                                                   |
| Zitadel            | Yes       | Yes                  | No        | No                  | The instance: one active web key; "There can be only one active key on an instance."                                                                                                 | `internal/crypto/web_key.go`, `internal/command/web_key.go`, `cmd/defaults.yaml`, <https://zitadel.com/docs/guides/integrate/login/oidc/webkeys>                         |
| Auth0              | No        | No                   | No        | No                  | ID tokens: the Application; RS256, HS256 or PS256. Access tokens: the API, "HS256 and RS256", fixed when the API is created.                                                         | <https://auth0.com/docs/get-started/applications/signing-algorithms>, <https://auth0.com/docs/get-started/apis/api-settings>                                             |
| Okta               | No        | No                   | No        | No                  | None: the ID and access token `alg` "is always RS256".                                                                                                                               | <https://developer.okta.com/docs/api/openapi/okta-oauth/guides/overview>                                                                                                 |
| Microsoft Entra ID | Not found | Not found            | No        | Not found           | None found. Live discovery lists `["RS256"]`; its JWK Set holds RSA keys only.                                                                                                       | <https://learn.microsoft.com/en-us/entra/identity-platform/id-token-claims-reference>, <https://login.microsoftonline.com/common/v2.0/.well-known/openid-configuration>  |
| Google             | No        | No                   | No        | No                  | None. Live discovery lists `["RS256"]`.                                                                                                                                              | <https://accounts.google.com/.well-known/openid-configuration>                                                                                                           |

Every provider with a default defaults to RS256. Of the seven
open-source providers, four let a Client choose its ID token algorithm
(node-oidc-provider, Keycloak, Spring and Authelia); Hydra and Zitadel make
one choice for all. For access tokens, node-oidc-provider lets the Resource
Server choose, Keycloak the Client, and Spring and Hydra make one choice. No
managed service surveyed signs with ES256, EdDSA or ML-DSA.
node-oidc-provider and Authelia sign with `Ed25519`; Authelia recommends it
and accepts the deprecated `EdDSA` for compatibility. Keycloak, Hydra,
Zitadel and authentik publish `EdDSA`. ML-DSA is new and optional
everywhere: authentik and Authelia offer it, node-oidc-provider when enabled
and on Node.js 24.7 or later, and Keycloak's key provider for it is merged
but unreleased.

## What the libraries support

- **go-jose v4.1.9** defines `EdDSA`, ES256, RS256, PS256 and ML-DSA-44/65/87,
  but no `Ed25519` signature algorithm, and `newEd25519Signer` and the Ed25519
  verifier (`asymmetric.go`) refuse any algorithm but `EdDSA`. So it can neither
  sign nor verify a JWS whose `alg` is `Ed25519`.
  Issue go-jose/go-jose#330, "Support the fully specified Ed25519 JWS algorithm
  (RFC 9864)", opened 2026-11-06, and
  [a pull request](https://github.com/go-jose/go-jose/pull/336) that would add
  it were both open on 2026-12-23. ML-DSA signs and verifies when built with Go
  1.27 or later.
- **go-oidc v3.21.0** keeps from discovery only RS256/384/512, ES256/384/512,
  PS256/384/512 and `EdDSA` (`oidc.go`), and skips a JWK whose `alg` is not one
  of those (`jwks.go`), so an `Ed25519` ID token fails there too.
  [v3.22.0](https://github.com/coreos/go-oidc/releases/tag/v3.22.0) (2026-12-03)
  adds no `Ed25519`. It adds ML-DSA, when built with Go 1.27 or later, but
  `VerifyAccessToken` refuses it, since, the source says, "neither OpenID Connect
  Core 1.0 nor RFC 9964 defines an at_hash computation for ML-DSA". The
  [Token Hash guide](https://openid.net/specs/openid-connect-token-hash-algorithms-1_0.html),
  a draft, does, with 64 bytes of SHAKE256.

No conformance plan pulsar runs exercises an algorithm other than RS256, by the
suite's code.

## Rejected

- **ES256 beside RS256:** no consumer needs it. It is the first to add if one
  does: fully specified in JOSE, signed by all seven open-source providers and
  verified by go-oidc from discovery. It is not a step toward post-quantum
  signatures, since NIST retires it on the same dates as RS256.
- **`EdDSA` under its deprecated name,** as Keycloak, Hydra, Zitadel and
  authentik publish it: no consumer needs it, and it would depart from RFC 9864
  §4.4's SHOULD.
- **`Ed25519`,** as node-oidc-provider and Authelia sign with: neither pulsar's
  JOSE library nor its examples' could use it.
- **ML-DSA:** token size, and no consumer.

## What would change the answer

- A consumer that needs a second algorithm. It would be chosen per Client by
  `id_token_signed_response_alg`, RS256 when absent, with one key per algorithm,
  each with its `kid` and `alg`; ADR 0003's "an RSA-2048 key for RS256" would
  first be amended or superseded.
- For EdDSA, also go-jose supporting `Ed25519`.
- For ML-DSA, a specification in scope that asks for it, or NIST's dates, 2030
  and 2035, coming near.
