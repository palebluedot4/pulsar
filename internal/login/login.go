// Package login serves the login and consent pages, writes the pages of a
// logout for the logout endpoint, and keeps the Login Session that a
// successful login starts and a logout ends, and the Consents End-Users
// give, for the authorization endpoint to read.
//
// A Login Session is kept by scs, server-side in PostgreSQL. Its cookie
// has the __Host- prefix and is Secure and HttpOnly, and SameSite=Lax
// rather than Strict, because Strict would drop it on the top-level
// cross-site navigation that carries an authorization request. A Login
// Session ends 30 minutes after the last request that used it, which a
// failed login does not, or 10 hours after login, whichever comes first,
// and its token is replaced at each login, so that a token planted in a
// browser beforehand is worthless afterward.
//
// Only a login creates a Login Session. Every other request changes or
// extends the one it loaded, if that has not ended since, so that a request
// in progress when a logout or another login ends a Login Session does not
// bring it back. A request that changes one, by recording an answer of allow
// or by using one up, does so only if no other request has changed it since;
// two requests cannot both use up one answer (see [Interaction]).
//
// Only a login sets the cookie, for as long as the Login Session can last,
// and only a logout removes it. The idle limit is the server's to enforce:
// a response that set the cookie again to move its expiry could reach the
// browser after a later login's, and put back a token that login replaced.
//
// The login, consent and logout forms refuse cross-origin submissions,
// through [http.CrossOriginProtection], and no page may be framed.
//
// Logins are counted, through [guessing.Limiter], against the End-User
// whose username is given, or against the username if no End-User has it,
// and one that comes too soon after too many without a success gets 429
// before its password is checked (RFC 6749 §10.10). One that finds no room
// to check its password gets 503 before it is counted.
package login

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/palebluedot4/pulsar/internal/guessing"
	"github.com/palebluedot4/pulsar/internal/login/internal/queries"
	"github.com/palebluedot4/pulsar/internal/registry"
	"github.com/palebluedot4/pulsar/internal/securitylog"
)

// Path is the login page's path, relative to the issuer.
const Path = "/login"

// Login Session limits.
const (
	idleTimeout = 30 * time.Minute
	// SessionLifetime is the longest a Login Session lasts from when it
	// starts, however active its End-User.
	SessionLifetime = 10 * time.Hour
)

// cookieName is the Login Session cookie's name. The __Host- prefix makes
// a browser accept the cookie only if it is Secure, has Path=/ and has no
// Domain, so that no other host, such as a sibling subdomain, can set it.
const cookieName = "__Host-pulsar-session"

// Keys of the values a Login Session holds.
const (
	subjectKey  = "sub"       // the End-User's Subject
	authTimeKey = "auth_time" // when the End-User authenticated, in seconds since the epoch
)

// maxFormSize bounds the login form's body.
const maxFormSize = 64 << 10

// failedLogin is all a failed login says, whatever the reason, so that the
// page does not tell which usernames exist.
const failedLogin = "The username or password is incorrect."

// busy is what a login refused for want of room to check its password
// says.
const busy = "Too many sign-ins are being checked. Try again in a moment."

// errTooSoon ends a login that comes before the next may be made, before
// its password is checked.
var errTooSoon = errors.New("login: too soon after the last")

// The directives every page's Content-Security-Policy starts and ends
// with. default-src 'none' lets the page load nothing and run no script
// unless another directive allows it; base-uri 'none', which default-src
// does not stand in for, lets no base element change where the page's
// relative URLs lead; frame-ancestors 'none' lets no page frame it.
const (
	loadNothing = "default-src 'none'"
	noBase      = "base-uri 'none'"
	noFraming   = "frame-ancestors 'none'"
)

// Headers of every page this package serves. The page is personal and
// must not be cached. Its policy allows no script, and no other page may
// frame it, which is how RFC 9700 §4.16 has an authorization server
// prevent clickjacking; X-Frame-Options does the same for browsers without
// CSP frame-ancestors.
//
// Its referrer policy keeps the page's URL, which holds the authorization
// request, from other origins (RFC 9700 §4.2.4), which learn only pulsar's
// own. A stricter policy would have browsers send "Origin: null" with a
// form: no-referrer with every form, and [http.CrossOriginProtection] would
// then refuse pulsar's own from a browser that sends no Sec-Fetch-Site;
// same-origin with the form-post page's, whose Client could then not check
// that it comes from pulsar. Which headers are left out, and why, is in
// docs/research/browser-security.md.
var pageHeaders = map[string]string{
	"Content-Type":            "text/html; charset=utf-8",
	"Cache-Control":           "no-store",
	"Content-Security-Policy": loadNothing + "; " + noBase + "; " + noFraming,
	"X-Frame-Options":         "DENY",
	"Referrer-Policy":         "strict-origin-when-cross-origin",
}

