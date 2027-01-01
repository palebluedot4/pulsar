package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/go-jose/go-jose/v4"
	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/palebluedot4/pulsar/internal/guessing"
	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
	"github.com/palebluedot4/pulsar/internal/registry"
)

// logBuffer holds what a handler logs, as cmd/pulsar has it written: JSON,
// a line for each record. The tests send one request at a time, and read it
// between them.
type logBuffer struct {
	buf bytes.Buffer
}

// logLine is a line of the log, but for its time.
type logLine map[string]any

// take returns the lines logged since the last call.
func (l *logBuffer) take(t *testing.T) []logLine {
	t.Helper()
	var lines []logLine
	for raw := range bytes.Lines(l.buf.Bytes()) {
		var line logLine
		if err := json.Unmarshal(raw, &line); err != nil {
			t.Fatalf("log line %q is not a JSON object: %v", raw, err)
		}
		delete(line, slog.TimeKey)
		lines = append(lines, line)
	}
	l.buf.Reset()
	return lines
}

// newLoggedHandler returns the handler of newFlowHandlerFor with the
// registry reg, and what it logs, at every level.
func newLoggedHandler(t *testing.T, pool *pgxpool.Pool, reg *registry.Registry) (http.Handler, *logBuffer) {
	t.Helper()
	log := new(logBuffer)
	logger := slog.New(slog.NewJSONHandler(&log.buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return New(logger, mustParse(t, loginIssuer), pool, loadedKeys(t, pool), reg, guessing.New(pool, nil), ready()), log
}

// warned returns the line of a security event logged at Warn, and informed
// of one logged at Info, with msg and attrs.
func warned(msg string, attrs logLine) logLine   { return event("WARN", msg, attrs) }
func informed(msg string, attrs logLine) logLine { return event("INFO", msg, attrs) }

func event(level, msg string, attrs logLine) logLine {
	line := logLine{slog.LevelKey: level, slog.MessageKey: msg}
	maps.Copy(line, attrs)
	return line
}

// crossSite are the headers of a form that a page of another site submits.
var crossSite = http.Header{"Sec-Fetch-Site": {"cross-site"}, "Origin": {"https://evil.example"}}

// jtiOf returns the jti of accessToken.
func jtiOf(t *testing.T, handler http.Handler, accessToken string) any {
	t.Helper()
	return verify(t, handler, accessToken).claims["jti"]
}

// Each security event docs/operations.md lists is logged once, when it
// happens, with its level and attributes and no others; and what is like
// one but is not, such as a revocation of nothing, is not logged. Three are
// tested elsewhere: TestClientAuthenticationFailureLogged,
// TestLoginThrottledLogged and internal/signing's TestKeyChangeLogged.
func TestSecurityEvents(t *testing.T) {
	t.Parallel()

	const (
		profile = "openid profile"
		offline = "openid offline_access"
	)
	scopes := func(s string) []any {
		var values []any
		for v := range strings.FieldsSeq(s) {
			values = append(values, v)
		}
		return values
	}
	tests := []struct {
		name string
		// run takes the steps of the case, calling log.take after those
		// that lead to it, and returns the lines wanted after that, or an
		// error if a step is not answered as it must be.
		run func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error)
	}{
		{
			name: "login_succeeded",
			run: func(t *testing.T, handler http.Handler, _ *logBuffer) ([]logLine, error) {
				t.Helper()
				(&browser{t: t, handler: handler}).login("alice", alicePassword, nil)
				return []logLine{informed("login succeeded", logLine{"subject": aliceSubject})}, nil
			},
		},
		{
			name: "login_failed_wrong_password",
			run: func(t *testing.T, handler http.Handler, _ *logBuffer) ([]logLine, error) {
				t.Helper()
				(&browser{t: t, handler: handler}).login("alice", bobPassword, nil)
				return []logLine{warned("login failed", logLine{"subject": aliceSubject})}, nil
			},
		},
		{
			name: "login_failed_username_no_End_User_has",
			run: func(t *testing.T, handler http.Handler, _ *logBuffer) ([]logLine, error) {
				t.Helper()
				(&browser{t: t, handler: handler}).login("mallory", alicePassword, nil)
				return []logLine{warned("login failed", nil)}, nil
			},
		},
		{
			name: "cross_origin_forms_refused",
			run: func(t *testing.T, handler http.Handler, _ *logBuffer) ([]logLine, error) {
				t.Helper()
				var want []logLine
				for _, path := range []string{loginPath, consentPath, logoutConfirmationPath} {
					req := newFormRequest(t, path+"?"+authorizationParams().Encode(), url.Values{"decision": {"allow"}})
					maps.Copy(req.Header, crossSite)
					if resp := (&browser{t: t, handler: handler}).do(req); resp.status != http.StatusForbidden {
						return nil, fmt.Errorf("cross-origin POST %s status = %d, want %d", path, resp.status, http.StatusForbidden)
					}
					want = append(want, warned("cross-origin form refused", logLine{"path": path}))
				}
				return want, nil
			},
		},
		{
			name: "logout",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				b := &browser{t: t, handler: handler}
				b.login("alice", alicePassword, nil)
				page := b.logout(http.MethodGet, nil)
				log.take(t)
				b.answerLogout(page, confirmLogout)
				// No one is signed in by now, so no one is logged out.
				b.answerLogout(page, confirmLogout)
				return []logLine{informed("logged out", logLine{"subject": aliceSubject})}, nil
			},
		},
		{
			name: "logout_declined",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				b := &browser{t: t, handler: handler}
				b.login("alice", alicePassword, nil)
				log.take(t)
				b.answerLogout(b.logout(http.MethodGet, nil), declineLogout)
				return nil, nil
			},
		},
		{
			name: "consent_allowed_and_not_asked_again",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				b := &browser{t: t, handler: handler}
				page := b.signIn(b.authorize(http.MethodGet, authorizationParams()))
				log.take(t)
				if err := codeError(b.decide(page, "allow")); err != nil {
					return nil, fmt.Errorf("allowed request: %v", err)
				}
				if err := codeError(b.authorize(http.MethodGet, authorizationParams())); err != nil {
					return nil, fmt.Errorf("request the Consent covers: %v", err)
				}
				return []logLine{informed("consent allowed", logLine{"client_id": "rp", "subject": aliceSubject, "scopes": scopes(profile)})}, nil
			},
		},
		{
			name: "consent_allowed_to_a_public_Client_with_the_scope_of_a_claim_requested",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				b := &browser{t: t, handler: handler}
				params := requestWith(url.Values{"claims": {`{"userinfo": {"email": null}}`}})
				asPublic(params)
				withPKCE(params)
				page := b.signIn(b.authorize(http.MethodGet, params))
				log.take(t)
				b.decide(page, "allow")
				return []logLine{informed("consent allowed", logLine{"client_id": "public", "subject": aliceSubject, "scopes": scopes(profile + " email")})}, nil
			},
		},
		{
			name: "consent_denied",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				b := &browser{t: t, handler: handler}
				page := b.signIn(b.authorize(http.MethodGet, authorizationParams()))
				log.take(t)
				if diff := errorResponseDiff(b.decide(page, "deny"), accessDenied); diff != "" {
					return nil, fmt.Errorf("request denied: error response mismatch (-want +got):\n%s", diff)
				}
				return []logLine{informed("consent denied", logLine{"client_id": "rp", "subject": aliceSubject, "scopes": scopes(profile)})}, nil
			},
		},
		{
			name: "consent_denied_once_no_one_is_signed_in",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				b := &browser{t: t, handler: handler}
				page := b.signIn(b.authorize(http.MethodGet, authorizationParams()))
				log.take(t)
				b.session = nil
				if diff := errorResponseDiff(b.decide(page, "deny"), accessDenied); diff != "" {
					return nil, fmt.Errorf("request denied: error response mismatch (-want +got):\n%s", diff)
				}
				return []logLine{informed("consent denied", logLine{"client_id": "rp", "scopes": scopes(profile)})}, nil
			},
		},
		{
			name: "tokens_issued_for_a_code_and_a_refresh_token",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				form := rpNoPKCE.form(rpNoPKCE.offlineCode(t, handler, nil), "")
				log.take(t)
				first := tokenResponseOf(t, rpNoPKCE.redeem(t, handler, form))
				second := tokenResponseOf(t, rpNoPKCE.refresh(t, handler, first.RefreshToken, "openid"))
				return []logLine{
					informed("tokens issued", logLine{
						"grant_type": "authorization_code", "client_id": "rp", "subject": aliceSubject,
						"scopes": scopes(offline), "jti": jtiOf(t, handler, first.AccessToken),
					}),
					informed("tokens issued", logLine{
						"grant_type": "refresh_token", "client_id": "rp", "subject": aliceSubject,
						"scopes": scopes("openid"), "jti": jtiOf(t, handler, second.AccessToken),
					}),
				}, nil
			},
		},
		{
			name: "tokens_issued_for_a_Resource_Server",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				set := url.Values{"scope": {"openid orders:read"}, "resource": {ordersServer}}
				form := codeForm(code(t, handler, requestWith(set)))
				log.take(t)
				tokens := tokenResponseOf(t, tokenRequest(t, handler, "rp", rpSecret, form))
				return []logLine{informed("tokens issued", logLine{
					"grant_type": "authorization_code", "client_id": "rp", "subject": aliceSubject,
					"scopes": scopes("orders:read"), "jti": jtiOf(t, handler, tokens.AccessToken),
				})}, nil
			},
		},
		{
			name: "token_issued_to_a_machine_Client",
			run: func(t *testing.T, handler http.Handler, _ *logBuffer) ([]logLine, error) {
				t.Helper()
				tokens := tokenResponseOf(t, tokenRequest(t, handler, "batch", batchSecret, clientCredentialsForm(ordersServer, "orders:read")))
				return []logLine{informed("tokens issued", logLine{
					"grant_type": "client_credentials", "client_id": "batch",
					"scopes": scopes("orders:read"), "jti": jtiOf(t, handler, tokens.AccessToken),
				})}, nil
			},
		},
		{
			name: "access_token_revoked_once",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				tokens := rpNoPKCE.offlineTokens(t, handler, "", nil)
				log.take(t)
				for range 2 {
					if diff := revocationDiff(rpNoPKCE.revoke(t, handler, tokens.AccessToken, "")); diff != "" {
						return nil, fmt.Errorf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
					}
				}
				return []logLine{informed("access token revoked", logLine{
					"client_id": "rp", "subject": aliceSubject, "scopes": scopes(offline), "jti": jtiOf(t, handler, tokens.AccessToken),
				})}, nil
			},
		},
		{
			name: "refresh_token_revoked_once",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				tokens := rpNoPKCE.offlineTokens(t, handler, "", nil)
				log.take(t)
				for range 2 {
					if diff := revocationDiff(rpNoPKCE.revoke(t, handler, tokens.RefreshToken, "")); diff != "" {
						return nil, fmt.Errorf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
					}
				}
				return []logLine{informed("refresh token revoked", logLine{"client_id": "rp", "subject": aliceSubject, "scopes": scopes(offline)})}, nil
			},
		},
		{
			name: "revocation_of_nothing",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				tokens := rpNoPKCE.offlineTokens(t, handler, "", nil)
				log.take(t)
				if diff := revocationDiff(rpNoPKCE.revoke(t, handler, "unknown", "")); diff != "" {
					return nil, fmt.Errorf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
				}
				other := revocationAuth{basic: credentials{"other", otherSecret}}
				for _, token := range []string{tokens.AccessToken, tokens.RefreshToken} {
					if diff := jsonErrorDiff(other.send(t, handler, token), http.StatusBadRequest, "invalid_request"); diff != "" {
						return nil, fmt.Errorf("revocation by another Client: response mismatch (-want +got):\n%s", diff)
					}
				}
				return nil, nil
			},
		},
		{
			name: "code_replayed",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				form := codeForm(code(t, handler, authorizationParams()))
				tokenResponseOf(t, tokenRequest(t, handler, "rp", rpSecret, form))
				log.take(t)
				// With another redirect URI, it is no valid replay, and
				// revokes nothing.
				invalid := maps.Clone(form)
				invalid.Set("redirect_uri", rpQueryRedirectURI)
				for _, f := range []url.Values{invalid, form} {
					if diff := jsonErrorDiff(tokenRequest(t, handler, "rp", rpSecret, f), http.StatusBadRequest, "invalid_grant"); diff != "" {
						return nil, fmt.Errorf("code presented again: response mismatch (-want +got):\n%s", diff)
					}
				}
				return []logLine{warned("authorization code replayed", logLine{"client_id": "rp", "subject": aliceSubject})}, nil
			},
		},
		{
			// The wrong verifier uses the code up, and issues nothing.
			name: "code_presented_again_after_a_wrong_verifier",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				params := authorizationParams()
				withPKCE(params)
				issued := code(t, handler, params)
				log.take(t)
				for _, verifier := range []string{wrongVerifier, pkceVerifier} {
					if diff := jsonErrorDiff(rpPKCE.redeem(t, handler, rpPKCE.form(issued, verifier)), http.StatusBadRequest, "invalid_grant"); diff != "" {
						return nil, fmt.Errorf("code_verifier %q: response mismatch (-want +got):\n%s", verifier, diff)
					}
				}
				return []logLine{warned("authorization code replayed", logLine{"client_id": "rp", "subject": aliceSubject})}, nil
			},
		},
		{
			name: "refresh_token_reused",
			run: func(t *testing.T, handler http.Handler, log *logBuffer) ([]logLine, error) {
				t.Helper()
				tokens := rpNoPKCE.offlineTokens(t, handler, "", nil)
				tokenResponseOf(t, rpNoPKCE.refresh(t, handler, tokens.RefreshToken, ""))
				log.take(t)
				if diff := jsonErrorDiff(rpNoPKCE.refresh(t, handler, tokens.RefreshToken, ""), http.StatusBadRequest, "invalid_grant"); diff != "" {
					return nil, fmt.Errorf("refresh token presented again: response mismatch (-want +got):\n%s", diff)
				}
				return []logLine{warned("refresh token reused", logLine{"client_id": "rp", "subject": aliceSubject})}, nil
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			handler, log := newLoggedHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)), machineRegistry(t))
			want, err := tt.run(t, handler, log)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, log.take(t)); diff != "" {
				t.Errorf("log mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// A failed Client authentication is logged with the method the request
// tried and the endpoint, and with the Client it named only if that is
// registered. It is not parallel, since its subtests share the log and so
// run one at a time.
func TestClientAuthenticationFailureLogged(t *testing.T) {
	k := jwtKey(jose.RS256)
	assertion := func(set map[string]any) url.Values {
		claims := assertionClaims()
		maps.Copy(claims, set)
		return url.Values{"client_assertion_type": {jwtBearer}, "client_assertion": {signAssertion(t, k.alg, k.key, k.kid, claims)}}
	}
	replayed := assertion(nil)
	const basic, post, jwt = "client_secret_basic", "client_secret_post", "private_key_jwt"
	tests := []struct {
		name       string
		header     string      // Authorization, if any
		basic      credentials // of HTTP Basic authentication, if any
		body       url.Values
		wantClient string // "" for none
		wantMethod string
	}{
		{name: "wrong_secret_by_Basic", basic: credentials{"rp", otherSecret}, wantClient: "rp", wantMethod: basic},
		{name: "unregistered_Client_by_Basic", basic: credentials{"nobody", otherSecret}, wantMethod: basic},
		{name: "Client_of_another_method_by_Basic", basic: credentials{"post", postSecret}, wantClient: "post", wantMethod: basic},
		{name: "another_scheme", header: "Bearer x", wantMethod: basic},
		{name: "another_scheme_with_client_id", header: "Bearer x", body: url.Values{"client_id": {"rp"}}, wantClient: "rp", wantMethod: basic},
		{name: "Basic_not_form_encoded", header: "Basic JTp4", wantMethod: basic}, // %:x
		{name: "wrong_secret_in_the_body", body: url.Values{"client_id": {"post"}, "client_secret": {rpSecret}}, wantClient: "post", wantMethod: post},
		{name: "unregistered_Client_in_the_body", body: url.Values{"client_id": {"nobody"}, "client_secret": {rpSecret}}, wantMethod: post},
		{name: "expired_assertion", body: assertion(map[string]any{"exp": 1}), wantClient: "jwt", wantMethod: jwt},
		{name: "assertion_of_an_unregistered_Client", body: assertion(map[string]any{"iss": "nobody", "sub": "nobody"}), wantMethod: jwt},
		{name: "assertion_naming_a_Client_of_another_method", body: assertion(map[string]any{"iss": "rp", "sub": "rp"}), wantClient: "rp", wantMethod: jwt},
		{name: "assertion_signed_with_another_key", body: url.Values{"client_assertion_type": {jwtBearer}, "client_assertion": {signAssertion(t, jose.PS256, k.key, k.kid, assertionClaims())}}, wantClient: "jwt", wantMethod: jwt},
		{name: "malformed_assertion_with_client_id", body: url.Values{"client_id": {"jwt"}, "client_assertion_type": {jwtBearer}, "client_assertion": {"x"}}, wantClient: "jwt", wantMethod: jwt},
		{name: "assertion_without_its_type", body: url.Values{"client_assertion": {"x"}}, wantMethod: jwt},
		{name: "replayed_assertion", body: replayed, wantClient: "jwt", wantMethod: jwt},
		{name: "assertion_and_Basic", basic: credentials{"rp", rpSecret}, body: assertion(nil), wantMethod: jwt},
		{name: "confidential_Client_without_credentials", body: url.Values{"client_id": {"rp"}}, wantClient: "rp", wantMethod: "none"},
		{name: "no_Client", wantMethod: "none"},
	}
	endpoints := []struct {
		name   string
		logged string
		path   string
		form   url.Values
	}{
		{name: "token_endpoint", logged: "token endpoint", path: tokenPath, form: codeForm("x")},
		{name: "revocation_endpoint", logged: "revocation endpoint", path: revocationPath, form: revocationForm("x", "")},
	}
	handler, log := newLoggedHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)), flowRegistry(t))
	// The assertion authenticates once, here.
	form := revocationForm("x", "")
	maps.Copy(form, replayed)
	if diff := revocationDiff((&browser{t: t, handler: handler}).do(newFormRequest(t, revocationPath, form))); diff != "" {
		t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
	}

	for _, endpoint := range endpoints {
		for _, tt := range tests {
			t.Run(endpoint.name+"_"+tt.name, func(t *testing.T) {
				form := maps.Clone(endpoint.form)
				maps.Copy(form, tt.body)
				req := newFormRequest(t, endpoint.path, form)
				if tt.basic.id != "" {
					req.SetBasicAuth(url.QueryEscape(tt.basic.id), url.QueryEscape(tt.basic.secret))
				} else if tt.header != "" {
					req.Header.Set("Authorization", tt.header)
				}
				log.take(t)
				if diff := jsonErrorDiff((&browser{t: t, handler: handler}).do(req), http.StatusUnauthorized, "invalid_client"); diff != "" {
					t.Errorf("POST %s response mismatch (-want +got):\n%s", endpoint.path, diff)
				}
				attrs := logLine{"auth_method": tt.wantMethod, "endpoint": endpoint.logged}
				if tt.wantClient != "" {
					attrs["client_id"] = tt.wantClient
				}
				if diff := cmp.Diff([]logLine{warned("client authentication failed", attrs)}, log.take(t)); diff != "" {
					t.Errorf("log mismatch (-want +got):\n%s", diff)
				}
			})
		}
	}
}

