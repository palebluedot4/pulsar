---
checked: 2026-12-23
decides:
  - internal/login/login.go
  - internal/login/consent.go
---

# The End-User's pages: accessibility, forms, consent and errors

Surveyed 2026-12-23. It asks whether the pages pulsar shows an End-User
(login, consent, logout confirmation, signed in, signed out, errors) are what
current standards and practice ask for. Headers, CSP, cookies and cross-site
request forgery are in [browser-security.md](browser-security.md).

The answer: they are sound because they are small. Native controls, no styles
and no script but the one that submits the `form_post` page meet most criteria
by leaving the browser alone. #123 made four changes:

- the username field turns off capitals and the spelling check;
- a failed login is said in the page's title and in the password field's
  description;
- the consent page says how long offline access lasts and whether the answer
  is remembered;
- the "Invalid request" page tells the End-User what to do.

The code was read at commit `452d652`. The guidance is WCAG 2.2 (W3C
Recommendation of 12 December 2024) with its Understanding and Techniques
pages, NIST SP 800-63B-4, OpenID Connect Core 1.0, RFC 6749, RFC 8252, RFC
9700, RFC 10017, RFC 7591 and OWASP ASVS 5.0.0 (tag `v5.0.0_release`). Six
providers were read in source: Keycloak 26.8.4, Ory's reference login and
consent app v26.2.0, Zitadel v4.23.2, Dex v2.46.1, Authelia v4.39.28 and
authentik version/2026.11.1. Anything not confirmed is marked **UNVERIFIED**.

WCAG and ASVS are not among the specifications in scope. They are used
as the most precise checklists there are, not as requirements pulsar has
accepted.

## Accessibility

