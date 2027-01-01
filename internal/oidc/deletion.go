package oidc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/palebluedot4/pulsar/internal/oidc/internal/queries"
)

// assertionMargin is how long after a client assertion expires its jti is
// kept: as far as the replicas' clocks may be apart for it to be accepted
// only once.
const assertionMargin = time.Minute

// DeleteDue deletes from the database behind db the records due at now:
// the authorization codes due, the access tokens and client assertions
// expired, and the Refresh Token Families ended, with their refresh
// tokens. Each row records when it is due: a code at its expiry, unless it
// is redeemed and the tokens issued from it may still be revoked, so that
// a second redemption still revokes them (RFC 6749 §4.1.2).
//
// A client assertion is due assertionMargin after it expires, since each
// replica compares its expiry with a clock of its own: one deleted at once
// by a replica whose clock is ahead would be accepted a second time by one
// whose clock is behind.
//
// Every endpoint checks a record's expiry itself, so a record kept past
// the time it is due is never accepted; deleting it then only bounds how
// long it stays. Each deletion is attempted even if another fails, and
// their errors are returned joined.
//
// A deletion skips a row that another transaction has locked, so that none
// waits for one while it holds others: two transactions that each lock
// several rows of a table, in different orders, could otherwise each wait
// for the other. The next run deletes the row, if it is still due.
func DeleteDue(ctx context.Context, db *pgxpool.Pool, now time.Time) error {
	q := queries.New(db)
	deletions := []struct {
		what   string
		delete func(context.Context, time.Time) error
	}{
		{"authorization codes due", q.DeleteDueAuthorizationCodes},
		{"expired access tokens", q.DeleteExpiredAccessTokens},
		{"ended refresh token families", q.DeleteEndedRefreshTokenFamilies},
		{"expired client assertions", func(ctx context.Context, now time.Time) error {
			return q.DeleteExpiredClientAssertions(ctx, now.Add(-assertionMargin))
		}},
	}
	var errs []error
	for _, d := range deletions {
		if err := d.delete(ctx, now); err != nil {
			errs = append(errs, fmt.Errorf("delete %s: %v", d.what, err))
		}
	}
	return errors.Join(errs...)
}