// A login that comes too soon is logged with how long it had to wait, and
// the End-User who has the username, if one does; it is not logged as
// failed, since its password is not checked.
func TestLoginThrottledLogged(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
	synctest.Test(t, func(t *testing.T) {
		handler, log := newLoggedHandler(t, postgrestest.Open(t, databaseURL), flowRegistry(t))
		for username, attrs := range map[string]logLine{"alice": {"subject": aliceSubject}, "mallory": {}} {
			b := &browser{t: t, handler: handler}
			for range 5 {
				b.login(username, "wrong", nil)
			}
			log.take(t)
			b.login(username, alicePassword, nil)
			attrs["wait_seconds"] = 1.0 // as encoding/json decodes a number
			if diff := cmp.Diff([]logLine{warned("login throttled", attrs)}, log.take(t)); diff != "" {
				t.Errorf("sixth login as %q: log mismatch (-want +got):\n%s", username, diff)
			}
		}
	})
}

// What PostgreSQL fails to record has not happened, so it is logged as an
// error of pulsar's own and as no security event.
func TestFailedChangeNotLoggedAsEvent(t *testing.T) {
	t.Parallel()

	login := func(t *testing.T, handler http.Handler) func() response {
		t.Helper()
		return func() response { return (&browser{t: t, handler: handler}).login("alice", alicePassword, nil) }
	}
	logout := func(t *testing.T, handler http.Handler) func() response {
		t.Helper()
		b := &browser{t: t, handler: handler}
		b.login("alice", alicePassword, nil)
		page := b.logout(http.MethodGet, nil)
		return func() response { return b.answerLogout(page, confirmLogout) }
	}
	decide := func(decision string) func(t *testing.T, handler http.Handler) func() response {
		return func(t *testing.T, handler http.Handler) func() response {
			t.Helper()
			b := &browser{t: t, handler: handler}
			page := b.signIn(b.authorize(http.MethodGet, authorizationParams()))
			return func() response { return b.decide(page, decision) }
		}
	}
	redeemCode := func(times int) func(t *testing.T, handler http.Handler) func() response {
		return func(t *testing.T, handler http.Handler) func() response {
			t.Helper()
			form := codeForm(code(t, handler, authorizationParams()))
			send := func() response { return tokenRequest(t, handler, "rp", rpSecret, form) }
			for range times {
				tokenResponseOf(t, send())
			}
			return send
		}
	}
	assertion := func(t *testing.T, handler http.Handler) func() response {
		t.Helper()
		k := jwtKey(jose.ES256)
		form := jwtForm(code(t, handler, clientParams("jwt", jwtRedirectURI)), signAssertion(t, k.alg, k.key, k.kid, assertionClaims()))
		return func() response { return postTokenRequest(t, handler, form) }
	}
	refresh := func(times int) func(t *testing.T, handler http.Handler) func() response {
		return func(t *testing.T, handler http.Handler) func() response {
			t.Helper()
			token := rpNoPKCE.offlineTokens(t, handler, "", nil).RefreshToken
			send := func() response { return rpNoPKCE.refresh(t, handler, token, "") }
			for range times {
				tokenResponseOf(t, send())
			}
			return send
		}
	}
	revoke := func(token func(tokenResponse) string) func(t *testing.T, handler http.Handler) func() response {
		return func(t *testing.T, handler http.Handler) func() response {
			t.Helper()
			tokens := rpNoPKCE.offlineTokens(t, handler, "", nil)
			return func() response { return rpNoPKCE.revoke(t, handler, token(tokens), "") }
		}
	}
	tests := []struct {
		name string
		// setUp takes the steps before the one that fails, and returns a
		// func that sends the request whose step fails.
		setUp     func(t *testing.T, handler http.Handler) (send func() response)
		op, table string // the statement that fails
		wantMsg   string
	}{
		{name: "login", setUp: login, op: "INSERT", table: "login_sessions", wantMsg: "login page"},
		{name: "logout", setUp: logout, op: "DELETE", table: "login_sessions", wantMsg: "logout"},
		{name: "consent_allowed", setUp: decide("allow"), op: "INSERT", table: "consents", wantMsg: "authorization endpoint"},
		{name: "consent_denied", setUp: decide("deny"), op: "UPDATE", table: "login_sessions", wantMsg: "consent form"},
		{name: "code_redeemed", setUp: redeemCode(0), op: "INSERT", table: "access_tokens", wantMsg: "token endpoint"},
		{name: "client_assertion", setUp: assertion, op: "INSERT", table: "client_assertions", wantMsg: "token endpoint"},
		{name: "code_replayed", setUp: redeemCode(1), op: "DELETE", table: "access_tokens", wantMsg: "token endpoint"},
		{name: "refresh", setUp: refresh(0), op: "INSERT", table: "access_tokens", wantMsg: "token endpoint"},
		{name: "refresh_token_reused", setUp: refresh(1), op: "DELETE", table: "access_tokens", wantMsg: "token endpoint"},
		{
			name: "access_token_revoked", setUp: revoke(func(r tokenResponse) string { return r.AccessToken }),
			op: "DELETE", table: "access_tokens", wantMsg: "revocation endpoint",
		},
		{
			name: "refresh_token_revoked", setUp: revoke(func(r tokenResponse) string { return r.RefreshToken }),
			op: "DELETE", table: "access_tokens", wantMsg: "revocation endpoint",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			databaseURL := postgrestest.NewDatabase(t)
			handler, log := newLoggedHandler(t, postgrestest.Open(t, databaseURL), flowRegistry(t))
			send := tt.setUp(t, handler)
			log.take(t)
			postgrestest.FailOn(t, databaseURL, tt.op, tt.table)
			send()
			got := log.take(t)
			for _, line := range got {
				delete(line, "error")
			}
			if diff := cmp.Diff([]logLine{event("ERROR", tt.wantMsg, nil)}, got); diff != "" {
				t.Errorf("log mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// secretParams are the parameters, of a request, a redirect or a token
// response, whose values must never be logged (docs/research/logging.md,
// "What must never be logged").
var secretParams = []string{
	"code", "access_token", "refresh_token", "id_token", "token", "id_token_hint",
	"client_secret", "client_assertion", "password", "username", "login_hint",
	"code_verifier", "state", "nonce",
}

// secretCollector passes requests on to handler, and collects every value
// that must never be logged from them and their responses, by where it was
// found.
type secretCollector struct {
	t       *testing.T
	handler http.Handler
	values  map[string]map[string]bool
}

func (c *secretCollector) add(kind, value string) {
	if value == "" {
		return
	}
	if c.values[kind] == nil {
		c.values[kind] = make(map[string]bool)
	}
	c.values[kind][value] = true
}

func (c *secretCollector) addParams(params url.Values) {
	for _, name := range secretParams {
		for _, v := range params[name] {
			c.add(name, v)
		}
	}
}

func (c *secretCollector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	form, err := url.ParseQuery(string(body))
	if err != nil {
		c.t.Fatal(err)
	}
	c.addParams(form)
	c.addParams(r.URL.Query())
	if _, credentials, ok := strings.Cut(r.Header.Get("Authorization"), " "); ok {
		c.add("Authorization", credentials)
	}
	if _, pass, ok := r.BasicAuth(); ok {
		secret, err := url.QueryUnescape(pass)
		if err != nil {
			c.t.Fatal(err)
		}
		c.add("client_secret", secret)
	}
	for _, cookie := range r.Cookies() {
		c.add("Cookie", cookie.Value)
	}

	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, r)
	resp := rec.Result()
	defer resp.Body.Close() //nolint:errcheck // A recorder's body cannot fail to close.
	for _, cookie := range resp.Cookies() {
		c.add("Set-Cookie", cookie.Value)
	}
	if u, err := resp.Location(); err == nil {
		c.addParams(u.Query())
	}
	var members map[string]any
	if json.Unmarshal(rec.Body.Bytes(), &members) == nil {
		for _, name := range secretParams {
			if v, ok := members[name].(string); ok {
				c.add(name, v)
			}
		}
	}

	maps.Copy(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(rec.Body.Bytes()) // The writer is another recorder's.
}

// The logout confirmed twice at once, as by a double click, ends one Login
// Session, and is logged once: the request that finds it already ended logs
// nothing.
func TestLogoutConfirmedTwiceAtOnceLoggedOnce(t *testing.T) {
	t.Parallel()

	pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
	handler, log := newLoggedHandler(t, pool, flowRegistry(t))
	b := &browser{t: t, handler: handler}
	b.login("alice", alicePassword, nil)
	page := b.logout(http.MethodGet, nil)
	log.take(t)
	confirm := func(b *browser) response { return b.answerLogout(page, confirmLogout) }
	for _, resp := range b.atOnce(pool, lockLoginSessionRows, confirm, confirm) {
		if got, want := outcome(t, resp), signedOut; got != want {
			t.Errorf("logout confirmed twice at once: outcome = %q, want %q", got, want)
		}
	}
	want := []logLine{informed("logged out", logLine{"subject": aliceSubject})}
	if diff := cmp.Diff(want, log.take(t)); diff != "" {
		t.Errorf("log of a logout confirmed twice at once mismatch (-want +got):\n%s", diff)
	}
}

// No value that gives access, and nothing an End-User typed, is ever
// logged: not by a login, a consent, a code exchange, a refresh, a
// revocation, a request to UserInfo or a logout, nor by the failures of
// each that this test causes, some of them PostgreSQL's. The values looked
// for are those the requests and responses of this test carried.
func TestNoSecretLogged(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.NewDatabase(t)
	handler, log := newLoggedHandler(t, postgrestest.Open(t, databaseURL), machineRegistry(t))
	c := &secretCollector{t: t, handler: handler, values: make(map[string]map[string]bool)}
	send := func(method, path string, form url.Values) response {
		return (&browser{t: t, handler: c}).send(method, path, form)
	}

	// Logins: a password typed as the username; a username, and its
	// password, that is wrong, until pulsar makes it wait; and a right one,
	// submitted from another site.
	b := &browser{t: t, handler: c}
	b.login("hunter2 typed as the username", "an empty mind", nil)
	for range 10 {
		if b.login("bob", "not bob's password", nil).status == http.StatusTooManyRequests {
			break
		}
	}
	b.login("alice", alicePassword, crossSite)

	// Authorization, by an End-User who logs in, denies, and then allows.
	params := authorizationParams()
	params.Set("scope", "openid offline_access")
	params.Set("prompt", "consent")
	params.Set("login_hint", "alice's hint")
	withPKCE(params)
	consent := b.signIn(b.authorize(http.MethodGet, params))
	b.decide(consent, "deny")
	b.submitConsent(parseConsentPage(t, consent), url.Values{"decision": {"allow"}}, crossSite)
	callback := location(t, b.decide(b.authorize(http.MethodGet, params), "allow"))
	codeOf := func(resp response) string { return location(t, resp).Query().Get("code") }

	// The code: with a wrong verifier, after which another is needed;
	// redeemed; and replayed.
	wrong := rpPKCE.form(callback.Query().Get("code"), wrongVerifier)
	rpPKCE.redeem(t, c, wrong)
	form := rpPKCE.form(codeOf(b.decide(b.authorize(http.MethodGet, params), "allow")), pkceVerifier)
	replayed := tokenResponseOf(t, rpPKCE.redeem(t, c, form))
	rpPKCE.redeem(t, c, form)
	rpPKCE.refresh(t, c, replayed.RefreshToken, "")

	// Refresh tokens: redeemed, reused and revoked; and access tokens, at
	// UserInfo and revoked.
	offline := func() tokenResponse {
		resp := b.decide(b.authorize(http.MethodGet, params), "allow")
		return tokenResponseOf(t, rpPKCE.redeem(t, c, rpPKCE.form(codeOf(resp), pkceVerifier)))
	}
	first := offline()
	second := tokenResponseOf(t, rpPKCE.refresh(t, c, first.RefreshToken, ""))
	userInfo(t, c, getHeader, second.AccessToken)
	rpPKCE.refresh(t, c, first.RefreshToken, "")
	userInfo(t, c, postBody, second.AccessToken)
	third := offline()
	rpPKCE.mustRevoke(t, c, third.AccessToken, "")
	rpPKCE.mustRevoke(t, c, third.RefreshToken, "")

	// Clients that authenticate, and fail to, by each method.
	tokenRequest(t, c, "rp", "not rp's secret", form)
	tokenResponseOf(t, tokenRequest(t, c, "batch", batchSecret, clientCredentialsForm(ordersServer, "orders:read")))
	postForm := clientCredentialsForm(ordersServer, "orders:read")
	postForm.Set("client_id", "batch-post")
	postForm.Set("client_secret", batchPostSecret)
	tokenResponseOf(t, send(http.MethodPost, tokenPath, postForm))
	postForm.Set("client_secret", "not batch-post's secret")
	send(http.MethodPost, tokenPath, postForm)
	jwtForm := clientCredentialsForm(ordersServer, "orders:read")
	jwtForm.Set("client_assertion_type", jwtBearer)
	jwtForm.Set("client_assertion", batchJWTAssertion(t))
	tokenResponseOf(t, send(http.MethodPost, tokenPath, jwtForm))
	send(http.MethodPost, tokenPath, jwtForm)

	// Failures of PostgreSQL, whose errors are logged.
	last := offline()
	for _, f := range []struct {
		op, table string
		send      func()
	}{
		{"INSERT", "login_sessions", func() { (&browser{t: t, handler: c}).login("alice", alicePassword, nil) }},
		{"INSERT", "authorization_codes", func() { b.decide(b.authorize(http.MethodGet, params), "allow") }},
		{"INSERT", "refresh_tokens", func() { rpPKCE.refresh(t, c, last.RefreshToken, "") }},
		{"DELETE", "access_tokens", func() { rpPKCE.revoke(t, c, last.AccessToken, "") }},
		{"INSERT", "client_assertions", func() {
			jwtForm.Set("client_assertion", batchJWTAssertion(t))
			send(http.MethodPost, tokenPath, jwtForm)
		}},
	} {
		restore := postgrestest.FailOn(t, databaseURL, f.op, f.table)
		f.send()
		restore()
	}

	// Logout, with an ID token as the hint.
	logout := b.logout(http.MethodGet, url.Values{"id_token_hint": {last.IDToken}, "post_logout_redirect_uri": {rpSignedOutURI}, "state": {"the logout's state"}})
	b.answerLogout(logout, confirmLogout)

	// Every kind of value was carried, so that finding none in the log
	// means that none is logged.
	wantKinds := append(slices.Clone(secretParams), "Authorization", "Cookie", "Set-Cookie")
	slices.Sort(wantKinds)
	if diff := cmp.Diff(wantKinds, slices.Sorted(maps.Keys(c.values))); diff != "" {
		t.Errorf("kinds of value the requests and responses carried mismatch (-want +got):\n%s", diff)
	}
	logged := log.buf.String()
	for kind, values := range c.values {
		for v := range values {
			quoted, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			for _, form := range []string{v, url.QueryEscape(v), strings.Trim(string(quoted), `"`)} {
				if strings.Contains(logged, form) {
					t.Errorf("the log holds a %s, %q", kind, form)
				}
			}
		}
	}
	// And every event was logged that this test's steps lead to: all that
	// docs/operations.md lists, but for the signing key's.
	messages := make(map[string]bool)
	for _, line := range log.take(t) {
		if line[slog.LevelKey] != "ERROR" {
			messages[line[slog.MessageKey].(string)] = true
		}
	}
	wantMessages := []string{
		"access token revoked", "authorization code replayed", "client authentication failed", "consent allowed", "consent denied",
		"cross-origin form refused", "logged out", "login failed", "login succeeded", "login throttled",
		"refresh token reused", "refresh token revoked", "tokens issued",
	}
	if diff := cmp.Diff(wantMessages, slices.Sorted(maps.Keys(messages))); diff != "" {
		t.Errorf("events logged mismatch (-want +got):\n%s", diff)
	}
}
