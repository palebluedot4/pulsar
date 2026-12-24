package login

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/palebluedot4/pulsar/internal/login/internal/queries"
)

// store keeps scs's sessions in PostgreSQL, as the scs.CtxStore that scs
// calls in preference to its Store methods.
//
// It stands in for scs's own pgxstore, which differs in three ways:
//
//   - It compares each session's expiry with the database's
//     current_timestamp. pulsar computes every time in Go and passes it to
//     SQL (#11), so that testing/synctest can move the clock past a Login
//     Session's idle and absolute limits; the database's clock would
//     ignore it.
//   - It has one statement for every save, which creates the session if it
//     is not there. scs does not tell a store whether a session is new, so
//     the store keeps, in the request's context, the one it found (stored):
//     only a session it did not find is inserted, and one it found is
//     updated, if it is still there and as it was found.
//   - It deletes ended sessions from a goroutine of its own; here pulsar's
//     periodic task does, through DeleteEndedSessions.
type store struct {
	queries *queries.Queries
}

// errStale is returned by CommitCtx and extend for a session that is no
// longer as the request found it: it has ended, or, by CommitCtx, another
// request has changed it since.
var errStale = errors.New("login: the Login Session has ended or changed")

// stored is the session a request found in the store, if it found one.
type stored struct {
	token   string // as the store keeps it, or "" if none was found
	version int64
}

type storedKey struct{}

// withStored returns ctx with a place for FindCtx to note the session it
// finds, for CommitCtx, extend and end to read.
func withStored(ctx context.Context) context.Context {
	return context.WithValue(ctx, storedKey{}, new(stored))
}

// storedIn returns the session FindCtx found under ctx, which withStored
// returned or which derives from it.
func storedIn(ctx context.Context) *stored {
	return ctx.Value(storedKey{}).(*stored)
}

// idleExpiry returns when a session whose absolute limit is deadline ends
// if no request uses it after now.
func idleExpiry(now, deadline time.Time) time.Time {
	idle := now.Add(idleTimeout)
	if idle.Before(deadline) {
		return idle
	}
	return deadline
}

// FindCtx returns the data of the session whose token is token, if it has
// not ended by pulsar's clock.
func (s *store) FindCtx(ctx context.Context, token string) ([]byte, bool, error) {
	row, err := s.queries.FindLoginSession(ctx, queries.FindLoginSessionParams{Token: token, Now: time.Now()})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	*storedIn(ctx) = stored{token: token, version: row.Version}
	return row.Data, true, nil
}

// CommitCtx stores a session's data, and its expiry, which idleExpiry
// computes from deadline, its absolute limit. A session under another
// token than the one the request found, as a login gives it, is new. The
// one found is changed, or, if it is no longer as it was found, left as it
// is, and the error is errStale.
func (s *store) CommitCtx(ctx context.Context, token string, data []byte, deadline time.Time) error {
	found, now := storedIn(ctx), time.Now()
	if token != found.token {
		return s.queries.InsertLoginSession(ctx, queries.InsertLoginSessionParams{Token: token, Data: data, Expiry: idleExpiry(now, deadline)})
	}
	n, err := s.queries.ChangeLoginSession(ctx, queries.ChangeLoginSessionParams{
		Token:   token,
		Version: found.version,
		Data:    data,
		Expiry:  idleExpiry(now, deadline),
		Now:     now,
	})
	return staleIfNone(n, err)
}

// extend moves the idle expiry of the session the request found, whose
// absolute limit is deadline, and changes nothing else. If the session has
// ended, the error is errStale.
func (s *store) extend(ctx context.Context, deadline time.Time) error {
	now := time.Now()
	n, err := s.queries.ExtendLoginSession(ctx, queries.ExtendLoginSessionParams{
		Token:  storedIn(ctx).token,
		Expiry: idleExpiry(now, deadline),
		Now:    now,
	})
	return staleIfNone(n, err)
}

// staleIfNone returns err, or errStale if a statement without an error
// affected no row.
func staleIfNone(rows int64, err error) error {
	if err == nil && rows == 0 {
		return errStale
	}
	return err
}

// DeleteCtx deletes a session, if it exists.
func (s *store) DeleteCtx(ctx context.Context, token string) error {
	_, err := s.queries.DeleteLoginSession(ctx, token)
	return err
}

// end deletes the session the request found, if it found one, and reports
// whether it did: false if the session had already ended, as when another
// request deleted it first.
func (s *store) end(ctx context.Context) (bool, error) {
	n, err := s.queries.DeleteLoginSession(ctx, storedIn(ctx).token)
	return n > 0, err
}

// DeleteEndedSessions deletes from the database behind pool the Login
// Sessions ended at now. Finding a Login Session checks its end itself, so
// one kept past it is never used; deleting it only bounds how long it
// stays.
func DeleteEndedSessions(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	return queries.New(pool).DeleteEndedLoginSessions(ctx, now)
}

// Find, Commit and Delete complete scs.Store, which scs.CtxStore embeds.
// scs never calls them, since store has the methods that take a context.

func (s *store) Find(token string) ([]byte, bool, error) {
	return s.FindCtx(withStored(context.Background()), token)
}

func (s *store) Commit(token string, data []byte, deadline time.Time) error {
	return s.CommitCtx(withStored(context.Background()), token, data, deadline)
}

func (s *store) Delete(token string) error {
	return s.DeleteCtx(context.Background(), token)
}
