package server

// The tests in this file check what becomes of a Login Session that
// several requests use. Those that send requests at once, through atOnce,
// set the order: the test locks the Login Session's row, sends each
// request, which loads the Login Session and then waits for the lock to
// save it, and lets them go on once all of them wait.

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

// tabRequest is a request from one tab of a browser. It is sent on a
// goroutine of its own, so it must not fail the test.
type tabRequest func(b *browser) response

// atOnce sends requests, each with the cookie b has now, while a
// transaction of the test's that ran statement holds the lock they wait
// for, in the order given. It commits the transaction once all of them
// wait, and returns their responses.
func (b *browser) atOnce(pool *pgxpool.Pool, statement string, requests ...tabRequest) []response {
	b.t.Helper()
	tx, err := pool.Begin(b.t.Context())
	if err != nil {
		b.t.Fatal(err)
	}
	// Before the pool is closed, which waits for every connection. After
	// Commit it does nothing.
	b.t.Cleanup(func() { _ = tx.Rollback(context.WithoutCancel(b.t.Context())) })
	if _, err := tx.Exec(b.t.Context(), statement); err != nil {
		b.t.Fatalf("%s: %v", statement, err)
	}
	resps := make([]response, len(requests))
	var wg sync.WaitGroup
	for i, request := range requests {
		tab := *b
		wg.Go(func() { resps[i] = request(&tab) })
		postgrestest.WaitBlocked(b.t, pool, i+1)
	}
	if err := tx.Commit(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
	wg.Wait()
	return resps
}

// lockLoginSessionRows locks every Login Session and changes none.
const lockLoginSessionRows = "SELECT FROM login_sessions FOR UPDATE"

// getLoginPage is a tabRequest that uses the Login Session and changes
// nothing in it but its idle expiry.
func getLoginPage(b *browser) response { return b.get() }

// authorizeWith returns a tabRequest that sends an authorization request
// with params.
func authorizeWith(params url.Values) tabRequest {
	return func(b *browser) response { return b.authorize(http.MethodGet, params) }
}

// submitDecision returns a tabRequest that submits the consent form of
// page with decision.
func submitDecision(page consentPage, decision string) tabRequest {
	return func(b *browser) response {
		return b.submitConsent(page, url.Values{"decision": {decision}}, nil)
	}
}

// codeIn returns the code that resp carries to a Client, or "" if it
// carries none.
func codeIn(t *testing.T, resp response) string {
	t.Helper()
	if resp.status != http.StatusSeeOther {
		return ""
	}
	return location(t, resp).Query().Get("code")
}

// startsAgainDiff returns how resp differs from a redirect of the browser to
// the authorization endpoint with params, and nowhere else, that no cache
// keeps, or "" if it does not.
func startsAgainDiff(resp response, params url.Values) string {
	type restart struct {
		Status                 int
		Location, CacheControl string
	}
	return cmp.Diff(
		restart{Status: http.StatusSeeOther, Location: authorizationPath + "?" + params.Encode(), CacheControl: "no-store"},
		restart{Status: resp.status, Location: resp.header.Get("Location"), CacheControl: resp.header.Get("Cache-Control")},
	)
}

// loginSessionEnds are the ways a Login Session ends while a request uses
// it: the statement by which each changes its row, for atOnce.
var loginSessionEnds = map[string]string{
	"by_a_logout_or_another_login": "DELETE FROM login_sessions",
	"by_its_idle_limit":            "UPDATE login_sessions SET expiry = '2000-01-01'",
}

// endedLoginSessionDiff returns what shows that b's Login Session has not
// simply ended while resp was prepared, or "" if nothing does: resp neither
// sets nor removes the cookie, which may by then be a new login's, and b is
// signed in no longer, since the request did not store the Login Session
// again.
func endedLoginSessionDiff(b *browser, resp response) string {
	b.t.Helper()
	var diffs strings.Builder
	if got := resp.header.Values("Set-Cookie"); len(got) != 0 {
		fmt.Fprintf(&diffs, "the response sets cookies %q, want none\n", got)
	}
	if diff := errorResponseDiff(b.promptNone(), loginRequired); diff != "" {
		fmt.Fprintf(&diffs, "prompt=none after the request: error response mismatch (-want +got):\n%s\n", diff)
	}
	return diffs.String()
}

// REQ-LOGOUT-8: a Login Session that ends while a request uses it has
// ended: an authorization request or a decision is not answered as if its
// End-User were still signed in, but starts the request again.
func TestLoginSessionEndsDuringRequest(t *testing.T) {
	t.Parallel()

	params := authorizationParams()
	askConsent := requestWith(url.Values{"prompt": {"consent"}})
	tests := []struct {
		name string
		// request takes the steps before the request in progress, and
		// returns it.
		request    func(b *browser) tabRequest
		wantParams url.Values // of the authorization request started again
	}{
		{
			name:       "authorization_request_the_Consent_covers",
			request:    func(*browser) tabRequest { return authorizeWith(params) },
			wantParams: params,
		},
		{
			name:       "authorization_request_that_asks_for_consent",
			request:    func(*browser) tabRequest { return authorizeWith(askConsent) },
			wantParams: askConsent,
		},
		{
			name: "consent_form",
			request: func(b *browser) tabRequest {
				return submitDecision(parseConsentPage(b.t, b.authorize(http.MethodGet, askConsent)), "allow")
			},
			wantParams: askConsent,
		},
	}
	for _, tt := range tests {
		for name, end := range loginSessionEnds {
			t.Run(tt.name+"_"+name, func(t *testing.T) {
				t.Parallel()
				pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
				b, _ := signedInWithHint(t, newFlowHandler(t, pool))
				resp := b.atOnce(pool, end, tt.request(b))[0]
				if diff := startsAgainDiff(resp, tt.wantParams); diff != "" {
					t.Errorf("response mismatch (-want +got):\n%s", diff)
				}
				if diff := endedLoginSessionDiff(b, resp); diff != "" {
					t.Errorf("after the Login Session ended:\n%s", diff)
				}
			})
		}
	}
}

// REQ-LOGOUT-8: a Login Session that ends while the login page uses it has
// ended, and the page is shown.
func TestLoginSessionEndsDuringLoginPage(t *testing.T) {
	t.Parallel()

	for name, end := range loginSessionEnds {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
			b, _ := signedInWithHint(t, newFlowHandler(t, pool))
			resp := b.atOnce(pool, end, getLoginPage)[0]
			if resp.status != http.StatusOK || !strings.Contains(resp.body, `name="password"`) {
				t.Errorf("login page status = %d, body %q; want %d and the login form", resp.status, resp.body, http.StatusOK)
			}
			if diff := endedLoginSessionDiff(b, resp); diff != "" {
				t.Errorf("after the Login Session ended:\n%s", diff)
			}
		})
	}
}

