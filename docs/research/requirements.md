---
checked: 2026-12-23
decides:
  - docs/requirements/README.md
  - internal/cmd/repocheck/main.go
---

# Selecting and checking requirements

How a project built to a standard records which normative statements it
implements and tests: which statements count, how one deliberately not covered
is recorded, and how a missed one is found.

The answer: [docs/requirements/README.md](../requirements/README.md) says which
clauses get an ID, and has each file say under "Not listed" what it leaves out
and why; omissions are found by reading a specification from start to end, not
in the gate; and `repocheck` counts an ID as defined only by the line that
defines it. #123 decided the first two, and #125 changed `repocheck`.

Surveyed 2026-12-23 from the specifications and from official source code:
Duvet `v0.4.2`, s2n-quic `v1.93.0`, the OpenID conformance suite
`release-v5.3.6` (`20a8e959`), web-platform-tests (`c829875e`) and the Rust
Reference (`e88e8314`). pulsar was read at `452d652`, which had 265 entries;
since #123 there are 318 entries from the same 22 specifications. How tests
should be written is outside this document.

## What `repocheck` missed

It collected every string of the form `REQ-…` anywhere under
`docs/requirements/` as defined, so a mention counted as a definition: 83 of the
265 IDs were also mentioned by another entry or note. In a scratch copy,
deleting the entry that defined REQ-AT-5 left it passing, because other entries
still named it. Since #125 a deleted definition fails, as does an ID defined
twice. It still cannot report a statement that has no ID.

## Which words are normative

- RFC 2119 defines MUST, REQUIRED and SHALL as "an absolute requirement of
  the specification". SHOULD means "there may exist valid reasons in
  particular circumstances to ignore a particular item, but the full
  implications must be understood and carefully weighed before choosing a
  different course". MAY marks an item that is "truly optional".
- RFC 8174 limits those meanings to words "in all capitals", and adds that
  "normative text does not require the use of these key words": "a lot of
  normative text does not use them and is still normative".

Two things follow. A SHOULD not followed needs a recorded reason, so it
belongs in the record as much as a MUST does. And a search for keywords
finds most requirements but not all: RFC 7009 §2.1's "The invalidation takes
place immediately", which pulsar rightly lists as REQ-REVOKE-8, has none.

Sources: <https://www.rfc-editor.org/rfc/rfc2119>,
<https://www.rfc-editor.org/rfc/rfc8174#section-2>.

## How others do it

| Project                                | Unit recorded                            | Statement not covered                               | What finds an omission                                                                                  |
| -------------------------------------- | ---------------------------------------- | --------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| Duvet, used by s2n-quic                | Quotation of the clause, in a comment    | `exception` with a reason, or `todo` with its issue | Keywords extracted from the specification; a requirement no comment quotes                              |
| Rust Reference                         | A named rule in the specification itself | None; listed as uncovered                           | A generated table: 2,627 of 3,040 rules without a linked test on 2026-12-23                             |
| OpenID conformance suite               | Section, or list item, passed to a check | None found                                          | Review; a unit test checks that each reference names a known specification                              |
| web-platform-tests                     | Link to a section (CSS tests)            | Issues labeled `type:missing-coverage`              | People, reading the specification against the tests                                                     |
| IETF implementation reports (RFC 5657) | Feature, "just sufficient" detail        | Stated in the report                                | Not a checklist, on purpose                                                                             |
| W3C Recommendation Track               | "each feature"                           | Features may be marked "at risk"                    | The Team asks "is each feature of the current specification implemented, and how is this demonstrated?" |

**Duvet** is the closest match to pulsar's practice, and the only one of
these that finds omissions mechanically in a specification it does not
control. It scans a specification for the RFC 2119 keywords and reports which
extracted sentences are quoted by a comment. Its annotation types are
`implementation`, `test`, `implication` (correct by construction), `exception`
("explicitly choosing not to implement it", with an optional reason), `todo`,
and `spec`, for text that "does not use the key words" but "is still
considered as providing a requirement". An `exception` counts as covered. It
reads "IETF and Markdown" specifications, so not the HTML of OpenID's four.
Its `snapshot` report fails CI when coverage changes without the committed
file changing.

