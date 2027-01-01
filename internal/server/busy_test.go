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

// fillHashing takes all the room reg has to verify passwords, until the
// test ends. It does so by logins held where each would be counted, once it
// has room and before its password is verified. Every password hash of
// flowRegistry takes the same memory, so GOMAXPROCS of them fill it.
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

// A login that finds no room for two seconds to verify the password gets
// 503 with Retry-After, while a token request with the right secret or a
// wrong one, and a revocation request with a wrong one, are answered at
// once, since checking a Client's secret needs no room. None needs the
// database first: here it cannot be reached. It cites no requirement: no
// clause of the specifications in scope asks for the cap (ADR 0005).
func TestBusy(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		reg := flowRegistry(t)
		handler := newFlowHandlerWithoutDatabaseFor(t, reg)
		fillHashing(t, reg)
		start := time.Now()
		login := (&browser{t: t, handler: handler}).login("alice", alicePassword, nil)
		if got, want := time.Since(start), 2*time.Second; got != want {
			t.Errorf("POST %s was answered after %v, want %v", loginPath, got, want)
		}
		const message = "Too many sign-ins are being checked. Try again in a moment."
		if login.status != http.StatusServiceUnavailable || !strings.Contains(login.body, message) {
			t.Errorf("POST %s status = %d, body %q; want %d and %q", loginPath, login.status, login.body, http.StatusServiceUnavailable, message)
		}
		wantHeader := map[string]string{"Retry-After": "1", "Cache-Control": "no-store"}
		if diff := cmp.Diff(wantHeader, headers(login.header, wantHeader)); diff != "" {
			t.Errorf("POST %s headers mismatch (-want +got):\n%s", loginPath, diff)
		}

		// rp authenticates, and is then refused a grant it is not
		// registered for.
		start = time.Now()
		token := tokenRequest(t, handler, "rp", rpSecret, clientCredentialsForm(ordersServer, "orders:read"))
		if got := time.Since(start); got != 0 {
			t.Errorf("POST %s was answered after %v, want at once", tokenPath, got)
		}
		if diff := jsonErrorDiff(token, http.StatusBadRequest, "unauthorized_client"); diff != "" {
			t.Errorf("POST %s response mismatch (-want +got):\n%s", tokenPath, diff)
		}
		start = time.Now()
		token = tokenRequest(t, handler, "rp", otherSecret, codeForm("unknown"))
		if got := time.Since(start); got != 0 {
			t.Errorf("POST %s with a wrong secret was answered after %v, want at once", tokenPath, got)
		}
		if diff := jsonErrorDiff(token, http.StatusUnauthorized, "invalid_client"); diff != "" {
			t.Errorf("POST %s with a wrong secret: response mismatch (-want +got):\n%s", tokenPath, diff)
		}
		start = time.Now()
		revocation := (&browser{t: t, handler: handler}).do(newRevocationRequest(t, "rp", otherSecret, revocationForm("unknown", "")))
		if got := time.Since(start); got != 0 {
			t.Errorf("POST %s with a wrong secret was answered after %v, want at once", revocationPath, got)
		}
		if diff := jsonErrorDiff(revocation, http.StatusUnauthorized, "invalid_client"); diff != "" {
			t.Errorf("POST %s with a wrong secret: response mismatch (-want +got):\n%s", revocationPath, diff)
		}
	})
}
