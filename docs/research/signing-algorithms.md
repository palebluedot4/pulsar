# Signing algorithms: ES256, EdDSA and ML-DSA beside RS256

Surveyed 2026-11-10, rechecked 2026-12-23. It asks whether, and how, pulsar
should sign ID tokens and access tokens with ES256 and EdDSA as well as
RS256, and, since the recheck, whether the move to post-quantum signatures
changes the answer. It covers these questions: what the specifications
require and allow; whether `EdDSA` has been replaced by a fully specified
`Ed25519`, and which name pulsar should publish; who chooses the algorithm
for each token, and what other providers do; what the Go libraries pinned in
this repository support; what changes in key generation, storage and
rotation; whether the conformance plans pulsar runs exercise any algorithm
but RS256; and how large the work is.

Specifications were read at these versions:

- OpenID Connect Core 1.0, Discovery 1.0 and Dynamic Client Registration 1.0,
  each "incorporating errata set 2"
- OpenID Connect Token Hash Algorithm Implementer's Guide 1.0, draft 00
  (published 2026-09-04)
- RFC 7518, RFC 8037, RFC 8414, RFC 8725, RFC 9068, RFC 9864 (October 2025)
  and RFC 9964 (May 2026)
- NIST IR 8547, final (October 2026)

Libraries were read at the versions this repository pinned at the recheck:
`github.com/go-jose/go-jose/v4` v4.1.9 (`go.mod` and `examples/go.mod`),
`github.com/coreos/go-oidc/v3` v3.21.0 and `golang.org/x/oauth2` v0.38.0
(`examples/go.mod`). On 2026-12-23 v4.1.9 is still go-jose's latest release;
go-oidc's is v3.22.0, read too, which the examples use since #121.

The OpenID conformance suite was read at `release-v5.3.4`, commit
`23353b36957d6466010de767c812d2c91ed37638`, and compared with
`release-v5.3.6`, commit `20a8e959e9502c3a48a04c895b06f17afcf9c02e`, with
paths under
`src/main/java/net/openid/conformance/`, as in the
[earlier survey](logout-revocation-resources.md). Open-source providers were
read from source at their latest releases on 2026-12-23:

- node-oidc-provider v9.16.3, `4b48869ffc462ee38bdbedf650697db9455e7c05`
- Ory Hydra v26.2.0, `0b84568fffccf151dc5e6c7955fdfb738555bf4b`
- Keycloak 26.8.4, `25276dfef2cd63ca74882346ba44a4d90cf31488`
- Spring Authorization Server, in Spring Security 7.2.1,
  `b21fb6d69a1392ed3b0d83ebd8e931bf2670faee`, module
  `oauth2/oauth2-authorization-server`
- Zitadel v4.23.2, `b1aad4be89f27701400946460578f998db486d6e`
- Authelia v4.39.28, `8da42b2348b0351c6284a2940a9c5eec3d4cd3fd`
- authentik version/2026.11.1, `c306447fdeff77b34c2600f70bc0c47d5edec516`

Managed services were read from their documentation by URL; Entra's and
Google's live discovery documents were fetched again on 2026-12-23. Anything
not confirmed is marked **UNVERIFIED**.

## What pulsar does today

- `internal/signing` signs every JWT with one constant, `algorithm =
jose.RS256`. It generates RSA-2048 keys, accepts only RSA keys of at least
  2048 bits when it decrypts one, and publishes each key with `alg: RS256`.
  `KeySet.Active` returns one key, and a key's successor is the next row in
  `ListSigningKeys`, ordered by `activates_at`.
- `VerifyJWT` and `VerifyIDTokenHint` parse with `[]jose.SignatureAlgorithm{
jose.RS256}`; `idTokenSubject` in `internal/oidc/authorize.go` does too.
- `accessTokenHash` in `internal/oidc/token.go` always hashes with SHA-256.
- Discovery lists `id_token_signing_alg_values_supported: ["RS256"]`.
- The table `signing_keys` (migrations 00002 and 00010) has no column for
  the algorithm.
- The registry already accepts RS256, PS256 and ES256 for the keys Clients
  register for `private_key_jwt` (`registry.AssertionAlgorithms`); that list
  is about verifying Clients, not about what pulsar signs.
- `examples/api/api.go` accepts only RS256 access tokens. The web app and the
  CLI verify ID tokens through go-oidc's `Provider.Verifier` without setting
  `SupportedSigningAlgs`.

## What the specifications say

### OpenID Connect

