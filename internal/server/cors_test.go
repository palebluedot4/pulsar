package server

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

// The origins of the Clients of flowRegistry that the CORS tests send
// requests from: those of public's and rp's redirect URIs, and one no
// Client registered.
const (
	publicOrigin  = "https://public.example"
	rpOrigin      = "https://rp.example"
	unknownOrigin = "https://attacker.example"
)

// corsResponseHeaders are the CORS headers of a response that the tests
// compare, each "" when it is absent.
var corsResponseHeaders = []string{
	"Access-Control-Allow-Origin",
	"Access-Control-Allow-Methods",
	"Access-Control-Allow-Headers",
	"Access-Control-Max-Age",
	"Access-Control-Expose-Headers",
	"Access-Control-Allow-Credentials",
	"Vary",
}

// corsHeaders returns the value of each of corsResponseHeaders in resp.
func corsHeaders(resp response) map[string]string {
	got := make(map[string]string, len(corsResponseHeaders))
	for _, k := range corsResponseHeaders {
		got[k] = resp.header.Get(k)
	}
	return got
}

// noCORS returns the CORS headers of a response that a browser withholds
// from the application: none, but Vary when vary is not "".
func noCORS(vary string) map[string]string {
	h := make(map[string]string, len(corsResponseHeaders))
	for _, k := range corsResponseHeaders {
		h[k] = ""
	}
	h["Vary"] = vary
	return h
}

// withCORS returns noCORS("Origin") with the headers of set in addition.
func withCORS(set map[string]string) map[string]string {
	h := noCORS("Origin")
	maps.Copy(h, set)
	return h
}

// fromOrigin sends req with an Origin header of origin, unless it is "",
// as a browser does for a cross-origin request.
func fromOrigin(t *testing.T, handler http.Handler, req *http.Request, origin string) response {
	t.Helper()
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	b := &browser{t: t, handler: handler}
	return b.do(req)
}

