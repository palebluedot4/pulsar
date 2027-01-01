package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/go-jose/go-jose/v4"

	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

// publicRedirectURI is the redirect URI that the public Client public
// registered in flowRegistry.
const publicRedirectURI = "https://public.example/callback" //nolint:gosec // G101: a redirect URI, not a credential.

// The code_verifier and its S256 code_challenge of RFC 7636 Appendix B.
const (
	pkceVerifier  = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	pkceChallenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
)

// wrongVerifier is a code_verifier of the form RFC 7636 §4.1 gives, other
// than pkceVerifier.
var wrongVerifier = strings.Repeat("a", 43)

// asPublic makes params, an authorization request's, one from public.
func asPublic(params url.Values) {
	params.Set("client_id", "public")
	params.Set("redirect_uri", publicRedirectURI)
}

// withPKCE adds pkceChallenge to params, an authorization request's, by
// S256.
func withPKCE(params url.Values) {
	withChallenge(params, pkceChallenge)
}

// withChallenge adds challenge to params, an authorization request's, by
// S256.
func withChallenge(params url.Values, challenge string) {
	params.Set("code_challenge", challenge)
	params.Set("code_challenge_method", "S256")
}

// challengeOf returns the S256 code_challenge of verifier (RFC 7636 §4.2).
func challengeOf(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// pkceClient is a Client that sends an authorization request, with or
// without PKCE, and redeems the code it gets.
type pkceClient struct {
	clientID    string
	redirectURI string
	basic       credentials // of HTTP Basic authentication, if any; a public Client sends its client_id instead
	challenge   string      // the S256 code_challenge the authorization request sends, if any
}

// The Clients of the tests: public with PKCE, and rp, a confidential
// Client, with and without.
var (
	publicPKCE = pkceClient{clientID: "public", redirectURI: publicRedirectURI, challenge: pkceChallenge}
	rpPKCE     = pkceClient{clientID: "rp", redirectURI: rpRedirectURI, basic: credentials{"rp", rpSecret}, challenge: pkceChallenge}
	rpNoPKCE   = pkceClient{clientID: "rp", redirectURI: rpRedirectURI, basic: credentials{"rp", rpSecret}}
)

// publicFor returns public, sending the challenge of verifier.
func publicFor(verifier string) pkceClient {
	c := publicPKCE
	c.challenge = challengeOf(verifier)
	return c
}

// code returns a code issued for the Client's authorization request.
func (c pkceClient) code(t *testing.T, handler http.Handler) string {
	t.Helper()
	params := clientParams(c.clientID, c.redirectURI)
	if c.challenge != "" {
		withChallenge(params, c.challenge)
	}
	return code(t, handler, params)
}

// form returns the form of a token request from the Client that redeems
// code for its redirect URI with verifier, unless it is "".
func (c pkceClient) form(code, verifier string) url.Values {
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {c.redirectURI}}
	if c.basic.id == "" {
		form.Set("client_id", c.clientID)
	}
	if verifier != "" {
		form.Set("code_verifier", verifier)
	}
	return form
}

// redeem sends the token request with form, authenticated as the Client.
func (c pkceClient) redeem(t *testing.T, handler http.Handler, form url.Values) response {
	t.Helper()
	return tokenRequest(t, handler, c.basic.id, c.basic.secret, form)
}

// REQ-BCP-5, REQ-BCP-6, REQ-PKCE-5, REQ-PKCE-6, REQ-OAUTH-11: a public
// Client redeems its code with its client_id and the code_verifier of the
// code_challenge it sent, by S256, with a verifier of 43 to 128
// characters; a confidential Client does so with or without PKCE.
//
// REQ-PKCE-9, REQ-PKCE-11, REQ-PKCE-12: the code holds neither the
// challenge nor its bytes.
func TestPKCE(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	longest := strings.Repeat("~", 128) // the longest verifier RFC 7636 §4.1 allows
	tests := []struct {
		name     string
		client   pkceClient
		verifier string
	}{
		{name: "public_Client", client: publicPKCE, verifier: pkceVerifier},
		{name: "public_Client_verifier_of_128_characters", client: publicFor(longest), verifier: longest},
		{name: "confidential_Client_with_PKCE", client: rpPKCE, verifier: pkceVerifier},
		{name: "confidential_Client_without_PKCE", client: rpNoPKCE},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			issued := tt.client.code(t, handler)
			challenge, err := base64.RawURLEncoding.DecodeString(tt.client.challenge)
			if err != nil {
				t.Fatal(err)
			}
			random, err := base64.RawURLEncoding.DecodeString(issued)
			if err != nil {
				t.Fatal(err)
			}
			if tt.client.challenge != "" && (strings.Contains(issued, tt.client.challenge) || bytes.Contains(random, challenge)) {
				t.Errorf("code = %q, want one without the code_challenge %q", issued, tt.client.challenge)
			}
			form := tt.client.form(issued, tt.verifier)
			if got := idTokenAudience(t, handler, tt.client.redeem(t, handler, form)); got != tt.client.clientID {
				t.Errorf("POST %s ID token aud = %v, want %q", tokenPath, got, tt.client.clientID)
			}
		})
	}
}

