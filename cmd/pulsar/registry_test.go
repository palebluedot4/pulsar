package main

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-jose/go-jose/v4"

	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

// testHash is the Argon2id PHC string of the password "correct horse", with
// parameters far below any production setting so that tests run fast.
const testHash = "$argon2id$v=19$m=64,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"

// testSecretHash is the client_secret_hash of a secret `pulsar
// client-secret` made.
const testSecretHash = "sha256:3ebd1fc223b7a98c58ef2fd2c0d1b8c6c0a6ca136b116691f5a57d30aa3711ff" //nolint:gosec // G101: a test value, guarding nothing.

// entry is a Client or End-User in a registry file, as JSON members.
type entry = map[string]any

func secretClient() entry {
	return entry{
		"client_id":                  "rp",
		"token_endpoint_auth_method": "client_secret_basic",
		"client_secret_hash":         testSecretHash,
		"redirect_uris":              []string{"https://rp.example/callback"},
	}
}

func endUser() entry {
	return entry{
		"sub":           "7c9e6679-7425-40de-944b-e07fc1f90ae7",
		"username":      "alice",
		"password_hash": testHash,
	}
}

// jwks returns a JWK Set holding key, which is a public or private P-256
// key, for ES256.
func jwks(t *testing.T, key any) map[string]any {
	t.Helper()
	return jwksFor(t, key, "ES256", "sig")
}

// jwksFor returns a JWK Set holding key, with alg and use, each left out
// if "".
func jwksFor(t *testing.T, key any, alg, use string) map[string]any {
	t.Helper()
	b, err := json.Marshal(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: key, KeyID: "k1", Algorithm: alg, Use: use}}})
	if err != nil {
		t.Fatal(err)
	}
	var set map[string]any
	if err := json.Unmarshal(b, &set); err != nil {
		t.Fatal(err)
	}
	return set
}