// REQ-LOGOUT-8: a Login Session that ends while a logout request uses it has
// ended, and the confirmation page is shown for no one.
func TestLoginSessionEndsDuringLogoutRequest(t *testing.T) {
	t.Parallel()

	for name, end := range loginSessionEnds {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
			b, _ := signedInWithHint(t, newFlowHandler(t, pool))
			resp := b.atOnce(pool, end, func(b *browser) response { return b.logout(http.MethodGet, nil) })[0]
			if got := parseLogoutPage(t, resp).signedIn; got != "" {
				t.Errorf("logout confirmation page says the browser is signed in as %q, want no one", got)
			}
			if diff := endedLoginSessionDiff(b, resp); diff != "" {
				t.Errorf("after the Login Session ended:\n%s", diff)
			}
		})
	}
}

// REQ-LOGOUT-8: a Login Session that ends while the End-User declines to log
// out has ended, and the page says that they are signed out.
func TestLoginSessionEndsDuringLogoutDeclined(t *testing.T) {
	t.Parallel()

	for name, end := range loginSessionEnds {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
			b, _ := signedInWithHint(t, newFlowHandler(t, pool))
			page := b.logout(http.MethodGet, nil)
			parseLogoutPage(t, page)
			resp := b.atOnce(pool, end, func(b *browser) response { return b.answerLogout(page, declineLogout) })[0]
			if got := outcome(t, resp); got != signedOut {
				t.Errorf("declined logout page says %q, want %q", got, signedOut)
			}
			if diff := endedLoginSessionDiff(b, resp); diff != "" {
				t.Errorf("after the Login Session ended:\n%s", diff)
			}
		})
	}
}

