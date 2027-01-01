package registry

import (
	"encoding/base64"
	"testing"
)

// parsePasswordHash accepts a hash at each limit RFC 9106 §3.1 sets on the
// inputs a PHC string carries, m of at least 8p KiB, a salt of at least 8
// bytes and a tag of at least 4, and at pulsar's own, m of at most 2 GiB,
// t and m that fit in 32 bits and p in 8, as x/crypto/argon2 takes them;
// and refuses one past each. It cites no requirement: RFC 9106 is not among
// the specifications in scope.
func TestParsePasswordHashLimits(t *testing.T) {
	t.Parallel()

	b64 := func(n int) string { return base64.RawStdEncoding.EncodeToString(make([]byte, n)) }
	phc := func(params string, salt, key int) string {
		return "$argon2id$v=19$" + params + "$" + b64(salt) + "$" + b64(key)
	}
	tests := []struct {
		name string
		hash string
		ok   bool
	}{
		{name: "m_of_8p", hash: phc("m=8,t=1,p=1", 16, 32), ok: true},
		{name: "m_of_8p_for_p_of_2", hash: phc("m=16,t=1,p=2", 16, 32), ok: true},
		{name: "m_below_8p_for_p_of_2", hash: phc("m=15,t=1,p=2", 16, 32)},
		{name: "m_of_2_GiB", hash: phc("m=2097152,t=1,p=1", 16, 32), ok: true},
		{name: "m_above_2_GiB", hash: phc("m=2097153,t=1,p=1", 16, 32)},
		{name: "t_of_2_to_the_32_minus_1", hash: phc("m=8,t=4294967295,p=1", 16, 32), ok: true},
		{name: "t_of_2_to_the_32", hash: phc("m=8,t=4294967296,p=1", 16, 32)},
		{name: "p_of_255", hash: phc("m=2040,t=1,p=255", 16, 32), ok: true},
		{name: "p_of_256", hash: phc("m=2048,t=1,p=256", 16, 32)},
		{name: "salt_of_8_bytes", hash: phc("m=8,t=1,p=1", 8, 32), ok: true},
		{name: "salt_of_7_bytes", hash: phc("m=8,t=1,p=1", 7, 32)},
		{name: "tag_of_4_bytes", hash: phc("m=8,t=1,p=1", 16, 4), ok: true},
		{name: "tag_of_3_bytes", hash: phc("m=8,t=1,p=1", 16, 3)},
		{name: "tag_with_a_character_outside_base64", hash: phc("m=8,t=1,p=1", 16, 32) + "!"},
		{name: "parameters_without_names", hash: phc("8,1,1", 16, 32)},
		{name: "text_before_the_first_dollar_sign", hash: "x" + phc("m=8,t=1,p=1", 16, 32)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := parsePasswordHash(tt.hash)
			switch {
			case tt.ok && err != nil:
				t.Errorf("parsePasswordHash(%q) error = %v, want nil", tt.hash, err)
			case !tt.ok && err == nil:
				t.Errorf("parsePasswordHash(%q) error = nil, want an error", tt.hash)
			}
		})
	}
}