// REQ-BROWSER-1, REQ-DISC-20, REQ-CORE-65, REQ-REVOKE-13: a preflight to
// the token or revocation endpoint is approved for the origin of a public
// Client's redirect URI, and one to UserInfo for that of any Client's,
// with the method and request headers each endpoint takes; any other
// origin, or an OPTIONS request that is not a preflight, gets no CORS
// headers. A preflight needs neither the database nor the signing keys.
func TestCORSPreflight(t *testing.T) {
	t.Parallel()

	handler := newFlowHandlerWithoutDatabase(t)
	tokenPreflight := map[string]string{
		"Access-Control-Allow-Methods": "POST",
		"Access-Control-Max-Age":       "3600",
	}
	userInfoPreflight := map[string]string{
		"Access-Control-Allow-Methods": "GET, POST",
		"Access-Control-Allow-Headers": "Authorization",
		"Access-Control-Max-Age":       "3600",
	}
	with := func(base map[string]string, origin string) map[string]string {
		h := withCORS(base)
		h["Access-Control-Allow-Origin"] = origin
		return h
	}
	tests := []struct {
		name      string
		path      string
		origin    string
		method    string // Access-Control-Request-Method, if any
		reqHeader string // Access-Control-Request-Headers, if any
		wantAllow string
		want      map[string]string
	}{
		{
			name: "token_public_Clients_origin", path: tokenPath, origin: publicOrigin, method: http.MethodPost,
			wantAllow: "OPTIONS, POST", want: with(tokenPreflight, publicOrigin),
		},
		{
			// A confidential Client cannot keep its secret in a browser.
			name: "token_confidential_Clients_origin", path: tokenPath, origin: rpOrigin, method: http.MethodPost,
			wantAllow: "OPTIONS, POST", want: noCORS("Origin"),
		},
		{
			name: "token_unknown_origin", path: tokenPath, origin: unknownOrigin, method: http.MethodPost,
			wantAllow: "OPTIONS, POST", want: noCORS("Origin"),
		},
		{
			name: "token_not_a_preflight", path: tokenPath, origin: publicOrigin,
			wantAllow: "OPTIONS, POST", want: noCORS("Origin"),
		},
		{
			name: "revocation_public_Clients_origin", path: revocationPath, origin: publicOrigin, method: http.MethodPost,
			wantAllow: "OPTIONS, POST", want: with(tokenPreflight, publicOrigin),
		},
		{
			name: "revocation_confidential_Clients_origin", path: revocationPath, origin: rpOrigin, method: http.MethodPost,
			wantAllow: "OPTIONS, POST", want: noCORS("Origin"),
		},
		{
			name: "revocation_unknown_origin", path: revocationPath, origin: unknownOrigin, method: http.MethodPost,
			wantAllow: "OPTIONS, POST", want: noCORS("Origin"),
		},
		{
			name: "UserInfo_confidential_Clients_origin", path: userInfoPath, origin: rpOrigin, method: http.MethodGet, reqHeader: "authorization",
			wantAllow: "GET, HEAD, OPTIONS, POST", want: with(userInfoPreflight, rpOrigin),
		},
		{
			name: "UserInfo_public_Clients_origin", path: userInfoPath, origin: publicOrigin, method: http.MethodPost, reqHeader: "authorization",
			wantAllow: "GET, HEAD, OPTIONS, POST", want: with(userInfoPreflight, publicOrigin),
		},
		{
			name: "UserInfo_unknown_origin", path: userInfoPath, origin: unknownOrigin, method: http.MethodGet, reqHeader: "authorization",
			wantAllow: "GET, HEAD, OPTIONS, POST", want: noCORS("Origin"),
		},
		{
			// The origin a browser sends for a document with an opaque origin.
			name: "UserInfo_null_origin", path: userInfoPath, origin: "null", method: http.MethodGet, reqHeader: "authorization",
			wantAllow: "GET, HEAD, OPTIONS, POST", want: noCORS("Origin"),
		},
		{
			name: "UserInfo_no_origin", path: userInfoPath, method: http.MethodGet,
			wantAllow: "GET, HEAD, OPTIONS, POST", want: noCORS("Origin"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "https://op.example"+tt.path, http.NoBody)
			if tt.method != "" {
				req.Header.Set("Access-Control-Request-Method", tt.method)
			}
			if tt.reqHeader != "" {
				req.Header.Set("Access-Control-Request-Headers", tt.reqHeader)
			}
			resp := fromOrigin(t, handler, req, tt.origin)
			if resp.status != http.StatusNoContent {
				t.Errorf("OPTIONS %s from %q status = %d, want %d", tt.path, tt.origin, resp.status, http.StatusNoContent)
			}
			if got := resp.header.Get("Allow"); got != tt.wantAllow {
				t.Errorf("OPTIONS %s Allow = %q, want %q", tt.path, got, tt.wantAllow)
			}
			if diff := cmp.Diff(tt.want, corsHeaders(resp)); diff != "" {
				t.Errorf("OPTIONS %s from %q CORS headers mismatch (-want +got):\n%s", tt.path, tt.origin, diff)
			}
		})
	}
}

// publicCORS are the CORS headers with which public's application, at
// publicOrigin, can read a token or revocation response.
var publicCORS = withCORS(map[string]string{"Access-Control-Allow-Origin": publicOrigin})

// sendTokenRequest sends the Client's token request with form by fromOrigin.
func sendTokenRequest(t *testing.T, handler http.Handler, c pkceClient, form url.Values, origin string) response {
	t.Helper()
	return fromOrigin(t, handler, newTokenRequest(t, c.basic.id, c.basic.secret, form), origin)
}

