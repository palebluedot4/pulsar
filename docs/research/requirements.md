# Selecting and checking requirements

How a project built to a standard records which normative statements it
implements and tests: which statements count, how one deliberately not covered
is recorded, and how a missed one is found. Asked because pulsar says that
each normative statement it implements has an ID in `docs/requirements/`,
quoting its clause, and that a test cites the ID, but nothing says how
statements were selected, and `repocheck` cannot see one that was left out.
#123 decided the first and corrected the record, which is noted where it
applies, and #125 changes `repocheck`. Surveyed 2026-12-23 from the
specifications and from official source code: Duvet `v0.4.2`, s2n-quic
`v1.93.0`, the OpenID conformance suite `release-v5.3.6` (`20a8e959`),
web-platform-tests (`c829875e`) and the Rust Reference (`e88e8314`). pulsar
was read at `452d652`. Anything not confirmed is marked **UNVERIFIED**. How
tests should be written is outside this document.

## What pulsar does now

"Now" is `452d652`. Since #123 there are 318 entries from the same 22
specifications, a [README](../requirements/README.md) says which clauses get
one, and the seven files whose specifications were read from start to end
finish with "Not listed".

`docs/requirements/` holds 265 entries in 21 files, one per specification;
three entries, REQ-ASMETA-1 to 3, quote a 22nd, RFC 8414. By the strongest
BCP 14 keyword quoted, 158 are at the level of MUST (REQUIRED and SHALL
included), 31 at SHOULD, 16 at MAY, and 60 quote no keyword. Nine notes begin
"Departure:". Some files say in their introduction what they leave out:
JSONP and TLS in `rfc7009.md`, WebFinger in
`openid-connect-discovery-1.0.md`. Most do not.

`repocheck` (`internal/cmd/repocheck/main.go`) collects every string of the
form `REQ-…` anywhere under `docs/requirements/` as defined, and every one
in a test's comments as cited, and compares the two sets. So:

- It cannot report a statement that has no ID.
- A mention counts as a definition. 83 of the 265 IDs are also mentioned
  by another entry or note. In a scratch copy, deleting the entry that
  defines REQ-AT-5 left `repocheck` passing, because other entries still
  name it.
- It does not notice one ID defined twice. None is today.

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
per-clause record. node-oidc-provider's README lists the specifications it
implements, "not exhaustive", and its certifications. A record kept under
another name could have been missed.

**Safety-critical practice** is traceability in both directions, scaled to
the software's class. NASA's NPR 7150.2D §3.12 requires links between
software requirements and their verification for every class it lists, but
from design to code for classes A to C only. The first link is the one that
fits here, and pulsar has it. ISO/IEC/IEEE 29148 is sold, and was not read.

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
<https://www.rfc-editor.org/rfc/rfc6410>,
<https://github.com/panva/node-oidc-provider/blob/v9.16.3/README.md>,
<https://nodis3.gsfc.nasa.gov/displayDir.cfm?Internal_ID=N_PR_7150_002D_&page_name=Chapter3>.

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
pulsar meets 21. The other two are RFC 9068 §4's SHOULD on RFC 8414 metadata,
met only for an issuer without a path, and RFC 9207 §2's `https` issuer, from
which the loopback exception departs, recorded for Discovery (REQ-DISC-1) but
not there. Several restate another entry: RFC 9068 §2.2.3's rule that every
scope have meaning for the audience is REQ-RESOURCE-7's, and §5's distinct
`aud` is enforced by the registry and tested. So in the sample the gap is in
the record, not in the behavior. #123 has since read the five from start to
end and closed it: a clause that applies has an ID, or its file says under
"Not listed" why it has none.

One reader classified the sentences, and the split into sentences is
mechanical, so another count would differ by a few.

### Outside the sample

The same search over all 21 specifications gives 1,221 sentences, of which
1,004 have no keyword quoted by any entry. Most bind clients or concern flows
pulsar does not offer. A skim of those that name the server, not a review,
found three that pulsar did not meet and no file in `docs/requirements/`
recorded against their source. #123 has since settled each, as said at its
end:

