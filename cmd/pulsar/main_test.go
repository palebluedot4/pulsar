package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"maps"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3/lock"

	"github.com/palebluedot4/pulsar/internal/postgres"
	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
	"github.com/palebluedot4/pulsar/internal/signing"
)

// loopbackIssuer is an issuer pulsar accepts without TLS, for tests about
// something else.
const loopbackIssuer = "http://127.0.0.1"

// testSecret is a valid PULSAR_SECRET: "0123456789abcdef0123456789abcdef"
// in base64. start supplies it when a test gives none.
const testSecret = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=" //nolint:gosec // G101: a test value, guarding nothing.

// testRegistry is a valid PULSAR_REGISTRY, with no Client or End-User.
// start supplies it when a test gives none.
const testRegistry = "testdata/registry.json"

// runWithoutConfig runs pulsar with args after the program name and an
// empty environment, and returns what it printed and run's result.
func runWithoutConfig(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	noEnv := func(string) string { return "" }
	err := run(t.Context(), append([]string{"pulsar"}, args...), noEnv, &out)
	return out.String(), err
}

// `pulsar --help`, in the forms Go's flag package takes, prints the usage
// and succeeds, with no configuration at all.
func TestRunHelp(t *testing.T) {
	t.Parallel()

	for _, arg := range []string{"--help", "-help", "-h"} {
		out, err := runWithoutConfig(t, arg)
		if err != nil {
			t.Errorf("run(%s) = %v, want nil", arg, err)
		}
		if want := usage + "\n"; out != want {
			t.Errorf("run(%s) printed %q, want %q", arg, out, want)
		}
	}
}

func TestRun(t *testing.T) {
	t.Parallel()

	p := start(t, map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": postgrestest.NewDatabase(t),
	})
	listening := p.waitFor("listening")
	if want := buildVersion(); listening.Version != want {
		t.Errorf("run() logged listening with version %q, want %q", listening.Version, want)
	}
	addr := listening.Addr
	p.waitMigrated()
	p.waitKeysLoaded()

	for _, path := range []string{"/livez", "/readyz", "/jwks"} {
		if got := status(t, "http://"+addr+path); got != http.StatusOK {
			t.Errorf("GET %s status = %d, want %d", path, got, http.StatusOK)
		}
	}

	if err := p.stop(); err != nil {
		t.Errorf("run() = %v, want nil after cancellation", err)
	}
}

// REQ-DISC-1, REQ-DISC-17, REQ-ISS-3: an issuer that is https, or http on
// a loopback host, is accepted and published exactly as configured.
func TestRunPublishesIssuer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		issuer string
		path   string
	}{
		{name: "https", issuer: "https://op.example", path: "/.well-known/openid-configuration"},
		{name: "https_with_port_and_path", issuer: "https://op.example:8443/tenant", path: "/tenant/.well-known/openid-configuration"},
		{name: "http_on_127_0_0_1", issuer: "http://127.0.0.1:8080", path: "/.well-known/openid-configuration"},
		{name: "http_on_IPv6_loopback", issuer: "http://[::1]", path: "/.well-known/openid-configuration"},
		{name: "http_on_localhost", issuer: "http://localhost", path: "/.well-known/openid-configuration"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := start(t, map[string]string{
				"PULSAR_ISSUER":       tt.issuer,
				"PULSAR_DATABASE_URL": postgrestest.NewDatabase(t),
			})
			addr := p.waitListening()
			if got := discoveredIssuer(t, http.DefaultClient, "http://"+addr+tt.path); got != tt.issuer {
				t.Errorf("GET %s issuer = %q, want %q", tt.path, got, tt.issuer)
			}
			if err := p.stop(); err != nil {
				t.Errorf("run() = %v, want nil after cancellation", err)
			}
		})
	}
}

func TestRunServesTLS(t *testing.T) {
	t.Parallel()

	certFile, keyFile, roots := writeCertificate(t)
	p := start(t, map[string]string{
		"PULSAR_ISSUER":       "https://127.0.0.1",
		"PULSAR_DATABASE_URL": postgrestest.NewDatabase(t),
		"PULSAR_TLS_CERT":     certFile,
		"PULSAR_TLS_KEY":      keyFile,
	})
	addr := p.waitListening()
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12},
	}}
	if got, want := discoveredIssuer(t, client, "https://"+addr+"/.well-known/openid-configuration"), "https://127.0.0.1"; got != want {
		t.Errorf("GET /.well-known/openid-configuration over TLS issuer = %q, want %q", got, want)
	}
	if err := p.stop(); err != nil {
		t.Errorf("run() = %v, want nil after cancellation", err)
	}
}