// REQ-BROWSER-1, REQ-DISC-20: a public Client redeems its code from the
// origin of its redirect URI, and reads the response, an error included. A
// request from any other origin gets invalid_request without CORS headers,
// before the code is redeemed: a token request is sent without a
// preflight, so its sender cannot read the response.
func TestTokenCORSPublicClient(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	form := publicPKCE.form(publicPKCE.code(t, handler), pkceVerifier)
	for _, origin := range []string{unknownOrigin, rpOrigin, "null"} {
		resp := sendTokenRequest(t, handler, publicPKCE, form, origin)
		if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_request"); diff != "" {
			t.Errorf("POST %s from %q response mismatch (-want +got):\n%s", tokenPath, origin, diff)
		}
		if diff := cmp.Diff(noCORS("Origin"), corsHeaders(resp)); diff != "" {
			t.Errorf("POST %s from %q CORS headers mismatch (-want +got):\n%s", tokenPath, origin, diff)
		}
	}

	// The refused requests left the code to be redeemed.
	resp := sendTokenRequest(t, handler, publicPKCE, form, publicOrigin)
	if _, err := readTokenResponse(resp); err != nil {
		t.Errorf("POST %s from %q: %v", tokenPath, publicOrigin, err)
	}
	if diff := cmp.Diff(publicCORS, corsHeaders(resp)); diff != "" {
		t.Errorf("POST %s from %q CORS headers mismatch (-want +got):\n%s", tokenPath, publicOrigin, diff)
	}

	// An error the application can read.
	resp = sendTokenRequest(t, handler, publicPKCE, form, publicOrigin)
	if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_grant"); diff != "" {
		t.Errorf("POST %s for a code redeemed before: response mismatch (-want +got):\n%s", tokenPath, diff)
	}
	if diff := cmp.Diff(publicCORS, corsHeaders(resp)); diff != "" {
		t.Errorf("POST %s from %q, failed: CORS headers mismatch (-want +got):\n%s", tokenPath, publicOrigin, diff)
	}
}

// REQ-BROWSER-1, REQ-DISC-20: a token request with an origin whose Client
// is not known, or that names two origins, gets invalid_request without
// CORS headers, before its code is redeemed.
func TestTokenCORSClientNotKnown(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	form := publicPKCE.form(publicPKCE.code(t, handler), pkceVerifier)
	withoutID := maps.Clone(form)
	withoutID.Del("client_id")
	twoOrigins := newTokenRequest(t, "", "", form)
	twoOrigins.Header.Add("Origin", publicOrigin)
	twoOrigins.Header.Add("Origin", publicOrigin)
	for name, resp := range map[string]response{
		"without client_id":       sendTokenRequest(t, handler, publicPKCE, withoutID, publicOrigin),
		"with two Origin headers": fromOrigin(t, handler, twoOrigins, ""),
	} {
		if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_request"); diff != "" {
			t.Errorf("POST %s %s: response mismatch (-want +got):\n%s", tokenPath, name, diff)
		}
		if diff := cmp.Diff(noCORS("Origin"), corsHeaders(resp)); diff != "" {
			t.Errorf("POST %s %s: CORS headers mismatch (-want +got):\n%s", tokenPath, name, diff)
		}
	}

	// The refused requests left the code to be redeemed.
	if _, err := readTokenResponse(sendTokenRequest(t, handler, publicPKCE, form, publicOrigin)); err != nil {
		t.Errorf("POST %s from %q: %v", tokenPath, publicOrigin, err)
	}
}

// REQ-BROWSER-1, REQ-DISC-20: a public Client redeems its refresh token from
// the origin of its redirect URI, and reads the response. A request from
// another origin gets invalid_request, before the refresh token is rotated.
func TestTokenCORSRefreshToken(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	refreshToken := publicPKCE.offlineTokens(t, handler, pkceVerifier, nil).RefreshToken
	form := refreshForm(refreshToken, "")
	form.Set("client_id", publicPKCE.clientID)
	resp := sendTokenRequest(t, handler, publicPKCE, form, unknownOrigin)
	if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_request"); diff != "" {
		t.Errorf("POST %s from %q response mismatch (-want +got):\n%s", tokenPath, unknownOrigin, diff)
	}

	// The refused request left the refresh token unused: redeemed now,
	// it does not revoke its family as a reused one would.
	resp = sendTokenRequest(t, handler, publicPKCE, form, publicOrigin)
	if tokenResponseOf(t, resp).RefreshToken == "" {
		t.Errorf("POST %s from %q has no refresh_token", tokenPath, publicOrigin)
	}
	if diff := cmp.Diff(publicCORS, corsHeaders(resp)); diff != "" {
		t.Errorf("POST %s from %q CORS headers mismatch (-want +got):\n%s", tokenPath, publicOrigin, diff)
	}
}