// REQ-PKCE-4, REQ-PKCE-6, REQ-BCP-6, REQ-BCP-7, REQ-OAUTH-11,
// REQ-OAUTH-26, REQ-OAUTH-27: a token request fails as follows.
//
// With invalid_grant: a code_verifier that does not match the code's
// code_challenge; one of another form than RFC 7636 §4.1 gives, even if
// it matches; none, from a confidential Client, for a code issued with a
// challenge; or one for a code issued without.
//
// With invalid_request: no code_verifier from a public Client, whatever
// its code.
//
// With invalid_client: a Client that identifies itself by client_id alone
// and is not public; a public Client that sends credentials; or a request
// that identifies no Client.
//
// REQ-PKCE-11: a code_verifier equal to the challenge, which the method
// plain would accept, does not match.
func TestPKCETokenErrors(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	// Verifiers of a form RFC 7636 §4.1 does not allow, each sent with its
	// own challenge, so that only their form can fail them.
	short := pkceVerifier[1:]
	long := strings.Repeat("a", 129)
	plus := strings.Repeat("a", 42) + "+"
	// The characters just past the end of each range of unreserved
	// letters and digits.
	afterUpper := strings.Repeat("a", 42) + "["
	afterLower := strings.Repeat("a", 42) + "{"
	afterDigit := strings.Repeat("a", 42) + ":"
	tests := []struct {
		name       string
		client     pkceClient  // the Client the code is issued to
		redeemer   *pkceClient // the Client that redeems it, if not client
		verifier   string
		edit       func(url.Values)
		wantStatus int
		wantError  string
	}{
		{name: "public_Client_wrong_verifier", client: publicPKCE, verifier: wrongVerifier, wantStatus: http.StatusBadRequest, wantError: "invalid_grant"},
		{name: "public_Client_the_challenge_as_verifier", client: publicPKCE, verifier: pkceChallenge, wantStatus: http.StatusBadRequest, wantError: "invalid_grant"},
		{name: "public_Client_no_verifier", client: publicPKCE, wantStatus: http.StatusBadRequest, wantError: "invalid_request"},
		{
			name: "verifier_of_42_characters_matching_its_challenge", client: publicFor(short), verifier: short,
			wantStatus: http.StatusBadRequest, wantError: "invalid_grant",
		},
		{
			name: "verifier_of_129_characters_matching_its_challenge", client: publicFor(long), verifier: long,
			wantStatus: http.StatusBadRequest, wantError: "invalid_grant",
		},
		{
			name: "verifier_with_a_character_that_is_not_unreserved_matching_its_challenge", client: publicFor(plus), verifier: plus,
			wantStatus: http.StatusBadRequest, wantError: "invalid_grant",
		},
		{
			name: "verifier_with_the_character_after_Z_matching_its_challenge", client: publicFor(afterUpper), verifier: afterUpper,
			wantStatus: http.StatusBadRequest, wantError: "invalid_grant",
		},
		{
			name: "verifier_with_the_character_after_z_matching_its_challenge", client: publicFor(afterLower), verifier: afterLower,
			wantStatus: http.StatusBadRequest, wantError: "invalid_grant",
		},
		{
			name: "verifier_with_the_character_after_9_matching_its_challenge", client: publicFor(afterDigit), verifier: afterDigit,
			wantStatus: http.StatusBadRequest, wantError: "invalid_grant",
		},
		{name: "confidential_Client_wrong_verifier", client: rpPKCE, verifier: wrongVerifier, wantStatus: http.StatusBadRequest, wantError: "invalid_grant"},
		{name: "confidential_Client_no_verifier", client: rpPKCE, wantStatus: http.StatusBadRequest, wantError: "invalid_grant"},
		{
			name: "verifier_for_a_code_issued_without_a_challenge", client: rpNoPKCE, verifier: pkceVerifier,
			wantStatus: http.StatusBadRequest, wantError: "invalid_grant",
		},
		{
			name: "repeated_verifier", client: publicPKCE, verifier: pkceVerifier,
			edit:       func(v url.Values) { v.Add("code_verifier", pkceVerifier) },
			wantStatus: http.StatusBadRequest, wantError: "invalid_request",
		},
		{
			name: "public_Client_no_client_id", client: publicPKCE, verifier: pkceVerifier,
			edit:       func(v url.Values) { v.Del("client_id") },
			wantStatus: http.StatusUnauthorized, wantError: "invalid_client",
		},
		{
			name: "public_Client_unknown_client_id", client: publicPKCE, verifier: pkceVerifier,
			edit:       func(v url.Values) { v.Set("client_id", "unknown") },
			wantStatus: http.StatusUnauthorized, wantError: "invalid_client",
		},
		{
			name: "public_Client_a_client_secret", client: publicPKCE, verifier: pkceVerifier,
			edit:       func(v url.Values) { v.Set("client_secret", rpSecret) },
			wantStatus: http.StatusUnauthorized, wantError: "invalid_client",
		},
		{
			name: "public_Client_by_Basic", client: publicPKCE, verifier: pkceVerifier,
			redeemer:   &pkceClient{clientID: "public", redirectURI: publicRedirectURI, basic: credentials{"public", ""}},
			wantStatus: http.StatusUnauthorized, wantError: "invalid_client",
		},
		{
			name: "confidential_Client_by_its_client_id_alone", client: rpPKCE, verifier: pkceVerifier,
			redeemer:   &pkceClient{clientID: "rp", redirectURI: rpRedirectURI},
			wantStatus: http.StatusUnauthorized, wantError: "invalid_client",
		},
		{
			name: "public_Client_code_issued_to_another_Client", client: rpPKCE, verifier: pkceVerifier,
			redeemer:   &pkceClient{clientID: "public", redirectURI: rpRedirectURI},
			wantStatus: http.StatusBadRequest, wantError: "invalid_grant",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			redeemer := tt.client
			if tt.redeemer != nil {
				redeemer = *tt.redeemer
			}
			form := redeemer.form(tt.client.code(t, handler), tt.verifier)
			if tt.edit != nil {
				tt.edit(form)
			}
			if diff := jsonErrorDiff(redeemer.redeem(t, handler, form), tt.wantStatus, tt.wantError); diff != "" {
				t.Errorf("POST %s response mismatch (-want +got):\n%s", tokenPath, diff)
			}
		})
	}
}