| Clause                                                 | What it says                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| ------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Core §15.1                                             | "OPs MUST support signing ID Tokens with the RSA SHA-256 algorithm (an alg value of RS256), unless the OP only supports returning ID Tokens from the Token Endpoint (as is the case for the Authorization Code Flow) and only allows Clients to register specifying none as the requested ID Token signing algorithm."                                                                                                                                   |
| Core §10.1                                             | "The private key used to sign the content MUST be associated with a public key used for signature verification published by the sender in its JWK Set document. If there are multiple keys in the referenced JWK Set document, a kid value MUST be provided in the JOSE Header."                                                                                                                                                                         |
| Core §10.1.1                                           | Rotation by adding keys to the JWK Set; the verifier "knows to go back to the jwks_uri location to re-retrieve the keys when it sees an unfamiliar kid value."                                                                                                                                                                                                                                                                                           |
| Core §3.1.3.7, step 6                                  | "The alg value SHOULD be the default of RS256 or the algorithm sent by the Client in the id_token_signed_response_alg parameter during Registration."                                                                                                                                                                                                                                                                                                    |
| Core §3.1.3.6, `at_hash`                               | "the hash algorithm used is the hash algorithm used in the alg Header Parameter of the ID Token's JOSE Header. For instance, if the alg is RS256, hash the access_token value with SHA-256".                                                                                                                                                                                                                                                             |
| Discovery §3, `id_token_signing_alg_values_supported`  | "REQUIRED. JSON array containing a list of the JWS signing algorithms (alg values) supported by the OP for the ID Token to encode the Claims in a JWT. The algorithm RS256 MUST be included."                                                                                                                                                                                                                                                            |
| Discovery §3, `userinfo_signing_alg_values_supported`  | "OPTIONAL." pulsar returns UserInfo as JSON only, so this does not apply.                                                                                                                                                                                                                                                                                                                                                                                |
| Registration §2, `id_token_signed_response_alg`        | "OPTIONAL. JWS alg algorithm [JWA] REQUIRED for signing the ID Token issued to this Client. The value none MUST NOT be used as the ID Token alg value unless the Client uses only Response Types that return no ID Token from the Authorization Endpoint (such as when only using the Authorization Code Flow). The default, if omitted, is RS256."                                                                                                      |
| Registration §2, `userinfo_signed_response_alg`        | "OPTIONAL. JWS alg algorithm [JWA] REQUIRED for signing UserInfo Responses. If this is specified, the response will be JWT serialized". Without it, UserInfo answers JSON, as pulsar's does.                                                                                                                                                                                                                                                             |
| Token Hash Algorithm Implementer's Guide, draft 00, §2 | "When EdDSA is used, implementations MUST determine the EdDSA parameter set from the key used to validate the ID Token signature, such as the JWK crv value". Table 1: SHA-256 for RS256 and ES256; SHA-512 for `EdDSA` with an Ed25519 key, and for `Ed25519`; 64 bytes of SHAKE256 for ML-DSA-44, ML-DSA-65 and ML-DSA-87. Its abstract: "It is intended to remain open for maintenance and is not intended to advance to Final Specification status." |

So RS256 stays mandatory and listed. Any other algorithm is optional, and
the specifications' model is that each Client chooses its ID token
algorithm, by `id_token_signed_response_alg`, with RS256 as the default.
pulsar's registry is a static file (ADR 0001), not Dynamic Client
Registration, but the Client metadata names are the same.

Sources: <https://openid.net/specs/openid-connect-core-1_0.html>,
<https://openid.net/specs/openid-connect-discovery-1_0.html>,
<https://openid.net/specs/openid-connect-registration-1_0.html>,
<https://openid.net/specs/openid-connect-token-hash-algorithms-1_0.html>.

### Access tokens: RFC 9068 and RFC 8414

- RFC 9068 §2.1: "JWT access tokens MUST NOT use "none" as the signing
  algorithm." "Authorization servers and resource servers conforming to this
  specification MUST include RS256 (as defined in [RFC7518]) among their
  supported signature algorithms."
- RFC 9068 §4: "Authorization servers SHOULD use OAuth 2.0 Authorization
  Server Metadata [RFC8414] to advertise to resource servers their signing
  keys via "jwks_uri"". "An authorization server MAY elect to use different
  keys to sign OpenID Connect ID Tokens and JWT access tokens. This
  specification does not provide a mechanism for identifying a specific key
  as the one used to sign JWT access tokens. An authorization server can sign
  JWT access tokens with any of the keys advertised via authorization server
  (AS) metadata or OpenID Connect discovery."
- RFC 9068 §5: "Given that resource servers have no way of knowing what key
  should be used to validate JWT access tokens in particular, they have to
  accept signatures performed with any of the keys published in AS metadata
  or OpenID Connect discovery; consequently, an attacker just needs to
  compromise any key among the ones published to be able to generate and sign
  JWTs that will be accepted as valid by the resource server."
