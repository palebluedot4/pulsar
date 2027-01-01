package server

import (
	"encoding/base64"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

// The error responses to rp's authorization requests, as errorResponseDiff
// compares them, when the End-User must log in and when they deny a request.
var (
	loginRequired = url.Values{"error": {"login_required"}, "state": {"af0ifjsldkj"}, "iss": {loginIssuer}}
	accessDenied  = url.Values{"error": {"access_denied"}, "state": {"af0ifjsldkj"}, "iss": {loginIssuer}}
)

// errorResponseDiff returns how resp differs from a redirect to rp's redirect
// URI with want, the parameters of an error response without
// error_description, or "" if it does not. The error's text must hold only
// the characters RFC 6749 allows.
func errorResponseDiff(resp response, want url.Values) string {
	callback, err := redirect(resp)
	if err != nil {
		return err.Error()
	}
	type errorResponse struct {
		RedirectURI    string
		Params         url.Values
		DisallowedText []string
	}
	params := callback.Query()
	disallowed := disallowedText(params.Get("error"), params.Get("error_description"))
	params.Del("error_description")
	return cmp.Diff(
		errorResponse{RedirectURI: rpRedirectURI, Params: want},
		errorResponse{RedirectURI: withoutQuery(callback), Params: params, DisallowedText: disallowed},
	)
}

// REQ-CORE-14, REQ-CORE-29, REQ-CORE-30, REQ-OAUTH-9, REQ-ISS-2: a request
// with prompt=none never shows a page. Without a Login Session it gets
// login_required, and without a Consent that covers it consent_required;
// with both it gets a code.
func TestPromptNone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		setup func(b *browser) // signs b in, or not, and gives Consent, or not
		want  url.Values       // the error response; nil for a code
	}{
		{
			name:  "no_Login_Session",
			setup: func(*browser) {},
			want:  loginRequired,
		},
		{
			name:  "no_Consent",
			setup: func(b *browser) { parseConsentPage(b.t, b.signIn(b.authorize(http.MethodGet, authorizationParams()))) },
			want:  url.Values{"error": {"consent_required"}, "state": {"af0ifjsldkj"}, "iss": {loginIssuer}},
		},
		{
			name:  "Consent_for_fewer_scopes",
			setup: func(b *browser) { b.giveConsent(withScope("openid")) },
			want:  url.Values{"error": {"consent_required"}, "state": {"af0ifjsldkj"}, "iss": {loginIssuer}},
		},
		{
			name:  "Login_Session_and_Consent",
			setup: func(b *browser) { b.giveConsent(authorizationParams()) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := &browser{t: t, handler: newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))}
			tt.setup(b)
			params := authorizationParams()
			params.Set("prompt", "none")
			resp := b.authorize(http.MethodGet, params)
			if tt.want == nil {
				if err := codeError(resp); err != nil {
					t.Fatalf("prompt=none: %v", err)
				}
				return
			}
			if diff := errorResponseDiff(resp, tt.want); diff != "" {
				t.Errorf("prompt=none error response mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// idToken redeems the code that resp carries and returns the ID token.
func idToken(t *testing.T, handler http.Handler, resp response) string {
	t.Helper()
	return redeem(t, handler, location(t, resp).Query().Get("code"))
}

// redeem redeems code, issued to rp, and returns the ID token.
func redeem(t *testing.T, handler http.Handler, code string) string {
	t.Helper()
	return tokenResponseOf(t, tokenRequest(t, handler, "rp", rpSecret, codeForm(code))).IDToken
}

// authTime redeems the code that resp carries and returns the auth_time of
// the ID token, in seconds since the epoch.
func authTime(t *testing.T, handler http.Handler, resp response) int64 {
	t.Helper()
	at, ok := verify(t, handler, idToken(t, handler, resp)).claims["auth_time"].(float64)
	if !ok {
		t.Fatalf("ID token has no numeric auth_time")
	}
	return int64(at)
}

// reauthenticate follows resp, a redirect to the login page, which must
// show the form even though the browser is signed in, signs in there as
// alice, and returns the response of the authorization endpoint it
// resumes at.
func (b *browser) reauthenticate(resp response) response {
	b.t.Helper()
	loginURL := location(b.t, resp)
	if loginURL.Path != loginPath {
		b.t.Fatalf("redirected to %q, want the login page %q", loginURL, loginPath)
	}
	page := b.send(http.MethodGet, loginURL.RequestURI(), nil)
	if page.status != http.StatusOK || !strings.Contains(page.body, `name="password"`) {
		b.t.Fatalf("GET %s status = %d, want %d and the login form; Location %q", loginURL.RequestURI(), page.status, http.StatusOK, page.header.Get("Location"))
	}
	return b.signIn(resp)
}

// REQ-CORE-15, REQ-CORE-17, REQ-CORE-20, REQ-CORE-13: prompt=login,
// prompt=select_account, max_age=0 and a max_age the Login Session's
// authentication has exceeded each send a signed-in End-User to the login
// form; signing in there returns them to the Client with a code, not to
// the form again, and the ID token's auth_time is the new login's. A
// max_age not exceeded asks for nothing.
func TestForcedLogin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		set         url.Values    // parameters set on the request
		wait        time.Duration // between the first login and the request
		wantLogin   bool
		wantConsent bool // whether the consent page follows the login
	}{
		{name: "prompt_login", set: url.Values{"prompt": {"login"}}, wait: time.Second, wantLogin: true},
		{name: "prompt_select_account", set: url.Values{"prompt": {"select_account"}}, wait: time.Second, wantLogin: true},
		{name: "prompt_login_consent", set: url.Values{"prompt": {"login consent"}}, wait: time.Second, wantLogin: true, wantConsent: true},
		{name: "max_age_0", set: url.Values{"max_age": {"0"}}, wantLogin: true},
		{name: "max_age_exceeded", set: url.Values{"max_age": {"60"}}, wait: 61 * time.Second, wantLogin: true},
		{name: "max_age_1_exceeded", set: url.Values{"max_age": {"1"}}, wait: 2 * time.Second, wantLogin: true},
		{name: "max_age_not_exceeded", set: url.Values{"max_age": {"60"}}, wait: 60 * time.Second},
		{name: "max_age_beyond_int64", set: url.Values{"max_age": {"99999999999999999999"}}, wait: 20 * time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
			synctest.Test(t, func(t *testing.T) {
				handler := newBubbleFlowHandler(t, databaseURL)
				start := time.Now().Unix()
				b := &browser{t: t, handler: handler}
				b.giveConsent(authorizationParams())
				time.Sleep(tt.wait)

				resp := b.authorize(http.MethodGet, requestWith(tt.set))
				want := start
				if tt.wantLogin {
					resp = b.reauthenticate(resp)
					if tt.wantConsent {
						resp = b.decide(resp, "allow")
					}
					want = start + int64(tt.wait/time.Second)
				}
				if err := codeError(resp); err != nil {
					t.Fatalf("%s: %v", tt.name, err)
				}
				if got := authTime(t, handler, resp); got != want {
					t.Errorf("%s: ID token auth_time = %d, want %d", tt.name, got, want)
				}
			})
		})
	}
}