// REQ-PKCE-4: a token request with a wrong code_verifier fails with
// invalid_grant, and uses up the code, so that a code can be tried with
// one verifier only: the right one then fails too.
func TestPKCEWrongVerifierUsesUpCode(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	issued := publicPKCE.code(t, handler)
	wrong, right := publicPKCE.form(issued, wrongVerifier), publicPKCE.form(issued, pkceVerifier)
	if diff := jsonErrorDiff(publicPKCE.redeem(t, handler, wrong), http.StatusBadRequest, "invalid_grant"); diff != "" {
		t.Errorf("POST %s with a wrong verifier response mismatch (-want +got):\n%s", tokenPath, diff)
	}
	if diff := jsonErrorDiff(publicPKCE.redeem(t, handler, right), http.StatusBadRequest, "invalid_grant"); diff != "" {
		t.Errorf("POST %s with the right verifier after a wrong one response mismatch (-want +got):\n%s", tokenPath, diff)
	}
}

// REQ-PKCE-6: a code_verifier of the wrong form is refused before the
// Client authenticates, so a private_key_jwt Client's assertion sent with
// it is not used up and authenticates the corrected request.
func TestPKCEMalformedVerifierKeepsAssertion(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	params := clientParams("jwt", jwtRedirectURI)
	withPKCE(params)
	k := jwtKey(jose.RS256)
	form := jwtForm(code(t, handler, params), signAssertion(t, k.alg, k.key, k.kid, assertionClaims()))
	form.Set("code_verifier", pkceVerifier[1:])
	if diff := jsonErrorDiff(postTokenRequest(t, handler, form), http.StatusBadRequest, "invalid_grant"); diff != "" {
		t.Errorf("POST %s with a verifier of 42 characters response mismatch (-want +got):\n%s", tokenPath, diff)
	}
	form.Set("code_verifier", pkceVerifier)
	if got := idTokenAudience(t, handler, postTokenRequest(t, handler, form)); got != "jwt" {
		t.Errorf("POST %s with the assertion again and the right verifier ID token aud = %v, want %q", tokenPath, got, "jwt")
	}
}

// REQ-OAUTH-28: a public Client's request is never answered from a
// remembered Consent. The consent page is shown again for the scopes the
// End-User allowed it before, and prompt=none gets consent_required.
func TestPublicClientConsentNotRemembered(t *testing.T) {
	t.Parallel()

	b := &browser{t: t, handler: newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))}
	params := clientParams("public", publicRedirectURI)
	withPKCE(params)
	if u := location(t, b.decide(b.signIn(b.authorize(http.MethodGet, params)), "allow")); u.Query().Get("code") == "" {
		t.Fatalf("first request, allowed: redirected to %q, want a code", u)
	}

	if _, err := readConsentPage(b.authorize(http.MethodGet, params)); err != nil {
		t.Errorf("request sent again: %v", err)
	}

	params.Set("prompt", "none")
	u := location(t, b.authorize(http.MethodGet, params))
	if got := withoutQuery(u); got != publicRedirectURI {
		t.Fatalf("prompt=none redirected to %q, want %q", u, publicRedirectURI)
	}
	if got := u.Query().Get("error"); got != "consent_required" {
		t.Errorf("prompt=none error = %q, want %q", got, "consent_required")
	}
}