// REQ-DISC-1, REQ-ISS-3: the issuer must be an https URL with no query or
// fragment; the loopback exception is the departure recorded beside it.
// REQ-DISC-13: an issuer never has a terminating slash to remove.
func TestRunRefusesInvalidConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		env     map[string]string
		setting string // the setting the error must name
	}{
		{name: "missing_issuer", env: map[string]string{}, setting: "PULSAR_ISSUER"},
		{name: "relative_issuer", env: map[string]string{"PULSAR_ISSUER": "/op"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_without_host", env: map[string]string{"PULSAR_ISSUER": "https:///op"}, setting: "PULSAR_ISSUER"},
		{name: "http_issuer", env: map[string]string{"PULSAR_ISSUER": "http://op.example"}, setting: "PULSAR_ISSUER"},
		{name: "http_issuer_under_localhost", env: map[string]string{"PULSAR_ISSUER": "http://localhost.op.example"}, setting: "PULSAR_ISSUER"},
		{name: "http_issuer_on_an_address_not_loopback", env: map[string]string{"PULSAR_ISSUER": "http://192.0.2.1"}, setting: "PULSAR_ISSUER"},
		{name: "other_scheme", env: map[string]string{"PULSAR_ISSUER": "ftp://op.example"}, setting: "PULSAR_ISSUER"},
		{name: "other_scheme_on_a_loopback_host", env: map[string]string{"PULSAR_ISSUER": "ftp://127.0.0.1:2121"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_fragment", env: map[string]string{"PULSAR_ISSUER": "https://op.example#top"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_empty_fragment", env: map[string]string{"PULSAR_ISSUER": "https://op.example#"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_query", env: map[string]string{"PULSAR_ISSUER": "https://op.example?tenant=a"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_empty_query", env: map[string]string{"PULSAR_ISSUER": "https://op.example?"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_userinfo", env: map[string]string{"PULSAR_ISSUER": "https://user@op.example"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_empty_port", env: map[string]string{"PULSAR_ISSUER": "https://op.example:"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_default_https_port", env: map[string]string{"PULSAR_ISSUER": "https://op.example:443"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_default_http_port", env: map[string]string{"PULSAR_ISSUER": "http://localhost:80"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_uppercase_host", env: map[string]string{"PULSAR_ISSUER": "https://OP.example"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_dot_segment", env: map[string]string{"PULSAR_ISSUER": "https://op.example/."}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_encoded_dot_segment", env: map[string]string{"PULSAR_ISSUER": "https://op.example/%2e"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_dot_dot_segment", env: map[string]string{"PULSAR_ISSUER": "https://op.example/a/../b"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_with_empty_segment", env: map[string]string{"PULSAR_ISSUER": "https://op.example//tenant"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_not_in_canonical_form", env: map[string]string{"PULSAR_ISSUER": "HTTPS://op.example"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_ending_with_slash", env: map[string]string{"PULSAR_ISSUER": "https://op.example/"}, setting: "PULSAR_ISSUER"},
		{name: "issuer_path_ending_with_slash", env: map[string]string{"PULSAR_ISSUER": "https://op.example/tenant/"}, setting: "PULSAR_ISSUER"},
		{
			name: "TLS_with_http_issuer",
			env: map[string]string{
				"PULSAR_ISSUER":   "http://127.0.0.1",
				"PULSAR_TLS_CERT": "cert.pem",
				"PULSAR_TLS_KEY":  "key.pem",
			},
			setting: "PULSAR_ISSUER",
		},
		{
			name:    "certificate_without_key",
			env:     map[string]string{"PULSAR_ISSUER": "https://op.example", "PULSAR_TLS_CERT": "cert.pem"},
			setting: "PULSAR_TLS_KEY",
		},
		{
			name:    "key_without_certificate",
			env:     map[string]string{"PULSAR_ISSUER": "https://op.example", "PULSAR_TLS_KEY": "key.pem"},
			setting: "PULSAR_TLS_CERT",
		},
		{
			name: "unreadable_certificate_and_key",
			env: map[string]string{
				"PULSAR_ISSUER":   "https://op.example",
				"PULSAR_TLS_CERT": "testdata/missing-cert.pem",
				"PULSAR_TLS_KEY":  "testdata/missing-key.pem",
			},
			setting: "PULSAR_TLS_CERT",
		},
	}
	// A well-formed database URL, so that no case fails for want of one.
	// The context below is canceled, so it is never connected to.
	databaseURL := postgrestest.UnreachableURL(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := maps.Clone(tt.env)
			env["PULSAR_DATABASE_URL"] = databaseURL
			env["PULSAR_SECRET"] = testSecret
			env["PULSAR_REGISTRY"] = testRegistry
			err := runCanceled(t, env)
			if err == nil || !strings.Contains(err.Error(), tt.setting) {
				t.Errorf("run() = %v, want an error naming %s", err, tt.setting)
			}
		})
	}
}

func TestRunDoesNotEchoIssuerPassword(t *testing.T) {
	t.Parallel()

	const password = "hunter2"
	tests := []struct {
		name   string
		issuer string
	}{
		{name: "userinfo", issuer: "https://user:" + password + "@op.example"},
		{name: "fails_to_parse", issuer: "https://user:" + password + "@op.example:abc"},
		{name: "no_host", issuer: "https://user:" + password + "@/tenant"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := runCanceled(t, map[string]string{"PULSAR_ISSUER": tt.issuer})
			if err == nil || !strings.Contains(err.Error(), "PULSAR_ISSUER") || strings.Contains(err.Error(), password) {
				t.Errorf("run() = %v, want an error naming PULSAR_ISSUER without the password", err)
			}
		})
	}
}

