package server

import (
	"context"
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/palebluedot4/pulsar/internal/oidc"
	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

// REQ-OAUTH-29, REQ-OAUTH-19, REQ-AT-11: a second redemption of a code by
// its own Client, with its redirect URI and, if it was issued with a code
// challenge, the matching code_verifier, fails with invalid_grant, and
// UserInfo then refuses the access token issued from the code with 401 and
// invalid_token: at once, 30 seconds later, and after the code has
// expired, while the token has not, even once the records due have been
// deleted.
func TestTokenCodeReuseRevokesTokens(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		wait     time.Duration // between the two redemptions
		client   pkceClient
		verifier string // the code_verifier of both redemptions, if any
		// deleteDue is whether the records due are deleted after the wait.
		deleteDue bool
	}{
		{name: "at_once", client: rpNoPKCE},
		{name: "30_seconds_later", wait: 30 * time.Second, client: rpNoPKCE},
		{name: "after_the_code_expired", wait: 5 * time.Minute, client: rpNoPKCE},
		{name: "after_the_code_expired_and_the_records_due_were_deleted", wait: 5 * time.Minute, client: rpNoPKCE, deleteDue: true},
		{name: "with_PKCE", client: rpPKCE, verifier: pkceVerifier},
		{name: "by_a_public_Client", client: publicPKCE, verifier: pkceVerifier},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
			synctest.Test(t, func(t *testing.T) {
				pool := postgrestest.Open(t, databaseURL)
				handler := newFlowHandler(t, pool)
				form := tt.client.form(tt.client.code(t, handler), tt.verifier)
				accessToken, _ := tokensOf(t, tt.client.redeem(t, handler, form))
				time.Sleep(tt.wait)
				if tt.deleteDue {
					deleteDue(t, pool)
				}
				if diff := userInfoDiff(claimsOf(aliceProfile), userInfo(t, handler, getHeader, accessToken)); diff != "" {
					t.Errorf("UserInfo before the second redemption response mismatch (-want +got):\n%s", diff)
				}

				if diff := jsonErrorDiff(tt.client.redeem(t, handler, form), http.StatusBadRequest, "invalid_grant"); diff != "" {
					t.Errorf("second POST %s response mismatch (-want +got):\n%s", tokenPath, diff)
				}
				if diff := userInfoErrorDiff(userInfo(t, handler, getHeader, accessToken), http.StatusUnauthorized, "invalid_token"); diff != "" {
					t.Errorf("UserInfo after the second redemption response mismatch (-want +got):\n%s", diff)
				}
			})
		})
	}
}

// REQ-OAUTH-29, REQ-BCP-11: a second redemption of a code issued with
// offline access, by its own Client, with its redirect URI and matching
// code_verifier, revokes the Refresh Token Family the code started: it
// fails with invalid_grant, the family's newest refresh token then fails
// with invalid_grant too, and UserInfo refuses with 401 the access tokens
// issued in the family not yet expired: the one from a refresh, and the
// one from the code unless it has expired in the wait. It does so at
// once, after the code has expired, and a day later, each time after the
// records due have been deleted: a code is kept while its family lives.
func TestTokenCodeReuseRevokesFamily(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		wait     time.Duration // between the code's redemption and the refresh before the second
		client   pkceClient
		verifier string
	}{
		{name: "at_once", client: rpNoPKCE},
		{name: "after_the_code_expired", wait: 2 * time.Minute, client: rpNoPKCE},
		{name: "a_day_later", wait: 24 * time.Hour, client: rpNoPKCE},
		{name: "a_day_later_by_a_public_Client", wait: 24 * time.Hour, client: publicPKCE, verifier: pkceVerifier},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
			synctest.Test(t, func(t *testing.T) {
				pool := postgrestest.Open(t, databaseURL)
				handler := newFlowHandler(t, pool)
				form := tt.client.form(tt.client.offlineCode(t, handler, nil), tt.verifier)
				first := tokenResponseOf(t, tt.client.redeem(t, handler, form))
				time.Sleep(tt.wait)
				refreshed := tokenResponseOf(t, tt.client.refresh(t, handler, first.RefreshToken, ""))
				deleteDue(t, pool)
				// The access tokens of the family not yet expired: the
				// refresh's, and the code's unless the wait outlasted it.
				accessTokens := []string{refreshed.AccessToken}
				if tt.wait < oidc.TokenLifetime {
					accessTokens = append(accessTokens, first.AccessToken)
				}
				if diff := userInfoDiff(claimsOf(), userInfos(t, handler, accessTokens)...); diff != "" {
					t.Errorf("UserInfo before the second redemption response mismatch (-want +got):\n%s", diff)
				}

				if diff := jsonErrorDiff(tt.client.redeem(t, handler, form), http.StatusBadRequest, "invalid_grant"); diff != "" {
					t.Errorf("second POST %s response mismatch (-want +got):\n%s", tokenPath, diff)
				}
				if diff := revokedDiff(tt.client.refresh(t, handler, refreshed.RefreshToken, ""), userInfos(t, handler, accessTokens)...); diff != "" {
					t.Errorf("requests with the tokens of the revoked Refresh Token Family mismatch (-want +got):\n%s", diff)
				}
			})
		})
	}
}