- RFC 8414 §2 defines `*_auth_signing_alg_values_supported` for client
  authentication only. No metadata for the algorithm of access tokens was
  found in RFC 8414 or RFC 9068.

So a Resource Server learns the algorithm only from the token's header and
the key its `kid` names, and checks it against an allow-list of its own.
Which algorithm a given Resource Server's tokens use is a matter of
configuration between it and the authorization server.

Sources: <https://www.rfc-editor.org/rfc/rfc9068>,
<https://www.rfc-editor.org/rfc/rfc8414>.

### The algorithms: RFC 7518, RFC 8037 and RFC 9864

- RFC 7518 §3.1 lists ES256, "ECDSA using P-256 and SHA-256", as
  "Recommended+", where "+" "indicates that the requirement strength is likely
  to be increased in a future version"; RS256 is "Recommended". §3.4 defines
  the signature as R and S, "256-bit unsigned integers", concatenated, not
  DER.
- RFC 8037 §3.1: "algorithm "EdDSA" is defined here, to be applied as the
  value of the "alg" parameter." "The key type used with these keys is "OKP"
  and the algorithm used for signing is "EdDSA"." "The EdDSA variant used is
  determined by the subtype of the key (Ed25519 for "Ed25519" and Ed448 for
  "Ed448")."