// pulsar ends with an error when PULSAR_DATABASE_URL is unusable, one that
// names the setting and never repeats the password in it.
func TestRunRefusesDatabaseURL(t *testing.T) {
	t.Parallel()

	unreachable, err := url.Parse(postgrestest.UnreachableURL(t))
	if err != nil {
		t.Fatal(err)
	}
	unreachable.User = url.UserPassword("pulsar", "hunter2")

	tests := []struct {
		name        string
		databaseURL string
	}{
		{name: "unset", databaseURL: ""},
		{name: "malformed", databaseURL: "not a connection string"},
		{name: "malformed_with_a_password", databaseURL: "postgres://pulsar:hunter2@localhost:notaport/pulsar"},
		{name: "unreachable_with_a_password", databaseURL: unreachable.String()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := map[string]string{
				"PULSAR_ADDR":         "127.0.0.1:0",
				"PULSAR_ISSUER":       loopbackIssuer,
				"PULSAR_DATABASE_URL": tt.databaseURL,
				"PULSAR_SECRET":       testSecret,
				"PULSAR_REGISTRY":     testRegistry,
			}
			getenv := func(key string) string { return env[key] }
			err := run(t.Context(), nil, getenv, io.Discard)
			if err == nil {
				t.Fatal("run() = nil, want an error naming PULSAR_DATABASE_URL")
			}
			if !strings.Contains(err.Error(), "PULSAR_DATABASE_URL") {
				t.Errorf("run() = %q, want an error naming PULSAR_DATABASE_URL", err)
			}
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("run() = %q, want an error without the password", err)
			}
		})
	}
}

// pulsar refuses to start unless PULSAR_SECRET is 32 bytes in standard,
// padded base64, with an error that names the setting and never repeats
// its value. REQ-JWK-4: the secret is a symmetric key, and with it anyone
// who reads the database has the private keys.
func TestRunRefusesSecret(t *testing.T) {
	t.Parallel()

	// Every secret holds this, in the clear or once decoded, so an error that
	// echoes the decoded secret is caught, as is one that echoes the value.
	const marker = "hunter2"
	// secret returns size bytes: the marker, then fill.
	secret := func(size int, fill string) []byte {
		return []byte(marker + strings.Repeat(fill, size-len(marker)))
	}
	std := base64.StdEncoding.EncodeToString
	tests := []struct {
		name   string
		secret string
	}{
		{name: "unset", secret: ""},
		{name: "not_base64", secret: marker + "!not base64!"},
		{name: "31_bytes", secret: std(secret(31, "x"))},
		{name: "33_bytes", secret: std(secret(33, "x"))},
		{name: "32_bytes_unpadded", secret: base64.RawStdEncoding.EncodeToString(secret(32, "x"))},
		{name: "32_bytes_URL_alphabet", secret: base64.URLEncoding.EncodeToString(secret(32, "\xff"))},
		{name: "32_bytes_surrounded_by_spaces", secret: " " + std(secret(32, "x")) + " "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := map[string]string{
				"PULSAR_ISSUER":       loopbackIssuer,
				"PULSAR_DATABASE_URL": postgrestest.UnreachableURL(t),
				"PULSAR_SECRET":       tt.secret,
			}
			err := runCanceled(t, env)
			if err == nil || !strings.Contains(err.Error(), "PULSAR_SECRET") {
				t.Fatalf("run() = %v, want an error naming PULSAR_SECRET", err)
			}
			if tt.secret != "" && strings.Contains(err.Error(), strings.TrimSpace(tt.secret)) {
				t.Errorf("run() = %q, want an error without the secret", err)
			}
			if strings.Contains(err.Error(), marker) {
				t.Errorf("run() = %q, want an error without the decoded secret", err)
			}
		})
	}
}