// REQ-CORE-15, REQ-CORE-20: a forced login is satisfied only by a login on
// the login form, in the same browser, for the same request, once.
// Visiting the form without signing in, a login for another request, or a
// request replayed after its login was used all send the browser to the
// form again.
func TestForcedLoginCannotBeForged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// forge acts on b, signed in as alice with a Consent, before the
		// request with prompt=login that must still be sent to log in.
		forge func(b *browser, params url.Values)
	}{
		{
			name: "parameters_added",
			forge: func(_ *browser, params url.Values) {
				params.Set("auth_time", "4102444800")
				params.Set("max_age", "100000")
			},
		},
		{
			name: "login_page_visited_without_signing_in",
			forge: func(b *browser, params url.Values) {
				b.send(http.MethodGet, loginPath+"?"+params.Encode(), nil)
			},
		},
		{
			name: "login_for_another_request",
			forge: func(b *browser, _ url.Values) {
				other := requestWith(url.Values{"prompt": {"login"}, "state": {"other"}})
				b.reauthenticate(b.authorize(http.MethodGet, other))
			},
		},
		{
			name: "replayed_after_its_login",
			forge: func(b *browser, params url.Values) {
				t := b.t
				if err := codeError(b.reauthenticate(b.authorize(http.MethodGet, params))); err != nil {
					t.Fatalf("first request with prompt=login: %v", err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := &browser{t: t, handler: newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))}
			b.giveConsent(authorizationParams())
			params := requestWith(url.Values{"prompt": {"login"}})
			tt.forge(b, params)
			if u := location(t, b.authorize(http.MethodGet, params)); u.Path != loginPath {
				t.Errorf("prompt=login request redirected to %q, want the login page %q", u, loginPath)
			}
		})
	}
}

