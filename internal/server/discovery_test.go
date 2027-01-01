package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// REQ-DISC-2, REQ-DISC-3, REQ-DISC-4, REQ-DISC-5, REQ-DISC-6, REQ-DISC-7,
// REQ-DISC-8, REQ-DISC-9, REQ-DISC-10, REQ-DISC-11, REQ-DISC-12,
// REQ-DISC-14, REQ-DISC-15, REQ-DISC-16, REQ-DISC-17, REQ-DISC-19,
// REQ-DISC-22, REQ-DISC-23, REQ-ISS-1, REQ-BCP-1, REQ-ASMETA-1,
// REQ-ASMETA-2, REQ-ASMETA-3, REQ-REVOKE-3, REQ-REVOKE-15, REQ-REVOKE-16:
// the discovery document, at the path derived from the issuer, with the
// metadata specs #11 and #69 list, including #69's Response Modes and
// end_session_endpoint.
//
// REQ-OAUTH-66, REQ-ISS-4, REQ-ISS-5, REQ-AT-20, REQ-PKCE-13: it gives the
// issuer, which is the iss of authorization responses and access tokens,
// the jwks_uri, and S256 as the one PKCE method.
func TestDiscovery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		issuer string
		path   string // where a Client fetches the document
	}{
		{name: "issuer_without_path", issuer: "https://op.example", path: "/.well-known/openid-configuration"},
		{name: "issuer_with_path", issuer: "https://op.example/tenant", path: "/tenant/.well-known/openid-configuration"},
		{name: "loopback_issuer_with_port", issuer: "http://127.0.0.1:8080", path: "/.well-known/openid-configuration"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, http.NoBody)
			newHandlerWithoutDatabase(t, tt.issuer).ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want %d", tt.path, rec.Code, http.StatusOK)
			}
			wantHeader := map[string]string{
				"Content-Type":                "application/json",
				"Cache-Control":               "public, max-age=3600",
				"Access-Control-Allow-Origin": "*",
			}
			gotHeader := headers(rec.Header(), wantHeader)
			if diff := cmp.Diff(wantHeader, gotHeader); diff != "" {
				t.Errorf("GET %s headers mismatch (-want +got):\n%s", tt.path, diff)
			}

			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("GET %s body is not a JSON object: %v", tt.path, err)
			}
			want := map[string]any{
				"issuer":                                tt.issuer,
				"authorization_endpoint":                tt.issuer + "/authorize",
				"token_endpoint":                        tt.issuer + "/token",
				"userinfo_endpoint":                     tt.issuer + "/userinfo",
				"jwks_uri":                              tt.issuer + "/jwks",
				"end_session_endpoint":                  tt.issuer + "/logout",
				"scopes_supported":                      []any{"openid", "profile", "email", "address", "phone", "offline_access"},
				"response_types_supported":              []any{"code"},
				"response_modes_supported":              []any{"query", "form_post"},
				"grant_types_supported":                 []any{"authorization_code", "refresh_token", "client_credentials"},
				"subject_types_supported":               []any{"public"},
				"id_token_signing_alg_values_supported": []any{"RS256"},
				"token_endpoint_auth_methods_supported": []any{
					"client_secret_basic", "client_secret_post", "private_key_jwt", "none",
				},
				"token_endpoint_auth_signing_alg_values_supported": []any{"RS256", "PS256", "ES256"},
				"code_challenge_methods_supported":                 []any{"S256"},
				"revocation_endpoint":                              tt.issuer + "/revoke",
				"revocation_endpoint_auth_methods_supported": []any{
					"client_secret_basic", "client_secret_post", "private_key_jwt", "none",
				},
				"revocation_endpoint_auth_signing_alg_values_supported": []any{"RS256", "PS256", "ES256"},
				"claims_supported": []any{
					"sub", "iss", "aud", "exp", "iat", "auth_time", "nonce",
					"name", "family_name", "given_name", "middle_name", "nickname",
					"preferred_username", "profile", "picture", "website", "gender",
					"birthdate", "zoneinfo", "locale", "updated_at",
					"email", "email_verified", "address",
					"phone_number", "phone_number_verified",
				},
				"claims_parameter_supported":                     true,
				"request_parameter_supported":                    false,
				"request_uri_parameter_supported":                false,
				"authorization_response_iss_parameter_supported": true,
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("GET %s metadata mismatch (-want +got):\n%s", tt.path, diff)
			}
		})
	}
}

// REQ-DISC-12: the document, the JWK Set and the UserInfo endpoint are
// served under the issuer's path only.
func TestNotFound(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
	}{
		{name: "discovery_document", path: "/.well-known/openid-configuration"},
		{name: "UserInfo", path: "/userinfo"},
		{name: "JWK_Set", path: "/jwks"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, http.NoBody)
			newHandlerWithoutDatabase(t, "https://op.example/tenant").ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Errorf("GET %s status = %d, want %d", tt.path, rec.Code, http.StatusNotFound)
			}
		})
	}
}
