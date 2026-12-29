# Requirements

What the specifications in scope require of pulsar, one file for each
specification, but for RFC 8414, whose clauses are in OpenID Connect
Discovery's. An entry quotes its clause under an ID, says how pulsar meets
it where that is not plain, and is cited by the tests that prove it. The gate
fails on an ID that no test cites, and on a citation of an ID that is not
here.

## Which clauses are listed

A statement of a specification gets an ID when:

- it holds a BCP 14 keyword of requirement or recommendation (MUST, SHALL,
  REQUIRED, SHOULD, RECOMMENDED, or the negative of one), and binds a role
  pulsar plays, as an authorization server, an OP, or UserInfo's resource
  server, for something pulsar offers; or
- it holds MAY, OPTIONAL or no keyword, and what pulsar does rests on it, as
  on the meaning of an error code; or
- it binds another party, such as the Client, and pulsar enforces it.

One that pulsar does not meet is listed too, with "Departure" and the reason.
Its tests show what pulsar does instead.

A statement that another entry already covers is not listed again. Nor is one
about TLS between pulsar and its Clients, which the deployment provides, or
one about something pulsar does not offer.

## How far they were read

These were read from start to end against the rule above, and each file ends
with "Not listed", the statements left out and why: RFC 6749, RFC 7009, RFC
7636, RFC 9068, RFC 9207, RFC 9700, RP-Initiated Logout 1.0 and OpenID Connect
Core Error Code unmet_authentication_requirements 1.0.

The others were read for the features they define, not statement by
statement, so a clause that the rule selects may be missing from their files.
A clause found missing is added, with a test that proves it.