// REQ-CORE-15, REQ-CORE-20: a login made for a request whose consent page
// the End-User then left does not satisfy the same request sent again
// later, even once a Consent given meanwhile covers it: the request asks
// for a login again rather than issuing a code with the old auth_time. A
// max_age is measured from that login like any other; prompt=login and
// max_age=0 accept it for no longer than an interaction may take, 10
// minutes.
func TestForcedLoginRecordExpires(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		set  url.Values    // parameters set on the request
		wait time.Duration // between the login for the request and its second sending
	}{
		{name: "max_age_60", set: url.Values{"max_age": {"60"}}, wait: 61 * time.Second},
		{name: "prompt_login", set: url.Values{"prompt": {"login"}}, wait: 10 * time.Minute},
		{name: "max_age_0", set: url.Values{"max_age": {"0"}}, wait: 10 * time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
			synctest.Test(t, func(t *testing.T) {
				b := &browser{t: t, handler: newBubbleFlowHandler(t, databaseURL)}
				b.giveConsent(authorizationParams())
				time.Sleep(61 * time.Second)

				// A login for the request, whose consent page, for the scope
				// email not yet allowed, is left unanswered.
				set := url.Values{"scope": {"openid profile email"}}
				maps.Copy(set, tt.set)
				left := requestWith(set)
				parseConsentPage(t, b.reauthenticate(b.authorize(http.MethodGet, left)))

				// Another request is allowed email.
				if err := codeError(b.decide(b.authorize(http.MethodGet, withScope("openid email")), "allow")); err != nil {
					t.Fatalf("request for email: %v", err)
				}

				time.Sleep(tt.wait)
				if u := location(t, b.authorize(http.MethodGet, left)); u.Path != loginPath {
					t.Errorf("%s: request sent again %v after its login redirected to %q, want the login page %q", tt.name, tt.wait, u, loginPath)
				}
			})
		})
	}
}

// REQ-CORE-20: a max_age shorter than the time the End-User takes on the
// consent page that follows a login made for the request does not send
// them back to log in: the decision they make there for the same request
// completes it, with that login's auth_time. (A consent page left
// unanswered does not: TestForcedLoginRecordExpires.)
func TestMaxAgeWithConsentPage(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
	synctest.Test(t, func(t *testing.T) {
		handler := newBubbleFlowHandler(t, databaseURL)
		start := time.Now().Unix()
		b := &browser{t: t, handler: handler}
		page := b.signIn(b.authorize(http.MethodGet, requestWith(url.Values{"max_age": {"1"}})))
		time.Sleep(2 * time.Second)
		resp := b.decide(page, "allow")
		if err := codeError(resp); err != nil {
			t.Fatalf("allowed 2 seconds after a login for max_age=1: %v", err)
		}
		if got := authTime(t, handler, resp); got != start {
			t.Errorf("ID token auth_time = %d, want %d, the login's", got, start)
		}
	})
}

// REQ-CORE-20: a consent page that follows a login made before the
// request, not for it, does not stand for the re-authentication max_age
// asks for: if max_age is exceeded by the time the End-User decides there,
// the decision sends them to log in rather than issuing a code.
func TestMaxAgeExceededOnConsentPage(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
	synctest.Test(t, func(t *testing.T) {
		b := &browser{t: t, handler: newBubbleFlowHandler(t, databaseURL)}
		b.giveConsent(authorizationParams())
		page := b.authorize(http.MethodGet, requestWith(url.Values{"scope": {"openid profile email"}, "max_age": {"60"}}))
		time.Sleep(61 * time.Second)
		if u := location(t, b.decide(page, "allow")); u.Path != loginPath {
			t.Errorf("allowed 61 seconds after a login for max_age=60 redirected to %q, want the login page %q", u, loginPath)
		}
	})
}