- RFC 9864 (Standards Track, October 2025, updates RFCs 7518, 8037 and 9053)
  calls EdDSA "polymorphic": "Those requiring information beyond the
  algorithm identifier to determine the cryptographic operations to be
  performed." Of negotiation by `alg` values, as Discovery does: "This does
  not work for polymorphic algorithms. For instance, with EdDSA, it is not
  known which of the curves Ed25519 and/or Ed448 are supported."
  - §2.2 registers the JOSE algorithm `Ed25519`, "EdDSA using the Ed25519
    parameter set in Section 5.1 of [RFC8032]", JOSE Implementation
    Requirements "Optional".
  - §4.1.2: "IANA has updated the status to "Deprecated" for the following
    registration": `EdDSA`.
  - §4.4 defines Deprecated: "There is a preferred mechanism to achieve
    functionality similar to that referenced by the identifier; this
    replacement functionality SHOULD be utilized in new deployments in
    preference to the deprecated identifier, unless there exist documented
    operational or regulatory requirements that prevent migration away from
    the deprecated identifier." Prohibited, by contrast, means "MUST NOT be
    used".
  - §5: the key representation is unchanged, "except that the "alg" value
    would be Ed25519 rather than EdDSA, if included."
  - §2.1: ES256 in JOSE is already fully specified ("The corresponding JOSE
    registrations in [RFC7518] are fully specified"); only COSE's ES256 is
    deprecated, for ESP256.

So `EdDSA` is deprecated, not prohibited. RFC 9864 says new deployments
SHOULD publish `Ed25519` unless documented operational requirements prevent
it. ES256 is unaffected.

Sources: <https://www.rfc-editor.org/rfc/rfc7518>,
<https://www.rfc-editor.org/rfc/rfc8037>,
<https://www.rfc-editor.org/rfc/rfc9864>.

### RFC 8725 and its successor

- §3.1: "Libraries MUST enable the caller to specify a supported set of
  algorithms and MUST NOT use any other algorithms when performing
  cryptographic operations. [...] Moreover, each key MUST be used with
  exactly one algorithm, and this MUST be checked when the cryptographic
  operation is performed." pulsar records this as REQ-JWTBCP-1 for Client
  keys; it applies to pulsar's own keys too once they are of several types.
- §3.2: "applications MUST only allow the use of cryptographically current
  algorithms that meet the security requirements of the application. [...]
  Applications MUST therefore be designed to enable cryptographic agility."
- Its successor, draft-ietf-oauth-rfc8725bis-10, is in the RFC Editor's
  queue and will obsolete it. It keeps one algorithm per key and adds: "New
  deployments SHOULD prefer fully-specified algorithm identifiers (for
  example, "Ed25519" rather than "EdDSA")", "unless backward compatibility
  requires use of the older polymorphic identifiers."

Sources: <https://www.rfc-editor.org/rfc/rfc8725>,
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
  RS256 regardless, and in AGENTS.md's order the specifications win. The
  key size is pulsar's own choice: RSA-3072 would meet 11.2.3 within RS256.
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

## Who chooses the algorithm, and what providers offer

| Provider           | ES256     | EdDSA                | `Ed25519` | ML-DSA              | Who chooses                                                                                                                                                                          | Default | `at_hash` with EdDSA                                                                                                                   | Source                                                                                                                                                                   |
| ------------------ | --------- | -------------------- | --------- | ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------- | -------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| node-oidc-provider | Yes       | Yes                  | Yes       | Opt-in              | ID tokens: the Client, by `id_token_signed_response_alg`. Access tokens: the Resource Server, by `jwt.sign.alg` in what `getResourceServerInfo` returns.                             | RS256   | SHA-512 (`getHashArgs`: `case 'Ed25519': case 'EdDSA': // alias for Ed25519, Ed448 is not supported`); 64 bytes of SHAKE256 for ML-DSA | `lib/helpers/defaults.js` (`enabledJWA.idTokenSigningAlgValues: ['RS256', 'PS256', 'ES256', 'Ed25519', 'EdDSA']`), `lib/models/id_token.js`, `lib/models/formats/jwt.js` |
| Keycloak           | Yes       | Yes                  | No        | No (on `main` only) | The Client (`id.token.signed.response.alg`, `access.token.signed.response.alg`), then the realm's default, then RS256.                                                               | RS256   | SHA-512 for Ed25519, SHAKE256 for Ed448 (`JavaAlgorithm.getJavaAlgorithmForHash`)                                                      | `core/.../crypto/Algorithm.java`, `server-spi-private/.../OIDCConfigAttributes.java`, `services/.../jose/jws/DefaultTokenManager.java`                                   |
| Ory Hydra          | Yes       | Yes                  | No        | No                  | One choice per key set: the first private key of `hydra.openid.id-token` for ID tokens, of `hydra.jwt.access-token` for access tokens. No `id_token_signed_response_alg` on Clients. | RS256   | SHA-256: `ComputeHash` reads the size from `alg[2:]`, which for `EdDSA` does not parse. Read from code, not run.                       | `cmd/cmd_create_jwks.go`, `jwk/helper.go`, `client/client.go`, `fosite/handler/openid/helper.go`                                                                         |
| Spring AS          | Yes       | No                   | No        | No                  | ID tokens: the registered Client, by `TokenSettings.idTokenSignatureAlgorithm`. Access tokens: fixed RS256 in `JwtGenerator`. Discovery hard-codes `RS256`.                          | RS256   | Not applicable; no `at_hash` found in the module                                                                                       | `oauth2-jose/.../jws/SignatureAlgorithm.java`, `token/JwtGenerator.java`, `OidcProviderConfigurationEndpointFilter.java`                                                 |
| Authelia           | Yes       | Accepted as an alias | Yes       | Yes                 | The Client (`id_token_signed_response_alg`), among the keys the operator configures; one RS256 key is required.                                                                      | RS256   | Not read                                                                                                                               | `internal/oidc/const.go`, `internal/oidc/util.go`, `docs/.../provider.md`                                                                                                |
| authentik          | Yes       | Yes                  | No        | Yes                 | The type of the signing key chosen for the provider, one provider per application; HS256 without a key.                                                                              | —       | SHA-512 for Ed25519 keys; 64 bytes of SHAKE256 for ML-DSA                                                                              | `authentik/providers/oauth2/models.py`                                                                                                                                   |
| Zitadel            | Yes       | Yes                  | No        | No                  | The instance: one active web key; "There can be only one active key on an instance."                                                                                                 | RS256   | SHA-512 (zitadel/oidc `GetHashAlgorithm`, `case jose.EdDSA`)                                                                           | `internal/crypto/web_key.go`, `internal/command/web_key.go`, `cmd/defaults.yaml`, <https://zitadel.com/docs/guides/integrate/login/oidc/webkeys>                         |
| Auth0              | No        | No                   | No        | No                  | ID tokens: the Application; RS256, HS256 or PS256. Access tokens: the API, "HS256 and RS256", fixed when the API is created.                                                         | —       | —                                                                                                                                      | <https://auth0.com/docs/get-started/applications/signing-algorithms>, <https://auth0.com/docs/get-started/apis/api-settings>                                             |
| Okta               | No        | No                   | No        | No                  | None: the ID and access token `alg` "is always RS256".                                                                                                                               | RS256   | —                                                                                                                                      | <https://developer.okta.com/docs/api/openapi/okta-oauth/guides/overview>                                                                                                 |
| Microsoft Entra ID | Not found | Not found            | No        | Not found           | None found. Live discovery lists `["RS256"]`; its JWK Set holds RSA keys only.                                                                                                       | RS256   | —                                                                                                                                      | <https://learn.microsoft.com/en-us/entra/identity-platform/id-token-claims-reference>, <https://login.microsoftonline.com/common/v2.0/.well-known/openid-configuration>  |
| Google             | No        | No                   | No        | No                  | None. Live discovery lists `["RS256"]`.                                                                                                                                              | RS256   | —                                                                                                                                      | <https://accounts.google.com/.well-known/openid-configuration>                                                                                                           |

Keycloak, node-oidc-provider and Zitadel publish keys of several algorithms
in one JWK Set at once; Hydra publishes its ID token and access token sets
together. Every provider with a default defaults to RS256. Of the seven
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

## Libraries

### go-jose v4.1.9

- `shared.go` defines `EdDSA`, `ES256`, `RS256`, PS256 and the rest, and
  ML-DSA-44/65/87; it defines no `Ed25519` signature algorithm.
  `newEd25519Signer` and the Ed25519 verifier (`asymmetric.go`) refuse any
  algorithm but `EdDSA`. So go-jose can neither sign nor verify a JWS whose
  `alg` is `Ed25519`.
- Issue go-jose/go-jose#330, "Support the fully specified Ed25519 JWS
  algorithm (RFC 9864)", opened 2026-11-06, is open, and so is pull request
  go-jose/go-jose#336, which would add it (both read 2026-12-23).
- ML-DSA-44, ML-DSA-65 and ML-DSA-87 sign and verify, with `AKP` JWKs and
  their thumbprints, when built with Go 1.27 or later.
- v4.1.7 (2026-10-30) fixed five security advisories, and earlier v4.1
  releases others; the pinned v4.1.9 has every fix, and no later advisory was
  published by 2026-12-23.
- `makeJWSRecipient` signs with a concrete `ed25519.PrivateKey`,
  `*rsa.PrivateKey`, `*ecdsa.PrivateKey` or an `OpaqueSigner`; any other
  `crypto.Signer` gets `ErrUnsupportedKeyType`. The `cryptosigner` package
  wraps a `crypto.Signer` as an `OpaqueSigner`, converting an ECDSA DER
  signature to RFC 7518's R‖S and passing Ed25519 the whole message. An AWS
  KMS signer, as ADR 0003 anticipates, would go through it.
- `JSONWebKey.Thumbprint` handles RSA, EC, Ed25519 and ML-DSA keys, so
  pulsar's kid (an RFC 7638 thumbprint) works for every key type.

### go-oidc v3.21.0 and v3.22.0

- `Provider` reads `id_token_signing_alg_values_supported` and keeps only
  the values in `supportedAlgorithms` (`oidc.go`): RS256/384/512,
  ES256/384/512, PS256/384/512 and `EdDSA`. `Provider.Verifier` then
  accepts those, when `Config.SupportedSigningAlgs` is empty (`verify.go`,
  `newVerifier`). With neither set, it accepts RS256 only.
- `RemoteKeySet` skips a JWK whose `alg` is not one of those (`jwks.go`,
  `jwkJSON.UnmarshalJSON`), so a key published with `alg: Ed25519` is
  ignored.
- `IDToken.VerifyAccessToken` hashes `at_hash` with SHA-256 for RS256, ES256
  and PS256, and SHA-512 for `EdDSA`; any other `alg` is an error.
- v3.22.0 (2026-12-03) adds ML-DSA to the accepted algorithms when built
  with Go 1.27 or later. `VerifyAccessToken` still refuses it, since, the
  source says, "neither OpenID Connect Core 1.0 nor RFC 9964 defines an
  at_hash computation for ML-DSA". It adds no `Ed25519`.

So, with discovery listing `["RS256", "ES256", "EdDSA"]`, go-oidc verifies
ES256 and EdDSA ID tokens with no change to the web app or the CLI. An
`Ed25519` ID token fails: the algorithm is dropped from discovery, the key
from the JWK Set, and go-jose cannot verify it. No go-oidc issue for
`Ed25519` was found.

### Go's standard library

Go 1.27 added `crypto/mldsa` (FIPS 204), and `x509.MarshalPKCS8PrivateKey`
encodes its keys, so ADR 0003's sealing of PKCS #8 would hold an ML-DSA key
unchanged.

### golang.org/x/oauth2 v0.38.0

The examples import only the root package, which exchanges codes and
refreshes tokens and verifies no JWT. The `jws` subpackage is not imported.

### What the examples would need

| Example                  | ES256 or EdDSA ID tokens                                                                                                                                                         | ES256 or EdDSA access tokens                                                                                    |
| ------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| Web app, CLI             | No code change: go-oidc takes the algorithms from discovery. Setting `SupportedSigningAlgs` to the Client's registered algorithm would follow Core §3.1.3.7 step 6 more closely. | Not verified by these examples.                                                                                 |
| API                      | Not applicable.                                                                                                                                                                  | `jwt.ParseSigned(raw, []jose.SignatureAlgorithm{jose.RS256})` and its README row change to the API's algorithm. |
| `examples_test.go`       | `keyID` parses with RS256 only.                                                                                                                                                  | The same.                                                                                                       |
| `examples/registry.json` | A Client registered for ES256 or EdDSA, so that the examples prove the path over the wire.                                                                                       | A Resource Server whose tokens use it, if the algorithm is chosen per Resource Server.                          |

## Key management

- **One key per algorithm.** Each key is used with exactly one algorithm
  (RFC 8725 §3.1), so the JWK Set holds one current RSA key, one P-256 key
  and, for EdDSA, one Ed25519 key, each with its `kid` and `alg`. Core §10.1
  already requires the `kid` in every header, which pulsar sends. Thumbprints
  of keys of different types differ, so kids stay unique.
- **Generation.** `crypto/ecdsa` P-256 and `crypto/ed25519` keys encode as
  PKCS #8 like RSA keys, so the sealing in ADR 0003 (AES-256-GCM under a key
  derived from `PULSAR_SECRET`, with the kid as additional data) is
  unchanged. `open` would check the decrypted key's type and curve against
  the row's algorithm, as it checks RSA size today.
