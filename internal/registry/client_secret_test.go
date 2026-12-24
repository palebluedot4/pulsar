package registry

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"strings"
	"testing"
	"testing/cryptotest"
)

// REQ-OAUTH-21, REQ-OAUTH-44: NewClientSecret's secret is the first 256
// bits read from crypto/rand, in unpadded base64url, which form-encoding
// leaves as it is. Its hash is "sha256:" and the SHA-256 of the secret's
// characters, in lowercase hexadecimal.
func TestNewClientSecret(t *testing.T) {
	cryptotest.SetGlobalRandom(t, 1)
	random := make([]byte, 32)
	_, _ = rand.Read(random) // crypto/rand.Read never returns an error.
	cryptotest.SetGlobalRandom(t, 1)

	secret, hash := NewClientSecret()

	if want := base64.RawURLEncoding.EncodeToString(random); secret != want {
		t.Errorf("NewClientSecret() secret = %q, want %q", secret, want)
	}
	if escaped := url.QueryEscape(secret); escaped != secret {
		t.Errorf("url.QueryEscape(NewClientSecret() secret) = %q, want it unchanged, %q", escaped, secret)
	}
	if want := secretHashOf(secret); hash != want {
		t.Errorf("NewClientSecret() hash = %q, want %q", hash, want)
	}
}

// secretHashOf returns the client_secret_hash of secret, whatever its form.
func secretHashOf(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// parseClientSecretHash accepts only the form NewClientSecret returns, and
// refuses any other, an Argon2id hash included, with an error that names
// the command that makes one and does not quote the hash.
func TestParseClientSecretHash(t *testing.T) {
	t.Parallel()

	const digits = "3ebd1fc223b7a98c58ef2fd2c0d1b8c6c0a6ca136b116691f5a57d30aa3711ff"
	tests := []struct {
		name string
		hash string
		ok   bool
	}{
		{name: "SHA-256", hash: "sha256:" + digits, ok: true},
		{name: "Argon2id", hash: "$argon2id$v=19$m=64,t=1,p=1$cHVsc2FyLXRlc3Qtc2FsdA$uyPucYpBTL3QggLzn0NmC8SoC4Vzjt3c7gsjLiRHGWc"},
		{name: "no algorithm", hash: digits},
		{name: "algorithm in uppercase", hash: "SHA256:" + digits},
		{name: "another algorithm", hash: "sha512:" + digits + digits},
		{name: "digits in uppercase", hash: "sha256:" + strings.ToUpper(digits)},
		{name: "a digit too few", hash: "sha256:" + digits[1:]},
		{name: "a byte too few", hash: "sha256:" + digits[2:]},
		{name: "a byte too many", hash: "sha256:" + digits + "00"},
		{name: "no digits", hash: "sha256:"},
		{name: "a character that is no digit", hash: "sha256:" + digits[1:] + "g"},
		{name: "base64", hash: "sha256:Pr0fwiO3qYxY7y/SwNG4xsCmyhNrEWaR9aV9MKo3Ef8="},
		{name: "a line break after", hash: "sha256:" + digits + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseClientSecretHash(tt.hash)
			if tt.ok {
				if err != nil || hex.EncodeToString(got[:]) != digits {
					t.Errorf("parseClientSecretHash(%q) = %x, %v; want %s, nil", tt.hash, got, err, digits)
				}
				return
			}
			const want = "not of the form sha256:<64 lowercase hexadecimal digits>; make a new secret and its hash with `pulsar client-secret`"
			if err == nil || err.Error() != want {
				t.Errorf("parseClientSecretHash(%q) error = %v, want %q", tt.hash, err, want)
			}
		})
	}
}

// REQ-OAUTH-21, REQ-OAUTH-44: a Client authenticates only with a secret of
// the form `pulsar client-secret` gives one, 256 bits in unpadded
// base64url, even if the registry holds the hash of another it sends.
func TestAuthenticateClientSecretForm(t *testing.T) {
	t.Parallel()

	// 43 characters: 32 bytes, with the 2 bits left over 0.
	const generated = "v8tbiIz4Gqd6EAOZkNUKHw4imbQ47qOQlnQnlUnNN3A"
	tests := []struct {
		name   string
		secret string
		want   bool
	}{
		{name: "generated", secret: generated, want: true},
		{name: "chosen", secret: "correct horse battery staple"},
		{name: "empty", secret: ""},
		{name: "31 bytes", secret: generated[:42]},
		{name: "33 bytes", secret: generated + "A"},
		{name: "padded", secret: generated + "="},
		{name: "standard base64", secret: "+/" + generated[2:]},
		{name: "a space", secret: " " + generated[1:]},
		{name: "a line break in place of a character", secret: "\n" + generated[1:]},
		{name: "a line break besides", secret: generated + "\n"},
		{name: "bits left over not 0", secret: generated[:42] + "B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			reg, err := Parse([]byte(`{"clients": [{"client_id": "rp", "token_endpoint_auth_method": "client_secret_basic",
				"client_secret_hash": "` + secretHashOf(tt.secret) + `", "redirect_uris": ["https://rp.example/callback"]}]}`))
			if err != nil {
				t.Fatal(err)
			}
			if _, got := reg.AuthenticateClientSecret(ClientSecretBasic, "rp", tt.secret); got != tt.want {
				t.Errorf("AuthenticateClientSecret(rp, %q), whose hash is registered = %t, want %t", tt.secret, got, tt.want)
			}
		})
	}
}
