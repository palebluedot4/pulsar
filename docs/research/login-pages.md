# The End-User's pages: accessibility, forms, consent and errors

Surveyed 2026-12-23. It asks whether the pages pulsar shows an End-User
(login, consent, logout confirmation, signed in, signed out, errors) are what
current standards and practice ask for. The templates were written with the
endpoints they serve, and no survey supported their markup or wording until
now. #123 decided what changes. Headers, CSP, cookies and cross-site request
forgery are in [browser-security.md](browser-security.md), and are not
repeated here.

The code was read at commit `452d652`; what #123 changed since is noted where
it applies. The guidance is WCAG 2.2 (W3C Recommendation of 12 December 2024)
with its Understanding and Techniques pages, NIST SP 800-63B-4, OpenID Connect
Core 1.0, RFC 6749, RFC 8252, RFC 9700, RFC 10017, RFC 7591 and OWASP ASVS
5.0.0 (tag `v5.0.0_release`). Six providers were read in source: Keycloak
26.8.4, Ory's reference login and consent app v26.2.0, Zitadel v4.23.2, Dex
v2.46.1, Authelia v4.39.28 and authentik version/2026.11.1. Anything not
confirmed is marked **UNVERIFIED**.

WCAG and ASVS are not among the authorities `AGENTS.md` lists. They are used
as the most precise checklists there are, not as requirements pulsar has
accepted.

## What pulsar has today

Six templates: four in `internal/login/` (`login.go`, `consent.go` and two
in `logout.go`) and two in `internal/oidc/` (`authorize.go`, for errors, and
`formpost.go`). They are plain HTML in English, with native controls, no
stylesheet, and no script but the one that submits the `form_post` page.

| Page          | What it shows                                                                                                                               |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| Login         | Two labeled fields and a button; a failure in a `<p role="alert">` above them, with the username kept                                       |
| Signed in     | "Signed in as …", with no heading                                                                                                           |
| Consent       | The username; the Client's `client_id`; each scope's value and description; the Resource Server's identifier and its scopes; Allow and Deny |
| Logout        | The username and the `client_id`, when known; Sign out and Stay signed in; then a page with the outcome                                     |
| Invalid       | "Invalid request" and one fixed sentence, with status 400                                                                                   |
| Other failure | Not a page: a line of plain text from `http.Error`, with status 400, 403 or 500, or an empty 503 before startup finishes                    |

#123 has since moved a failed login's message into the page's title and the
password field's description, added how long offline access lasts and whether
an answer is remembered to the consent page, and what the End-User can do to
"Invalid request".

## Accessibility

### The WCAG 2.2 criteria that apply