- **Schema.** `signing_keys` needs an `alg` column. `reload` retires a key
  by its successor, today the next row; with several algorithms the successor
  is the next row of the same algorithm, and it must know the algorithm
  before decrypting, since retired keys are not decrypted. A new migration,
  00015, adds the column and sets it to `RS256` for existing rows, and
  `ListSigningKeys` orders by algorithm, then activation.
- **First start and new algorithms.** `ensureKey` generates the first key
  of each algorithm under the advisory lock. A key of an algorithm added to
  a database that already serves tokens needs `ActivationDelay` before it
  signs, as a rotated key does, so that every replica's JWK Set and every
  Client's cached copy has it first; only an empty database may sign at once.
- **Rotation.** `pulsar keys rotate` either rotates every algorithm at once,
  with one activation time, or takes the algorithm as an argument. `Rotated`
  reports one kid today.
- **Verification.** `verify` takes the key by `kid`, then requires the
  header's `alg` to be that key's algorithm (RFC 8725 §3.1). Hints signed by
  retired keys keep working per algorithm.
- **AWS KMS.** `ECC_NIST_P256` signs with `ECDSA_SHA_256`, which is ES256,
  and `ECC_NIST_EDWARDS25519` with `ED25519_SHA_512`, which "requires
  MessageType:RAW". `Sign` takes "Messages can be 0-4096 bytes", so an
  Ed25519 KMS key can sign a JWT whose signing input is at most 4096 bytes;
  RSA and ECDSA sign a digest and have no such limit. ECDSA signatures come
  back "DER-encoded", which go-jose's `cryptosigner` converts. RSA keys
  share 1,000 requests per second, and ECC keys, Ed25519 included, a separate
  1,000. KMS also has `ML_DSA_44`, `ML_DSA_65` and `ML_DSA_87` keys, which
  sign with `ML_DSA_SHAKE_256` and share another 1,000.