// The first start generates a signing key and publishes it; a restart
// publishes the same key rather than another.
func TestRunReusesSigningKey(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": postgrestest.NewDatabase(t),
	}
	var published []jwkSet
	for range 2 {
		p := start(t, env)
		addr := p.waitListening()
		p.waitKeysLoaded()
		published = append(published, fetchJWKS(t, "http://"+addr+"/jwks"))
		if err := p.stop(); err != nil {
			t.Fatalf("run() = %v, want nil", err)
		}
	}
	if got := len(published[0].Keys); got != 1 {
		t.Errorf("GET /jwks after the first start has %d keys, want 1", got)
	}
	if diff := cmp.Diff(published[0], published[1]); diff != "" {
		t.Errorf("GET /jwks after a restart mismatch (-first +second):\n%s", diff)
	}
}

// REQ-JWK-4: no stored value holds the private key in the clear, and the
// key cannot be used without the secret it was stored under: a start with
// another PULSAR_SECRET ends with an error before it is ready.
//
// A stored private key in PKCS #1 or PKCS #8 DER, raw or in PEM, contains
// each prime factor of the modulus as 128 consecutive octets, so the test
// looks for an octet string that divides the published modulus.
func TestRunStoresPrivateKeyEncrypted(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.NewDatabase(t)
	env := map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": databaseURL,
	}
	p := start(t, env)
	addr := p.waitListening()
	p.waitKeysLoaded()
	published := fetchJWKS(t, "http://"+addr+"/jwks")
	if err := p.stop(); err != nil {
		t.Fatalf("run() = %v, want nil", err)
	}
	if len(published.Keys) != 1 {
		t.Fatalf("GET /jwks has %d keys, want 1", len(published.Keys))
	}
	nBytes, err := base64.RawURLEncoding.DecodeString(published.Keys[0]["n"].(string))
	if err != nil {
		t.Fatalf("GET /jwks key n: %v", err)
	}
	n := new(big.Int).SetBytes(nBytes)

	rows, err := connect(t, databaseURL).Query(t.Context(), "SELECT * FROM signing_keys")
	if err != nil {
		t.Fatal(err)
	}
	stored := 0
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		for i, v := range values {
			var b []byte
			switch v := v.(type) {
			case []byte:
				b = v
			case string:
				b = []byte(v)
			default:
				continue
			}
			candidates := [][]byte{b}
			if block, _ := pem.Decode(b); block != nil {
				candidates = append(candidates, block.Bytes)
			}
			for _, c := range candidates {
				if holdsFactor(n, c, len(nBytes)/2) {
					t.Errorf("signing_keys column %s holds a prime factor of the published modulus in the clear", rows.FieldDescriptions()[i].Name)
				}
			}
			stored++
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if stored == 0 {
		t.Fatal("signing_keys holds no text or binary value, want the stored key")
	}

	env["PULSAR_SECRET"] = base64.StdEncoding.EncodeToString([]byte("another secret, of 32 bytes ...."))
	p = start(t, env)
	p.waitListening()
	logged, err := p.waitExit()
	if slices.Contains(logged, "signing keys loaded") {
		t.Errorf("run() with another PULSAR_SECRET logged %q, want it to end with an error first", "signing keys loaded")
	}
	if err == nil || !strings.Contains(err.Error(), "PULSAR_SECRET") {
		t.Errorf("run() with another PULSAR_SECRET = %v, want an error naming PULSAR_SECRET", err)
	}
}

