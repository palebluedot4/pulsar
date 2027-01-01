package login

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"time"
)

// Keys of the values a Login Session holds about the authorization request
// the End-User is going through.
const (
	loginForKey   = "login_for"   // the key of the request the End-User signed in on the login page for
	allowedForKey = "allowed_for" // the key of the request the End-User allowed on the consent page
	allowedAtKey  = "allowed_at"  // when, in seconds since the epoch
)

// interactionLifetime is how long a login made, or an answer of allow
// given, on a page for a request counts as made for it: time enough to
// read the consent page that may follow a login. Past it, the request asks
// again, so that a page left open cannot later stand in for either.
const interactionLifetime = 10 * time.Minute

// requestKey returns the key under which a Login Session records what the
// End-User did for the authorization request whose parameters, encoded as
// a query, are query: a hash, so that the Login Session holds no copy of
// the request.
func requestKey(query string) string {
	sum := sha256.Sum256([]byte(query))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// HasCookie reports whether r carries a Login Session cookie, valid or
// not. A browser leaves out the SameSite=Lax cookie from a request another
// site sends it by POST.
func (s *Sessions) HasCookie(r *http.Request) bool {
	_, err := r.Cookie(cookieName)
	return err == nil
}

// Interaction is what a browser's Login Session records about one
// authorization request: who is signed in, and what the End-User did on
// the login and consent pages for that request.
//
// The login and consent pages resume an authorization request by sending
// the browser back to the authorization endpoint with the request's own
// parameters. A request whose parameters ask for a page, as prompt=login,
// max_age=0 and prompt=consent do, would send the browser around in a
// circle if the endpoint could not tell that the page had just been
// answered for it: seconds, the unit of auth_time and max_age, are too
// coarse to tell a login just made from one made a moment before the
// request. So a login, and an answer of allow on the consent page, records
// in the Login Session the key of the request the page was shown for, a
// hash of the request's parameters; the authorization endpoint counts
// either only under the key of the request it is serving, and removes it,
// with [Interaction.Finish] and [Interaction.Save], before it answers the
// Client. Of two requests that find one login or answer recorded at once,
// only one removes it, so only one is answered by it.
//
// A login or an answer so recorded counts for interactionLifetime at most,
// and an answer only for the End-User the consent page was shown for. A
// login clears the Login Session, so an answer recorded for a request was
// given after the login recorded for it, if any. The Login Session holds
// one answer, the last given; a request whose answer is gone asks again.
//
// An answer of deny is never recorded, since one that was lost, replaced
// or ended with its Login Session could leave the request to be answered
// from the Consent, with a code. It ends the request at once (see
// [Sessions.ConsentHandler]).
//
// The record is server-side, in a Login Session that only a login in this
// browser starts, and only forms that refuse cross-origin submissions
// write it. A parameter added to a crafted URL cannot stand in for it, and
// would change the request's key besides.
//
// An Interaction is read from the Login Session when it is loaded; what
// Finish changes is written by Save.
type Interaction struct {
	sessions *Sessions
	r        *http.Request // carries the loaded Login Session
	key      string

	auth               Authentication // with a nil EndUser if no one is signed in
	signedInForRequest bool
	allowed            bool

	finish bool // whether Save removes what is recorded for the request
}

// FetchInteraction loads r's Login Session, or a new empty one, and returns
// what it records about the authorization request whose parameters,
// encoded as a query, are query: the same query the endpoint sends the
// browser to the login page and the consent form with.
func (s *Sessions) FetchInteraction(r *http.Request, query string) (*Interaction, error) {
	r, err := s.load(r)
	if err != nil {
		return nil, err
	}
	i := &Interaction{sessions: s, r: r, key: requestKey(query)}
	ctx, m := r.Context(), s.manager
	// A Login Session for a Subject the registry no longer lists records
	// no authentication.
	u, ok := s.endUser(r)
	if !ok {
		return i, nil
	}
	i.auth = Authentication{EndUser: u, Time: time.Unix(m.GetInt64(ctx, authTimeKey), 0)}
	// The login time is auth_time, recorded with the login.
	i.signedInForRequest = m.GetString(ctx, loginForKey) == i.key && time.Since(i.auth.Time) < interactionLifetime
	allowedAt := time.Unix(m.GetInt64(ctx, allowedAtKey), 0)
	i.allowed = m.GetString(ctx, allowedForKey) == i.key && time.Since(allowedAt) < interactionLifetime
	return i, nil
}

// Authentication returns the End-User's authentication, if the browser is
// signed in.
func (i *Interaction) Authentication() (Authentication, bool) {
	return i.auth, i.auth.EndUser != nil
}

// SignedInForRequest reports whether the End-User signed in on the login
// page for the request, as opposed to before it, within the last
// interactionLifetime.
func (i *Interaction) SignedInForRequest() bool {
	return i.signedInForRequest
}

// Allowed reports whether the End-User allowed the request on the consent
// page for it, within the last interactionLifetime.
func (i *Interaction) Allowed() bool {
	return i.allowed
}

// Finish has Save remove what the Login Session records about the request,
// which the authorization endpoint is about to answer, with a code or an
// error, so that a later request with the same parameters starts again.
func (i *Interaction) Finish() {
	i.finish = true
}

// Save stores the Login Session, with what Finish changes, and moves its
// idle expiry. It reports false, having stored nothing, if the Login
// Session is no longer as it was loaded: it has ended, or Finish changes
// it and another request has changed it since. What the Interaction holds
// then no longer counts, and the request must start again. Save must be
// called before the request is answered, and before a code is issued for
// it.
func (i *Interaction) Save() (bool, error) {
	ctx, m := i.r.Context(), i.sessions.manager
	if i.finish {
		if m.GetString(ctx, loginForKey) == i.key {
			m.Remove(ctx, loginForKey)
		}
		if m.GetString(ctx, allowedForKey) == i.key {
			m.Remove(ctx, allowedForKey)
			m.Remove(ctx, allowedAtKey)
		}
	}
	return i.sessions.save(i.r)
}

// allow records, in r's Login Session, that the End-User whose Subject is
// subject allowed, now, the authorization request whose parameters are r's
// query. It records nothing if another End-User is signed in, or no one, or
// if another request changes the Login Session meanwhile; the request then
// asks again.
func (s *Sessions) allow(r *http.Request, subject string) error {
	r, err := s.load(r)
	if err != nil {
		return err
	}
	if u, ok := s.endUser(r); ok && u.Subject == subject {
		ctx, m := r.Context(), s.manager
		m.Put(ctx, allowedForKey, requestKey(r.URL.RawQuery))
		m.Put(ctx, allowedAtKey, time.Now().Unix())
	}
	_, err = s.save(r)
	return err
}

// forgetAttempts is how many times Forget tries. Each try but the last
// fails only because another request of the same browser changed the Login
// Session between its load and its save.
const forgetAttempts = 5

// Forget removes what r's Login Session, if it has one, records about the
// authorization request whose parameters, encoded as a query, are query,
// for a request that ends whatever is recorded for it. If another request
// changes the Login Session meanwhile, Forget loads it and tries again. It
// returns the Subject of the End-User signed in, or "" if no one is.
func (s *Sessions) Forget(r *http.Request, query string) (subject string, err error) {
	for range forgetAttempts {
		i, err := s.FetchInteraction(r, query)
		if err != nil {
			return "", err
		}
		i.Finish()
		ok, err := i.Save()
		if err != nil {
			return "", err
		}
		if ok {
			if auth, signedIn := i.Authentication(); signedIn {
				subject = auth.EndUser.Subject
			}
			return subject, nil
		}
	}
	return "", fmt.Errorf("forget the request: the Login Session changed %d times meanwhile", forgetAttempts)
}