- **RFC 9700 §2.6:** "authorization servers MUST NOT allow redirection URIs
  that use the http scheme except for native clients that use loopback
  interface redirection". The registry accepted any `http` redirect URI with a
  host: a scratch test registered `http://rp.example/cb` for a public Client.
  The web app in `examples/`, a confidential Client redirected to
  `http://localhost:8082/callback`, is outside the exception too, so enforcing
  the clause needed a recorded departure for loopback hosts. RP-Initiated
  Logout §2 and §3.1 likewise allow `http` post-logout URIs only for
  confidential Clients, and the registry accepted them for any. Fixed: pulsar
  refuses to start on either kind of URI if it is `http` on a host that is not
  loopback, and allowing a loopback host to every Client is recorded as a
  departure (REQ-BCP-18, REQ-LOGOUT-14).
- **RFC 10017 §6.3.2.3:** "Authorization servers SHOULD link the lifetime of
  the refresh token to the user's authenticated session with the authorization
  server." pulsar departs from this. REQ-BCP-13 recorded the departure against
  the OAuth 2.1 draft alone, and gave as a reason that the draft is "still a
  draft"; RFC 10017 is a Best Current Practice. Recorded: REQ-BROWSER-2 has
  the departure against RFC 10017, with other reasons.
- **RFC 8252 §8.4:** a private-use URI scheme without a period "SHOULD be
  rejected". The registry accepted `myapp:/cb`. Fixed: pulsar refuses to start
  on one (REQ-NATIVE-2).

This is the case for a completeness check: the first is a MUST NOT of the
specification `AGENTS.md` calls the security baseline.

Sources: the specifications linked from
[docs/requirements/](../requirements/),
<https://www.rfc-editor.org/rfc/rfc9700#section-2.6>,
<https://www.rfc-editor.org/rfc/rfc10017#section-6.3.2.3>,
<https://www.rfc-editor.org/rfc/rfc8252#section-8.4>,
<https://www.rfc-editor.org/rfc/rfc8414#section-3>.

## What this means for pulsar

These were recommendations for the maintainer, not decisions. #123 took up the
first four, the second and third for seven specifications, and #125 takes up
the fifth.

1. **Write the selection rule down**, in `AGENTS.md`'s "Requirements and
   tests" or a README in `docs/requirements/`. It matches what most files
   already do:
   - A MUST or SHOULD, in any of its forms, that binds a role pulsar plays,
     for something pulsar offers, gets an ID. One not met or not followed
     gets it too, with a note that starts "Departure".
   - A MAY, or a sentence without a keyword, gets one when pulsar's behavior
     rests on it.
   - A statement that binds another role gets one only when pulsar enforces
     it, and the entry says so, as REQ-PKCE-6 to 8 do.
2. **Record what is left out.** End each file with "Not listed": the section,
   the opening words and one reason, which is that the feature is not
   offered, that the deployment meets it, or that another ID states it. This
   is Duvet's `exception` in the form `rfc7009.md` already uses. Statements
   that bind only other roles need no line; the rule covers them.
3. **Find omissions by one reading per specification**, not in the gate. List
   the keyword sentences, classify each, and give the list to the review of
   any change that adds a specification or an endpoint. The five sampled need
   23 lines or IDs. The other 16 hold 1,103 sentences; start with RFC 9700
   (97) and RFC 6749 (190), then OpenID Connect Core (362).
4. **Until then, narrow the claim.** The README's "Each normative statement
   it implements is quoted under an ID", and the same sentence in
   `docs/behavior.md`, are not literally true: the sample found 21 that
   pulsar meets and no entry quotes. "265 clauses of 22 specifications are
   quoted under IDs, and a test cites each" would be; the README counts 21,
   without RFC 8414.
5. **Change one rule in `repocheck`:** count an ID as defined only by a line
   that starts `- REQ-X-1 (`, report an ID defined twice, and report an ID
   mentioned under `docs/requirements/` that no such line defines. All 265
   entries already have that form, so no document changes. It closes the gap
   shown with REQ-AT-5.

Not recommended for the gate:

- **Extracting keywords**, as Duvet does. It would report 1,004 sentences on
  the first run, and each needs a person to say which role it binds. Duvet
  itself does not read OpenID's HTML.
- **Checking quotations.** It needs 1.8 MB of specifications in the
  repository, or the network in the gate, to guard against an error found 0
  times in 265. Run it by hand when entries are added.

What would change this: a misquotation found in review makes the quotation
check worth its cost; another unmet MUST found after the reading in 3
makes a stored, classified list, which a tool can compare, worth keeping; a
specification that changes under pulsar, such as OAuth 2.1 becoming an RFC,
needs its file read again whatever the tooling.