// PULSAR_SECRET is replaced as docs/operations.md says: with pulsar stopped,
// the stored signing keys are deleted, and pulsar, started with another
// secret, publishes a new key in place of the old one.
func TestRunReplacesSecret(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.NewDatabase(t)
	env := map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": databaseURL,
	}
	var published [][]string
	for _, secret := range []string{testSecret, base64.StdEncoding.EncodeToString([]byte("another secret, of 32 bytes ...."))} {
		env["PULSAR_SECRET"] = secret
		p := start(t, env)
		addr := p.waitListening()
		p.waitKeysLoaded()
		published = append(published, kids(fetchJWKS(t, "http://"+addr+"/jwks")))
		if err := p.stop(); err != nil {
			t.Fatalf("run() = %v, want nil", err)
		}
		if _, err := connect(t, databaseURL).Exec(t.Context(), "DELETE FROM signing_keys"); err != nil {
			t.Fatal(err)
		}
	}
	if len(published[0]) != 1 || len(published[1]) != 1 || published[0][0] == published[1][0] {
		t.Errorf("GET /jwks before and after PULSAR_SECRET was replaced has the keys %q and %q, want one each, and not the same", published[0], published[1])
	}
}

// holdsFactor reports whether some size consecutive octets of b, read as a
// big-endian integer above 1, divide n.
func holdsFactor(n *big.Int, b []byte, size int) bool {
	var f, r big.Int
	for i := 0; i+size <= len(b); i++ {
		f.SetBytes(b[i : i+size])
		if f.Cmp(big.NewInt(1)) > 0 && r.Mod(n, &f).Sign() == 0 {
			return true
		}
	}
	return false
}

// Replicas starting together against a database with no signing key store
// one between them, and both publish it.
//
// Both must have found no key before either stores one, or the test would
// prove nothing; started together they rarely do, because goose's lock
// makes one wait a second to migrate. So the test holds the lock under
// which a key is stored, as a third replica storing one would, until both
// wait for it. Like goose's, the lock's ID is part of the contract.
//
// The connection string, or the database, may set another default
// isolation level. Under repeatable read a transaction's snapshot is taken
// by its first statement, the one that waits for the lock, so a recheck in
// it would miss the key stored meanwhile; under serializable one replica's
// insert would fail.
func TestRunConcurrentStartsGenerateOneKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		isolation string // default_transaction_isolation, or "" for the server's
	}{
		{name: "default_isolation"},
		{name: "repeatable_read", isolation: "repeatable read"},
		{name: "serializable", isolation: "serializable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			databaseURL := postgrestest.NewDatabase(t)
			if tt.isolation != "" {
				databaseURL = postgrestest.WithParam(t, databaseURL, "default_transaction_isolation", tt.isolation)
			}
			release := postgrestest.Hold(t, databaseURL, fmt.Sprintf("SELECT pg_advisory_xact_lock(%d)", signing.GenerationLockID))

			env := map[string]string{
				"PULSAR_ISSUER":       loopbackIssuer,
				"PULSAR_DATABASE_URL": databaseURL,
			}
			replicas := []*pulsar{start(t, env), start(t, env)}
			addrs := []string{replicas[0].waitListening(), replicas[1].waitListening()}
			// The only lock held, so the one both wait for: goose's is only
			// ever tried.
			postgrestest.WaitBlocked(t, postgrestest.Open(t, databaseURL), 2)
			release()

			var published []jwkSet
			for i, p := range replicas {
				p.waitKeysLoaded()
				published = append(published, fetchJWKS(t, "http://"+addrs[i]+"/jwks"))
			}
			for _, p := range replicas {
				if err := p.stop(); err != nil {
					t.Errorf("run() = %v, want nil", err)
				}
			}
			if got := len(published[0].Keys); got != 1 {
				t.Errorf("GET /jwks from the first replica has %d keys, want 1", got)
			}
			if diff := cmp.Diff(published[0], published[1]); diff != "" {
				t.Errorf("GET /jwks from two replicas started together mismatch (-first +second):\n%s", diff)
			}
		})
	}
}

// connect opens a connection to databaseURL of the test's own, closed when
// the test ends.
func connect(t *testing.T, databaseURL string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(context.WithoutCancel(t.Context())) }) // Closing after use; a failure loses nothing.
	return conn
}

// Restarting pulsar against a database it has already migrated applies
// nothing, and fails nothing.
func TestRunMigratesOnce(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": postgrestest.NewEmptyDatabase(t),
	}

	first := start(t, env)
	applied := first.waitMigrated()
	if err := first.stop(); err != nil {
		t.Fatalf("first run() = %v, want nil", err)
	}
	if applied == 0 {
		t.Errorf("first run() applied = %d migrations, want more than 0", applied)
	}

	second := start(t, env)
	applied = second.waitMigrated()
	if err := second.stop(); err != nil {
		t.Fatalf("second run() = %v, want nil", err)
	}
	if applied != 0 {
		t.Errorf("second run() applied = %d migrations, want 0", applied)
	}
}