Criteria about media, motion, dragging, hover and links have nothing to
apply to. The rest of levels A and AA that matter here, read against the
HTML from [WCAG 2.2](https://www.w3.org/TR/WCAG22/):

| Criterion                                      | Level | Result                                                                                                |
| ---------------------------------------------- | ----- | ----------------------------------------------------------------------------------------------------- |
| 1.3.1 Info and Relationships, 4.1.2 Name, Role | A     | Met: native controls, each inside its `<label>`; real lists and headings                              |
| 1.3.5 Identify Input Purpose                   | AA    | Met: `autocomplete="username"` and `"current-password"`                                               |
| 1.4.3 Contrast, 1.4.11 Non-text Contrast       | AA    | Met by setting no color ([G148](https://www.w3.org/WAI/WCAG22/Techniques/general/G148))               |
| 2.4.7 Focus Visible                            | AA    | Met: the browser's own focus indicator, not removed                                                   |
| 2.5.8 Target Size (Minimum)                    | AA    | Met: excepted, as "determined by the user agent and is not modified by the author"                    |
| 1.4.10 Reflow                                  | AA    | Nothing in the HTML has a fixed width; a long unbroken identifier at 320 CSS pixels is **UNVERIFIED** |
| 2.2.1 Timing Adjustable                        | A     | Arguable; see below                                                                                   |
| 2.4.2 Page Titled, 3.1.1 Language of Page      | A     | Met by every template; not by the plain-text failures, which have neither                             |
| 3.3.1 Error Identification, 3.3.2 Labels       | A     | Met: the message is text and names the two fields                                                     |
| 3.3.3 Error Suggestion                         | AA    | Met: saying which field is wrong would "jeopardize the security", which the criterion excepts         |
| 3.3.7 Redundant Entry                          | A     | Met: the username is filled in again; re-entering the password is for security, which is excepted     |
| 3.3.8 Accessible Authentication (Minimum)      | AA    | Met: password managers and pasting work, which its Note 2 names as mechanisms that satisfy it         |
| 4.1.3 Status Messages                          | AA    | Does not apply: each message arrives with a new page, and the criterion is about changes without one  |

axe-core 4.14.1 was run on 2026-12-23 over the seven pages these templates
render (login with and without an error, signed in, consent, logout, signed
out, invalid request), in jsdom 31.3.0. It reported no violation. It left
`color-contrast`, `landmark-one-main` and `page-has-heading-one` undecided
on every page. Chrome would not start in the sandbox, so nothing here was
measured in a browser or heard in a screen reader.

### The error after a failed login was probably not announced

Changed in #123, by both remedies below but `aria-invalid`.

`role="alert"` looks like the accessible choice, but it did nothing here.
W3C's [alert pattern](https://www.w3.org/WAI/ARIA/apg/patterns/alert/) says
that "screen readers do not inform users of alerts that are present on the
page before page load completes", and
[ARIA19](https://www.w3.org/WAI/WCAG22/Techniques/aria/ARIA19) needs an empty
container that a script fills later. pulsar sends the message in the page. The
title was "Sign in" both before and after a failure, so an End-User who could
not see the page might hear the same thing twice.

This broke no criterion, and axe-core did not report it. Two remedies need no
script:

- **Say it in the title.** The GOV.UK Design System adds "'Error: ' to the
  beginning of the page `<title>` so screen readers read it out as soon as
  possible"
  ([Error summary](https://design-system.service.gov.uk/components/error-summary/)).
- **Tie it to the field and focus the field.** `aria-describedby` with
  `aria-invalid` is
  [ARIA21](https://www.w3.org/WAI/WCAG22/Techniques/aria/ARIA21), and
  Keycloak sets `aria-invalid`. With `autofocus` on the password field after
  a failure, as in Dex, focus lands where the End-User must type. That a
  screen reader then reads the description is inferred, not tested.

### Time limits

A Login Session ends after 30 minutes idle, and with `prompt=login` a login
counts for its request for ten minutes (`interactionLifetime`). An End-User
who reads the consent page for longer must sign in again and sees the page
again; nothing they entered is lost but the password. WCAG 2.2.1 covers
limits set "to address security concerns", and
[its explanation](https://www.w3.org/WAI/WCAG22/Understanding/timing-adjustable)
says certain security limits "can be considered essential, and may be
exempt", with one-time codes as its example. Whether a session limit is
exempt is a judgment, so a claim to meet this criterion could be disputed. A
warning before expiry would need a script.

## Password managers and forms

- **`autocomplete`, `name` and `type`.** The two values are the ones
  [Chromium](https://www.chromium.org/developers/design-documents/form-styles-that-chromium-understands/)
  asks for, in one form that navigates when submitted. Leaving out the
  username's `type` changes nothing, since `text` is the default.
- **Pasting.** NIST says verifiers "SHALL allow the use of password managers
  and autofill functionality" and "SHOULD permit claimants to use the
  'paste' function"
  ([SP 800-63B-4 §3.1.1.2](https://pages.nist.gov/800-63-4/sp800-63b.html)).
  ASVS
  [6.2.7](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x15-V6-Authentication.md)
  (L1) asks the same. pulsar blocks neither.
- **Showing the password.** NIST says the verifier "SHOULD offer an option
  to display the password"; ASVS 6.2.6 says applications "may". HTML has no
  such control, so it needs a script. pulsar could allow one by hash, as
  `form_post` does (`login.NewScriptPage`), but the login page would no
  longer be free of script. Keycloak and Authelia have the button; Dex and
  Ory's app do not.
- **Capital letters on a phone.** Usernames are compared exactly
  (`internal/registry/registry.go`), so "Alice" is not "alice" and the failure
  counts toward the delay of [ADR
  0005](../adr/0005-logins-throttled-per-end-user-by-delay.md). HTML leaves
  the default to the browser
  ([autocapitalize](https://html.spec.whatwg.org/multipage/interaction.html#autocapitalization)).
  Chromium turns capitals off for `autocomplete="username"`
  ([source](https://github.com/chromium/chromium/blob/5d2335bb7ace8956f85f559f9271e3fcc22b6081/third_party/blink/renderer/core/html/forms/html_form_control_element.cc)).
  WebKit on iOS starts sentences with a capital unless the form's `action`
  attribute contains "login"
  ([source](https://github.com/WebKit/WebKit/blob/c6cb3010c4691b3f16d0dffda1f2865fd2659e64/Source/WebKit/UIProcess/ios/WKContentViewInteraction.mm)),
  and pulsar's form has no `action`. So a username typed on an iPhone should
  start with a capital; this was read in the source, not tried on a device.
  [Authelia](https://github.com/authelia/authelia/blob/v4.39.28/web/src/views/LoginPortal/FirstFactor/FirstFactorForm.tsx)
  and
  [Zitadel](https://github.com/zitadel/zitadel/blob/v4.23.2/apps/login/src/components/username-form.tsx)
  set `autocapitalize="none"`; Zitadel also turns off spelling and correction.
  pulsar has set it, and turned off the spelling check, since #123.

## The consent page

### What the specifications ask

- **OpenID Connect Core
  [§3.1.2.4](https://openid.net/specs/openid-connect-core-1_0.html#Consent)**
  requires a decision before anything is released. It may come from asking
  the End-User in a way "that makes it clear what is being consented to".
- **RFC 6749
  [§10.2](https://www.rfc-editor.org/rfc/rfc6749.html#section-10.2)**: the
  server "SHOULD enforce explicit resource owner authentication and provide
  the resource owner with information about the client and the requested
  authorization scope and lifetime". Where it cannot authenticate the
  Client, it "can engage the resource owner to assist in identifying the
  client and its origin", given as an example.
- **RFC 8252 [§8.6](https://www.rfc-editor.org/rfc/rfc8252.html#section-8.6)
  and RFC 10017
  [§6.3.3.2](https://www.rfc-editor.org/rfc/rfc10017.html#section-6.3.3.2)**
  say when to ask again, not what to show. pulsar asks every time for a
  public Client. RFC 10017 lets an exact `https` redirect URI count as proof
  of identity, and warns that asking every time leads to "consent fatigue"
  (§6.3.4.2.3); pulsar is stricter by choice (REQ-OAUTH-28).
- **RFC 9700** has no rule for the page's content. Its
  [§4.11.2](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.11.2) is
  about a Client that sends End-Users to pulsar only to have them redirected
  to a phishing site. It names Dynamic Client Registration as the way in,
  which pulsar does not have.
- **RFC 7591 [§2](https://www.rfc-editor.org/rfc/rfc7591.html#section-2)**:
  the server "MAY display the raw 'client_id' value to the end-user" when a
  Client has no `client_name`.
- **ASVS
  [10.7.2](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x19-V10-OAuth-and-OIDC.md)**
  (L2) asks for the scopes, the resource server, the application's identity
  and "the lifetime of these authorizations". 10.7.3 (L2) asks that an
  End-User can "review, modify, and revoke consents".

### What providers show

| Provider                                                                                                                             | The Client                                             | What it asks for                                                  | Also                                                         |
| ------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------ | ----------------------------------------------------------------- | ------------------------------------------------------------ |
| [Keycloak](https://github.com/keycloak/keycloak/blob/26.8.4/themes/src/main/resources/theme/keycloak.v2/login/login-oauth-grant.ftl) | Name, or `client_id` if it has none; logo              | A text per scope                                                  | Links to its terms and privacy policy                        |
| [Ory's app](https://github.com/ory/hydra-login-consent-node/blob/v26.2.0/views/consent.pug)                                          | Name, or `client_id` if it has none; logo              | Scope values without a description, each with a checkbox          | The End-User; "Do not ask me again"; links as in Keycloak    |
| [Authelia](https://github.com/authelia/authelia/tree/v4.39.28/web/src/views/ConsentPortal/OpenIDConnect)                             | Description, with the `client_id` under it             | Scopes with descriptions, claims, audience and resources          | The End-User, with a way to switch; an option to remember it |
| [Dex](https://github.com/dexidp/dex/blob/v2.46.1/web/templates/approval.html)                                                        | Name                                                   | Descriptions of four scopes; any other is left out without a word | Nothing                                                      |
| [authentik](https://github.com/goauthentik/authentik/blob/version/2026.11.1/web/src/flow/stages/consent/ConsentStage.ts)             | "You're about to sign into" and the application's name | Permission names, new ones apart from old; `openid` is hidden     | The End-User; one button, Continue, and none to refuse       |
| [Zitadel](https://github.com/zitadel/zitadel/blob/v4.23.2/apps/login/src/components/consent.tsx)                                     | Name, in a disclaimer                                  | Scope descriptions                                                | For the device flow only; none was found for the code flow   |

pulsar already shows more than most: the End-User, every scope with its
value and its description, the Resource Server apart, and a refusal as
prominent as the permission. In the files read, no provider's page shows
where the response goes, or how long the access asked for lasts.

### What was missing

- **Lifetime.** This was the one SHOULD of the specifications above that the
  page did not meet, and `docs/requirements/rfc6749.md` did not list the
  clause. The text for `offline_access` said the Client can "keep acting for
  you when you are not signed in", but not that it ends after 30 days
  (`familyLifetime`). The page also did not say that a confidential Client's
  Consent is remembered. Since #123 it says both, and the clause is
  REQ-OAUTH-67, which records as a departure that the page does not give an
  access token's ten minutes.
- **Taking a Consent back.** Nothing lets an End-User see or withdraw one.
  #123 recorded this as a departure (REQ-CORE-70).

### What a Client could use to mislead

The registry is the operator's file, so a Client cannot choose the name it
is shown under, and a redirect URI must match a registered one. What remains
is a program on the End-User's device that sends a public Client's
`client_id` with its loopback or private-scheme redirect URI. Showing the
redirect URI would not expose it, because both programs would show the same
one; asking every time is the defense, and pulsar does that.

It is different where Clients register themselves. The Model Context
Protocol, for Client ID Metadata Documents, says servers "MUST clearly
display the redirect URI hostname during authorization"
([2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization/security-considerations#localhost-redirect-uri-risks)).
`AGENTS.md` leaves those out; adding them would bring this duty.

## Error pages and messages

- **Telling the End-User is right.** With a bad `client_id` or redirect URI,
  the server "SHOULD inform the resource owner of the error and MUST NOT
  automatically redirect"
  ([RFC 6749 §4.1.2.1](https://www.rfc-editor.org/rfc/rfc6749.html#section-4.1.2.1)).
- **Naming the fault reveals nothing secret.** A `client_id` "is not a
  secret; it is exposed to the resource owner" (§2.2), so saying one is not
  registered is harmless. Keycloak ("Client not found.") and Dex ("Invalid
  client_id provided.") say the same. pulsar never repeats the request in
  the message, so nobody can put words on its page.
- **Login failures are generic**, as ASVS 6.3.8 (L3) and OWASP's
  [Authentication cheat sheet](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e6/cheatsheets/Authentication_Cheat_Sheet.md)
  ask, with the same text and status whether or not the username exists. A
  throttled login says how long to wait. Keycloak instead repeats "Invalid
  username or password." to someone locked out, which hides the throttle but
  leaves them guessing. A username nobody has is throttled the same way, so
  pulsar's message gives nothing away.
- **Internal failures reveal nothing**: a status text, with the cause in the
  log (ASVS
  [16.5.1](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x25-V16-Security-Logging-and-Error-Handling.md),
  L2). Ory's sample prints a stack trace when it has one, which is not a
  model to follow.

Two things fell short, of which the second remains. The "Invalid request" page
spoke to the Client's developer ("The authorization request names a client_id
that is not registered.") and never told the End-User what to do; since #123
it does that first. And the plain-text failures are what an End-User sees when
the database is down. A form refused as cross-origin says "cross-origin
request detected from Sec-Fetch-Site header", the default text of Go's
`http.CrossOriginProtection`.

## Languages

- **`ui_locales`.** Core requires support, and says the minimum "is simply
  to have their use not result in errors"
  ([§15.1](https://openid.net/specs/openid-connect-core-1_0.html#ServerMTI)).
  pulsar meets that (REQ-CORE-22), and issue #11 put localization out of
  scope.
- **Tagged claims.** A claim may be sent as `family_name#ja-Kana-JP`, and an
  OP "SHOULD try to match requested Claim locales with Claims it has"
  ([§5.2](https://openid.net/specs/openid-connect-core-1_0.html#ClaimsLanguagesAndScripts)).
  The registry has no member with a tag, so pulsar has none to match. A
  request for `name#en` is ignored like any claim it cannot release, and
  `name` is still sent under its scope.
- **Other providers.** Keycloak has 41 message files for its login pages,
  Authelia 59 locales and Zitadel 15; authentik follows `ui_locales`. Dex
  and Ory's app are in English only, and no use of `ui_locales` was found in
  either.

English only is sound here. Translations would need a catalog, a rule for
choosing a language and someone able to review each one, and would show
nothing about the protocol. The pages declare `lang="en"`, so a browser can
offer to translate them. One limit: a Resource Server's scope descriptions
come from the registry and are marked as English whatever they are written
in.

## An automated check in the gate

Nothing pulsar pins today could run one. axe-core needs a DOM, and its
contrast and layout rules a browser; `html-validate` 11.30.0 needs only
Node, but also the rendered pages.

Tried on these pages, both found nothing that matters: axe-core no
violation, and `html-validate` only the implicit `type` and the case of the
doctype. Neither reported the alert that is not announced, the unchanged
title or the missing heading. axe-core's
[README](https://github.com/dequelabs/axe-core/blob/v4.14.1/README.md)
claims "on average 57% of WCAG issues", and W3C says tools "can not
determine accessibility, they can only assist in doing so"
([WAI](https://www.w3.org/WAI/test-evaluate/tools/selecting/)).

Of the providers, only Keycloak was found to run axe, going by file names
and package manifests: in tests of its
[admin console](https://github.com/keycloak/keycloak/blob/26.8.4/js/apps/admin-ui/test/realm-settings/accessibility.spec.ts).
None was found for its login pages.

## What this means for pulsar

These were recommendations for the maintainer, not decisions. No MUST read for
this survey is broken. The pages are sound because they are small: native
controls, no styles and no script meet most criteria by leaving the browser
alone.

**Change; each is a line or two of a template.** #123 made all four:

1. **Turn off capitals in the username field**: `autocapitalize="none"` and
   `spellcheck="false"`, in `internal/login/login.go`. It prevents failed
   logins that also count toward the delay.
2. **Make a failed login heard**: begin the title with "Error: ", point
   `aria-describedby` at the message, and put `autofocus` on the password
   field when there is an error. Drop `role="alert"`, which does nothing at
   page load.
3. **Say how long access lasts** (RFC 6749 §10.2, SHOULD): "for up to 30
   days" in the description of `offline_access`, from the constant that sets
   it, and on a confidential Client's page that the answer is remembered.
   Give the clause a requirement ID.
4. **Tell the End-User what to do** on the "Invalid request" page: go back
   to the application and try again, and if it happens again, tell the
   people who run it. Keep the sentence for the developer below it.

**Optional:**

- Answer the login, consent and logout failures that now use `http.Error`
  with the same error page, and give `CrossOriginProtection` a deny handler
  that does so. It gives them a title and a language, and costs a shared
  function.
- Give the "Signed in as" page a heading, like the others.
- Say "application" rather than "client" to the End-User, as Ory's app and
  authentik do. "Client" is the glossary's word, not theirs.
- Accept `client_name` in the registry and show it above the `client_id`, as
  Authelia does. Until a Client's `client_id` is unreadable, RFC 7591 allows
  what pulsar does.

**Leave out, on purpose:**

- **An accessibility tool in the gate.** Seven small pages that rarely
  change do not repay a browser. Assert the attributes above in the tests
  that already read the pages, and repeat the table by hand when a template
  changes.
- **A button that shows the password.** It is a NIST SHOULD for federal
  services and an ASVS "may", WCAG is met without it, and it would put a
  script on the page that takes the password.
- **The redirect URI on the consent page**, logos and policy links. They
  help where Clients register themselves.
- **Checkboxes per scope, and translations.** No specification in scope asks
  for either.
- **A page to review and withdraw Consents** (ASVS 10.7.3). It is a feature of
  an account console. `docs/behavior.md` should say that a Consent cannot be
  withdrawn, and does since #123.
- **A claim of WCAG conformance.** Nothing was checked with a screen reader,
  and 2.2.1 is arguable.

**What would change this:** a stylesheet, which takes over contrast, focus
and target size, or a script on the login page, would justify axe-core in a
browser. Client ID Metadata Documents or Dynamic Client Registration would
call for showing the redirect URI's host. Real End-Users would justify
translations, a Consent page and a test with a screen reader.