// REQ-CORE-24: a request whose id_token_hint names another End-User than
// the one who signs in for it ends with login_required; sent again, it
// sends the browser to the login form again, rather than failing at once.
func TestIDTokenHintOtherEndUserAgain(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	bob := &browser{t: t, handler: handler}
	hint := idToken(t, handler, bob.decide(bob.signInAs(bob.authorize(http.MethodGet, authorizationParams()), "bob", bobPassword), "allow"))

	b := &browser{t: t, handler: handler}
	b.giveConsent(authorizationParams())
	params := requestWith(url.Values{"id_token_hint": {hint}})
	if diff := errorResponseDiff(b.reauthenticate(b.authorize(http.MethodGet, params)), loginRequired); diff != "" {
		t.Fatalf("request for bob, alice signs in again: error response mismatch (-want +got):\n%s", diff)
	}
	if u := location(t, b.authorize(http.MethodGet, params)); u.Path != loginPath {
		t.Errorf("the same request sent again redirected to %q, want the login page %q", u, loginPath)
	}
}

// REQ-CORE-19: a signed-in End-User with a Consent who sends a request
// with a prompt value pulsar does not know gets a code, as without it.
func TestPromptUnknownValueSignedIn(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	b := &browser{t: t, handler: handler}
	b.giveConsent(authorizationParams())
	for _, prompt := range []string{"x-unknown", "create"} {
		if err := codeError(b.authorize(http.MethodGet, requestWith(url.Values{"prompt": {prompt}}))); err != nil {
			t.Fatalf("prompt=%s: %v", prompt, err)
		}
	}
}

// REQ-CORE-14, REQ-CORE-20: with prompt=none, a max_age the Login
// Session's authentication has exceeded gets login_required rather than
// the login page.
func TestPromptNoneMaxAge(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
	synctest.Test(t, func(t *testing.T) {
		b := &browser{t: t, handler: newBubbleFlowHandler(t, databaseURL)}
		b.giveConsent(authorizationParams())
		time.Sleep(11 * time.Second)
		resp := b.authorize(http.MethodGet, requestWith(url.Values{"prompt": {"none"}, "max_age": {"10"}}))
		if diff := errorResponseDiff(resp, loginRequired); diff != "" {
			t.Errorf("prompt=none with max_age exceeded error response mismatch (-want +got):\n%s", diff)
		}
	})
}