// Replicas starting together against a new database migrate it once: one
// applies the migrations and the other, held by the lock, finds none left.
func TestRunConcurrentStartsMigrateOnce(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": postgrestest.NewEmptyDatabase(t),
	}
	replicas := []*pulsar{start(t, env), start(t, env)}

	var applied []int
	for _, p := range replicas {
		applied = append(applied, p.waitMigrated())
	}
	for _, p := range replicas {
		if err := p.stop(); err != nil {
			t.Errorf("run() = %v, want nil", err)
		}
	}
	migrated := 0
	for _, n := range applied {
		if n > 0 {
			migrated++
		}
	}
	if migrated != 1 {
		t.Errorf("concurrent run() applied = %v migrations, want exactly one run to apply more than 0", applied)
	}
}

// While another replica migrates, pulsar waits for it rather than migrating
// too. The other replica is stood in for by a session holding goose's
// advisory lock; the lock's ID is part of the contract, since replicas of
// two releases must exclude each other during a rolling deploy.
//
// The wait is on the real clock, not in a testing/synctest bubble. The
// bubble cannot hold this test: pulsar talks to a real PostgreSQL, and a
// goroutine waiting on the network is not durably blocked, so the bubble's
// clock gains nothing; and process-wide state that the bubble initializes
// first belongs to it. Tried on 2026-11-05, the test binary crashed with
// "select on synctest channel from outside bubble" when a parallel test
// resolved localhost after the bubble had started net's resolver.
//
// It serves meanwhile: /livez answers at once, so a liveness probe does not
// kill a replica that is rightly waiting, and /readyz and the JWK Set
// answer 503 until the migrations are applied and the signing keys loaded.
func TestRunWaitsForMigrationLock(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.NewEmptyDatabase(t)
	unlock := holdMigrationLock(t, databaseURL)

	p := start(t, map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": databaseURL,
	})
	addr := p.waitListening()
	// Long enough for pulsar to have tried the lock, and retried it once.
	wait := postgres.LockRetryInterval * 3 / 2
	select {
	case b, ok := <-p.lines:
		if ok {
			t.Fatalf("run() logged %s while another session held the migration lock, want no log line before it is released", b)
		}
		t.Fatalf("run() = %v while another session held the migration lock, want it to wait", <-p.done)
	case <-time.After(wait):
	}
	if got := status(t, "http://"+addr+"/livez"); got != http.StatusOK {
		t.Errorf("GET /livez while waiting for the migration lock status = %d, want %d", got, http.StatusOK)
	}
	if got := status(t, "http://"+addr+"/readyz"); got != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz while waiting for the migration lock status = %d, want %d", got, http.StatusServiceUnavailable)
	}
	// No key can be loaded before the schema exists.
	if got := status(t, "http://"+addr+"/jwks"); got != http.StatusServiceUnavailable {
		t.Errorf("GET /jwks while waiting for the migration lock status = %d, want %d", got, http.StatusServiceUnavailable)
	}

	unlock()
	if applied := p.waitMigrated(); applied == 0 {
		t.Errorf("run() after the lock was released applied = %d migrations, want more than 0", applied)
	}
	p.waitKeysLoaded()
	if got := status(t, "http://"+addr+"/readyz"); got != http.StatusOK {
		t.Errorf("GET /readyz after migrating and loading the signing keys status = %d, want %d", got, http.StatusOK)
	}
	if err := p.stop(); err != nil {
		t.Errorf("run() = %v, want nil", err)
	}
}

// A signal while pulsar waits to migrate, as when a rolling deploy replaces
// a replica that is still starting, is a graceful exit like one while it
// serves, not a database fault.
func TestRunStopsWhileWaitingForMigrationLock(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.NewEmptyDatabase(t)
	holdMigrationLock(t, databaseURL)

	p := start(t, map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": databaseURL,
	})
	p.waitListening()
	if err := p.stop(); err != nil {
		t.Errorf("run() stopped while waiting for the migration lock = %v, want nil", err)
	}
}