// REQ-OAUTH-29, REQ-OAUTH-8, REQ-OAUTH-14, REQ-OAUTH-19, REQ-OAUTH-26,
// REQ-PKCE-4: a second redemption of a code whose parameters are not those
// of a valid request revokes nothing (OAuth 2.1 draft -17 §7.5.3): one by
// another Client, for another redirect URI, or with a code_verifier that
// does not match fails with invalid_grant; one whose Client fails to
// authenticate, or authenticates by a method other than the one it
// registered, fails with invalid_client. Either way, UserInfo still
// accepts the access token issued from the code, and, for a code issued
// with offline access, the refresh token issued from it is still redeemed.
func TestTokenCodeReuseWithInvalidParametersRevokesNothing(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	tests := []struct {
		name   string
		client pkceClient // the Client the code is issued to, which redeems it first
		// verifier is the code_verifier of the first redemption, if any.
		verifier string
		// The second redemption: the credentials it sends by HTTP Basic
		// authentication, if any, and its form for the code.
		basic      credentials
		form       func(code string) url.Values
		wantStatus int
		wantError  string
	}{
		{
			name:       "by_another_Client",
			client:     rpNoPKCE,
			basic:      credentials{"other", otherSecret},
			form:       codeForm,
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid_grant",
		},
		{
			name:   "with_another_redirect_URI",
			client: rpNoPKCE,
			basic:  credentials{"rp", rpSecret},
			form: func(code string) url.Values {
				form := codeForm(code)
				form.Set("redirect_uri", rpQueryRedirectURI)
				return form
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid_grant",
		},
		{
			name:       "with_a_code_verifier_that_does_not_match",
			client:     rpPKCE,
			verifier:   pkceVerifier,
			basic:      credentials{"rp", rpSecret},
			form:       func(code string) url.Values { return rpPKCE.form(code, wrongVerifier) },
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid_grant",
		},
		{
			name:       "without_the_code_verifier",
			client:     rpPKCE,
			verifier:   pkceVerifier,
			basic:      credentials{"rp", rpSecret},
			form:       codeForm,
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid_grant",
		},
		{
			name:       "with_a_code_verifier_for_a_code_without_a_challenge",
			client:     rpNoPKCE,
			basic:      credentials{"rp", rpSecret},
			form:       func(code string) url.Values { return rpNoPKCE.form(code, pkceVerifier) },
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid_grant",
		},
		{
			name:       "by_a_public_Client_with_a_code_verifier_that_does_not_match",
			client:     publicPKCE,
			verifier:   pkceVerifier,
			form:       func(code string) url.Values { return publicPKCE.form(code, wrongVerifier) },
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid_grant",
		},
		{
			name:       "with_a_wrong_secret",
			client:     rpNoPKCE,
			basic:      credentials{"rp", otherSecret},
			form:       codeForm,
			wantStatus: http.StatusUnauthorized,
			wantError:  "invalid_client",
		},
		{
			name:   "by_a_method_other_than_the_registered_one",
			client: rpNoPKCE,
			form: func(code string) url.Values {
				form := codeForm(code)
				form.Set("client_id", "rp")
				form.Set("client_secret", rpSecret)
				return form
			},
			wantStatus: http.StatusUnauthorized,
			wantError:  "invalid_client",
		},
	}
	for _, tt := range tests {
		for _, offline := range []bool{false, true} {
			name := tt.name
			if offline {
				name += "_with_offline_access"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				var c string
				if offline {
					c = tt.client.offlineCode(t, handler, url.Values{"scope": {"openid profile offline_access"}})
				} else {
					c = tt.client.code(t, handler)
				}
				first := tokenResponseOf(t, tt.client.redeem(t, handler, tt.client.form(c, tt.verifier)))

				replay := tokenRequest(t, handler, tt.basic.id, tt.basic.secret, tt.form(c))
				if diff := jsonErrorDiff(replay, tt.wantStatus, tt.wantError); diff != "" {
					t.Errorf("second POST %s response mismatch (-want +got):\n%s", tokenPath, diff)
				}
				if diff := userInfoDiff(claimsOf(aliceProfile), userInfo(t, handler, getHeader, first.AccessToken)); diff != "" {
					t.Errorf("UserInfo after the second redemption response mismatch (-want +got):\n%s", diff)
				}
				if offline {
					if _, err := readTokenResponse(tt.client.refresh(t, handler, first.RefreshToken, "")); err != nil {
						t.Errorf("POST %s with the refresh token after the second redemption: %v", tokenPath, err)
					}
				}
			})
		}
	}
}