Read against the HTML, the criteria of levels A and AA in
[WCAG 2.2](https://www.w3.org/TR/WCAG22/) that matter here are met, with these
exceptions and doubts:

- **1.4.10 Reflow (AA).** Nothing in the HTML has a fixed width; a long
  unbroken identifier at 320 CSS pixels is **UNVERIFIED**.
- **2.4.2 Page Titled, 3.1.1 Language of Page (A).** Met by every template;
  not by the plain-text failures of `http.Error`, which have neither.
- **2.2.1 Timing Adjustable (A).** Arguable. A Login Session ends after 30
  minutes idle, and with `prompt=login` a login counts for its request for ten
  minutes. [The criterion's
  explanation](https://www.w3.org/WAI/WCAG22/Understanding/timing-adjustable)
  says certain security limits "can be considered essential, and may be
  exempt"; whether a session limit is exempt is a judgment.

axe-core 4.14.1 was run on 2026-12-23 over the seven pages these templates
render, in jsdom 31.3.0. It reported no violation, and left `color-contrast`,
`landmark-one-main` and `page-has-heading-one` undecided on every page.
Nothing was measured in a browser or heard in a screen reader, so pulsar makes
no claim of WCAG conformance.

### A failed login

`role="alert"` looks like the accessible choice, but it did nothing here.
W3C's [alert pattern](https://www.w3.org/WAI/ARIA/apg/patterns/alert/) says
that "screen readers do not inform users of alerts that are present on the
page before page load completes", and
[ARIA19](https://www.w3.org/WAI/WCAG22/Techniques/aria/ARIA19) needs an empty
container that a script fills later. pulsar sends the message in the page. Two
remedies need no script, and pulsar uses both:

- **Say it in the title.** The GOV.UK Design System adds "'Error: ' to the
  beginning of the page `<title>` so screen readers read it out as soon as
  possible"
  ([Error summary](https://design-system.service.gov.uk/components/error-summary/)).
- **Tie it to the field and focus the field**, with `aria-describedby`
  ([ARIA21](https://www.w3.org/WAI/WCAG22/Techniques/aria/ARIA21)) and, as in
  Dex, `autofocus` on the password field after a failure. That a screen reader
  then reads the description is inferred, not tested.

## Password managers and forms

- **`autocomplete`.** `username` and `current-password` are the values
  [Chromium](https://www.chromium.org/developers/design-documents/form-styles-that-chromium-understands/)
  asks for, in one form that navigates when submitted.
- **Pasting.** NIST says verifiers "SHALL allow the use of password managers
  and autofill functionality" and "SHOULD permit claimants to use the
  'paste' function"
  ([SP 800-63B-4 §3.1.1.2](https://pages.nist.gov/800-63-4/sp800-63b.html)).
  ASVS
  [6.2.7](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x15-V6-Authentication.md)
  (L1) asks the same. pulsar blocks neither.
- **Capital letters on a phone.** Usernames are compared exactly, so "Alice" is
  not "alice" and the failure counts toward the delay of [ADR
  0005](../adr/0005-logins-throttled-per-end-user-by-delay.md). HTML leaves
  the default to the browser
  ([autocapitalize](https://html.spec.whatwg.org/multipage/interaction.html#autocapitalization)).
  Chromium turns capitals off for `autocomplete="username"`
  ([source](https://github.com/chromium/chromium/blob/5d2335bb7ace8956f85f559f9271e3fcc22b6081/third_party/blink/renderer/core/html/forms/html_form_control_element.cc)).
  WebKit on iOS starts sentences with a capital unless the form's `action`
  attribute contains "login"
  ([source](https://github.com/WebKit/WebKit/blob/c6cb3010c4691b3f16d0dffda1f2865fd2659e64/Source/WebKit/UIProcess/ios/WKContentViewInteraction.mm)),
  and pulsar's form has no `action`; this was read in the source, not tried on
  a device.
  [Authelia](https://github.com/authelia/authelia/blob/v4.39.28/web/src/views/LoginPortal/FirstFactor/FirstFactorForm.tsx)
  and
  [Zitadel](https://github.com/zitadel/zitadel/blob/v4.23.2/apps/login/src/components/username-form.tsx)
  set `autocapitalize="none"`; Zitadel also turns off spelling and correction.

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
  authorization scope and lifetime". The lifetime was the one SHOULD the page
  did not meet; REQ-OAUTH-67 records what it says now, and the departure.
- **RFC 8252 [§8.6](https://www.rfc-editor.org/rfc/rfc8252.html#section-8.6)
  and RFC 10017
  [§6.3.3.2](https://www.rfc-editor.org/rfc/rfc10017.html#section-6.3.3.2)**
  say when to ask again, not what to show. pulsar asks every time for a
  public Client. RFC 10017 lets an exact `https` redirect URI count as proof
  of identity, and warns that asking every time leads to "consent fatigue"
  (§6.3.4.2.3); pulsar is stricter by choice (REQ-OAUTH-28).
- **RFC 7591 [§2](https://www.rfc-editor.org/rfc/rfc7591.html#section-2)**:
  the server "MAY display the raw 'client_id' value to the end-user" when a
  Client has no `client_name`.
- **ASVS
  [10.7.2](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x19-V10-OAuth-and-OIDC.md)**
  (L2) asks for the scopes, the resource server, the application's identity
  and "the lifetime of these authorizations". 10.7.3 (L2) asks that an
  End-User can "review, modify, and revoke consents", which pulsar's cannot
  (REQ-CORE-70).

### What providers show

[Keycloak](https://github.com/keycloak/keycloak/blob/26.8.4/themes/src/main/resources/theme/keycloak.v2/login/login-oauth-grant.ftl),
[Ory's app](https://github.com/ory/hydra-login-consent-node/blob/v26.2.0/views/consent.pug),
[Authelia](https://github.com/authelia/authelia/tree/v4.39.28/web/src/views/ConsentPortal/OpenIDConnect),
[Dex](https://github.com/dexidp/dex/blob/v2.46.1/web/templates/approval.html)
and
[authentik](https://github.com/goauthentik/authentik/blob/version/2026.11.1/web/src/flow/stages/consent/ConsentStage.ts)
show the Client's name or description and some form of the scopes. pulsar
shows more than most: the End-User, every scope with its value and its
description, the Resource Server apart, and a refusal as prominent as the
permission. In the files read, no provider's page shows where the response
goes, or how long the access asked for lasts.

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
`docs/scope.md` leaves those out; adding them would bring this duty.

## Error pages and messages

- **Telling the End-User is right.** With a bad `client_id` or redirect URI,
  the server "SHOULD inform the resource owner of the error and MUST NOT
  automatically redirect"
  ([RFC 6749 §4.1.2.1](https://www.rfc-editor.org/rfc/rfc6749.html#section-4.1.2.1)).
- **Naming the fault reveals nothing secret.** A `client_id` "is not a
  secret; it is exposed to the resource owner" (§2.2). Keycloak ("Client not
  found.") and Dex ("Invalid client_id provided.") say the same. pulsar never
  repeats the request in the message, so nobody can put words on its page.
- **Login failures are generic**, as ASVS 6.3.8 (L3) and OWASP's
  [Authentication cheat sheet](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e6/cheatsheets/Authentication_Cheat_Sheet.md)
  ask, with the same text and status whether or not the username exists. A
  throttled login says how long to wait. A username nobody has is throttled
  the same way, so the message gives nothing away.
- **Internal failures reveal nothing**: a status text, with the cause in the
  log (ASVS
  [16.5.1](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x25-V16-Security-Logging-and-Error-Handling.md),
  L2). That line of plain text is what an End-User sees when the database is
  down, or when a form is refused as cross-origin.

## English only

Core requires support for `ui_locales`, and says the minimum "is simply
to have their use not result in errors"
([§15.1](https://openid.net/specs/openid-connect-core-1_0.html#ServerMTI)),
which pulsar meets (REQ-CORE-22); issue #11 put localization out of scope.
Translations would need a catalog, a rule for choosing a language and someone
able to review each one, and would show nothing about the protocol. The pages
declare `lang="en"`, so a browser can offer to translate them.

## Left out

- **An accessibility tool in the gate.** Seven small pages that rarely change
  do not repay a browser. axe-core and `html-validate` 11.30.0 were tried, and
  neither reported the alert that is not announced. axe-core's
  [README](https://github.com/dequelabs/axe-core/blob/v4.14.1/README.md)
  claims "on average 57% of WCAG issues", and W3C says tools "can not
  determine accessibility, they can only assist in doing so"
  ([WAI](https://www.w3.org/WAI/test-evaluate/tools/selecting/)).
- **A button that shows the password.** It is a NIST SHOULD for federal
  services and an ASVS "may" (6.2.6), WCAG is met without it, and it would put
  a script on the page that takes the password.
- **The redirect URI on the consent page**, logos and policy links. They
  help where Clients register themselves.
- **Checkboxes per scope.** No specification in scope asks for them.
- **A page to review and withdraw Consents** (ASVS 10.7.3). It is a feature of
  an account console.
- **`client_name` in the registry.** Until a Client's `client_id` is
  unreadable, RFC 7591 allows what pulsar does.

**What would change this:** a stylesheet, which takes over contrast, focus
and target size, or a script on the login page, would justify axe-core in a
browser. Client ID Metadata Documents or Dynamic Client Registration would
call for showing the redirect URI's host. Real End-Users would justify
translations, a Consent page and a test with a screen reader.