// holdMigrationLock takes goose's migration lock on databaseURL from a
// session of the test's own, as another replica migrating would hold it,
// and returns a function that releases it. The session ends with the test.
func holdMigrationLock(t *testing.T, databaseURL string) (unlock func()) {
	t.Helper()
	conn := connect(t, databaseURL)
	if _, err := conn.Exec(t.Context(), "SELECT pg_advisory_lock($1)", lock.DefaultLockID); err != nil {
		t.Fatal(err)
	}
	return func() {
		t.Helper()
		if _, err := conn.Exec(t.Context(), "SELECT pg_advisory_unlock($1)", lock.DefaultLockID); err != nil {
			t.Fatal(err)
		}
	}
}

// pulsar is a running instance of run, observed as an operator would: through
// its logs, its HTTP address and its exit error.
type pulsar struct {
	t      *testing.T
	cancel context.CancelFunc
	done   chan error  // receives run's result
	lines  chan []byte // log lines, closed when run's output ends or logErr is set
	logErr error       // why reading the log failed, if it did; read it once lines is closed
}

// start runs pulsar on a free loopback port with env, and nothing else, as
// its environment; PULSAR_SECRET is testSecret and PULSAR_REGISTRY is
// testRegistry unless env sets them.
func start(t *testing.T, env map[string]string) *pulsar {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	getenv := environment(env)
	return observe(t, cancel, func(stdout io.Writer) error {
		return run(ctx, nil, getenv, stdout)
	})
}

// observe calls runPulsar, which runs an instance, logging to stdout, until
// it ends or cancel is called, and returns the instance.
func observe(t *testing.T, cancel context.CancelFunc, runPulsar func(stdout io.Writer) error) *pulsar {
	t.Helper()
	logs, stdout := io.Pipe()
	p := &pulsar{t: t, cancel: cancel, done: make(chan error, 1), lines: make(chan []byte, 64)}
	go func() {
		p.done <- runPulsar(stdout)
		_ = stdout.Close() // An io.PipeWriter's Close always returns nil.
	}()
	go func() {
		defer close(p.lines)
		sc := bufio.NewScanner(logs)
		for sc.Scan() {
			p.lines <- bytes.Clone(sc.Bytes())
		}
		if err := sc.Err(); err != nil {
			// Nothing reads the log any more, so end the instance, and fail its
			// writes rather than block them.
			p.logErr = err
			_ = logs.CloseWithError(err) // An io.PipeReader's CloseWithError always returns nil.
			cancel()
		}
	}()
	return p
}

// runCanceled returns the error of run with env and PULSAR_ADDR, a free
// loopback port. Its context is canceled from the start, so that a
// configuration wrongly accepted makes run return at once instead of serving.
func runCanceled(t *testing.T, env map[string]string) error {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	env = maps.Clone(env)
	env["PULSAR_ADDR"] = "127.0.0.1:0"
	getenv := func(key string) string { return env[key] }
	return run(ctx, nil, getenv, io.Discard)
}

// environment returns a getenv for env, completed by [withDefaults], and
// nothing else.
func environment(env map[string]string) func(string) string {
	env = withDefaults(env)
	return func(key string) string { return env[key] }
}

// withDefaults returns a copy of env with PULSAR_ADDR a free loopback port, and
// PULSAR_SECRET testSecret and PULSAR_REGISTRY testRegistry unless env sets
// them.
func withDefaults(env map[string]string) map[string]string {
	env = maps.Clone(env)
	env["PULSAR_ADDR"] = "127.0.0.1:0"
	if _, ok := env["PULSAR_SECRET"]; !ok {
		env["PULSAR_SECRET"] = testSecret
	}
	if _, ok := env["PULSAR_REGISTRY"]; !ok {
		env["PULSAR_REGISTRY"] = testRegistry
	}
	return env
}

// logLine is a JSON log line, with the attributes the tests read.
type logLine struct {
	Msg     string `json:"msg"`
	Addr    string `json:"addr"`
	Applied int    `json:"applied"`
	KID     string `json:"kid"`
	Version string `json:"version"`
}

// logWait bounds how long a test waits for a log line, so that a pulsar
// that never logs it fails the test instead of hanging it.
const logWait = 30 * time.Second

// waitFor reads log lines until one has msg, and returns it.
func (p *pulsar) waitFor(msg string) logLine {
	p.t.Helper()
	timeout := time.After(logWait)
	for {
		select {
		case b, ok := <-p.lines:
			if !ok {
				p.failOnLogReadError()
				p.t.Fatalf("run() = %v before logging %q, want it to log %q", <-p.done, msg, msg)
			}
			var line logLine
			if err := json.Unmarshal(b, &line); err != nil {
				p.t.Fatalf("log line %q is not JSON: %v", b, err)
			}
			if line.Msg == msg {
				return line
			}
		case <-timeout:
			p.t.Fatalf("run() logged no %q within %v", msg, logWait)
		}
	}
}