// Only a login sets the Login Session cookie, for the 10 hours a Login
// Session can last, so that no response to an earlier request can put back
// the token a later login replaced.
func TestLoginSessionCookieSetOnlyByLogin(t *testing.T) {
	t.Parallel()

	b, _ := signedInWithHint(t, newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t))))
	const lifetime = 10 * 60 * 60 // seconds, which scs rounds up
	if got := b.session.MaxAge; got < lifetime || got > lifetime+1 {
		t.Errorf("login set a cookie with Max-Age %d, want %d", got, lifetime)
	}
	page := b.logout(http.MethodGet, nil)
	for name, resp := range map[string]response{
		"login page":             b.get(),
		"authorization request":  b.authorize(http.MethodGet, authorizationParams()),
		"logout request":         page,
		"logout declined":        b.answerLogout(page, declineLogout),
		"login that fails":       b.login("alice", "wrong", nil),
		"authorization, consent": b.authorize(http.MethodGet, requestWith(url.Values{"prompt": {"consent"}})),
	} {
		if got := resp.header.Values("Set-Cookie"); len(got) != 0 {
			t.Errorf("%s set cookies %q, want none", name, got)
		}
	}
	if err := codeError(b.promptNone()); err != nil {
		t.Fatalf("prompt=none after them: %v", err)
	}
}

// REQ-CORE-28, REQ-CORE-16: what an End-User did on a page
// for an authorization request answers it once: of two such requests sent
// at once, one gets a code, and the other starts again, and is shown the
// page.
func TestInteractionAnswersOneRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		params url.Values
		// wantLogin is whether the request started again shows the login
		// page, rather than the consent page.
		wantLogin bool
	}{
		{
			name:   "decision_for_a_public_Client",
			params: requestWith(url.Values{"client_id": {"public"}, "redirect_uri": {publicRedirectURI}, "code_challenge": {strings.Repeat("a", 43)}, "code_challenge_method": {"S256"}}),
		},
		{
			name:   "decision_with_prompt_consent",
			params: requestWith(url.Values{"prompt": {"consent"}}),
		},
		{
			name:      "login_with_prompt_login",
			params:    requestWith(url.Values{"prompt": {"login"}}),
			wantLogin: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
			b := &browser{t: t, handler: newFlowHandler(t, pool)}
			page := parseConsentPage(t, b.signIn(b.authorize(http.MethodGet, tt.params)))
			if diff := startsAgainDiff(submitDecision(page, "allow")(b), tt.params); diff != "" {
				t.Errorf("consent form response mismatch (-want +got):\n%s", diff)
			}

			resps := b.atOnce(pool, lockLoginSessionRows, authorizeWith(tt.params), authorizeWith(tt.params))
			first, second := resps[0], resps[1]
			if codeIn(t, first) == "" {
				first, second = second, first
			}
			if codeIn(t, first) == "" {
				t.Fatalf("neither request got a code: Locations %q and %q", first.header.Get("Location"), second.header.Get("Location"))
			}
			if diff := startsAgainDiff(second, tt.params); diff != "" {
				t.Errorf("the other request response mismatch (-want +got):\n%s", diff)
			}
			again := b.send(http.MethodGet, location(t, second).RequestURI(), nil)
			if tt.wantLogin {
				if got := location(t, again).Path; got != loginPath {
					t.Errorf("request started again redirects to %q, want the login page %q", got, loginPath)
				}
			} else if _, err := readConsentPage(again); err != nil {
				t.Errorf("request started again: %v", err)
			}
		})
	}
}

// REQ-CORE-28: a request that only uses the Login Session leaves what
// another records in it at the same time, whichever is stored first: a
// decision is not lost, and one that has answered its request does not
// come back.
func TestLoginSessionKeepsConcurrentChange(t *testing.T) {
	t.Parallel()

	params := requestWith(url.Values{"prompt": {"consent"}})
	for _, order := range []struct {
		name      string
		pageFirst bool
	}{{"page_first", true}, {"page_last", false}} {
		t.Run(order.name, func(t *testing.T) {
			t.Parallel()
			pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
			b := &browser{t: t, handler: newFlowHandler(t, pool)}
			with := func(change tabRequest) response {
				t.Helper()
				if order.pageFirst {
					return b.atOnce(pool, lockLoginSessionRows, getLoginPage, change)[1]
				}
				return b.atOnce(pool, lockLoginSessionRows, change, getLoginPage)[0]
			}
			page := parseConsentPage(t, b.signIn(b.authorize(http.MethodGet, params)))
			if diff := startsAgainDiff(with(submitDecision(page, "allow")), params); diff != "" {
				t.Errorf("consent form response mismatch (-want +got):\n%s", diff)
			}
			if err := codeError(with(authorizeWith(params))); err != nil {
				t.Fatalf("request the decision was made for: %v", err)
			}
			if _, err := readConsentPage(b.authorize(http.MethodGet, params)); err != nil {
				t.Errorf("request sent again once it is answered: %v", err)
			}
		})
	}
}