// REQ-OAUTH-29: a code whose record has been deleted revokes nothing when
// presented again: without the record, nothing shows that the request's
// parameters are the code's. pulsar deletes a redeemed code's record only
// once its tokens can no longer be revoked; the test deletes it sooner, so
// that the tokens are still there to be revoked.
func TestTokenCodeReuseAfterRecordDeletedRevokesNothing(t *testing.T) {
	t.Parallel()

	pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
	handler := newFlowHandler(t, pool)
	c := code(t, handler, withScope("openid"))
	form := codeForm(c)
	accessToken, _ := tokensOf(t, tokenRequest(t, handler, "rp", rpSecret, form))
	hash := sha256.Sum256([]byte(c))
	tag, err := pool.Exec(t.Context(), "DELETE FROM authorization_codes WHERE code_hash = $1", hash[:])
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("deleting the code's record: %d rows, error %v; want 1 row", tag.RowsAffected(), err)
	}

	if diff := jsonErrorDiff(tokenRequest(t, handler, "rp", rpSecret, form), http.StatusBadRequest, "invalid_grant"); diff != "" {
		t.Errorf("second POST %s response mismatch (-want +got):\n%s", tokenPath, diff)
	}
	if diff := userInfoDiff(claimsOf(), userInfo(t, handler, getHeader, accessToken)); diff != "" {
		t.Errorf("UserInfo after the second redemption response mismatch (-want +got):\n%s", diff)
	}
}

// REQ-OAUTH-29: a valid second redemption of a code that has expired, sent
// while another redemption of it is in progress, waits for that one to
// commit and then revokes the access token it recorded. A redemption of an
// expired code does not wait on the code's row as one of a code not yet
// expired does, so this is what locking the row first gives.
//
// The redemption in progress is the test's own transaction. It marks the
// code redeemed and moves to it the record of an access token that
// UserInfo has accepted, issued from another code, and commits once the
// request waits on a lock.
func TestTokenCodeReuseWaitsForRedemptionInProgress(t *testing.T) {
	t.Parallel()

	pool := postgrestest.Open(t, postgrestest.NewDatabase(t))
	handler := newFlowHandler(t, pool)
	accessToken, _ := issuedTokens(t, handler, withScope("openid"))
	if diff := userInfoDiff(claimsOf(), userInfo(t, handler, getHeader, accessToken)); diff != "" {
		t.Fatalf("UserInfo before the redemption in progress response mismatch (-want +got):\n%s", diff)
	}
	jti := verify(t, handler, accessToken).claims["jti"]
	c := code(t, handler, withScope("openid"))
	hash := sha256.Sum256([]byte(c))

	ctx := t.Context()
	if _, err := pool.Exec(ctx, "UPDATE authorization_codes SET expiry = $1 WHERE code_hash = $2", time.Now().Add(-time.Minute), hash[:]); err != nil {
		t.Fatalf("expiring the code: %v", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin() error = %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	if _, err := tx.Exec(ctx, "UPDATE authorization_codes SET redeemed = true WHERE code_hash = $1", hash[:]); err != nil {
		t.Fatalf("marking the code redeemed: %v", err)
	}
	if _, err := tx.Exec(ctx, "UPDATE access_tokens SET code_hash = $1 WHERE jti = $2", hash[:], jti); err != nil {
		t.Fatalf("moving the access token's record to the code: %v", err)
	}

	resp := serveWhileLocked(t, pool, handler, newTokenRequest(t, "rp", rpSecret, codeForm(c)), tx)
	if diff := jsonErrorDiff(resp, http.StatusBadRequest, "invalid_grant"); diff != "" {
		t.Errorf("POST %s of the expired code response mismatch (-want +got):\n%s", tokenPath, diff)
	}
	if diff := userInfoErrorDiff(userInfo(t, handler, getHeader, accessToken), http.StatusUnauthorized, "invalid_token"); diff != "" {
		t.Errorf("UserInfo with the token of the redemption in progress response mismatch (-want +got):\n%s", diff)
	}
}

// serveWhileLocked serves req on its own goroutine while tx, the test's
// transaction in progress, holds locks the request must wait for. Once it
// waits for one, serveWhileLocked commits tx, and returns the response. It
// fails the test if the request does not wait.
func serveWhileLocked(t *testing.T, pool *pgxpool.Pool, handler http.Handler, req *http.Request, tx pgx.Tx) response {
	t.Helper()
	// The request is served on its own goroutine, which must not fail the
	// test, so it is sent without the helpers that do.
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		done <- rec
	}()
	// If the request ends without waiting, WaitBlocked fails the test, and
	// the response says why.
	t.Cleanup(func() {
		select {
		case rec := <-done:
			t.Logf("%s %s did not wait for the lock: status %d, body %q", req.Method, req.URL.Path, rec.Code, rec.Body)
		default:
		}
	})
	postgrestest.WaitBlocked(t, pool, 1)
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatalf("Commit() error = %v", err)
	}
	rec := <-done
	return response{status: rec.Code, header: rec.Header(), body: rec.Body.String()}
}

