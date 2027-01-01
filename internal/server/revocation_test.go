package server

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/google/go-cmp/cmp"

	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

// revocationPath is the path of the revocation endpoint under loginIssuer.
const revocationPath = "/tenant/revoke"

// newRevocationRequest returns a revocation request with form, from
// clientID with secret by HTTP Basic authentication, or without an
// Authorization header if clientID is "".
func newRevocationRequest(t *testing.T, clientID, secret string, form url.Values) *http.Request {
	t.Helper()
	return newRevocationRequestWithBody(t, clientID, secret, form.Encode())
}

// newRevocationRequestWithBody is newRevocationRequest with body, as it
// is, for its form-encoded body.
func newRevocationRequestWithBody(t *testing.T, clientID, secret, body string) *http.Request {
	t.Helper()
	req := newFormRequestWithBody(t, revocationPath, body)
	if clientID != "" {
		req.SetBasicAuth(url.QueryEscape(clientID), url.QueryEscape(secret))
	}
	return req
}

// revocationForm returns the form of a revocation request for token, with
// hint as its token_type_hint unless it is "".
func revocationForm(token, hint string) url.Values {
	form := url.Values{"token": {token}}
	if hint != "" {
		form.Set("token_type_hint", hint)
	}
	return form
}

// revocationRequest returns a revocation request from the Client for
// token, with hint as its token_type_hint unless it is "".
func (c pkceClient) revocationRequest(t *testing.T, token, hint string) *http.Request {
	t.Helper()
	form := revocationForm(token, hint)
	if c.basic.id == "" {
		form.Set("client_id", c.clientID)
	}
	return newRevocationRequest(t, c.basic.id, c.basic.secret, form)
}

// revoke sends the Client's revocationRequest.
func (c pkceClient) revoke(t *testing.T, handler http.Handler, token, hint string) response {
	t.Helper()
	b := &browser{t: t, handler: handler}
	return b.do(c.revocationRequest(t, token, hint))
}

// revocationDiff returns how resp differs from a successful revocation
// response, 200 with an empty body, which no cache may keep, or "" if it does
// not.
func revocationDiff(resp response) string {
	type revocation struct {
		Status int
		Body   string
		Header map[string]string
	}
	want := revocation{Status: http.StatusOK, Header: map[string]string{"Cache-Control": "no-store", "Pragma": "no-cache"}}
	return cmp.Diff(want, revocation{Status: resp.status, Body: resp.body, Header: headers(resp.header, want.Header)})
}

// mustRevoke revokes token by the Client's revocationRequest, failing the
// test if that does not succeed.
func (c pkceClient) mustRevoke(t *testing.T, handler http.Handler, token, hint string) {
	t.Helper()
	if diff := revocationDiff(c.revoke(t, handler, token, hint)); diff != "" {
		t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
	}
}