// REQ-BROWSER-1, REQ-DISC-20: a token request from a confidential Client's
// origin, even one that names the Client by client_id, gets
// invalid_request without CORS headers, before the code is redeemed. A
// request with no origin, as a Client that is not a browser sends, is
// answered as before.
func TestTokenCORSConfidentialClient(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	form := rpNoPKCE.form(rpNoPKCE.code(t, handler), "")
	resp := sendTokenRequest(t, handler, rpNoPKCE, form, rpOrigin)
	if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_request"); diff != "" {
		t.Errorf("POST %s by rp from %q response mismatch (-want +got):\n%s", tokenPath, rpOrigin, diff)
	}
	if diff := cmp.Diff(noCORS("Origin"), corsHeaders(resp)); diff != "" {
		t.Errorf("POST %s by rp from %q CORS headers mismatch (-want +got):\n%s", tokenPath, rpOrigin, diff)
	}

	// Naming itself by client_id as well, so that the request's Client
	// is known before it authenticates.
	named := maps.Clone(form)
	named.Set("client_id", "rp")
	resp = sendTokenRequest(t, handler, rpNoPKCE, named, rpOrigin)
	if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_request"); diff != "" {
		t.Errorf("POST %s by rp with its client_id from %q response mismatch (-want +got):\n%s", tokenPath, rpOrigin, diff)
	}
	if diff := cmp.Diff(noCORS("Origin"), corsHeaders(resp)); diff != "" {
		t.Errorf("POST %s by rp with its client_id from %q CORS headers mismatch (-want +got):\n%s", tokenPath, rpOrigin, diff)
	}

	// Without an origin, as from rp's server.
	resp = sendTokenRequest(t, handler, rpNoPKCE, form, "")
	if _, err := readTokenResponse(resp); err != nil {
		t.Errorf("POST %s by rp without an origin: %v", tokenPath, err)
	}
	if diff := cmp.Diff(noCORS("Origin"), corsHeaders(resp)); diff != "" {
		t.Errorf("POST %s by rp without an origin: CORS headers mismatch (-want +got):\n%s", tokenPath, diff)
	}
}

// sendRevocation sends the Client's revocation request for token by
// fromOrigin.
func sendRevocation(t *testing.T, handler http.Handler, c pkceClient, token, origin string) response {
	t.Helper()
	return fromOrigin(t, handler, c.revocationRequest(t, token, ""), origin)
}

// REQ-REVOKE-13, REQ-BROWSER-1, REQ-DISC-20: a public Client revokes its
// token from the origin of its redirect URI, and reads the response, an
// error included. A request from any other origin gets invalid_request
// without CORS headers, and revokes nothing, as at the token endpoint: a
// revocation request is sent without a preflight, so its sender cannot
// read the response.
func TestRevocationCORSPublicClient(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tokens := publicPKCE.offlineTokens(t, handler, pkceVerifier, nil)
	for _, origin := range []string{unknownOrigin, rpOrigin, "null"} {
		resp := sendRevocation(t, handler, publicPKCE, tokens.RefreshToken, origin)
		if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_request"); diff != "" {
			t.Errorf("POST %s from %q response mismatch (-want +got):\n%s", revocationPath, origin, diff)
		}
		if diff := cmp.Diff(noCORS("Origin"), corsHeaders(resp)); diff != "" {
			t.Errorf("POST %s from %q CORS headers mismatch (-want +got):\n%s", revocationPath, origin, diff)
		}
	}
	// The refused requests revoked nothing.
	if diff := userInfoDiff(claimsOf(), userInfo(t, handler, getHeader, tokens.AccessToken)); diff != "" {
		t.Errorf("UserInfo after refused revocations response mismatch (-want +got):\n%s", diff)
	}

	resp := sendRevocation(t, handler, publicPKCE, tokens.RefreshToken, publicOrigin)
	if diff := revocationDiff(resp); diff != "" {
		t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
	}
	if diff := cmp.Diff(publicCORS, corsHeaders(resp)); diff != "" {
		t.Errorf("POST %s from %q CORS headers mismatch (-want +got):\n%s", revocationPath, publicOrigin, diff)
	}
	if diff := revokedDiff(publicPKCE.refresh(t, handler, tokens.RefreshToken, ""), userInfos(t, handler, []string{tokens.AccessToken})...); diff != "" {
		t.Errorf("requests with the tokens of the revoked Refresh Token Family mismatch (-want +got):\n%s", diff)
	}

	// An error the application can read.
	resp = sendRevocation(t, handler, publicPKCE, "", publicOrigin)
	if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_request"); diff != "" {
		t.Errorf("POST %s without token: response mismatch (-want +got):\n%s", revocationPath, diff)
	}
	if diff := cmp.Diff(publicCORS, corsHeaders(resp)); diff != "" {
		t.Errorf("POST %s from %q, failed: CORS headers mismatch (-want +got):\n%s", revocationPath, publicOrigin, diff)
	}
}