// SetPageHeaders sets on h the headers of every page pulsar serves: the
// login, consent and logout pages, and the error page of the authorization
// and logout endpoints.
func SetPageHeaders(h http.Header) {
	for k, v := range pageHeaders {
		h.Set(k, v)
	}
}

// A ScriptPage is the headers of a page that runs one inline script: those
// of [SetPageHeaders], with a Content-Security-Policy that is the same but
// for allowing that script, by its SHA-256 hash (CSP Level 3 §2.3.1). No
// other script runs, nor any event handler or javascript: URL, which a
// hash does not allow.
type ScriptPage struct {
	policy string
}

// NewScriptPage returns the headers of a page whose one inline script has
// the text script. The policy is computed once, here.
func NewScriptPage(script string) ScriptPage {
	sum := sha256.Sum256([]byte(script))
	allowScript := "script-src 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	return ScriptPage{policy: loadNothing + "; " + allowScript + "; " + noBase + "; " + noFraming}
}

// SetHeaders sets the page's headers on h.
func (p ScriptPage) SetHeaders(h http.Header) {
	SetPageHeaders(h)
	h.Set("Content-Security-Policy", p.policy)
}

// writePage writes the page that t renders from data, with the headers of
// every page pulsar serves.
func writePage(w http.ResponseWriter, t *template.Template, data any) error {
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return fmt.Errorf("render the %s page: %w", t.Name(), err)
	}
	SetPageHeaders(w.Header())
	w.WriteHeader(http.StatusOK)
	_, _ = buf.WriteTo(w) // A failed write means the browser has gone.
	return nil
}

// page is the login page's content.
type page struct {
	SignedInAs string // the username of the End-User signed in, if any
	Username   string // the username to fill the form with
	Error      string
}