s2n-quic keeps exceptions in files by specification and section, each a
quotation and a reason. One, for a statement that binds another role, reads
"s2n-quic cannot enforce the packet delivery behavior of links." Its script
runs Duvet with `--require-tests false`, so even there a requirement without
a test fails nothing.

**The OpenID conformance suite** tags each check with its clause, such as
`OIDCC-3.1.3.3`. Its contributing guide says that calls "should include the
identifiers for all the relevant clauses of all the relevant
specifications", and maps keywords to results: a failure for "mandatory spec
clauses", a warning for "recommended" ones. It also stores the text of the
specifications in `library/specs/`, hashed by a unit test, and tells
contributors and agents to "Read the clause there before citing it." I found
no list of clauses it does not test, so a pass is evidence for the clauses
checked, not for the rest.

**RFC 5657** argues against completeness for its own sake: a report "need
not list every "MAY", "SHOULD", and "MUST" in a complete matrix", and
reports like the one for RTP "are more useful than an exhaustive checklist
of every normative statement in the specification". Its readers want
evidence of interoperability, though; pulsar's claim is about statements, so
the claim sets a stricter test than the RFC does. (RFC 6410 has since
dropped the Draft Standard stage these reports served.) The W3C's 2005 note
on test metadata prefers precision: "Identifying the exact string containing
the requirement to be tested is ideal."

**An Implementation Conformance Statement** is the W3C QA Framework's name
for the record itself: "an inventory of what has been implemented", with
options and limitations. It is filled in from a form the specification's
authors supply. None of the five specifications sampled below supplies one,
so an implementer has to make the list.

**Other OpenID Providers.** The file listings of Keycloak `26.8.4`, Ory Hydra
`v26.2.0`, Authelia `v4.39.28`, Zitadel `v4.23.2`, Dex `v2.46.1`, authentik
`version/2026.11.1` and node-oidc-provider `v9.16.3` show no file named as a
per-clause record. A record kept under another name could have been missed.

Sources:
<https://github.com/awslabs/duvet/blob/v0.4.2/guide/src/annotations.md>,
<https://github.com/awslabs/duvet/blob/v0.4.2/guide/src/specifications.md>,
<https://github.com/awslabs/duvet/blob/v0.4.2/guide/src/reports.md>,
<https://github.com/awslabs/duvet/blob/v0.4.2/duvet/src/report/ci.rs>,
<https://github.com/aws/s2n-quic/blob/v1.93.0/scripts/compliance>,
<https://github.com/aws/s2n-quic/blob/v1.93.0/specs/exceptions/rfc8899/2.toml>,
<https://doc.rust-lang.org/nightly/reference/test-summary.html>,
<https://github.com/rust-lang/reference/blob/e88e8314/dev-guide/src/rules/test-annotations.md>,
<https://gitlab.com/openid/conformance-suite/-/wikis/Developers/Contributing>,
<https://gitlab.com/openid/conformance-suite/-/blob/release-v5.3.6/AGENTS.md>,
<https://gitlab.com/openid/conformance-suite/-/blob/release-v5.3.6/library/README.md>,
<https://github.com/web-platform-tests/wpt/blob/c829875e/docs/writing-tests/css-metadata.md>,
<https://github.com/web-platform-tests/wpt/blob/c829875e/docs/writing-tests/making-a-testing-plan.md>,
<https://www.rfc-editor.org/rfc/rfc5657>,
<https://www.w3.org/policies/process/>,
<https://www.w3.org/TR/test-metadata/>,
<https://www.w3.org/TR/qaframe-spec/>,
<https://www.rfc-editor.org/rfc/rfc6410>.

## Measured on pulsar

### Accuracy

A script compared the quotation in each of the 265 entries, split at its
elisions, with the text published on 2026-12-23, ignoring line breaks, page
breaks and the expanded citations in OpenID's HTML. Every quotation is in its
specification, in the section the entry names, with its parts in order.
**No misquotation was found.** The script does not judge whether an elision
changes the meaning.