// REQ-REVOKE-1, REQ-REVOKE-2, REQ-REVOKE-5, REQ-REVOKE-6, REQ-REVOKE-8,
// REQ-REVOKE-9, REQ-REVOKE-10, REQ-REVOKE-11, REQ-REVOKE-14: a
// confidential or a public Client revokes one of its refresh tokens, the
// newest or one already redeemed, with any token_type_hint, a wrong or an
// unknown one included, and gets 200 with an empty body. The whole Refresh
// Token Family is revoked: its newest refresh token is refused, and
// UserInfo refuses every access token issued in it.
func TestRevokeRefreshToken(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tests := []struct {
		name     string
		client   pkceClient
		verifier string
		revoked  int // which refresh token is revoked: 0 for the code's, 1 for the newest
		hint     string
	}{
		{name: "confidential_Client_newest_no_hint", client: rpNoPKCE, revoked: 1},
		{name: "confidential_Client_newest_hint_refresh_token", client: rpNoPKCE, revoked: 1, hint: "refresh_token"},
		{name: "confidential_Client_newest_hint_access_token", client: rpNoPKCE, revoked: 1, hint: "access_token"},
		{name: "confidential_Client_newest_unknown_hint", client: rpNoPKCE, revoked: 1, hint: "id_token"},
		{name: "confidential_Client_already_redeemed", client: rpNoPKCE, revoked: 0},
		{name: "public_Client_newest", client: publicPKCE, verifier: pkceVerifier, revoked: 1},
		{name: "public_Client_hint_access_token", client: publicPKCE, verifier: pkceVerifier, revoked: 1, hint: "access_token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			first := tt.client.offlineTokens(t, handler, tt.verifier, nil)
			second := tokenResponseOf(t, tt.client.refresh(t, handler, first.RefreshToken, ""))
			refreshTokens := []string{first.RefreshToken, second.RefreshToken}
			accessTokens := []string{first.AccessToken, second.AccessToken}
			if diff := userInfoDiff(claimsOf(), userInfos(t, handler, accessTokens)...); diff != "" {
				t.Errorf("UserInfo before the revocation response mismatch (-want +got):\n%s", diff)
			}

			if diff := revocationDiff(tt.client.revoke(t, handler, refreshTokens[tt.revoked], tt.hint)); diff != "" {
				t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
			}
			if diff := revokedDiff(tt.client.refresh(t, handler, second.RefreshToken, ""), userInfos(t, handler, accessTokens)...); diff != "" {
				t.Errorf("requests with the tokens of the revoked Refresh Token Family mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// REQ-REVOKE-1, REQ-REVOKE-5, REQ-REVOKE-8, REQ-REVOKE-9, REQ-REVOKE-10:
// a confidential or a public Client revokes one of its
// access tokens, with any token_type_hint, a wrong one included, and gets
// 200. UserInfo refuses that token from then on, and nothing else is
// revoked: UserInfo accepts the family's other access token, and the
// family's refresh token is still redeemed.
func TestRevokeAccessToken(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tests := []struct {
		name     string
		client   pkceClient
		verifier string
		hint     string
	}{
		{name: "confidential_Client_no_hint", client: rpNoPKCE},
		{name: "confidential_Client_hint_access_token", client: rpNoPKCE, hint: "access_token"},
		{name: "confidential_Client_hint_refresh_token", client: rpNoPKCE, hint: "refresh_token"},
		{name: "public_Client_hint_access_token", client: publicPKCE, verifier: pkceVerifier, hint: "access_token"},
		{name: "public_Client_hint_refresh_token", client: publicPKCE, verifier: pkceVerifier, hint: "refresh_token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			first := tt.client.offlineTokens(t, handler, tt.verifier, nil)
			second := tokenResponseOf(t, tt.client.refresh(t, handler, first.RefreshToken, ""))

			if diff := revocationDiff(tt.client.revoke(t, handler, first.AccessToken, tt.hint)); diff != "" {
				t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
			}
			if diff := userInfoErrorDiff(userInfo(t, handler, getHeader, first.AccessToken), http.StatusUnauthorized, "invalid_token"); diff != "" {
				t.Errorf("UserInfo with the revoked access token response mismatch (-want +got):\n%s", diff)
			}
			if diff := userInfoDiff(claimsOf(), userInfo(t, handler, getHeader, second.AccessToken)); diff != "" {
				t.Errorf("UserInfo after another is revoked response mismatch (-want +got):\n%s", diff)
			}
			if _, err := readTokenResponse(tt.client.refresh(t, handler, second.RefreshToken, "")); err != nil {
				t.Errorf("POST %s with the refresh token after an access token is revoked: %v", tokenPath, err)
			}
		})
	}
}

// REQ-REVOKE-5, REQ-REVOKE-10: a token pulsar does not know, an ID token,
// and a refresh token or access token already revoked each get 200 with an
// empty body, whatever the token_type_hint, so that a Client retrying a
// revocation whose response it lost succeeds.
func TestRevokeInvalidToken(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tests := []struct {
		name string
		// token returns the token revoked, given tokens issued to rp with
		// offline access, after revoking whatever it needs to first.
		token func(t *testing.T, tokens tokenResponse) string
	}{
		{name: "unknown", token: func(*testing.T, tokenResponse) string { return "unknown" }},
		{name: "ID_token", token: func(_ *testing.T, tokens tokenResponse) string { return tokens.IDToken }},
		{
			name: "refresh_token_already_revoked",
			token: func(t *testing.T, tokens tokenResponse) string {
				t.Helper()
				rpNoPKCE.mustRevoke(t, handler, tokens.RefreshToken, "")
				return tokens.RefreshToken
			},
		},
		{
			name: "access_token_already_revoked",
			token: func(t *testing.T, tokens tokenResponse) string {
				t.Helper()
				rpNoPKCE.mustRevoke(t, handler, tokens.AccessToken, "")
				return tokens.AccessToken
			},
		},
		{
			name: "access_token_revoked_with_its_family",
			token: func(t *testing.T, tokens tokenResponse) string {
				t.Helper()
				rpNoPKCE.mustRevoke(t, handler, tokens.RefreshToken, "")
				return tokens.AccessToken
			},
		},
	}
	for _, tt := range tests {
		for _, hint := range []string{"", "refresh_token", "access_token"} {
			name := tt.name + "_without_hint"
			if hint != "" {
				name = tt.name + "_hint_" + hint
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				token := tt.token(t, rpNoPKCE.offlineTokens(t, handler, "", nil))
				if diff := revocationDiff(rpNoPKCE.revoke(t, handler, token, hint)); diff != "" {
					t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
				}
			})
		}
	}
}

// REQ-REVOKE-7, REQ-REVOKE-10: an access token that has expired, and a
// refresh token whose Refresh Token Family has ended, before and after the
// family is deleted, are invalid, and each gets 200, whether the Client
// they were issued to or another Client presents them: expiry is checked
// before the Client, so that the answer does not depend on when the
// periodic deletion runs.
func TestRevokeExpiredToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		auth revocationAuth
	}{
		{name: "by_its_own_Client", auth: revocationAuth{basic: credentials{"rp", rpSecret}}},
		{name: "by_another_Client", auth: revocationAuth{basic: credentials{"other", otherSecret}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
			synctest.Test(t, func(t *testing.T) {
				pool := postgrestest.Open(t, databaseURL)
				handler := newFlowHandler(t, pool)
				tokens := rpNoPKCE.offlineTokens(t, handler, "", nil)

				time.Sleep(10 * time.Minute)
				if diff := revocationDiff(tt.auth.send(t, handler, tokens.AccessToken)); diff != "" {
					t.Errorf("POST %s with an expired access token response mismatch (-want +got):\n%s", revocationPath, diff)
				}

				time.Sleep(30 * 24 * time.Hour)
				if diff := revocationDiff(tt.auth.send(t, handler, tokens.RefreshToken)); diff != "" {
					t.Errorf("POST %s with a refresh token whose family has ended response mismatch (-want +got):\n%s", revocationPath, diff)
				}
				deleteDue(t, pool)
				if diff := revocationDiff(tt.auth.send(t, handler, tokens.RefreshToken)); diff != "" {
					t.Errorf("POST %s with a refresh token whose family is deleted response mismatch (-want +got):\n%s", revocationPath, diff)
				}
			})
		})
	}
}

// REQ-REVOKE-7, REQ-REVOKE-10, REQ-AT-3, REQ-AT-7, REQ-AT-8: an access
// token signed by the OP's key whose claims UserInfo would refuse, for
// another iss, an aud without the issuer, no jti or no exp, is not one
// pulsar issued: it gets 200 even when its client_id names another Client,
// and nothing is revoked. One whose claims are valid is found: another
// Client's gets 400 and invalid_request, and the Client's own is revoked.
//
// Each token is forged from the claims of an access token issued to rp,
// with its jti, so that revoking it would revoke that one.
func TestRevokeAccessTokenClaims(t *testing.T) {
	t.Parallel()

	pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
	handler := newFlowHandler(t, pool)
	keys := loadedKeys(t, pool)
	set := func(name string, value any) func(map[string]any) {
		return func(c map[string]any) { setClaim(c, name, value) }
	}
	other := set("client_id", "other")
	tests := []struct {
		name    string
		edits   []func(map[string]any)
		status  int  // of the revocation
		revoked bool // whether UserInfo then refuses rp's access token
	}{
		{name: "another_iss", edits: []func(map[string]any){other, set("iss", "https://op.example")}, status: http.StatusOK},
		{name: "another_aud", edits: []func(map[string]any){other, set("aud", "https://rs.example")}, status: http.StatusOK},
		{name: "no_aud", edits: []func(map[string]any){other, set("aud", nil)}, status: http.StatusOK},
		{name: "no_jti", edits: []func(map[string]any){other, set("jti", nil)}, status: http.StatusOK},
		{name: "empty_jti", edits: []func(map[string]any){other, set("jti", "")}, status: http.StatusOK},
		{name: "no_exp", edits: []func(map[string]any){other, set("exp", nil)}, status: http.StatusOK},
		{name: "valid_another_Clients", edits: []func(map[string]any){other}, status: http.StatusBadRequest},
		{name: "valid_rps_own", status: http.StatusOK, revoked: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			accessToken := accessTokenOf(t, handler, "rp")
			claims := maps.Clone(verify(t, handler, accessToken).claims)
			for _, edit := range tt.edits {
				edit(claims)
			}
			resp := rpNoPKCE.revoke(t, handler, forge(t, keys, "at+jwt", claims), "")
			if tt.status == http.StatusOK {
				if diff := revocationDiff(resp); diff != "" {
					t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
				}
			} else if diff := jsonErrorDiff(resp, tt.status, "invalid_request"); diff != "" {
				t.Errorf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
			}
			if tt.revoked {
				if diff := userInfoErrorDiff(userInfo(t, handler, getHeader, accessToken), http.StatusUnauthorized, "invalid_token"); diff != "" {
					t.Errorf("UserInfo with the revoked access token response mismatch (-want +got):\n%s", diff)
				}
				return
			}
			if diff := userInfoDiff(claimsOf(aliceProfile), userInfo(t, handler, getHeader, accessToken)); diff != "" {
				t.Errorf("UserInfo after the revocation response mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// revocationAuth is how a revocation request authenticates its Client: the
// credentials it sends by HTTP Basic authentication, if any, and the
// parameters its form adds.
type revocationAuth struct {
	basic credentials
	form  func(t *testing.T) url.Values
}

// send sends a revocation request for token, authenticated as a says.
func (a revocationAuth) send(t *testing.T, handler http.Handler, token string) response {
	t.Helper()
	form := revocationForm(token, "")
	if a.form != nil {
		maps.Copy(form, a.form(t))
	}
	b := &browser{t: t, handler: handler}
	return b.do(newRevocationRequest(t, a.basic.id, a.basic.secret, form))
}

// formAuth returns a revocationAuth that adds params to the form.
func formAuth(params url.Values) revocationAuth {
	return revocationAuth{form: func(*testing.T) url.Values { return params }}
}

// assertionAuth returns a revocationAuth that authenticates jwt by a new
// client assertion.
func assertionAuth() revocationAuth {
	return revocationAuth{form: func(t *testing.T) url.Values {
		t.Helper()
		k := jwtKey(jose.RS256)
		return url.Values{"client_assertion_type": {jwtBearer}, "client_assertion": {signAssertion(t, k.alg, k.key, k.kid, assertionClaims())}}
	}}
}

// REQ-REVOKE-7, REQ-REVOKE-12, REQ-REVOKE-14, REQ-OAUTH-15: a refresh
// token or an access token presented by a Client other than the one it was
// issued to, whichever way that Client authenticates, is refused with 400
// and invalid_request, and nothing is revoked: the owner's refresh token
// is still redeemed, and UserInfo still accepts its access token.
func TestRevokeOtherClientsToken(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tests := []struct {
		name     string
		owner    pkceClient
		verifier string
		auth     revocationAuth // the other Client's
	}{
		{name: "by_client_secret_basic", owner: publicPKCE, verifier: pkceVerifier, auth: revocationAuth{basic: credentials{"rp", rpSecret}}},
		{name: "by_client_secret_basic_another_confidential_Client", owner: rpNoPKCE, auth: revocationAuth{basic: credentials{"other", otherSecret}}},
		{name: "by_client_secret_post", owner: rpNoPKCE, auth: formAuth(url.Values{"client_id": {"post"}, "client_secret": {postSecret}})},
		{name: "by_private_key_jwt", owner: rpNoPKCE, auth: assertionAuth()},
		{name: "as_a_public_Client", owner: rpNoPKCE, auth: formAuth(url.Values{"client_id": {"public"}})},
	}
	for _, tt := range tests {
		for _, kind := range []string{"refresh_token", "access_token"} {
			t.Run(tt.name+"_"+kind, func(t *testing.T) {
				t.Parallel()
				tokens := tt.owner.offlineTokens(t, handler, tt.verifier, nil)
				token := tokens.RefreshToken
				if kind == "access_token" {
					token = tokens.AccessToken
				}
				resp := tt.auth.send(t, handler, token)
				if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_request"); diff != "" {
					t.Errorf("POST %s with another Client's %s response mismatch (-want +got):\n%s", revocationPath, kind, diff)
				}
				if diff := userInfoDiff(claimsOf(), userInfo(t, handler, getHeader, tokens.AccessToken)); diff != "" {
					t.Errorf("UserInfo after another Client's revocation response mismatch (-want +got):\n%s", diff)
				}
				if _, err := readTokenResponse(tt.owner.refresh(t, handler, tokens.RefreshToken, "")); err != nil {
					t.Errorf("POST %s with the refresh token after another Client's revocation: %v", tokenPath, err)
				}
			})
		}
	}
}

// accessTokenOf returns an access token issued to the Client of
// flowRegistry whose client_id is clientID, from a code it redeems by its
// registered method.
func accessTokenOf(t *testing.T, handler http.Handler, clientID string) string {
	t.Helper()
	var resp response
	switch clientID {
	case "rp":
		resp = tokenRequest(t, handler, "rp", rpSecret, codeForm(code(t, handler, authorizationParams())))
	case "post":
		resp = postTokenRequest(t, handler, url.Values{
			"grant_type":    {"authorization_code"},
			"code":          {code(t, handler, clientParams("post", postRedirectURI))},
			"redirect_uri":  {postRedirectURI},
			"client_id":     {"post"},
			"client_secret": {postSecret},
		})
	case "jwt":
		k := jwtKey(jose.RS256)
		resp = postTokenRequest(t, handler, jwtForm(code(t, handler, clientParams("jwt", jwtRedirectURI)), signAssertion(t, k.alg, k.key, k.kid, assertionClaims())))
	case "public":
		resp = publicPKCE.redeem(t, handler, publicPKCE.form(publicPKCE.code(t, handler), pkceVerifier))
	default:
		t.Fatalf("accessTokenOf(%q): no such Client", clientID)
	}
	accessToken, _ := tokensOf(t, resp)
	return accessToken
}

// REQ-REVOKE-6, REQ-REVOKE-12, REQ-OAUTH-3, REQ-OAUTH-25, REQ-JWTAUTH-1,
// REQ-OAUTH-27: each Client revokes its access token by its registered
// method: client_secret_basic, client_secret_post, private_key_jwt, or,
// for a public Client, its client_id alone.
func TestRevocationClientAuthentication(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tests := []struct {
		clientID string
		auth     revocationAuth
	}{
		{clientID: "rp", auth: revocationAuth{basic: credentials{"rp", rpSecret}}},
		{clientID: "post", auth: formAuth(url.Values{"client_id": {"post"}, "client_secret": {postSecret}})},
		{clientID: "jwt", auth: assertionAuth()},
		{clientID: "public", auth: formAuth(url.Values{"client_id": {"public"}})},
	}
	for _, tt := range tests {
		t.Run(tt.clientID, func(t *testing.T) {
			t.Parallel()
			accessToken := accessTokenOf(t, handler, tt.clientID)
			if diff := revocationDiff(tt.auth.send(t, handler, accessToken)); diff != "" {
				t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
			}
			if diff := userInfoErrorDiff(userInfo(t, handler, getHeader, accessToken), http.StatusUnauthorized, "invalid_token"); diff != "" {
				t.Errorf("UserInfo with %s's revoked access token response mismatch (-want +got):\n%s", tt.clientID, diff)
			}
		})
	}
}

// REQ-REVOKE-6, REQ-REVOKE-12, REQ-REVOKE-14, REQ-OAUTH-14, REQ-OAUTH-24,
// REQ-OAUTH-26, REQ-OAUTH-27, REQ-ASSERT-2: a revocation request whose
// Client fails to authenticate by its registered method fails with
// invalid_client, or invalid_request for two methods at once, and revokes
// nothing: UserInfo still accepts the token.
func TestRevocationClientAuthenticationFails(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tests := []struct {
		name       string
		owner      string // the Client the token is issued to
		auth       revocationAuth
		wantStatus int
		wantError  string
	}{
		{name: "wrong_secret", owner: "rp", auth: revocationAuth{basic: credentials{"rp", otherSecret}}, wantStatus: http.StatusUnauthorized, wantError: "invalid_client"},
		{name: "unknown_Client", owner: "rp", auth: revocationAuth{basic: credentials{"unknown", rpSecret}}, wantStatus: http.StatusUnauthorized, wantError: "invalid_client"},
		{name: "no_credentials", owner: "rp", wantStatus: http.StatusUnauthorized, wantError: "invalid_client"},
		{name: "confidential_Client_by_client_id_alone", owner: "rp", auth: formAuth(url.Values{"client_id": {"rp"}}), wantStatus: http.StatusUnauthorized, wantError: "invalid_client"},
		{
			name: "client_secret_basic_Client_by_the_body", owner: "rp",
			auth:       formAuth(url.Values{"client_id": {"rp"}, "client_secret": {rpSecret}}),
			wantStatus: http.StatusUnauthorized, wantError: "invalid_client",
		},
		{
			name: "client_secret_post_Client_by_Basic", owner: "post",
			auth:       revocationAuth{basic: credentials{"post", postSecret}},
			wantStatus: http.StatusUnauthorized, wantError: "invalid_client",
		},
		{
			name: "private_key_jwt_Client_by_the_body", owner: "jwt",
			auth:       formAuth(url.Values{"client_id": {"jwt"}, "client_secret": {postSecret}}),
			wantStatus: http.StatusUnauthorized, wantError: "invalid_client",
		},
		{
			name: "invalid_assertion", owner: "jwt",
			auth:       formAuth(url.Values{"client_assertion_type": {jwtBearer}, "client_assertion": {"not-a-jwt"}}),
			wantStatus: http.StatusUnauthorized, wantError: "invalid_client",
		},
		{name: "public_Client_without_client_id", owner: "public", wantStatus: http.StatusUnauthorized, wantError: "invalid_client"},
		{
			name: "Basic_and_the_body", owner: "post",
			auth: revocationAuth{
				basic: credentials{"post", postSecret},
				form:  func(*testing.T) url.Values { return url.Values{"client_id": {"post"}, "client_secret": {postSecret}} },
			},
			wantStatus: http.StatusBadRequest, wantError: "invalid_request",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			accessToken := accessTokenOf(t, handler, tt.owner)
			if diff := jsonErrorDiff(tt.auth.send(t, handler, accessToken), tt.wantStatus, tt.wantError); diff != "" {
				t.Errorf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
			}
			if diff := userInfoDiff(claimsOf(aliceProfile), userInfo(t, handler, getHeader, accessToken)); diff != "" {
				t.Errorf("UserInfo after a revocation that failed response mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// REQ-REVOKE-17, REQ-OAUTH-44: failed attempts to authenticate as a Client
// at the revocation endpoint are not counted against it, as at the token
// endpoint, so that no one who knows its client_id can hold up its
// revocations: after many with a wrong secret, by either method, it still
// authenticates with its own.
func TestRevocationClientSecretNotThrottled(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tests := []struct {
		clientID     string
		wrong, right revocationAuth
	}{
		{
			clientID: "rp",
			wrong:    revocationAuth{basic: credentials{"rp", otherSecret}},
			right:    revocationAuth{basic: credentials{"rp", rpSecret}},
		},
		{
			clientID: "post",
			wrong:    formAuth(url.Values{"client_id": {"post"}, "client_secret": {otherSecret}}),
			right:    formAuth(url.Values{"client_id": {"post"}, "client_secret": {postSecret}}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.clientID, func(t *testing.T) {
			t.Parallel()
			accessToken := accessTokenOf(t, handler, tt.clientID)
			for i := range 20 {
				if diff := jsonErrorDiff(tt.wrong.send(t, handler, accessToken), http.StatusUnauthorized, "invalid_client"); diff != "" {
					t.Fatalf("POST %s with a wrong secret, number %d: response mismatch (-want +got):\n%s", revocationPath, i+1, diff)
				}
			}
			if diff := revocationDiff(tt.right.send(t, handler, accessToken)); diff != "" {
				t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
			}
		})
	}
}

// REQ-REVOKE-6, REQ-JWTAUTH-6, REQ-CORE-33: a client assertion
// authenticates one revocation request, as it does one token request: a
// second request with it fails with invalid_client and revokes nothing.
func TestRevocationAssertionReplay(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	k := jwtKey(jose.RS256)
	assertion := url.Values{"client_assertion_type": {jwtBearer}, "client_assertion": {signAssertion(t, k.alg, k.key, k.kid, assertionClaims())}}
	first, second := accessTokenOf(t, handler, "jwt"), accessTokenOf(t, handler, "jwt")

	if diff := revocationDiff(formAuth(assertion).send(t, handler, first)); diff != "" {
		t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
	}
	if diff := jsonErrorDiff(formAuth(assertion).send(t, handler, second), http.StatusUnauthorized, "invalid_client"); diff != "" {
		t.Errorf("POST %s with the assertion again response mismatch (-want +got):\n%s", revocationPath, diff)
	}
	if diff := userInfoDiff(claimsOf(aliceProfile), userInfo(t, handler, getHeader, second)); diff != "" {
		t.Errorf("UserInfo after a replayed assertion response mismatch (-want +got):\n%s", diff)
	}
}

// REQ-REVOKE-4, REQ-REVOKE-14, REQ-OAUTH-5, REQ-OAUTH-15: a revocation
// request without token, or that repeats a parameter, fails with
// invalid_request, before its Client authenticates, so that a client
// assertion sent with it authenticates the corrected request.
func TestRevocationRequestErrors(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	k := jwtKey(jose.RS256)
	tests := []struct {
		name string
		edit func(url.Values)
	}{
		{name: "no_token", edit: func(v url.Values) { v.Del("token") }},
		{name: "empty_token", edit: func(v url.Values) { v.Set("token", "") }},
		{name: "repeated_token", edit: func(v url.Values) { v.Add("token", v.Get("token")) }},
		{name: "repeated_token_type_hint", edit: func(v url.Values) { v["token_type_hint"] = []string{"access_token", "access_token"} }},
		{name: "repeated_client_assertion", edit: func(v url.Values) { v.Add("client_assertion", v.Get("client_assertion")) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			accessToken := accessTokenOf(t, handler, "jwt")
			form := revocationForm(accessToken, "")
			form.Set("client_assertion_type", jwtBearer)
			form.Set("client_assertion", signAssertion(t, k.alg, k.key, k.kid, assertionClaims()))
			malformed := maps.Clone(form)
			tt.edit(malformed)
			b := &browser{t: t, handler: handler}
			if diff := jsonErrorDiff(b.do(newRevocationRequest(t, "", "", malformed)), http.StatusBadRequest, "invalid_request"); diff != "" {
				t.Errorf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
			}
			if diff := userInfoDiff(claimsOf(aliceProfile), userInfo(t, handler, getHeader, accessToken)); diff != "" {
				t.Errorf("UserInfo after a malformed revocation response mismatch (-want +got):\n%s", diff)
			}
			if diff := revocationDiff(b.do(newRevocationRequest(t, "", "", form))); diff != "" {
				t.Errorf("POST %s with the request corrected response mismatch (-want +got):\n%s", revocationPath, diff)
			}
		})
	}
}

// REQ-REVOKE-4, REQ-OAUTH-15: a revocation request whose body is not a
// form, by its escapes, fails with invalid_request, and revokes nothing.
func TestRevocationMalformedEscape(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	accessToken := accessTokenOf(t, handler, "rp")
	req := newRevocationRequestWithBody(t, "rp", rpSecret, revocationForm(accessToken, "").Encode()+"&%zz")
	b := &browser{t: t, handler: handler}
	if diff := jsonErrorDiff(b.do(req), http.StatusBadRequest, "invalid_request"); diff != "" {
		t.Errorf("POST %s with a malformed escape response mismatch (-want +got):\n%s", revocationPath, diff)
	}
	if diff := userInfoDiff(claimsOf(aliceProfile), userInfo(t, handler, getHeader, accessToken)); diff != "" {
		t.Errorf("UserInfo after a revocation with a malformed escape response mismatch (-want +got):\n%s", diff)
	}
}

// REQ-REVOKE-4, REQ-OAUTH-15: a revocation request whose body is not a
// form, by its media type, fails with invalid_request, and revokes nothing.
func TestRevocationBodyNotForm(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	accessToken := accessTokenOf(t, handler, "rp")
	req := newRevocationRequest(t, "rp", rpSecret, revocationForm(accessToken, ""))
	req.Header.Set("Content-Type", "application/json")
	b := &browser{t: t, handler: handler}
	if diff := jsonErrorDiff(b.do(req), http.StatusBadRequest, "invalid_request"); diff != "" {
		t.Errorf("POST %s with a JSON body response mismatch (-want +got):\n%s", revocationPath, diff)
	}
	if diff := userInfoDiff(claimsOf(aliceProfile), userInfo(t, handler, getHeader, accessToken)); diff != "" {
		t.Errorf("UserInfo after a revocation with a JSON body response mismatch (-want +got):\n%s", diff)
	}
}

// REQ-REVOKE-2: the revocation endpoint answers no method but POST, and
// OPTIONS for a preflight.
func TestRevocationMethodNotAllowed(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequestWithContext(t.Context(), method, "https://op.example"+revocationPath+"?token=x", http.NoBody)
			b := &browser{t: t, handler: handler}
			if resp := b.do(req); resp.status != http.StatusMethodNotAllowed {
				t.Errorf("%s %s status = %d, want %d", method, revocationPath, resp.status, http.StatusMethodNotAllowed)
			}
		})
	}
}

// newRevocationRequestOfSize returns a revocation request from rp for
// accessToken whose body is size bytes long, padded by a parameter the
// endpoint ignores.
func newRevocationRequestOfSize(t *testing.T, accessToken string, size int) *http.Request {
	t.Helper()
	body := revocationForm(accessToken, "").Encode() + "&pad="
	return newRevocationRequestWithBody(t, "rp", rpSecret, body+strings.Repeat("a", size-len(body)))
}

// A request to the revocation endpoint, as to the token endpoint, is read
// up to 64 KiB of form-encoded body: a revocation request of that size is
// answered. It cites no requirement: no clause in scope bounds the size of
// a request.
func TestRevocationLargestBody(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	accessToken := accessTokenOf(t, handler, "rp")
	b := &browser{t: t, handler: handler}
	if diff := revocationDiff(b.do(newRevocationRequestOfSize(t, accessToken, 64<<10))); diff != "" {
		t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
	}
	if diff := userInfoErrorDiff(userInfo(t, handler, getHeader, accessToken), http.StatusUnauthorized, "invalid_token"); diff != "" {
		t.Errorf("UserInfo with the access token revoked by a request of 64 KiB response mismatch (-want +got):\n%s", diff)
	}
}

// A revocation request a byte longer than TestRevocationLargestBody's fails
// with invalid_request, and revokes nothing. It cites no requirement: no
// clause in scope bounds the size of a request.
func TestRevocationBodyTooLarge(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	accessToken := accessTokenOf(t, handler, "rp")
	b := &browser{t: t, handler: handler}
	if diff := jsonErrorDiff(b.do(newRevocationRequestOfSize(t, accessToken, 64<<10+1)), http.StatusBadRequest, "invalid_request"); diff != "" {
		t.Errorf("POST %s with a body of 64 KiB and a byte response mismatch (-want +got):\n%s", revocationPath, diff)
	}
	if diff := userInfoDiff(claimsOf(aliceProfile), userInfo(t, handler, getHeader, accessToken)); diff != "" {
		t.Errorf("UserInfo after a revocation of 64 KiB and a byte response mismatch (-want +got):\n%s", diff)
	}
}