Sources:
<https://docs.aws.amazon.com/kms/latest/developerguide/symm-asymm-choose-key-spec.html>,
<https://docs.aws.amazon.com/kms/latest/APIReference/API_Sign.html>,
<https://docs.aws.amazon.com/kms/latest/developerguide/requests-per-second.html>.

## The conformance suite at release-v5.3.4 and v5.3.6

At `release-v5.3.6` the Basic plan, the discovery condition and
`JWAUtil` are unchanged from `release-v5.3.4`, the suite still pins
`nimbus-jose-jwt` 10.9, and `AbstractVerifyJwsSignature` changed only in how
it matches certificate thumbprints. `WarnOnUnusableJwksKeys` was not read
again.

- **No plan pulsar runs exercises another algorithm.** The Basic plan's two
  ID token algorithm modules, `oidcc-idtoken-signature` ("requests an ID token
  without specifying an algorithm (which should default to RS256)") and
  `oidcc-idtoken-unsigned`, carry `@VariantNotApplicable(parameter =
ClientRegistration.class, values = { "static_client" })`
  (`openid/OIDCCBasicTestPlan.java`), and pulsar runs with `static_client`.
  Form Post Basic reuses those modules; Config OP and RP-Initiated Logout
  have none. The Dynamic OP plan, which pulsar does not run, tests RS256 and
  `none` only. The suite's conditions that add an ID token algorithm to a
  registration request cover RS256, PS256 and `none`
  (`condition/client/AddIdTokenSigningAlg*ToDynamicRegistrationRequest.java`).
- **Discovery.** `OIDCCCheckDiscEndpointIdTokenSigningAlgValuesSupported`
  requires `RS256` ("RS256 support is required, but the server does not list
  it") and does not penalize other values. The RFC 8414 schema the Config OP
  plan validates against has no `enum` for the field.
- **Verification.** `AbstractVerifyJwsSignature` selects the key by `kid`,
  then by `kty`, and verifies OKP Ed25519 keys with Nimbus's
  `Ed25519Verifier`, which accepts `EdDSA` and `Ed25519`.
  `JWAUtil.getDigestAlgorithmForSigAlg` hashes `at_hash` with SHA-512 for
  `EdDSA` and `Ed25519`. The suite pins `nimbus-jose-jwt` 10.9 (`pom.xml`),
  which defines `JWSAlgorithm.Ed25519`.
- **JWK Set.** `CheckForKeyIdInServerJWKs` and
  `CheckDistinctKeyIdValueInServerJWKs` fail a key without a `kid` or two
  keys sharing one; `WarnOnUnusableJwksKeys` warns on an unknown `alg`, and
  `ES256`, `EdDSA` and `Ed25519` are known.

So publishing an ES256 and an EdDSA key beside the RSA key, while the
conformance Clients stay on RS256, should change no result. That is read from
code; no run was made.

## Size

### What changes

| Area                                                           | Change                                                                                                                                                                                                                                                                                                         |
| -------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/signing`                                             | Keys of several types; per-algorithm active key, successor and retention; generation and `open` per type; JWK Set with one key per algorithm; `SignJWT` takes the algorithm; `verify` checks the header's `alg` against the key's.                                                                             |
| `internal/postgres/migrations`, `internal/signing/queries.sql` | 00015 adds `alg`; listing and the existence check per algorithm.                                                                                                                                                                                                                                               |
| `cmd/pulsar`                                                   | `keys rotate` rotates each algorithm, and logs each kid.                                                                                                                                                                                                                                                       |
| `internal/registry`                                            | `id_token_signed_response_alg` on Clients, checked against the supported list; RS256 when absent. Optionally an algorithm on Resource Servers.                                                                                                                                                                 |
| `internal/oidc/token.go`                                       | The ID token's algorithm from the Client; `at_hash` by algorithm (SHA-512 for EdDSA); the access token's algorithm.                                                                                                                                                                                            |
| `internal/oidc/authorize.go`, `logout.go`, `userinfo.go`       | Hints and access tokens parse with every supported algorithm, not RS256 alone.                                                                                                                                                                                                                                 |
| `internal/oidc/discovery.go`                                   | `id_token_signing_alg_values_supported` lists every supported algorithm.                                                                                                                                                                                                                                       |
| `docs/requirements/`                                           | New clauses: RFC 7518 §3.4 and its EC JWK members (§6.2.1); RFC 8037 §3.1 and the OKP members (§2); Registration §2 `id_token_signed_response_alg`; the Token Hash guide's §2. Notes that name RS256 change in REQ-DISC-9, REQ-CORE-7, REQ-AT-9, REQ-LOGOUT-2, REQ-JWTBCP-1, and the RFC 7518 file's preamble. |
| `docs/adr/`                                                    | ADR 0003 decides "an RSA-2048 key for RS256"; it needs amending, or a new ADR that supersedes that part.                                                                                                                                                                                                       |
| `examples/`                                                    | The API's allow-list and README; `keyID` in the tests; a Client, and perhaps a Resource Server, on ES256 or EdDSA in `registry.json`.                                                                                                                                                                          |
| `README.md`, `conformance/README.md`                           | README's sentences on "the signing key", one key, and conformance/README's "pulsar's ID tokens are RS256".                                                                                                                                                                                                     |

### Tickets

1. **Signing keys of several algorithms.** `internal/signing`, the
   migration, `keys rotate`, the JWK Set, verification of every algorithm;
   tokens still RS256. The ADR change. Closest to #23, key rotation (PR #45,
   +679/−124, 13 files), and #81 (PR #82, +423/−70, 12 files).
2. **ID token algorithm per Client.** Registry field, token signing,
   `at_hash`, discovery, requirements, and the examples' Client and test.
3. **Access token algorithm** (optional), per Resource Server, and the API
   example's allow-list.

For scale, #69's three sub-issues closed with PRs of +840, +2,099 and
+1,313 lines, and #70's with +1,375, +1,962 and +1,662. The tickets above
look closer to #72 (Form Post, +840) each than to #73 (RP-Initiated Logout,
+2,099); in total, roughly one of those specs' larger sub-issues, or a third
to a half of either spec. That is an estimate from the areas listed, not a
measurement.

## Recommendations

- Keep RS256 the default for every Client and every token, and keep it in
  discovery (Core §15.1, Discovery §3, Registration §2, RFC 9068 §2.1). The
  conformance plans need nothing else.
- Add ES256 first (recommended 2026-11-10 without a condition, and not
  followed, see the decision below; since 2026-12-23, only once a consumer
  needs a second algorithm). It is fully
  specified in JOSE (RFC 9864 §2.1), "Recommended+" in RFC 7518, signed by
  all seven open-source providers, verified by go-oidc from discovery, and
  backed by AWS KMS without a message-size limit. It is not a step toward
  post-quantum signatures: NIST retires it on the same dates as RS256.
- Let each Client choose its ID token algorithm with
  `id_token_signed_response_alg`, RS256 when absent, as Registration §2 and
  Core §3.1.3.7 describe and node-oidc-provider, Keycloak and Spring do.
- For access tokens, either stay with RS256 or let each Resource Server
  choose, as node-oidc-provider does; RFC 9068 offers no negotiation, and the
  registry already lists Resource Servers. Access tokens for UserInfo stay
  RS256, since pulsar verifies those itself.
- Publish one key per supported algorithm at all times, each with `kid` and
  `alg`, and rotate them together. RFC 9068 §5's point, that a Resource
  Server accepts any published key, argues for publishing only algorithms
  pulsar offers.
- If EdDSA is added, publish `EdDSA`, not `Ed25519`, and record the
  departure from RFC 9864 §4.4's SHOULD beside its requirement. go-jose
  v4.1.9 can neither sign nor verify `Ed25519` (go-jose/go-jose#330, open),
  and go-oidc, through v3.22.0, drops it from discovery and skips keys that
  name it, so neither pulsar nor its examples could use it; that is the
  "documented operational" requirement §4.4 allows. Keycloak, Hydra, Zitadel
  and authentik publish `EdDSA` too. Hash `at_hash` with SHA-512, as the
  Token Hash guide, the conformance suite, go-oidc, Keycloak, Zitadel and
  node-oidc-provider do. Revisit when go-jose supports `Ed25519`.
- Do not add ML-DSA until a consumer needs it. The libraries pulsar uses
  are ready, but no specification asks for it, RS256 must stay beside it,
  each token grows by about 3,000 characters or more, and go-oidc cannot
  check its `at_hash`. NIST's dates, 2030 and 2035, leave time. The design
  above, one key per algorithm chosen by the Client, would carry it.
- Amend ADR 0003, or write one that supersedes its "RSA-2048 key for RS256"
  decision, before the code of any of these.

## Decision

The maintainer decided on 2026-11-10 to add neither algorithm for now,
departing from the recommendation above to add ES256:

- ES256: OpenID Connect Core §15.1 and RFC 9068 §2.1 require only RS256,
  and no consumer needs another; the work, a third to a half of a
  specification, changes key storage and rotation for no current user.
- EdDSA: the same, and it could only be published under the name RFC 9864
  deprecates, since go-jose can neither sign nor verify `Ed25519`.

AGENTS.md's "Deliberately not doing" records it.

The evidence of 2026-12-23 supports that decision. Its facts still hold,
including that go-jose can neither sign nor verify `Ed25519`, and NIST IR
8547 removes the one argument that might have favored ES256 or EdDSA on
time. ML-DSA was not before the maintainer then; the recommendation above
applies the decision's own test, that a consumer needs it.

## Rechecked 2026-12-23

- Post-quantum signatures: not covered -> RFC 9964, NIST IR 8547 final,
  and support in Go, go-jose, go-oidc, AWS KMS and providers, each cited
  above.
- Providers: development heads -> latest releases; Authelia and authentik
  added. "Only node-oidc-provider signs with `Ed25519`" was wrong: [Authelia
  does
  too](https://github.com/authelia/authelia/blob/v4.39.28/internal/oidc/const.go).
- go-oidc's latest release: v3.21.0 ->
  [v3.22.0](https://github.com/coreos/go-oidc/releases/tag/v3.22.0), which
  adds ML-DSA. The examples moved to it in #121.
- go-jose's `Ed25519`: an open issue -> an issue and [a pull
  request](https://github.com/go-jose/go-jose/pull/336), both open. The pin
  in `go.mod`: v4.1.8 -> v4.1.9.
- RFC 8725: current -> current, with its
  [successor](https://datatracker.ietf.org/doc/draft-ietf-oauth-rfc8725bis/)
  in the RFC Editor's queue.
- The recommendation on ES256: add it -> add it once a consumer needs it,
  as the maintainer decided.
- Auth0: a quotation no longer on its page was removed.

Confirmed unchanged: the quoted clauses of OpenID Connect Core, Discovery
and Registration, RFC 9068 and RFC 9864, the Token Hash guide (still draft
00), Okta's "is always RS256", and `["RS256"]` in Entra's and Google's live
discovery. The size estimates are those of 2026-11-10.