// pageTemplate is the login page. A failed login is announced without
// script, which role="alert" would need, since a screen reader does not
// announce an alert already on the page when it loads: the title, which it
// reads first, starts with "Error: ", and the password field, which has the
// focus, is described by the message.
//
// The username is compared exactly, so the browser is asked not to
// capitalize it or mark its spelling. The evidence for both is in
// docs/research/login-pages.md.
var pageTemplate = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{if .SignedInAs}}Signed in{{else}}{{if .Error}}Error: {{end}}Sign in{{end}}</title>
</head>
<body>
<main>
{{- if .SignedInAs}}
<p>Signed in as {{.SignedInAs}}.</p>
{{- else}}
<h1>Sign in</h1>
{{- with .Error}}
<p id="error">{{.}}</p>
{{- end}}
<form method="post">
<p><label>Username <input name="username" autocomplete="username" autocapitalize="none" spellcheck="false" required value="{{.Username}}"></label></p>
<p><label>Password <input name="password" type="password" autocomplete="current-password" required{{if .Error}} aria-describedby="error" autofocus{{end}}></label></p>
<p><button type="submit">Sign in</button></p>
</form>
{{- end}}
</main>
</body>
</html>
`))

// baseSessions is the session manager every Sessions' is copied from.
// Only scs.New can make one, since it alone sets a manager's private
// context key, and it also installs an in-memory store with a goroutine
// that cleans it for the life of the process. Making the manager once,
// when the package is initialized, keeps that to one idle goroutine per
// process, outside any testing/synctest bubble, rather than one per
// Sessions. NewSessions replaces the store, so the in-memory one stays
// empty.
var baseSessions = scs.New()

// Sessions keeps the Login Sessions of the End-Users of a registry, in
// PostgreSQL. It is safe for concurrent use.
type Sessions struct {
	manager  *scs.SessionManager
	store    *store
	registry *registry.Registry
}

// NewSessions returns the Login Sessions of the End-Users of reg, kept in
// the database behind pool.
func NewSessions(pool *pgxpool.Pool, reg *registry.Registry) *Sessions {
	st := &store{queries: queries.New(pool)}
	m := new(scs.SessionManager)
	*m = *baseSessions
	m.Store = st
	// IdleTimeout stays unset: with it, scs counts every Login Session as
	// changed and writes all of it back. The store enforces the idle limit.
	m.Lifetime = SessionLifetime
	m.HashTokenInStore = true
	m.Cookie.Name = cookieName
	m.Cookie.Path = "/"
	m.Cookie.Secure = true
	m.Cookie.HttpOnly = true
	m.Cookie.SameSite = http.SameSiteLaxMode
	return &Sessions{manager: m, store: st, registry: reg}
}

// Authentication is an End-User's authentication, as a Login Session
// records it.
type Authentication struct {
	EndUser *registry.EndUser
	Time    time.Time // when the End-User authenticated
}

// load returns r with its Login Session, if it has one, or a new empty
// one, in its context.
func (s *Sessions) load(r *http.Request) (*http.Request, error) {
	var token string
	if c, err := r.Cookie(cookieName); err == nil {
		token = c.Value
	}
	ctx, err := s.manager.Load(withStored(r.Context()), token)
	if err != nil {
		return nil, fmt.Errorf("load the Login Session: %w", err)
	}
	return r.WithContext(ctx), nil
}

// start starts a Login Session for u, who has just signed in on the login
// page whose request r is, in place of the one the browser has, if any,
// which it ends, and sets its cookie. It must run before anything of the
// response is written.
func (s *Sessions) start(w http.ResponseWriter, r *http.Request, u *registry.EndUser) error {
	r, err := s.load(r)
	if err != nil {
		return err
	}
	ctx, m := r.Context(), s.manager
	if err := m.RenewToken(ctx); err != nil {
		return fmt.Errorf("renew the Login Session token: %w", err)
	}
	if err := m.Clear(ctx); err != nil {
		return fmt.Errorf("clear the Login Session: %w", err)
	}
	m.Put(ctx, subjectKey, u.Subject)
	m.Put(ctx, authTimeKey, time.Now().Unix())
	if r.URL.RawQuery != "" {
		// The login is for the authorization request the page was shown
		// for, which counts it as the new login it may ask for (see
		// Interaction).
		m.Put(ctx, loginForKey, requestKey(r.URL.RawQuery))
	}
	token, deadline, err := m.Commit(ctx)
	if err != nil {
		return fmt.Errorf("store the Login Session: %w", err)
	}
	m.WriteSessionCookie(ctx, w, token, deadline)
	return nil
}

// save moves the idle expiry of the request's Login Session, if it has
// one, and stores what the request changed in it, if anything. It reports
// false, having stored nothing, if the Login Session is no longer as the
// request loaded it: if it has ended, or if the request changed it and so
// has another request since.
//
// A handler that uses the Login Session calls it before it answers, rather
// than leave it to scs's LoadAndSave, which saves the Login Session when
// the response is first written, too late to answer otherwise.
func (s *Sessions) save(r *http.Request) (bool, error) {
	ctx, m := r.Context(), s.manager
	if storedIn(ctx).token == "" {
		return true, nil
	}
	var err error
	if m.Status(ctx) == scs.Modified {
		_, _, err = m.Commit(ctx)
	} else {
		err = s.store.extend(ctx, m.Deadline(ctx))
	}
	if errors.Is(err, errStale) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("save the Login Session: %w", err)
	}
	return true, nil
}

// endUser returns the End-User signed in by the request's Login Session.
// A Login Session for a Subject the registry no longer lists signs no one
// in.
func (s *Sessions) endUser(r *http.Request) (*registry.EndUser, bool) {
	sub := s.manager.GetString(r.Context(), subjectKey)
	if sub == "" {
		return nil, false
	}
	return s.registry.EndUser(sub)
}

// Handler serves the login page, by GET, and the login form's submission,
// by POST, at path. A login from a page whose URL has a query sends the
// browser on to continuePath with the same query: that is how an
// authorization request, sent to the login page with its parameters,
// resumes after login, and the login is recorded as made for that request
// (see [Interaction]). Such a page shows the form even to a browser
// already signed in, and fills its username with the request's
// login_hint. Any other login sends the browser back to the page. Logins
// are counted by limiter. It logs to logger any error that ends a request,
// and each login, whether it succeeds, fails or comes too soon.
func (s *Sessions) Handler(path, continuePath string, limiter *guessing.Limiter, logger *slog.Logger) http.Handler {
	h := &handler{path: path, continuePath: continuePath, sessions: s, limiter: limiter, logger: logger}
	return ProtectForm(path, h, logger)
}

// ProtectForm returns h, which serves a form's submission at path, behind
// [http.CrossOriginProtection]: a submission from another origin gets 403,
// and is logged to logger.
func ProtectForm(path string, h http.Handler, logger *slog.Logger) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		securitylog.CrossOriginFormRefused(r.Context(), logger, path)
		http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
	}))
	return protection.Handler(h)
}

type handler struct {
	path         string // the page's request path
	continuePath string // where a login from a page with a query goes on to
	sessions     *Sessions
	limiter      *guessing.Limiter
	logger       *slog.Logger
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	SetPageHeaders(w.Header())
	w.Header().Add("Vary", "Cookie")
	if r.Method == http.MethodPost {
		h.login(w, r)
		return
	}
	h.show(w, r)
}

// show serves the login page.
func (h *handler) show(w http.ResponseWriter, r *http.Request) {
	loaded, err := h.sessions.load(r)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	r = loaded
	live, err := h.sessions.save(r)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	// The username the authorization request suggests, if any (OpenID
	// Connect Core 1.0 §3.1.2.1).
	p := page{Username: r.URL.Query().Get("login_hint")}
	// A page for an authorization request always shows the form: the
	// authorization endpoint sends a signed-in End-User here only to log
	// in again.
	if u, ok := h.sessions.endUser(r); ok && live && r.URL.RawQuery == "" {
		p.SignedInAs = u.Username
	}
	h.render(w, r, http.StatusOK, p)
}

// login authenticates the End-User whose username and password the form
// carries, from the request body only, and on success starts a Login
// Session under a new token and sends the browser on. It reads the Login
// Session the browser has, which the new one replaces, only then: a failed
// login neither needs nor extends it.
func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormSize)
	if err := r.ParseForm(); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	username := r.PostForm.Get("username")
	// The login is counted once there is room to check its password, and
	// before it is checked: against the End-User who has the username, if
	// one does, and against the username otherwise. Each is one HMAC, so
	// neither tells which usernames exist by its time.
	var (
		target  guessing.Target
		wait    time.Duration
		subject string // of the End-User who has the username, or "" if none does
	)
	admit := func(u *registry.EndUser) error {
		if u != nil {
			subject = u.Subject
			target = h.limiter.EndUser(subject)
		} else {
			target = h.limiter.Username(username)
		}
		var err error
		if wait, err = h.limiter.Attempt(ctx, target); err != nil {
			return err
		}
		if wait > 0 {
			return errTooSoon
		}
		return nil
	}
	u, ok, err := h.sessions.registry.AuthenticateEndUser(ctx, username, r.PostForm.Get("password"), admit)
	switch {
	case errors.Is(err, errTooSoon):
		securitylog.LoginThrottled(ctx, h.logger, subject, wait)
		w.Header().Set("Retry-After", strconv.Itoa(int(wait/time.Second)))
		h.render(w, r, http.StatusTooManyRequests, page{Username: username, Error: tooManyAttempts(wait)})
		return
	case errors.Is(err, registry.ErrBusy):
		// Too many logins at once on this replica (RFC 9110 §15.6.4). The
		// login is not counted, so it may be made again at once.
		w.Header().Set("Retry-After", "1")
		h.render(w, r, http.StatusServiceUnavailable, page{Username: username, Error: busy})
		return
	case err != nil:
		h.fail(w, r, err)
		return
	case !ok:
		securitylog.LoginFailed(ctx, h.logger, subject)
		h.render(w, r, http.StatusOK, page{Username: username, Error: failedLogin})
		return
	}
	if err := h.limiter.Succeeded(ctx, target); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := h.sessions.start(w, r, u); err != nil { //nolint:contextcheck // r carries the request's context, which start uses.
		h.fail(w, r, err)
		return
	}
	securitylog.LoginSucceeded(ctx, h.logger, subject)
	h.continueAfterLogin(w, r)
}

// continueAfterLogin sends the browser on: to continuePath with the page's
// query, if it has one, and back to the page otherwise.
func (h *handler) continueAfterLogin(w http.ResponseWriter, r *http.Request) {
	// The query goes on unchanged to a fixed path on this origin, so it
	// cannot send the browser anywhere else. 303, not 307, so that a
	// password in this request's body is not sent on (RFC 9700 §4.12).
	next := h.path
	if r.URL.RawQuery != "" {
		next = h.continuePath + "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, next, http.StatusSeeOther) //nolint:gosec // G710: next is a fixed path on this origin; the query cannot change it.
}

// tooManyAttempts is what a login refused for coming too soon says: how
// long until the next may be made, in whole seconds, or minutes from a
// minute up.
func tooManyAttempts(wait time.Duration) string {
	n, unit := int(wait/time.Second), "second"
	if wait >= time.Minute {
		n, unit = int((wait+time.Minute-1)/time.Minute), "minute"
	}
	if n != 1 {
		unit += "s"
	}
	return fmt.Sprintf("Too many failed attempts to sign in with this username. Try again in %d %s.", n, unit)
}

// render writes the login page with p, under status.
func (h *handler) render(w http.ResponseWriter, r *http.Request, status int, p page) {
	var buf bytes.Buffer
	if err := pageTemplate.Execute(&buf, p); err != nil {
		h.fail(w, r, fmt.Errorf("render login page: %w", err))
		return
	}
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w) // A failed write means the browser has gone.
}

func (h *handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.ErrorContext(r.Context(), "login page", "error", err)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