// REQ-REVOKE-13, REQ-BROWSER-1, REQ-DISC-20: a revocation request from a
// confidential Client's origin gets invalid_request without CORS headers,
// and revokes nothing. A request with no origin, as a Client that is not a
// browser sends, is answered as before.
func TestRevocationCORSConfidentialClient(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tokens := rpNoPKCE.offlineTokens(t, handler, "", nil)
	resp := sendRevocation(t, handler, rpNoPKCE, tokens.AccessToken, rpOrigin)
	if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_request"); diff != "" {
		t.Errorf("POST %s by rp from %q response mismatch (-want +got):\n%s", revocationPath, rpOrigin, diff)
	}
	if diff := cmp.Diff(noCORS("Origin"), corsHeaders(resp)); diff != "" {
		t.Errorf("POST %s by rp from %q CORS headers mismatch (-want +got):\n%s", revocationPath, rpOrigin, diff)
	}
	if diff := userInfoDiff(claimsOf(), userInfo(t, handler, getHeader, tokens.AccessToken)); diff != "" {
		t.Errorf("UserInfo after a refused revocation response mismatch (-want +got):\n%s", diff)
	}

	// Without an origin, as from rp's server.
	resp = sendRevocation(t, handler, rpNoPKCE, tokens.AccessToken, "")
	if diff := revocationDiff(resp); diff != "" {
		t.Fatalf("POST %s response mismatch (-want +got):\n%s", revocationPath, diff)
	}
	if diff := cmp.Diff(noCORS("Origin"), corsHeaders(resp)); diff != "" {
		t.Errorf("POST %s by rp without an origin: CORS headers mismatch (-want +got):\n%s", revocationPath, diff)
	}
}