// REQ-CORE-25: login_hint fills the login form's username field, escaped
// as any other value the page shows.
func TestLoginHint(t *testing.T) {
	t.Parallel()

	handler := newFlowHandlerWithoutDatabase(t)
	tests := []struct {
		name string
		hint string
		want string // in the page's body
	}{
		{name: "username", hint: "alice", want: `value="alice"`},
		{name: "markup", hint: `"><script>x</script>`, want: `value="&#34;&gt;&lt;script&gt;x&lt;/script&gt;"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := &browser{t: t, handler: handler}
			loginURL := location(t, b.authorize(http.MethodGet, requestWith(url.Values{"login_hint": {tt.hint}})))
			resp := b.send(http.MethodGet, loginURL.RequestURI(), nil)
			if resp.status != http.StatusOK || !strings.Contains(resp.body, `name="username"`) {
				t.Fatalf("GET %s status = %d, want %d and the login form", loginURL.RequestURI(), resp.status, http.StatusOK)
			}
			if !strings.Contains(resp.body, tt.want) {
				t.Errorf("GET %s body = %q, want it to contain %q", loginURL.RequestURI(), resp.body, tt.want)
			}
		})
	}
}

// REQ-CORE-21, REQ-CORE-22, REQ-CORE-23, REQ-CORE-26, REQ-CORE-73: display,
// ui_locales, claims_locales and acr_values, with values pulsar supports or
// not, are accepted without error, as is a request for acr that is
// Voluntary, names no value, or is made of UserInfo, and no ID token
// carries acr.
func TestAcceptedParameters(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tests := []struct {
		name string
		set  url.Values // parameters set on the request
	}{
		{name: "display_popup", set: url.Values{"display": {"popup"}}},
		{name: "display_unknown", set: url.Values{"display": {"x-unknown"}}},
		{name: "ui_locales", set: url.Values{"ui_locales": {"fr-CA fr en"}}},
		{name: "claims_locales", set: url.Values{"claims_locales": {"ja-Kana-JP de"}}},
		{name: "acr_values", set: url.Values{"acr_values": {"urn:mace:incommon:iap:silver 1"}}},
		{name: "acr_with_a_value", set: url.Values{"claims": {`{"id_token": {"acr": {"value": "1"}}}`}}},
		{name: "acr_with_values_not_essential", set: url.Values{"claims": {`{"id_token": {"acr": {"essential": false, "values": ["1"]}}}`}}},
		{name: "essential_acr_without_a_value", set: url.Values{"claims": {`{"id_token": {"acr": {"essential": true}}}`}}},
		{name: "essential_acr_with_a_value_from_UserInfo", set: url.Values{"claims": {`{"userinfo": {"acr": {"essential": true, "value": "1"}}}`}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := code(t, handler, requestWith(tt.set))
			if acr, ok := verify(t, handler, redeem(t, handler, c)).claims["acr"]; ok {
				t.Errorf("ID token acr = %v, want none", acr)
			}
		})
	}
}

// REQ-CORE-24: an id_token_hint that names the End-User signed in, or
// signing in, gets a positive response. One that names another End-User
// gets login_required at once with prompt=none; otherwise it sends the
// browser to the login form, and gets login_required if the End-User who
// signs in there is not the one it names.
func TestIDTokenHint(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	// An ID token for each End-User, with each one's Consent given.
	hints := map[string]string{}
	for _, u := range []struct{ name, password string }{{"alice", alicePassword}, {"bob", bobPassword}} {
		b := &browser{t: t, handler: handler}
		resp := b.signInAs(b.authorize(http.MethodGet, authorizationParams()), u.name, u.password)
		hints[u.name] = idToken(t, handler, b.decide(resp, "allow"))
	}

	tests := []struct {
		name   string
		hint   string // whose ID token is the hint
		prompt string
		// respond follows resp, the authorization endpoint's response to
		// alice's browser, and returns its final response.
		respond func(b *browser, resp response) response
		want    url.Values // the error response; nil for a code
	}{
		{name: "alices_prompt_none", hint: "alice", prompt: "none", respond: func(_ *browser, resp response) response { return resp }},
		{name: "alices", hint: "alice", respond: func(_ *browser, resp response) response { return resp }},
		{name: "bobs_prompt_none", hint: "bob", prompt: "none", respond: func(_ *browser, resp response) response { return resp }, want: loginRequired},
		{name: "bobs_alice_signs_in_again", hint: "bob", respond: (*browser).reauthenticate, want: loginRequired},
		{
			name: "bobs_bob_signs_in", hint: "bob",
			respond: func(b *browser, resp response) response {
				if u := location(b.t, resp); u.Path != loginPath {
					b.t.Fatalf("redirected to %q, want the login page %q", u, loginPath)
				}
				return b.signInAs(resp, "bob", bobPassword)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := &browser{t: t, handler: handler}
			if err := codeError(b.signIn(b.authorize(http.MethodGet, authorizationParams()))); err != nil {
				t.Fatalf("alice's request: %v", err)
			}
			resp := tt.respond(b, b.authorize(http.MethodGet, requestWith(url.Values{"id_token_hint": {hints[tt.hint]}, "prompt": {tt.prompt}})))
			if tt.want == nil {
				if err := codeError(resp); err != nil {
					t.Fatalf("%s: %v", tt.name, err)
				}
				return
			}
			if diff := errorResponseDiff(resp, tt.want); diff != "" {
				t.Errorf("%s: error response mismatch (-want +got):\n%s", tt.name, diff)
			}
		})
	}
}

// REQ-CORE-71: whether this OP signed an id_token_hint is not checked, a
// departure, and a forged one gains nothing: a positive response is still
// about the End-User signed in. Nor is its typ, so that an access token
// passes as a hint.
func TestIDTokenHintSignatureNotVerified(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	b := &browser{t: t, handler: handler}
	c := location(t, b.decide(b.signIn(b.authorize(http.MethodGet, authorizationParams())), "allow")).Query().Get("code")
	accessToken, _ := tokensOf(t, tokenRequest(t, handler, "rp", rpSecret, codeForm(c)))
	forged := func(subject string) string {
		enc := base64.RawURLEncoding.EncodeToString
		return enc([]byte(`{"alg":"RS256"}`)) + "." + enc([]byte(`{"iss":"`+loginIssuer+`","sub":"`+subject+`"}`)) + "." + enc([]byte("sig"))
	}
	request := func(hint string) response {
		return b.authorize(http.MethodGet, requestWith(url.Values{"id_token_hint": {hint}, "prompt": {"none"}}))
	}

	if got := verify(t, handler, idToken(t, handler, request(forged(aliceSubject)))).claims["sub"]; got != aliceSubject {
		t.Errorf("forged hint for alice, signed in: ID token sub = %v, want %q", got, aliceSubject)
	}
	if err := codeError(request(accessToken)); err != nil {
		t.Fatalf("alice's access token as the hint: %v", err)
	}
	if diff := errorResponseDiff(request(forged(bobSubject)), loginRequired); diff != "" {
		t.Errorf("forged hint for bob: error response mismatch (-want +got):\n%s", diff)
	}
}

// REQ-CORE-24: an id_token_hint that is not a JWT by RS256 that names this
// OP as its issuer, and an End-User as its subject, is invalid_request.
func TestIDTokenHintInvalid(t *testing.T) {
	t.Parallel()

	handler := newFlowHandlerWithoutDatabase(t)
	enc := base64.RawURLEncoding.EncodeToString
	header := enc([]byte(`{"alg":"RS256"}`))
	tests := []struct {
		name string
		hint string
	}{
		{name: "not_a_JWT", hint: "not-a-jwt"},
		{name: "another_issuer", hint: header + "." + enc([]byte(`{"iss":"https://other.example","sub":"`+aliceSubject+`"}`)) + "." + enc([]byte("sig"))},
		{name: "no_sub", hint: header + "." + enc([]byte(`{"iss":"`+loginIssuer+`"}`)) + "." + enc([]byte("sig"))},
		{name: "alg_none", hint: enc([]byte(`{"alg":"none"}`)) + "." + enc([]byte(`{"iss":"`+loginIssuer+`","sub":"`+aliceSubject+`"}`)) + "."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := &browser{t: t, handler: handler}
			resp := b.authorize(http.MethodGet, requestWith(url.Values{"id_token_hint": {tt.hint}}))
			want := url.Values{"error": {"invalid_request"}, "state": {"af0ifjsldkj"}, "iss": {loginIssuer}}
			if diff := errorResponseDiff(resp, want); diff != "" {
				t.Errorf("id_token_hint %s: error response mismatch (-want +got):\n%s", tt.name, diff)
			}
		})
	}
}

// REQ-CORE-18, REQ-CORE-19: prompt=none with any other value is
// invalid_request; a prompt value pulsar does not know is ignored.
func TestPromptValues(t *testing.T) {
	t.Parallel()

	handler := newFlowHandlerWithoutDatabase(t)
	tests := []struct {
		name   string
		prompt string
		want   url.Values // the error response; nil for the login page
	}{
		{name: "none_and_login", prompt: "none login", want: url.Values{"error": {"invalid_request"}, "state": {"af0ifjsldkj"}, "iss": {loginIssuer}}},
		{name: "consent_and_none", prompt: "consent none", want: url.Values{"error": {"invalid_request"}, "state": {"af0ifjsldkj"}, "iss": {loginIssuer}}},
		{name: "none_and_select_account", prompt: "none select_account", want: url.Values{"error": {"invalid_request"}, "state": {"af0ifjsldkj"}, "iss": {loginIssuer}}},
		{name: "none_and_unknown", prompt: "none x-unknown", want: url.Values{"error": {"invalid_request"}, "state": {"af0ifjsldkj"}, "iss": {loginIssuer}}},
		{name: "unknown", prompt: "x-unknown"},
		{name: "create", prompt: "create"},
		{name: "login_and_unknown", prompt: "login x-unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			params := authorizationParams()
			params.Set("prompt", tt.prompt)
			b := &browser{t: t, handler: handler}
			resp := b.authorize(http.MethodGet, params)
			if tt.want == nil {
				if u := location(t, resp); u.Path != loginPath {
					t.Errorf("prompt=%q redirected to %q, want the login page %q", tt.prompt, u, loginPath)
				}
				return
			}
			if diff := errorResponseDiff(resp, tt.want); diff != "" {
				t.Errorf("prompt=%q error response mismatch (-want +got):\n%s", tt.prompt, diff)
			}
		})
	}
}
