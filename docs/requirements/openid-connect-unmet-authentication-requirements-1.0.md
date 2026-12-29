# OpenID Connect Core Error Code unmet_authentication_requirements 1.0

Clauses of [OpenID Connect Core Error Code unmet_authentication_requirements 1.0](https://openid.net/specs/openid-connect-unmet-authentication-requirements-1_0.html)
that pulsar, as an OP, must meet. All its normative text is in §1.

- REQ-UNMET-1 (§1, `unmet_authentication_requirements`): "The Authorization
  Server is unable to meet the requirements of the Relying Party for the
  authentication of the End-User. This error code SHALL be used if the
  Relying Party wants the OP to conform to a certain Authentication Context
  Class Reference value using an essential claim acr claim as specified in
  Section 5.5.1.1. of OpenID Connect Core [OpenID.Core] and the OP is unable
  to meet this requirement and MAY be used in other cases, if appropriate."

  pulsar uses it in that one case (REQ-CORE-72), and in no other.

## Not listed

- §2 registers the error code with IANA, which binds no OP.