### Completeness

Every sentence of five specifications that holds MUST, SHALL, SHOULD,
REQUIRED or RECOMMENDED, in capitals, was listed, leaving out the paragraph
that defines the keywords, and read for the role it binds. pulsar is the
authorization server or OP, and for RFC 9068 also the resource server at
UserInfo.

| Specification           | Sentences | Bind another role | Bind pulsar's, for something it does not offer | Apply to pulsar | Have an ID | Left out, with the reason recorded | Left out, unrecorded |
| ----------------------- | --------: | ----------------: | ---------------------------------------------: | --------------: | ---------: | ---------------------------------: | -------------------: |
| RFC 7636                |        23 |                10 |                                              1 |              12 |          4 |                                  0 |                    8 |
| RFC 7009                |        12 |                 3 |                                              0 |               9 |          8 |                                  1 |                    0 |
| RFC 9207                |        20 |                14 |                                              1 |               5 |          2 |                                  0 |                    3 |
| RFC 9068                |        41 |                 1 |                                              5 |              35 |         24 |                                  0 |                   11 |
| RP-Initiated Logout 1.0 |        22 |                 5 |                                              0 |              17 |         15 |                                  1 |                    1 |
| Total                   |       118 |                33 |                                              7 |              78 |         53 |                                  2 |                   23 |

Of the 23, 13 are at the level of MUST and 10 at SHOULD. Reading the code,
pulsar met 21, so in the sample the gap was in the record, not in the behavior.
#123 has since read the five from start to end and closed it: a clause that
applies has an ID, or its file says under "Not listed" why it has none.

One reader classified the sentences, and the split into sentences is
mechanical, so another count would differ by a few.

### Outside the sample

The same search over all 21 specifications gives 1,221 sentences, of which
1,004 had no keyword quoted by any entry. Most bind clients or concern flows
pulsar does not offer. A skim of those that name the server, not a review,
found three that pulsar did not meet and no file in `docs/requirements/`
recorded against their source. #123 settled each:

- **RFC 9700 §2.6:** "authorization servers MUST NOT allow redirection URIs
  that use the http scheme except for native clients that use loopback
  interface redirection". The registry accepted any `http` redirect URI with a
  host. Fixed: pulsar refuses to start on one whose host is not loopback, and
  allowing a loopback host to every Client is recorded as a departure
  (REQ-BCP-18, REQ-LOGOUT-14).
- **RFC 10017 §6.3.2.3:** "Authorization servers SHOULD link the lifetime of
  the refresh token to the user's authenticated session with the authorization
  server." Recorded: REQ-BROWSER-2 has the departure.
- **RFC 8252 §8.4:** a private-use URI scheme without a period "SHOULD be
  rejected". The registry accepted `myapp:/cb`. Fixed: pulsar refuses to start
  on one (REQ-NATIVE-2).

This is the case for reading each specification through: the first is a MUST NOT
of the specification `AGENTS.md` calls the security baseline.

Sources: the specifications linked from
[docs/requirements/](../requirements/),
<https://www.rfc-editor.org/rfc/rfc9700#section-2.6>,
<https://www.rfc-editor.org/rfc/rfc10017#section-6.3.2.3>,
<https://www.rfc-editor.org/rfc/rfc8252#section-8.4>,
<https://www.rfc-editor.org/rfc/rfc8414#section-3>.

## Rejected for the gate

- **Extracting keywords**, as Duvet does. It would have reported 1,004
  sentences on the first run, and each needs a person to say which role it
  binds. Duvet itself does not read OpenID's HTML.
- **Checking quotations.** It needs 1.8 MB of specifications in the
  repository, or the network in the gate, to guard against an error found 0
  times in 265. Run it by hand when entries are added.

What would change this: a misquotation found in review makes the quotation
check worth its cost; another unmet MUST found after such a reading makes a
stored, classified list, which a tool can compare, worth keeping; a
specification that changes under pulsar, such as OAuth 2.1 becoming an RFC,
needs its file read again whatever the tooling.
