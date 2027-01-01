---
checked: 2026-12-23
decides:
  - docs/adr/0003-signing-keys-generated-and-stored-encrypted.md
  - internal/signing/signing.go
---

# Signing keys: how OpenID Providers source, store and rotate them

Surveyed 2026-11-05, rechecked 2026-12-23, from source code and official
documentation at each project's latest release on the second date: Keycloak
26.8.4, Ory Hydra v26.2.0, Dex v2.46.1, Zitadel v4.23.2, Authelia v4.39.28,
node `oidc-provider` v9.16.3 and `luikyv/go-oidc` v0.25.0. It asks where
providers keep the private key, what generates it and what rotates it;
[ADR 0003](../adr/0003-signing-keys-generated-and-stored-encrypted.md) is the
decision. Which algorithms to sign with, post-quantum ones included, is in
[signing algorithms](signing-algorithms.md). Anything not confirmed is marked
**UNVERIFIED**.

The answer: pulsar generates its keys, seals them with AES-256-GCM in its own database
and rotates them by a command, as most providers do. Keys loaded from files were
rejected, since pulsar would then have to distribute and rotate those files across
replicas. The reasons are under [Conclusion](#conclusion).

## What providers do

| Product            | Where the private key lives                                                                                                                                 | Generated automatically                   | Rotation                                                                                                                                                    | External signer                               |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------- |
| Keycloak           | Database, PEM in the key provider's config; no application-level encryption found. A `java-keystore` provider can load the key from a keystore file instead | Yes, on realm creation                    | Manual: a higher-priority provider; the old one becomes passive. Guide suggests new keys every 3–6 months, deleting old ones 1–2 months later               | None in core docs (UNVERIFIED for extensions) |
| Ory Hydra          | Database, AES-256-GCM with `secrets.system`                                                                                                                 | Yes, on first use (`jwk/helper.go`)       | Manual (`hydra create jwks`); newest key signs; old keys stay until deleted                                                                                 | PKCS#11 HSM                                   |
| Dex                | Storage backend, plaintext JSON                                                                                                                             | Yes, at start                             | Automatic, every 6h by default (`signer.config.keysRotationPeriod`); old public keys kept for ID token validity (24h); replicas coordinate in a transaction | Vault/OpenBao transit                         |
| Zitadel            | Event store, encrypted with an application AES key in CFB mode, which does not authenticate the ciphertext                                                  | Yes                                       | Manual through the API, one active key per instance; deactivated public keys stay until deleted                                                             | None documented                               |
| Authelia           | PEM in the configuration; at least one RS256 key                                                                                                            | No                                        | Manual: edit the list                                                                                                                                       | None                                          |
| node oidc-provider | Whatever the host application passes as `jwks`                                                                                                              | Development keystore only, with a warning | Manual, two steps: append and reload, then move to the front and reload                                                                                     | `features.externalSigningSupport`             |
| luikyv/go-oidc     | A `JWKSFunc` from the host application                                                                                                                      | No                                        | Up to the host                                                                                                                                              | `provider.WithSigner`, a function that signs  |

Sources: Keycloak `AbstractGeneratedRsaKeyProviderFactory.java` and the
Server Administration Guide, "Managing realm keys"; Hydra
`.schema/config.schema.json`, `jwk/helper.go`,
<https://www.ory.com/docs/hydra/jwks>; Dex `storage/sql/crud.go`,
`server/signer/rotation.go`, `cmd/dex/serve.go`,
<https://dexidp.io/docs/configuration/tokens/>; Zitadel
`internal/command/command.go`,
[`internal/crypto/aes.go`](https://github.com/zitadel/zitadel/blob/v4.23.2/internal/crypto/aes.go)
(`EncryptAES`), `cmd/defaults.yaml`,
<https://zitadel.com/docs/guides/integrate/login/oidc/webkeys>;
Authelia's OpenID Connect provider configuration,
`identity_providers.oidc.jwks`; oidc-provider
`lib/helpers/initialize_keystore.js`, `docs/README.md`;
[luikyv/go-oidc](https://github.com/luikyv/go-oidc/tree/v0.25.0)
`provider.WithSigner` and `JWKSFunc`.

Managed services: Auth0 rotation is customer-initiated, with the next key
published first
(<https://auth0.com/docs/get-started/tenant-settings/signing-keys>); Okta
rotates automatically four times a year
(<https://developer.okta.com/docs/concepts/key-rotation/>); Cognito
publishes no schedule (UNVERIFIED).

## Guidance

- OpenID Connect Core 1.0 §10.1.1: rotate by adding keys to the JWKS and
  signing with the new `kid`; the JWKS "SHOULD retain recently decommissioned
  signing keys for a reasonable period". §15.1 makes RS256 mandatory.
- RFC 8725 and RFC 9700 say nothing about storage or rotation beyond key
  entropy (RFC 8725 §3.5) and metadata easing rotation (RFC 9700 §2.6).
  RFC 8725's successor, draft-ietf-oauth-rfc8725bis-10, is in the RFC
  Editor's queue.
- NIST SP 800-57 Part 1 Rev. 5, Table 1: a private signature key's
  cryptoperiod is 1–3 years. Rev. 5 is still final; a draft of Rev. 6 was
  published in December 2025
  (<https://csrc.nist.gov/pubs/sp/800/57/pt1/r6/ipd>).
- OWASP Key Management Cheat Sheet: "Keys should never be stored in
  plaintext format."; it gives private signing keys 1 to 3 years, and
  prefers a vault or HSM and automated rotation.
  <https://cheatsheetseries.owasp.org/cheatsheets/Key_Management_Cheat_Sheet.html>
- AWS KMS RSA keys support `RSASSA_PKCS1_V1_5_SHA_256`, which is RS256
  (<https://docs.aws.amazon.com/kms/latest/developerguide/asymmetric-key-specs.html>);
  RSA signing shares a default quota of 1,000 requests per second per
  account and Region
  (<https://docs.aws.amazon.com/kms/latest/developerguide/requests-per-second.html>).

## Conclusion

Keycloak, Hydra, Dex and Zitadel generate their keys by default and keep
them in their own storage; Hydra and Zitadel encrypt them with an
application secret, in line with OWASP's advice; Hydra's AES-256-GCM, which
pulsar uses too, also detects a changed row, and Zitadel's CFB does not.
Authelia, and Keycloak optionally, load keys from files; the embedded
libraries take keys from their host. Libraries that support a KMS do so
through a signing hook that the host implements.

pulsar's design, keys generated on first start, sealed with AES-256-GCM and
rotated by a command (ADR 0003), stays within this practice. Dex's
six-hour automatic rotation is the exception, not the norm.

Loading keys from files was rejected: pulsar would then need a way to
distribute and rotate those files across replicas (ADR 0003).

## What would change this

- A deployment that must keep private keys in a KMS or an HSM. pulsar signs
  through `crypto.Signer`, so its callers would not change (ADR 0003).
- A deployment held to OWASP ASVS level 2, which asks for a longer key; see
  [signing-algorithms.md](signing-algorithms.md).