// REQ-OAUTH-29: a code that is not redeemed, presented again, revokes no
// access token issued from another code.
func TestTokenCodeReuseRevokesOnlyItsTokens(t *testing.T) {
	t.Parallel()

	handler := newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))
	accessToken, _ := issuedTokens(t, handler, withScope("openid"))
	form := codeForm(code(t, handler, withScope("openid")))
	if diff := jsonErrorDiff(tokenRequest(t, handler, "other", otherSecret, form), http.StatusBadRequest, "invalid_grant"); diff != "" {
		t.Errorf("POST %s by another Client response mismatch (-want +got):\n%s", tokenPath, diff)
	}
	reused, _ := tokensOf(t, tokenRequest(t, handler, "rp", rpSecret, form))
	if diff := jsonErrorDiff(tokenRequest(t, handler, "rp", rpSecret, form), http.StatusBadRequest, "invalid_grant"); diff != "" {
		t.Errorf("second POST %s response mismatch (-want +got):\n%s", tokenPath, diff)
	}
	if diff := userInfoDiff(claimsOf(), userInfo(t, handler, getHeader, accessToken)); diff != "" {
		t.Errorf("UserInfo with a token of another code response mismatch (-want +got):\n%s", diff)
	}
	if diff := userInfoErrorDiff(userInfo(t, handler, getHeader, reused), http.StatusUnauthorized, "invalid_token"); diff != "" {
		t.Errorf("UserInfo with the reused code's token response mismatch (-want +got):\n%s", diff)
	}
}

// newAtOnceHandler returns a handler as [newFlowHandler] does, and the URL
// of its database, to which it opens enough connections for each of n
// requests that [sendAtOnce] sends to wait for a lock on one of its own.
func newAtOnceHandler(t *testing.T, n int) (handler http.Handler, databaseURL string) {
	t.Helper()
	databaseURL = postgrestest.NewDatabase(t)
	pool := postgrestest.Open(t, postgrestest.WithParam(t, databaseURL, "pool_max_conns", strconv.Itoa(n)))
	return newFlowHandler(t, pool), databaseURL
}

// sendAtOnce sends the n requests that send sends, given 0 to n-1, each on
// a goroutine of its own, and returns their responses. A transaction that
// ran statement holds a lock that every one of them needs, until all of
// them wait for it: each has then done all it does before that point, and
// none anything after it. The transaction is rolled back, so that statement
// may insert the row the requests race to insert.
func sendAtOnce(t *testing.T, databaseURL, statement string, n int, send func(i int) response) []response {
	t.Helper()
	release := postgrestest.Hold(t, databaseURL, statement)
	resps := make([]response, n)
	var wg sync.WaitGroup
	for i := range resps {
		wg.Go(func() { resps[i] = send(i) })
	}
	postgrestest.WaitBlocked(t, postgrestest.Open(t, databaseURL), n)
	release()
	wg.Wait()
	return resps
}

// REQ-OAUTH-16, REQ-OAUTH-29: of token requests that redeem one code at
// once, at most one succeeds, and the others revoke the access token it
// issued, whichever order they commit in.
func TestTokenConcurrentRedemption(t *testing.T) {
	t.Parallel()

	const requests = 8
	handler, databaseURL := newAtOnceHandler(t, requests)
	form := codeForm(code(t, handler, withScope("openid")))
	resps := sendAtOnce(t, databaseURL, "SELECT FROM authorization_codes FOR UPDATE", requests, func(int) response {
		return tokenRequest(t, handler, "rp", rpSecret, form)
	})
	counts := map[int]int{}
	var accessToken string
	for _, r := range resps {
		counts[r.status]++
		if r.status == http.StatusOK {
			accessToken, _ = tokensOf(t, r)
		}
	}
	want := map[int]int{http.StatusOK: 1, http.StatusBadRequest: requests - 1}
	if diff := cmp.Diff(want, counts); diff != "" {
		t.Fatalf("statuses of %d concurrent redemptions of one code mismatch (-want +got):\n%s", requests, diff)
	}
	if diff := userInfoErrorDiff(userInfo(t, handler, getHeader, accessToken), http.StatusUnauthorized, "invalid_token"); diff != "" {
		t.Errorf("UserInfo with the token of a code redeemed %d times response mismatch (-want +got):\n%s", requests, diff)
	}
}
