package registry

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
)

// clientSecretSize is the size of a Client secret: 256 bits, so that
// guessing one is as unlikely as guessing a code (RFC 6749 §10.10).
const clientSecretSize = 32 // bytes

// clientSecretHashPrefix names the algorithm of a client_secret_hash, as an
// OCI digest does.
const clientSecretHashPrefix = "sha256:"

// clientSecretHash is the SHA-256 hash of a Client secret, of its
// characters as the Client sends them. A secret is 256 random bits, so a
// slow hash or a salt would add nothing to it
// (docs/adr/0008-client-secrets-hashed-with-sha-256.md).
type clientSecretHash [sha256.Size]byte

// errNotClientSecretHash is the error for any client_secret_hash
// parseClientSecretHash refuses. It does not quote the hash.
var errNotClientSecretHash = errors.New("not of the form sha256:<64 lowercase hexadecimal digits>; make a new secret and its hash with `pulsar client-secret`")

// parseClientSecretHash parses a client_secret_hash, in the one form
// NewClientSecret returns.
func parseClientSecretHash(s string) (clientSecretHash, error) {
	digits, ok := strings.CutPrefix(s, clientSecretHashPrefix)
	if !ok || strings.ToLower(digits) != digits {
		return clientSecretHash{}, errNotClientSecretHash
	}
	b, err := hex.DecodeString(digits)
	if err != nil || len(b) != sha256.Size {
		return clientSecretHash{}, errNotClientSecretHash
	}
	return clientSecretHash(b), nil
}

// verify reports whether secret has the form of a generated Client secret
// and hashes to h. The comparison takes the same time wherever the two
// hashes differ.
func (h clientSecretHash) verify(secret string) bool {
	if !isClientSecret(secret) {
		return false
	}
	sum := sha256.Sum256([]byte(secret))
	return subtle.ConstantTimeCompare(sum[:], h[:]) == 1
}

// isClientSecret reports whether s has the form NewClientSecret gives a
// secret: clientSecretSize bytes in unpadded base64url. A registry holds
// only hashes, so this is where a secret that someone chose, which SHA-256
// would not protect, is refused. It cannot tell random bytes from others:
// a secret chosen to have this form passes.
func isClientSecret(s string) bool {
	if len(s) != base64.RawURLEncoding.EncodedLen(clientSecretSize) {
		return false
	}
	// The decoder skips line breaks, so the size is checked after it too.
	b, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return err == nil && len(b) == clientSecretSize
}

// NewClientSecret returns a new Client secret and its hash, for a registry
// file's client_secret_hash. The secret is clientSecretSize bytes from
// crypto/rand in unpadded base64url, which form-encoding leaves as it is,
// so that a Client that skips that step for client_secret_basic still
// authenticates. The hash is "sha256:" and the SHA-256 of those
// characters, in lowercase hexadecimal.
func NewClientSecret() (secret, hash string) {
	b := make([]byte, clientSecretSize)
	_, _ = rand.Read(b) // crypto/rand.Read never returns an error.
	secret = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(secret))
	return secret, clientSecretHashPrefix + hex.EncodeToString(sum[:])
}
