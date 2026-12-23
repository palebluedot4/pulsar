package server

import (
	"errors"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/palebluedot4/pulsar/internal/registry"
)

// fillHashing takes all the room reg has to verify passwords and secrets,
// until the test ends. It does so by logins held where each would be
// counted, once it has room and before its password is verified. Every
// hash of flowRegistry takes the same memory, so GOMAXPROCS of them fill
// it.
func fillHashing(t *testing.T, reg *registry.Registry) {
	t.Helper()
	held := errors.New("held until the test ends")
	admitted := make(chan struct{})
	release := make(chan struct{})
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			_, _, err := reg.AuthenticateEndUser(t.Context(), "alice", alicePassword, func(*registry.EndUser) error {
				admitted <- struct{}{}
				<-release
				return held
			})
			if !errors.Is(err, held) {
				t.Errorf("AuthenticateEndUser(alice) held = %v, want %v", err, held)
			}
		})
		<-admitted
	}
	t.Cleanup(func() {
		close(release)
		wg.Wait()
	})
}

// REQ-OAUTH-44: a login, a token request and a revocation request that
// find no room for two seconds to verify the password or secret get 503
// with Retry-After, and the last two temporarily_unavailable. None needs
// the database first: here it cannot be reached.
func TestBusy(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		reg := flowRegistry(t)
		handler := newFlowHandlerWithoutDatabaseFor(t, reg)
		fillHashing(t, reg)
		errorCode := func(path string) func(t *testing.T, resp response) {
			return func(t *testing.T, resp response) {
				t.Helper()
				if got := jsonErrorCode(t, path, resp, http.StatusServiceUnavailable); got != "temporarily_unavailable" {
					t.Errorf("POST %s error = %q, want %q", path, got, "temporarily_unavailable")
				}
			}
		}
		tests := []struct {
			path string
			send func() response
			want func(t *testing.T, resp response)
		}{
			{
				path: loginPath,
				send: func() response {
					return (&browser{t: t, handler: handler}).login("alice", alicePassword, nil)
				},
				want: func(t *testing.T, resp response) {
					t.Helper()
					const message = "Too many sign-ins are being checked. Try again in a moment."
					if resp.status != http.StatusServiceUnavailable || !strings.Contains(resp.body, message) {
						t.Errorf("POST %s status = %d, body %q; want %d and %q", loginPath, resp.status, resp.body, http.StatusServiceUnavailable, message)
					}
				},
			},
			{
				path: tokenPath,
				send: func() response { return tokenRequest(t, handler, "rp", rpSecret, codeForm("unknown")) },
				want: errorCode(tokenPath),
			},
			{
				path: revocationPath,
				send: func() response {
					return (&browser{t: t, handler: handler}).do(newRevocationRequest(t, "rp", rpSecret, revocationForm("unknown", "")))
				},
				want: errorCode(revocationPath),
			},
		}
		for _, tt := range tests {
			start := time.Now()
			resp := tt.send()
			if got := time.Since(start); got != 2*time.Second {
				t.Errorf("POST %s was answered after %v, want %v", tt.path, got, 2*time.Second)
			}
			tt.want(t, resp)
			wantHeader := map[string]string{"Retry-After": "1", "Cache-Control": "no-store"}
			if diff := cmp.Diff(wantHeader, headers(resp.header, wantHeader)); diff != "" {
				t.Errorf("POST %s headers mismatch (-want +got):\n%s", tt.path, diff)
			}
		}
	})
}