// writeRegistry writes a registry file and returns its path.
func writeRegistry(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "registry.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// registryJSON encodes a registry file of clients and endUsers.
func registryJSON(t *testing.T, clients, endUsers []entry) string {
	t.Helper()
	return encode(t, map[string]any{"clients": clients, "end_users": endUsers})
}

// encode returns registry, a registry file, as JSON.
func encode(t *testing.T, registry map[string]any) string {
	t.Helper()
	b, err := json.Marshal(registry)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ordersServer returns a Resource Server in a registry file, with one
// scope.
func ordersServer() entry {
	return entry{
		"identifier": "https://api.example/orders",
		"scopes":     []entry{{"scope": "orders:read", "description": "read your orders"}},
	}
}

// machineClient returns a Client in a registry file registered for
// client_credentials alone, for ordersServer's scope.
func machineClient() entry {
	return entry{
		"client_id":                  "batch",
		"grant_types":                []string{"client_credentials"},
		"token_endpoint_auth_method": "client_secret_basic",
		"client_secret_hash":         testSecretHash,
		"resource_servers":           []string{"https://api.example/orders"},
		"scope":                      "orders:read",
	}
}

// registryWithResourceServers encodes a registry file of resourceServers
// and clients, and no End-User.
func registryWithResourceServers(t *testing.T, resourceServers, clients []entry) string {
	t.Helper()
	return encode(t, map[string]any{"resource_servers": resourceServers, "clients": clients, "end_users": []entry{}})
}

// with returns a copy of e with key set to value, or removed if value is nil.
func with(e entry, key string, value any) entry {
	e = maps.Clone(e)
	if value == nil {
		delete(e, key)
	} else {
		e[key] = value
	}
	return e
}

// pulsar refuses to start on a registry file that is missing or invalid,
// with an error that names PULSAR_REGISTRY and the problem.
//
// REQ-OAUTH-1: a redirect URI is absolute, without a fragment.
// REQ-OAUTH-2: every Client registers its redirect URIs, each once.
// REQ-LOGOUT-10: a post-logout redirect URI is checked as a redirect URI
// is, and listed once per Client too.
// REQ-CORE-1: a Subject is unique, at most 255 ASCII characters and
// compared as a case-sensitive string, so it is a UUID in its one
// lowercase form.
// REQ-JWTBCP-1, REQ-JWTBCP-2, REQ-JWA-1: a private_key_jwt Client's key
// names the one algorithm it signs with, which is on the allow-list, and
// is a key that algorithm takes: RSA of at least 2048 bits, or P-256.
// REQ-RESOURCE-1: a Resource Server's identifier is an absolute URI
// without a fragment, registered once, and its scopes are its own: none
// is one of OpenID Connect's or another Resource Server's. A Client lists
// only Resource Servers registered, each once.
// REQ-AT-5, REQ-BCP-15: no Resource Server's identifier is the issuer,
// the default resource, whose access tokens UserInfo accepts.
// REQ-CLIENTMETA-1, REQ-CLIENTMETA-2, REQ-CLIENTMETA-3, REQ-OAUTH-47:
// grant_types lists client_credentials alone, or authorization_code and
// refresh_token, each once; a machine Client, which lists
// client_credentials, is confidential, registers no redirect or
// post-logout redirect URIs, and lists in scope, by single spaces, scopes
// of the Resource Servers it may request, at least one and each once; no
// other Client lists scope.
// REQ-BCP-17: no Client's client_id is a UUID, in any case, the form of
// every End-User's Subject: a machine Client's is the sub of its access
// tokens, and a code-flow Client's appears beside an End-User's sub in
// theirs.
//
// REQ-BCP-18, REQ-LOGOUT-14, REQ-NATIVE-2: a redirect URI or post-logout
// redirect URI is https, http on a loopback host, or of a scheme with a
// period in its name. REQ-OAUTH-52: a Client states whether it is public,
// by its token_endpoint_auth_method, which has no default. REQ-OAUTH-61:
// a public Client has no secret or key. REQ-AT-22: no two Resource
// Servers share an identifier.
func TestRunRefusesRegistry(t *testing.T) {
	t.Parallel()

	// Not cryptotest.SetGlobalRandom: the keys' values do not matter, only
	// their types and sizes, and the tests run in parallel, which a
	// process-wide source forbids.
	ecKey, errEC := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	p384Key, errP384 := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	rsa1024Key, errRSA := rsa.GenerateKey(rand.Reader, 1024)     //nolint:gosec // G403: a key too small, for the registry to refuse.
	rsa2047Key, errRSA2047 := rsa.GenerateKey(rand.Reader, 2047) //nolint:gosec // G403: a key one bit short of 2048, for the registry to refuse.
	edKey, _, errEd := ed25519.GenerateKey(rand.Reader)
	if err := errors.Join(errEC, errP384, errRSA, errRSA2047, errEd); err != nil {
		t.Fatal(err)
	}
	publicJWKS := jwks(t, &ecKey.PublicKey)
	privateJWKS := jwks(t, ecKey)
	jwtClient := with(with(secretClient(), "client_secret_hash", nil), "token_endpoint_auth_method", "private_key_jwt")
	jwtClient["jwks"] = publicJWKS
	withKey := func(key any, alg, use string) string {
		return registryJSON(t, []entry{with(jwtClient, "jwks", jwksFor(t, key, alg, use))}, nil)
	}
	publicClient := with(with(secretClient(), "client_secret_hash", nil), "token_endpoint_auth_method", "none")
	alice := endUser()
	bob := with(with(endUser(), "username", "bob"), "sub", "0b5c3c62-1f3e-4f2b-9f43-8c1d2e3f4a5b")
	withHash := func(hash string) string {
		return registryJSON(t, nil, []entry{with(endUser(), "password_hash", hash)})
	}
	withIdentifier := func(identifier any) string {
		return registryWithResourceServers(t, []entry{with(ordersServer(), "identifier", identifier)}, nil)
	}
	withScope := func(scope entry) string {
		return registryWithResourceServers(t, []entry{with(ordersServer(), "scopes", []entry{scope})}, nil)
	}
	billingServer := with(with(ordersServer(), "identifier", "https://api.example/billing"), "scopes", []entry{{"scope": "billing:read", "description": "read your invoices"}})
	permitting := func(identifiers ...string) string {
		return registryWithResourceServers(t, []entry{ordersServer()}, []entry{with(secretClient(), "resource_servers", identifiers)})
	}
	withMachine := func(key string, value any) string {
		return registryWithResourceServers(t, []entry{ordersServer(), billingServer}, []entry{with(machineClient(), key, value)})
	}
	withGrantTypes := func(grantTypes ...string) string {
		return registryJSON(t, []entry{with(secretClient(), "grant_types", grantTypes)}, nil)
	}

	tests := []struct {
		name     string
		registry string // the file's content; empty for no file at all
		problem  string // what the error must name besides PULSAR_REGISTRY
	}{
		{name: "missing_file", registry: "", problem: "no such file"},
		{name: "malformed_JSON", registry: `{"clients": [`, problem: "unexpected EOF"},
		{name: "trailing_data", registry: `{"clients": [], "end_users": []} {}`, problem: "after top-level value"},
		{name: "null", registry: `null`, problem: "JSON object"},
		{name: "array", registry: `[]`, problem: "array"},
		{name: "unknown_member", registry: `{"clients": [], "end_users": [], "admins": []}`, problem: "admins"},
		{name: "duplicate_member", registry: `{"clients": [], "clients": []}`, problem: "clients"},
		{name: "member_in_another_case", registry: `{"Clients": []}`, problem: "Clients"},
		{name: "misspelled_client_member", registry: registryJSON(t, []entry{with(with(secretClient(), "redirect_uris", nil), "redirect_uri", "https://rp.example/callback")}, nil), problem: "redirect_uri"},
		{name: "client_without_client_id", registry: registryJSON(t, []entry{with(secretClient(), "client_id", nil)}, nil), problem: "client_id is required"},
		{name: "duplicate_client_id", registry: registryJSON(t, []entry{secretClient(), secretClient()}, nil), problem: "client_id \"rp\" is not unique"},
		{name: "client_without_auth_method", registry: registryJSON(t, []entry{with(secretClient(), "token_endpoint_auth_method", nil)}, nil), problem: "token_endpoint_auth_method is required"},
		{name: "unsupported_auth_method", registry: registryJSON(t, []entry{with(secretClient(), "token_endpoint_auth_method", "client_secret_jwt")}, nil), problem: "token_endpoint_auth_method"},
		{name: "secret_client_without_hash", registry: registryJSON(t, []entry{with(secretClient(), "client_secret_hash", nil)}, nil), problem: "client_secret_hash"},
		{name: "secret_client_with_JWKS", registry: registryJSON(t, []entry{with(with(secretClient(), "token_endpoint_auth_method", "client_secret_post"), "jwks", publicJWKS)}, nil), problem: "jwks"},
		{name: "bcrypt_secret_hash", registry: registryJSON(t, []entry{with(secretClient(), "client_secret_hash", "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy")}, nil), problem: "client_secret_hash: not of the form sha256:"},
		{name: "Argon2id_secret_hash", registry: registryJSON(t, []entry{with(secretClient(), "client_secret_hash", testHash)}, nil), problem: "make a new secret and its hash with `pulsar client-secret`"},
		{name: "private_key_jwt_client_without_JWKS", registry: registryJSON(t, []entry{with(jwtClient, "jwks", nil)}, nil), problem: "jwks"},
		{name: "private_key_jwt_client_with_empty_JWKS", registry: registryJSON(t, []entry{with(jwtClient, "jwks", map[string]any{"keys": []any{}})}, nil), problem: "jwks"},
		{name: "private_key_jwt_client_with_private_key", registry: registryJSON(t, []entry{with(jwtClient, "jwks", privateJWKS)}, nil), problem: "not a valid public key"},
		{name: "private_key_jwt_client_with_secret_hash", registry: registryJSON(t, []entry{with(jwtClient, "client_secret_hash", testSecretHash)}, nil), problem: "client_secret_hash"},
		{name: "private_key_jwt_key_without_alg", registry: withKey(&ecKey.PublicKey, "", "sig"), problem: "alg is required"},
		{name: "private_key_jwt_key_for_ES384", registry: withKey(&p384Key.PublicKey, "ES384", "sig"), problem: "alg \"ES384\""},
		{name: "private_key_jwt_key_for_none", registry: withKey(&ecKey.PublicKey, "none", "sig"), problem: "alg \"none\""},
		{name: "private_key_jwt_key_for_EdDSA", registry: withKey(edKey, "EdDSA", "sig"), problem: "alg \"EdDSA\""},
		{name: "private_key_jwt_key_for_encryption", registry: withKey(&ecKey.PublicKey, "ES256", "enc"), problem: "use \"enc\""},
		{name: "private_key_jwt_EC_key_for_RS256", registry: withKey(&ecKey.PublicKey, "RS256", "sig"), problem: "RSA key"},
		{name: "private_key_jwt_P_384_key_for_ES256", registry: withKey(&p384Key.PublicKey, "ES256", "sig"), problem: "P-256 key"},
		{name: "private_key_jwt_1024_bit_RSA_key", registry: withKey(&rsa1024Key.PublicKey, "PS256", "sig"), problem: "at least 2048 bits"},
		{name: "private_key_jwt_2047_bit_RSA_key", registry: withKey(&rsa2047Key.PublicKey, "PS256", "sig"), problem: "at least 2048 bits"},
		{name: "public_client_with_secret_hash", registry: registryJSON(t, []entry{with(publicClient, "client_secret_hash", testSecretHash)}, nil), problem: "client_secret_hash"},
		{name: "public_client_with_JWKS", registry: registryJSON(t, []entry{with(publicClient, "jwks", publicJWKS)}, nil), problem: "jwks"},
		{name: "client_without_redirect_URIs", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", nil)}, nil), problem: "redirect_uris"},
		{name: "client_with_empty_redirect_URIs", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{})}, nil), problem: "redirect_uris"},
		{name: "relative_redirect_URI", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"/callback"})}, nil), problem: "redirect_uris"},
		{name: "redirect_URI_with_fragment", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"https://rp.example/callback#top"})}, nil), problem: "redirect_uris"},
		{name: "redirect_URI_with_empty_fragment", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"https://rp.example/callback#"})}, nil), problem: "redirect_uris"},
		{name: "redirect_URI_not_a_URI", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"https://rp.example:port/"})}, nil), problem: "redirect_uris"},
		{name: "redirect_URI_with_a_space", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"https://rp.example/a b"})}, nil), problem: "redirect_uris"},
		{name: "redirect_URI_with_angle_brackets", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"https://rp.example/<x>"})}, nil), problem: "redirect_uris"},
		{name: "redirect_URI_starting_with_an_angle_bracket", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"<https://rp.example/callback>"})}, nil), problem: "RFC 3986 does not allow"},
		{name: "redirect_URI_with_braces", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"https://rp.example/{x}"})}, nil), problem: "RFC 3986 does not allow"},
		{name: "redirect_URI_with_a_caret", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"https://rp.example/a^b"})}, nil), problem: "RFC 3986 does not allow"},
		{name: "https_redirect_URI_without_host", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"https:///callback"})}, nil), problem: "redirect_uris"},
		{name: "http_redirect_URI_without_host", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"http:///callback"})}, nil), problem: "no host"},
		{name: "redirect_URI_with_http", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"http://rp.example/callback"})}, nil), problem: "must use https, or http on a loopback host"},
		{name: "redirect_URI_with_http_a_host_that_starts_with_localhost", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"http://localhost.rp.example/callback"})}, nil), problem: "must use https, or http on a loopback host"},
		{name: "redirect_URI_with_http_a_private_address", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"http://192.168.0.1/callback"})}, nil), problem: "must use https, or http on a loopback host"},
		{name: "redirect_URI_with_http_the_unspecified_address", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"http://0.0.0.0/callback"})}, nil), problem: "must use https, or http on a loopback host"},
		{name: "redirect_URI_with_http_loopback_with_a_zone", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"http://[::1%25lo0]/callback"})}, nil), problem: "must use https, or http on a loopback host"},
		{name: "redirect_URI_with_http_IPv4_mapped_loopback", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"http://[::ffff:127.0.0.1]/callback"})}, nil), problem: "must use https, or http on a loopback host"},
		{name: "redirect_URI_with_a_private_use_scheme_without_a_period", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"myapp:/callback"})}, nil), problem: "a private-use scheme with a period"},
		{name: "redirect_URI_with_the_javascript_scheme", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"javascript:alert(1)"})}, nil), problem: "a private-use scheme with a period"},
		{name: "public_clients_redirect_URI_with_http", registry: registryJSON(t, []entry{with(publicClient, "redirect_uris", []string{"http://rp.example/callback"})}, nil), problem: "redirect_uris[0]"},
		{name: "post_logout_redirect_URI_with_http", registry: registryJSON(t, []entry{with(secretClient(), "post_logout_redirect_uris", []string{"http://rp.example/signed-out"})}, nil), problem: "post_logout_redirect_uris[0]"},
		{name: "post_logout_redirect_URI_with_a_private_use_scheme_without_a_period", registry: registryJSON(t, []entry{with(secretClient(), "post_logout_redirect_uris", []string{"myapp:/signed-out"})}, nil), problem: "post_logout_redirect_uris[0]"},
		{name: "relative_post_logout_redirect_URI", registry: registryJSON(t, []entry{with(secretClient(), "post_logout_redirect_uris", []string{"/signed-out"})}, nil), problem: "post_logout_redirect_uris[0]"},
		{name: "post_logout_redirect_URI_with_fragment", registry: registryJSON(t, []entry{with(secretClient(), "post_logout_redirect_uris", []string{"https://rp.example/signed-out#top"})}, nil), problem: "post_logout_redirect_uris[0]"},
		{name: "post_logout_redirect_URI_not_a_URI", registry: registryJSON(t, []entry{with(secretClient(), "post_logout_redirect_uris", []string{"https://rp.example/a b"})}, nil), problem: "post_logout_redirect_uris[0]"},
		{name: "https_post_logout_redirect_URI_without_host", registry: registryJSON(t, []entry{with(secretClient(), "post_logout_redirect_uris", []string{"https:///signed-out"})}, nil), problem: "post_logout_redirect_uris[0]"},
		{name: "duplicate_post_logout_redirect_URI", registry: registryJSON(t, []entry{with(secretClient(), "post_logout_redirect_uris", []string{"https://rp.example/signed-out", "https://rp.example/signed-out"})}, nil), problem: "post_logout_redirect_uris[1]"},
		{name: "duplicate_redirect_URI", registry: registryJSON(t, []entry{with(secretClient(), "redirect_uris", []string{"https://rp.example/callback", "https://rp.example/callback"})}, nil), problem: "redirect_uris[1]"},
		{name: "End_User_without_Subject", registry: registryJSON(t, nil, []entry{with(alice, "sub", nil)}), problem: "sub"},
		{name: "Subject_not_a_UUID", registry: registryJSON(t, nil, []entry{with(alice, "sub", "alice")}), problem: "sub"},
		{name: "Subject_in_uppercase", registry: registryJSON(t, nil, []entry{with(alice, "sub", "7C9E6679-7425-40DE-944B-E07FC1F90AE7")}), problem: "sub"},
		{name: "Subject_in_braces", registry: registryJSON(t, nil, []entry{with(alice, "sub", "{7c9e6679-7425-40de-944b-e07fc1f90ae7}")}), problem: "sub"},
		{name: "Subject_without_hyphens", registry: registryJSON(t, nil, []entry{with(alice, "sub", "7c9e6679742540de944be07fc1f90ae7")}), problem: "sub"},
		{name: "Subject_with_another_character_for_a_hyphen", registry: registryJSON(t, nil, []entry{with(alice, "sub", "7c9e6679_7425-40de-944b-e07fc1f90ae7")}), problem: "sub"},
		{name: "Subject_with_a_character_below_0", registry: registryJSON(t, nil, []entry{with(alice, "sub", "7c9e667/-7425-40de-944b-e07fc1f90ae7")}), problem: "sub"},
		{name: "Subject_with_a_letter_after_f", registry: registryJSON(t, nil, []entry{with(alice, "sub", "7c9e667g-7425-40de-944b-e07fc1f90ae7")}), problem: "sub"},
		{name: "duplicate_Subject", registry: registryJSON(t, nil, []entry{alice, with(bob, "sub", alice["sub"])}), problem: "is not unique"},
		{name: "End_User_without_username", registry: registryJSON(t, nil, []entry{with(alice, "username", nil)}), problem: "username is required"},
		{name: "duplicate_username", registry: registryJSON(t, nil, []entry{alice, with(bob, "username", "alice")}), problem: "username \"alice\" is not unique"},
		{name: "End_User_without_password_hash", registry: registryJSON(t, nil, []entry{with(alice, "password_hash", nil)}), problem: "password_hash"},
		{name: "unknown_claim", registry: registryJSON(t, nil, []entry{with(alice, "claims", map[string]any{"favorite_color": "blue"})}), problem: "favorite_color"},
		{name: "claim_of_the_wrong_type", registry: registryJSON(t, nil, []entry{with(alice, "claims", map[string]any{"email_verified": "yes"})}), problem: "email_verified"},
		{name: "Subject_among_claims", registry: registryJSON(t, nil, []entry{with(alice, "claims", map[string]any{"sub": "someone-else"})}), problem: "sub"},
		{name: "bcrypt_hash", registry: withHash("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"), problem: "password_hash"},
		{name: "Argon2i_hash", registry: withHash("$argon2i$v=19$m=64,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_of_version_16", registry: withHash("$argon2id$v=16$m=64,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_without_version", registry: withHash("$argon2id$m=64,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_with_too_little_memory", registry: withHash("$argon2id$v=19$m=7,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_with_more_memory_than_RFC_9106_recommends", registry: withHash("$argon2id$v=19$m=2097153,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_with_no_iterations", registry: withHash("$argon2id$v=19$m=64,t=0,p=1$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_with_no_parallelism", registry: withHash("$argon2id$v=19$m=64,t=1,p=0$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_with_parameters_out_of_order", registry: withHash("$argon2id$v=19$t=1,m=64,p=1$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_with_a_leading_zero", registry: withHash("$argon2id$v=19$m=064,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_with_an_extra_parameter", registry: withHash("$argon2id$v=19$m=64,t=1,p=1,keyid=AAAA$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_with_a_short_salt", registry: withHash("$argon2id$v=19$m=64,t=1,p=1$cHVsc2E$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_with_padded_base64", registry: withHash("$argon2id$v=19$m=64,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA==$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"), problem: "password_hash"},
		{name: "Argon2id_hash_with_invalid_base64", registry: withHash("$argon2id$v=19$m=64,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA$!!!!"), problem: "password_hash"},
		{name: "Argon2id_hash_without_hash", registry: withHash("$argon2id$v=19$m=64,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA"), problem: "password_hash"},
		{name: "plain_password", registry: withHash("correct horse"), problem: "password_hash"},
		{name: "Resource_Server_without_identifier", registry: withIdentifier(nil), problem: "identifier is required"},
		{name: "relative_identifier", registry: withIdentifier("/orders"), problem: "resource_servers[0]"},
		{name: "identifier_with_fragment", registry: withIdentifier("https://api.example/orders#top"), problem: "fragment"},
		{name: "identifier_with_empty_fragment", registry: withIdentifier("https://api.example/orders#"), problem: "fragment"},
		{name: "identifier_not_a_URI", registry: withIdentifier("https://api.example/a b"), problem: "resource_servers[0]"},
		{name: "https_identifier_without_host", registry: withIdentifier("https:///orders"), problem: "no host"},
		{name: "duplicate_identifier", registry: registryWithResourceServers(t, []entry{ordersServer(), with(billingServer, "identifier", "https://api.example/orders")}, nil), problem: "identifier \"https://api.example/orders\" is not unique"},
		{name: "misspelled_Resource_Server_member", registry: registryWithResourceServers(t, []entry{with(ordersServer(), "scope", []string{"orders:read"})}, nil), problem: "scope"},
		{name: "identifier_that_is_the_issuer", registry: withIdentifier(loopbackIssuer), problem: "PULSAR_ISSUER"},
		{name: "Resource_Server_without_scopes", registry: registryWithResourceServers(t, []entry{with(ordersServer(), "scopes", nil)}, nil), problem: "at least one scope"},
		{name: "Resource_Server_with_empty_scopes", registry: registryWithResourceServers(t, []entry{with(ordersServer(), "scopes", []entry{})}, nil), problem: "at least one scope"},
		{name: "scope_without_value", registry: withScope(entry{"description": "read your orders"}), problem: "scope is required"},
		{name: "scope_without_description", registry: withScope(entry{"scope": "orders:read"}), problem: "description is required"},
		{name: "scope_with_a_space", registry: withScope(entry{"scope": "orders read", "description": "read your orders"}), problem: "RFC 6749"},
		{name: "scope_with_a_quotation_mark", registry: withScope(entry{"scope": `orders"read`, "description": "read your orders"}), problem: "RFC 6749"},
		{name: "scope_with_a_backslash", registry: withScope(entry{"scope": `orders\read`, "description": "read your orders"}), problem: "RFC 6749"},
		{name: "scope_starting_with_a_quotation_mark", registry: withScope(entry{"scope": `"orders`, "description": "read your orders"}), problem: "RFC 6749"},
		{name: "scope_with_a_character_after_the_tilde", registry: withScope(entry{"scope": "orders\u007f", "description": "read your orders"}), problem: "RFC 6749"},
		{name: "scope_openid", registry: withScope(entry{"scope": "openid", "description": "x"}), problem: "OpenID Connect"},
		{name: "scope_profile", registry: withScope(entry{"scope": "profile", "description": "x"}), problem: "OpenID Connect"},
		{name: "scope_email", registry: withScope(entry{"scope": "email", "description": "x"}), problem: "OpenID Connect"},
		{name: "scope_address", registry: withScope(entry{"scope": "address", "description": "x"}), problem: "OpenID Connect"},
		{name: "scope_phone", registry: withScope(entry{"scope": "phone", "description": "x"}), problem: "OpenID Connect"},
		{name: "scope_offline_access", registry: withScope(entry{"scope": "offline_access", "description": "x"}), problem: "OpenID Connect"},
		{name: "scope_listed_twice", registry: registryWithResourceServers(t, []entry{with(ordersServer(), "scopes", []entry{{"scope": "orders:read", "description": "a"}, {"scope": "orders:read", "description": "b"}})}, nil), problem: `scopes[1]: scope "orders:read" is listed twice`},
		{name: "scope_of_another_Resource_Server", registry: registryWithResourceServers(t, []entry{ordersServer(), with(billingServer, "scopes", []entry{{"scope": "orders:read", "description": "x"}})}, nil), problem: "https://api.example/orders"},
		{name: "client_naming_an_unknown_Resource_Server", registry: permitting("https://api.example/billing"), problem: "resource_servers[0]"},
		{name: "client_naming_a_Resource_Server_twice", registry: permitting("https://api.example/orders", "https://api.example/orders"), problem: "resource_servers[1]"},
		{name: "unknown_grant_type", registry: withGrantTypes("password"), problem: "grant_types[0]"},
		{name: "grant_type_listed_twice", registry: withGrantTypes("authorization_code", "authorization_code"), problem: "grant_types[1]"},
		{name: "empty_grant_types", registry: withGrantTypes([]string{}...), problem: "grant_types"},
		{name: "authorization_code_alone", registry: withGrantTypes("authorization_code"), problem: "grant_types"},
		{name: "refresh_token_alone", registry: withGrantTypes("refresh_token"), problem: "grant_types"},
		{name: "scope_on_a_Client_of_the_code_flow", registry: registryWithResourceServers(t, []entry{ordersServer()}, []entry{with(with(secretClient(), "resource_servers", []string{"https://api.example/orders"}), "scope", "orders:read")}), problem: "scope is allowed only for client_credentials"},
		{name: "machine_client_also_for_authorization_code", registry: withMachine("grant_types", []string{"client_credentials", "authorization_code"}), problem: "alone"},
		{name: "machine_client_also_for_refresh_token", registry: withMachine("grant_types", []string{"refresh_token", "client_credentials"}), problem: "alone"},
		{name: "public_machine_client", registry: registryWithResourceServers(t, []entry{ordersServer()}, []entry{with(with(machineClient(), "client_secret_hash", nil), "token_endpoint_auth_method", "none")}), problem: "confidential"},
		{name: "machine_client_with_redirect_URIs", registry: withMachine("redirect_uris", []string{"https://rp.example/callback"}), problem: "redirect_uris is not allowed"},
		{name: "machine_client_with_post_logout_redirect_URIs", registry: withMachine("post_logout_redirect_uris", []string{"https://rp.example/signed-out"}), problem: "post_logout_redirect_uris is not allowed"},
		{name: "machine_client_whose_client_id_is_a_UUID", registry: withMachine("client_id", "7c9e6679-7425-40de-944b-e07fc1f90ae7"), problem: "is a UUID"},
		{name: "machine_client_whose_client_id_is_an_uppercase_UUID", registry: withMachine("client_id", "7C9E6679-7425-40DE-944B-E07FC1F90AE7"), problem: "is a UUID"},
		{name: "code_flow_client_whose_client_id_is_a_UUID", registry: registryJSON(t, []entry{with(secretClient(), "client_id", "7c9e6679-7425-40de-944b-e07fc1f90ae7")}, nil), problem: "is a UUID"},
		{name: "public_client_whose_client_id_is_a_mixed_case_UUID", registry: registryJSON(t, []entry{with(publicClient, "client_id", "7c9e6679-7425-40DE-944b-e07fc1f90ae7")}, nil), problem: "is a UUID"},
		{name: "machine_client_without_scope", registry: withMachine("scope", nil), problem: "scope is required"},
		{name: "machine_client_with_empty_scope", registry: withMachine("scope", ""), problem: "scope is required"},
		{name: "machine_client_with_a_scope_of_a_Resource_Server_not_listed", registry: withMachine("scope", "orders:read billing:read"), problem: `"billing:read"`},
		{name: "machine_client_with_an_unknown_scope", registry: withMachine("scope", "orders:write"), problem: `"orders:write"`},
		{name: "machine_client_with_openid", registry: withMachine("scope", "openid"), problem: `"openid"`},
		{name: "machine_client_with_a_scope_listed_twice", registry: withMachine("scope", "orders:read orders:read"), problem: "listed twice"},
		{name: "machine_client_with_scopes_separated_by_two_spaces", registry: withMachine("scope", "orders:read  orders:read"), problem: "single spaces"},
		{name: "machine_client_with_a_leading_space", registry: withMachine("scope", " orders:read"), problem: "single spaces"},
		{name: "machine_client_with_a_scope_that_is_not_a_scope_token", registry: withMachine("scope", `orders"read`), problem: "RFC 6749"},
		{name: "machine_client_with_a_scope_starting_outside_scope_token", registry: withMachine("scope", `"orders:read`), problem: "RFC 6749"},
		{name: "machine_client_without_Resource_Servers", registry: withMachine("resource_servers", nil), problem: `"orders:read"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "missing.json")
			if tt.registry != "" {
				path = writeRegistry(t, tt.registry)
			}
			env := map[string]string{
				"PULSAR_ISSUER":       loopbackIssuer,
				"PULSAR_DATABASE_URL": postgrestest.UnreachableURL(t),
				"PULSAR_SECRET":       testSecret,
				"PULSAR_REGISTRY":     path,
			}
			err := runCanceled(t, env)
			if err == nil || !strings.Contains(err.Error(), "PULSAR_REGISTRY") || !strings.Contains(err.Error(), tt.problem) {
				t.Errorf("run() = %v, want an error naming PULSAR_REGISTRY and %q", err, tt.problem)
			}
		})
	}
}

// pulsar refuses to start without PULSAR_REGISTRY.
func TestRunRequiresRegistry(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": postgrestest.UnreachableURL(t),
		"PULSAR_SECRET":       testSecret,
	}
	err := runCanceled(t, env)
	if err == nil || !strings.Contains(err.Error(), "PULSAR_REGISTRY") {
		t.Errorf("run() = %v, want an error naming PULSAR_REGISTRY", err)
	}
}

// pulsar starts with a registry of each kind of Client and an End-User
// with claims.
//
// REQ-OAUTH-1, REQ-CORE-1, REQ-LOGOUT-10, REQ-RESOURCE-1, REQ-AT-5: the
// forms the refusals above allow. A Resource Server's identifier may be a
// URN, or have a query, which RFC 8707 §2 discourages without forbidding.
// It may differ from the issuer by a trailing slash alone, since UserInfo
// compares aud with the issuer as strings, and refuses its tokens.
// REQ-CLIENTMETA-1, REQ-CLIENTMETA-2: a Client may list
// authorization_code and refresh_token, in either order, as it may leave
// grant_types out; a machine Client, by any confidential method, lists
// scopes of each Resource Server it may request. A client_id may be a
// UUID's 32 hexadecimal digits without hyphens, which is not a UUID's
// form, and so no Subject's.
//
// REQ-BCP-18, REQ-LOGOUT-14, REQ-NATIVE-2: any Client, confidential ones
// included, may register http on a loopback host, by address or as
// localhost, and a private-use scheme with a period in its name, for both
// kinds of redirect URI.
func TestRunAcceptsRegistry(t *testing.T) {
	t.Parallel()

	// Not cryptotest.SetGlobalRandom, as in TestRunRefusesRegistry.
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	jwtClient := with(with(with(secretClient(), "client_secret_hash", nil), "token_endpoint_auth_method", "private_key_jwt"), "client_id", "jwt")
	jwtClient["jwks"] = jwks(t, &ecKey.PublicKey)
	b, err := json.Marshal(map[string]any{
		"resource_servers": []entry{
			ordersServer(),
			{"identifier": "urn:example:billing", "scopes": []entry{
				{"scope": "billing:read", "description": "read your invoices"},
				{"scope": "https://api.example/billing.write", "description": "pay your invoices"},
			}},
			{"identifier": "https://api.example/reports?tenant=a", "scopes": []entry{
				{"scope": "reports", "description": "read your reports"},
				{"scope": "!reports~", "description": "read every report"},
			}},
			{"identifier": loopbackIssuer + "/", "scopes": []entry{{"scope": "local", "description": "use the local service"}}},
		},
		"clients": []entry{
			with(secretClient(), "resource_servers", []string{"https://api.example/orders", "urn:example:billing"}),
			with(with(secretClient(), "client_id", "post"), "token_endpoint_auth_method", "client_secret_post"),
			jwtClient,
			with(with(with(secretClient(), "client_secret_hash", nil), "token_endpoint_auth_method", "none"), "client_id", "native"),
			with(with(with(secretClient(), "client_id", "app"), "redirect_uris", []string{
				"https://rp.example/callback?tenant=a",
				"com.example.app:/oauth2redirect",
				"http://127.0.0.1:8080/callback",
				"http://127.1.2.3/callback",
				"http://[::1]:8080/callback",
				"http://localhost:8080/callback",
				"http://LOCALHOST:8080/callback",
				"https://rp.example/Zz9",
			}), "post_logout_redirect_uris", []string{
				"https://rp.example/signed-out?tenant=a",
				"com.example.app:/signed-out",
				"http://localhost:8080/signed-out",
				"http://127.0.0.1:8080/signed-out",
			}),
			with(with(secretClient(), "client_id", "listed"), "grant_types", []string{"refresh_token", "authorization_code"}),
			with(with(machineClient(), "resource_servers", []string{"https://api.example/orders", "urn:example:billing"}), "scope", "orders:read https://api.example/billing.write"),
			with(with(with(with(machineClient(), "client_id", "7c9e6679742540de944be07fc1f90ae7"), "client_secret_hash", nil), "token_endpoint_auth_method", "private_key_jwt"), "jwks", jwksFor(t, &ecKey.PublicKey, "ES256", "")),
		},
		"end_users": []entry{
			with(endUser(), "claims", map[string]any{
				"name":           "Alice Example",
				"email":          "alice@example.com",
				"email_verified": true,
				"address":        map[string]any{"country": "NZ"},
				"updated_at":     1700000000,
			}),
			with(with(endUser(), "sub", "0b5c3c62-1f3e-4f2b-9f43-8c1d2e3f4a5b"), "username", "Alice"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	p := start(t, map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": postgrestest.NewDatabase(t),
		"PULSAR_REGISTRY":     writeRegistry(t, string(b)),
	})
	p.waitListening()
	p.waitKeysLoaded()
	if err := p.stop(); err != nil {
		t.Errorf("run() = %v, want nil after cancellation", err)
	}
}
