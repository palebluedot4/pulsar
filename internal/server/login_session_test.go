package server

// The tests in this file check what becomes of a Login Session that
// several requests use. Those that send requests at once, through atOnce,
// set the order: the test locks the Login Session's row, sends each
// request, which loads the Login Session and then waits for the lock to
// save it, and lets them go on once all of them wait.

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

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

// wantStartsAgain checks that resp sends the browser to the authorization
// endpoint with params, and nowhere else, by a response no cache keeps.
func wantStartsAgain(t *testing.T, resp response, params url.Values, what string) {
	t.Helper()
	if got, want := location(t, resp).String(), authorizationPath+"?"+params.Encode(); got != want {
		t.Errorf("%s redirects to %q, want %q", what, got, want)
	}
	if got := resp.header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("%s Cache-Control = %q, want no-store", what, got)
	}
}

// REQ-LOGOUT-8: a Login Session that ends while a request uses it has
// ended: the request does not store it again, is not answered as if its
// End-User were still signed in, and neither sets nor removes the cookie,
// which may by then be a new login's.
func TestLoginSessionEndsDuringRequest(t *testing.T) {
	t.Parallel()

	params := authorizationParams()
	askConsent := requestWith(url.Values{"prompt": {"consent"}})
	tests := []struct {
		name string
		// request takes the steps before the request in progress, and
		// returns it.
		request func(b *browser) tabRequest
		want    func(t *testing.T, resp response)
	}{
		{
			name:    "login page",
			request: func(*browser) tabRequest { return getLoginPage },
			want: func(t *testing.T, resp response) {
				t.Helper()
				if resp.status != http.StatusOK || !strings.Contains(resp.body, `name="password"`) {
					t.Errorf("login page status = %d, body %q; want %d and the login form", resp.status, resp.body, http.StatusOK)
				}
			},
		},
		{
			name:    "authorization request the Consent covers",
			request: func(*browser) tabRequest { return authorizeWith(params) },
			want: func(t *testing.T, resp response) {
				t.Helper()
				wantStartsAgain(t, resp, params, "authorization request")
			},
		},
		{
			name:    "authorization request that asks for consent",
			request: func(*browser) tabRequest { return authorizeWith(askConsent) },
			want: func(t *testing.T, resp response) {
				t.Helper()
				wantStartsAgain(t, resp, askConsent, "authorization request")
			},
		},
		{
			name: "consent form",
			request: func(b *browser) tabRequest {
				return submitDecision(parseConsentPage(b.t, b.authorize(http.MethodGet, askConsent)), "allow")
			},
			want: func(t *testing.T, resp response) {
				t.Helper()
				wantStartsAgain(t, resp, askConsent, "consent form")
			},
		},
		{
			name: "logout request",
			request: func(*browser) tabRequest {
				return func(b *browser) response { return b.logout(http.MethodGet, nil) }
			},
			want: func(t *testing.T, resp response) {
				t.Helper()
				if got := parseLogoutPage(t, resp).signedIn; got != "" {
					t.Errorf("logout confirmation page says the browser is signed in as %q, want no one", got)
				}
			},
		},
		{
			name: "logout declined",
			request: func(b *browser) tabRequest {
				page := b.logout(http.MethodGet, nil)
				parseLogoutPage(b.t, page)
				return func(b *browser) response { return b.answerLogout(page, declineLogout) }
			},
			want: func(t *testing.T, resp response) {
				t.Helper()
				if got := outcome(t, resp); got != signedOut {
					t.Errorf("declined logout page says %q, want %q", got, signedOut)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			for name, end := range map[string]string{
				"by a logout or another login": "DELETE FROM login_sessions",
				"by its idle limit":            "UPDATE login_sessions SET expiry = '2000-01-01'",
			} {
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
					b, _ := signedInWithHint(t, newFlowHandler(t, pool))
					resp := b.atOnce(pool, end, tt.request(b))[0]
					tt.want(t, resp)
					if got := resp.header.Values("Set-Cookie"); len(got) != 0 {
						t.Errorf("the response sets cookies %q, want none", got)
					}
					wantSignedOut(t, b.handler, b.session, "after the request")
				})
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
	wantSignedIn(t, b, "after them")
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
		// wantPage checks the response to the request started again.
		wantPage func(t *testing.T, resp response)
	}{
		{
			name:   "decision for a public Client",
			params: requestWith(url.Values{"client_id": {"public"}, "redirect_uri": {publicRedirectURI}, "code_challenge": {strings.Repeat("a", 43)}, "code_challenge_method": {"S256"}}),
			wantPage: func(t *testing.T, resp response) {
				t.Helper()
				parseConsentPage(t, resp)
			},
		},
		{
			name:   "decision with prompt=consent",
			params: requestWith(url.Values{"prompt": {"consent"}}),
			wantPage: func(t *testing.T, resp response) {
				t.Helper()
				parseConsentPage(t, resp)
			},
		},
		{
			name:   "login with prompt=login",
			params: requestWith(url.Values{"prompt": {"login"}}),
			wantPage: func(t *testing.T, resp response) {
				t.Helper()
				if got := location(t, resp).Path; got != loginPath {
					t.Errorf("request started again redirects to %q, want the login page %q", got, loginPath)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
			b := &browser{t: t, handler: newFlowHandler(t, pool)}
			page := parseConsentPage(t, b.signIn(b.authorize(http.MethodGet, tt.params)))
			wantStartsAgain(t, submitDecision(page, "allow")(b), tt.params, "consent form")

			resps := b.atOnce(pool, lockLoginSessionRows, authorizeWith(tt.params), authorizeWith(tt.params))
			first, second := resps[0], resps[1]
			if codeIn(t, first) == "" {
				first, second = second, first
			}
			if codeIn(t, first) == "" {
				t.Fatalf("neither request got a code: Locations %q and %q", first.header.Get("Location"), second.header.Get("Location"))
			}
			wantStartsAgain(t, second, tt.params, "the other request")
			tt.wantPage(t, b.send(http.MethodGet, location(t, second).RequestURI(), nil))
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
	}{{"page first", true}, {"page last", false}} {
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
			wantStartsAgain(t, with(submitDecision(page, "allow")), params, "consent form")
			wantCode(t, with(authorizeWith(params)), "request the decision was made for")
			parseConsentPage(t, b.authorize(http.MethodGet, params))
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
	wantStartsAgain(t, submitDecision(allowedPage, "allow")(b), allowed, "consent form")

	resps := b.atOnce(pool, lockLoginSessionRows, authorizeWith(allowed), submitDecision(deniedPage, "deny"))
	wantCode(t, resps[0], "request allowed")
	wantDenied(t, resps[1])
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
		wantStartsAgain(t, resp, params, "consent form")
	}
	wantCode(t, b.authorize(http.MethodGet, params), "request the decision was made for")
	parseConsentPage(t, b.authorize(http.MethodGet, params))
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
	wantSignedIn(t, b, "after a failed login")
}