// REQ-CORE-28, REQ-OAUTH-22: a denial ends its request, and uses up the
// login made for it, even if another request changes the Login Session
// meanwhile. Here that is the request of another tab for the same Client,
// which uses up its own answer of allow and stores a Consent that would
// cover the one denied.
func TestConsentDeniedDuringAnotherRequest(t *testing.T) {
	t.Parallel()

	allowed, denied := requestWith(url.Values{"state": {"allowed"}}), requestWith(url.Values{"prompt": {"login"}})
	pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
	b := &browser{t: t, handler: newFlowHandler(t, pool)}
	deniedPage := parseConsentPage(t, b.signIn(b.authorize(http.MethodGet, denied)))
	allowedPage := parseConsentPage(t, b.authorize(http.MethodGet, allowed))
	if diff := startsAgainDiff(submitDecision(allowedPage, "allow")(b), allowed); diff != "" {
		t.Errorf("consent form response mismatch (-want +got):\n%s", diff)
	}

	resps := b.atOnce(pool, lockLoginSessionRows, authorizeWith(allowed), submitDecision(deniedPage, "deny"))
	if err := codeError(resps[0]); err != nil {
		t.Fatalf("request allowed: %v", err)
	}
	if diff := errorResponseDiff(resps[1], accessDenied); diff != "" {
		t.Errorf("request denied: error response mismatch (-want +got):\n%s", diff)
	}
	if got := location(t, b.authorize(http.MethodGet, denied)).Path; got != loginPath {
		t.Errorf("request denied and sent again redirects to %q, want the login page %q", got, loginPath)
	}
}

// REQ-CORE-28: a consent form submitted twice at once, as by a double
// click, records one answer, and both responses lead to the request it
// was made for.
func TestConsentSubmittedTwiceAtOnce(t *testing.T) {
	t.Parallel()

	params := requestWith(url.Values{"prompt": {"consent"}})
	pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
	b := &browser{t: t, handler: newFlowHandler(t, pool)}
	page := parseConsentPage(t, b.signIn(b.authorize(http.MethodGet, params)))
	for _, resp := range b.atOnce(pool, lockLoginSessionRows, submitDecision(page, "allow"), submitDecision(page, "allow")) {
		if diff := startsAgainDiff(resp, params); diff != "" {
			t.Errorf("consent form response mismatch (-want +got):\n%s", diff)
		}
	}
	if err := codeError(b.authorize(http.MethodGet, params)); err != nil {
		t.Fatalf("request the decision was made for: %v", err)
	}
	if _, err := readConsentPage(b.authorize(http.MethodGet, params)); err != nil {
		t.Errorf("request sent again once it is answered: %v", err)
	}
}

// A login that fails does not touch the browser's Login Session, which it
// has no use for: it is answered while the Login Sessions cannot even be
// read.
func TestFailedLoginLeavesLoginSession(t *testing.T) {
	t.Parallel()

	handler, databaseURL := newFailingFlowHandler(t)
	b, _ := signedInWithHint(t, handler)
	release := postgrestest.Hold(t, databaseURL, lockLoginSessions)
	resp := b.login("alice", "wrong", nil)
	if resp.status != http.StatusOK || !strings.Contains(resp.body, failedLogin) {
		t.Errorf("POST %s with a wrong password status = %d, body %q; want %d and the failed login's page", loginPath, resp.status, resp.body, http.StatusOK)
	}
	release()
	if err := codeError(b.promptNone()); err != nil {
		t.Fatalf("prompt=none after a failed login: %v", err)
	}
}