// REQ-CORE-65, REQ-BROWSER-1, REQ-DISC-20: UserInfo answers a request from
// the origin of a redirect URI of the Client the access token was issued
// to, confidential or public, and lets the application read the response
// and its WWW-Authenticate challenge, for a token since revoked too. A
// request from another origin gets invalid_request without CORS headers;
// so does one whose token pulsar did not sign, since its Client is not
// known. A request with no origin is answered as before.
func TestUserInfoCORS(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	rpToken, _ := tokensOf(t, tokenRequest(t, handler, "rp", rpSecret, codeForm(code(t, handler, authorizationParams()))))
	publicToken := tokenResponseOf(t, publicPKCE.redeem(t, handler, publicPKCE.form(publicPKCE.code(t, handler), pkceVerifier))).AccessToken
	// Redeeming a code again revokes its access token (REQ-OAUTH-29).
	revokedForm := codeForm(code(t, handler, authorizationParams()))
	revokedToken, _ := tokensOf(t, tokenRequest(t, handler, "rp", rpSecret, revokedForm))
	tokenRequest(t, handler, "rp", rpSecret, revokedForm)

	readable := func(origin string) map[string]string {
		return withCORS(map[string]string{"Access-Control-Allow-Origin": origin, "Access-Control-Expose-Headers": "WWW-Authenticate"})
	}
	tests := []struct {
		name       string
		token      string
		origin     string
		wantStatus int
		wantError  string // the error code of the challenge, for a status other than 200
		want       map[string]string
	}{
		{name: "confidential_Clients_token_from_its_origin", token: rpToken, origin: rpOrigin, wantStatus: http.StatusOK, want: readable(rpOrigin)},
		{name: "public_Clients_token_from_its_origin", token: publicToken, origin: publicOrigin, wantStatus: http.StatusOK, want: readable(publicOrigin)},
		{name: "revoked_token_from_its_Clients_origin", token: revokedToken, origin: rpOrigin, wantStatus: http.StatusUnauthorized, wantError: "invalid_token", want: readable(rpOrigin)},
		{name: "another_Clients_origin", token: rpToken, origin: publicOrigin, wantStatus: http.StatusBadRequest, wantError: "invalid_request", want: noCORS("Origin")},
		{name: "unknown_origin", token: rpToken, origin: unknownOrigin, wantStatus: http.StatusBadRequest, wantError: "invalid_request", want: noCORS("Origin")},
		{name: "token_pulsar_did_not_sign", token: "not-a-token", origin: rpOrigin, wantStatus: http.StatusUnauthorized, wantError: "invalid_token", want: noCORS("Origin")},
		{name: "no_origin", token: rpToken, wantStatus: http.StatusOK, want: noCORS("Origin")},
	}
	for _, tt := range tests {
		for _, s := range []tokenSending{getHeader, postHeader, postBody} {
			t.Run(tt.name+"_"+s.name, func(t *testing.T) {
				t.Parallel()
				resp := fromOrigin(t, handler, newUserInfoRequest(t, s, tt.token), tt.origin)
				diff := userInfoErrorDiff(resp, tt.wantStatus, tt.wantError)
				if tt.wantStatus == http.StatusOK {
					diff = userInfoDiff(claimsOf(aliceProfile), resp)
				}
				if diff != "" {
					t.Errorf("UserInfo %s from %q response mismatch (-want +got):\n%s", s.name, tt.origin, diff)
				}
				if diff := cmp.Diff(tt.want, corsHeaders(resp)); diff != "" {
					t.Errorf("UserInfo %s from %q CORS headers mismatch (-want +got):\n%s", s.name, tt.origin, diff)
				}
			})
		}
	}
}

// REQ-BCP-12, REQ-DISC-21: the authorization endpoint, to which a Client
// redirects the browser rather than sending a request itself, sends no
// CORS headers, and answers no preflight.
func TestAuthorizationNoCORS(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	params := authorizationParams()
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		var req *http.Request
		switch method {
		case http.MethodGet:
			req = httptest.NewRequestWithContext(t.Context(), method, "https://op.example"+authorizationPath+"?"+params.Encode(), http.NoBody)
		case http.MethodPost:
			req = newFormRequest(t, authorizationPath, params)
		}
		resp := fromOrigin(t, handler, req, rpOrigin)
		if diff := cmp.Diff(noCORS(""), corsHeaders(resp)); diff != "" {
			t.Errorf("%s %s from %q CORS headers mismatch (-want +got):\n%s", method, authorizationPath, rpOrigin, diff)
		}
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "https://op.example"+authorizationPath, http.NoBody)
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)
	resp := fromOrigin(t, handler, req, rpOrigin)
	if resp.status != http.StatusMethodNotAllowed {
		t.Errorf("OPTIONS %s status = %d, want %d", authorizationPath, resp.status, http.StatusMethodNotAllowed)
	}
	if diff := cmp.Diff(noCORS(""), corsHeaders(resp)); diff != "" {
		t.Errorf("OPTIONS %s CORS headers mismatch (-want +got):\n%s", authorizationPath, diff)
	}
}