// waitListening waits until the instance reports the address it listens
// on, and returns it.
func (p *pulsar) waitListening() string {
	p.t.Helper()
	return p.waitFor("listening").Addr
}

// waitMigrated waits until the instance reports its migrations applied, and
// returns how many it applied.
func (p *pulsar) waitMigrated() int {
	p.t.Helper()
	return p.waitFor("migrated").Applied
}

// waitKeysLoaded waits until the instance reports its signing keys loaded,
// after which it is ready.
func (p *pulsar) waitKeysLoaded() {
	p.t.Helper()
	p.waitFor("signing keys loaded")
}

// waitExit waits for the instance to end on its own, and returns the messages
// it logged and run's result. It fails the test if the instance has not ended
// within logWait.
func (p *pulsar) waitExit() (logged []string, err error) {
	p.t.Helper()
	timeout := time.After(logWait)
	for {
		select {
		case b, ok := <-p.lines:
			if !ok {
				p.failOnLogReadError()
				return logged, <-p.done
			}
			var line logLine
			if err := json.Unmarshal(b, &line); err != nil {
				p.t.Fatalf("log line %q is not JSON: %v", b, err)
			}
			logged = append(logged, line.Msg)
		case <-timeout:
			p.t.Fatalf("run() has not ended within %v; it logged %q", logWait, logged)
		}
	}
}

// stop cancels the instance and returns run's result.
func (p *pulsar) stop() error {
	p.t.Helper()
	p.cancel()
	for range p.lines {
	}
	p.failOnLogReadError()
	return <-p.done
}

// failOnLogReadError fails the test if reading the instance's log failed, as it
// does for a line longer than a bufio.Scanner takes. It must be called only
// once p.lines is closed.
func (p *pulsar) failOnLogReadError() {
	p.t.Helper()
	if p.logErr != nil {
		p.t.Errorf("reading the log of run() failed: %v", p.logErr)
	}
}

// get sends a GET request to url and fails the test if none comes back.
func get(t *testing.T, client *http.Client, url string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	return resp
}

// status sends a GET request to url and returns the response's status code.
func status(t *testing.T, url string) int {
	t.Helper()
	resp := get(t, http.DefaultClient, url)
	if err := resp.Body.Close(); err != nil {
		t.Errorf("close body: %v", err)
	}
	return resp.StatusCode
}

// fetchJSON fetches url with client and decodes the JSON it answers with into
// out.
func fetchJSON(t *testing.T, client *http.Client, url string, out any) {
	t.Helper()
	resp := get(t, client, url)
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d", url, resp.StatusCode, http.StatusOK)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatalf("GET %s: decode body: %v", url, err)
	}
}

// discoveredIssuer fetches the discovery document at url and returns its
// issuer.
func discoveredIssuer(t *testing.T, client *http.Client, url string) string {
	t.Helper()
	var doc struct {
		Issuer string `json:"issuer"`
	}
	fetchJSON(t, client, url, &doc)
	return doc.Issuer
}

// jwkSet is a JWK Set, with every member of each key kept, so that a
// comparison sees any difference.
type jwkSet struct {
	Keys []map[string]any `json:"keys"`
}

// fetchJWKS fetches the JWK Set at url.
func fetchJWKS(t *testing.T, url string) jwkSet {
	t.Helper()
	var set jwkSet
	fetchJSON(t, http.DefaultClient, url, &set)
	return set
}

// writeCertificate writes a self-signed certificate for 127.0.0.1, and its
// key, to PEM files, and returns their names and a pool that trusts it.
func writeCertificate(t *testing.T) (certFile, keyFile string, roots *x509.CertPool) {
	t.Helper()
	// Not cryptotest.SetGlobalRandom: the key need not be reproducible, and
	// resetting the process-wide source at cleanup races with TLS
	// connections that close in the background. Closing the client's
	// connections first is not enough: the server's connection goroutines
	// send their own close_notify after Shutdown returns.
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	// The client checks the validity period against the wall clock, so
	// this cannot run in a synctest bubble.
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(time.Hour),
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	certFile = filepath.Join(dir, "cert.pem")
	keyFile = filepath.Join(dir, "key.pem")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}), 0o600); err != nil {
		t.Fatal(err)
	}
	roots = x509.NewCertPool()
	roots.AddCert(cert)
	return certFile, keyFile, roots
}
