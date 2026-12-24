// Package securitylog logs pulsar's security events: what an operator
// needs to see that a credential was stolen or is being guessed, and who
// was given access to what. It is the one place their messages, levels and
// attribute names are written, and docs/operations.md lists them.
//
// Each message is constant, and what varies is an attribute, so that events
// can be counted. An attribute with nothing to say is left out.
//
// No event holds a code, a token, a password, a secret, a cookie, or
// anything a request sent that pulsar has not matched to its registry: a
// username may be a password typed into the wrong field, so a failed login
// names the End-User who has it, by Subject, or no one, and a Client is
// named only if it is registered. An access token is named by its jti,
// which identifies it and gives no access. A caller logs an event once it
// has happened: after the transaction that makes it so has committed.
package securitylog

import (
	"context"
	"log/slog"
	"time"

	"github.com/palebluedot4/pulsar/internal/registry"
)

// The names of the attributes. An event that has one of these to say says
// it under this name.
const (
	clientKey     = "client_id"
	subjectKey    = "subject"
	scopesKey     = "scopes"
	grantKey      = "grant_type"
	jtiKey        = "jti"
	authMethodKey = "auth_method"
	endpointKey   = "endpoint"
	waitKey       = "wait_seconds"
	pathKey       = "path"
	kidKey        = "kid"
)

// CodeReplayed logs that client presented an authorization code that was
// used up, by a redemption or by a code_verifier that did not match, and
// was issued for the End-User whose Subject is subject, so that any tokens
// issued from it were revoked (RFC 6749 §4.1.2).
func CodeReplayed(ctx context.Context, logger *slog.Logger, client *registry.Client, subject string) {
	logger.LogAttrs(ctx, slog.LevelWarn, "authorization code replayed", clientAttr(client), subjectAttr(subject))
}

// RefreshTokenReused logs that client presented again a refresh token it
// had redeemed, issued for the End-User whose Subject is subject, so that
// its Refresh Token Family was revoked (RFC 9700 §4.14.2).
func RefreshTokenReused(ctx context.Context, logger *slog.Logger, client *registry.Client, subject string) {
	logger.LogAttrs(ctx, slog.LevelWarn, "refresh token reused", clientAttr(client), subjectAttr(subject))
}

// ClientAuthenticationFailed logs that a request to endpoint failed to
// authenticate, by method, the Client it named: client, or nil if no
// registered Client could be told from it.
func ClientAuthenticationFailed(ctx context.Context, logger *slog.Logger, client *registry.Client, method registry.AuthMethod, endpoint string) {
	logger.LogAttrs(ctx, slog.LevelWarn, "client authentication failed",
		clientAttr(client), slog.String(authMethodKey, string(method)), slog.String(endpointKey, endpoint))
}

// LoginFailed logs a login with a wrong password as the End-User whose
// Subject is subject, or, if it is "", with a username no End-User has.
func LoginFailed(ctx context.Context, logger *slog.Logger, subject string) {
	logger.LogAttrs(ctx, slog.LevelWarn, "login failed", subjectAttr(subject))
}

// LoginThrottled logs a login refused, before its password was checked,
// for coming wait before the next could be made. Its subject is
// [LoginFailed]'s.
func LoginThrottled(ctx context.Context, logger *slog.Logger, subject string, wait time.Duration) {
	logger.LogAttrs(ctx, slog.LevelWarn, "login throttled", subjectAttr(subject), slog.Int64(waitKey, int64(wait/time.Second)))
}

// CrossOriginFormRefused logs that a form submitted from another origin to
// path was refused. path is the route's own, not the request's, which has
// a query.
func CrossOriginFormRefused(ctx context.Context, logger *slog.Logger, path string) {
	logger.LogAttrs(ctx, slog.LevelWarn, "cross-origin form refused", slog.String(pathKey, path))
}

// LoginSucceeded logs that a Login Session started for the End-User whose
// Subject is subject.
func LoginSucceeded(ctx context.Context, logger *slog.Logger, subject string) {
	logger.LogAttrs(ctx, slog.LevelInfo, "login succeeded", subjectAttr(subject))
}

// LoggedOut logs that the End-User whose Subject is subject ended their
// Login Session.
func LoggedOut(ctx context.Context, logger *slog.Logger, subject string) {
	logger.LogAttrs(ctx, slog.LevelInfo, "logged out", subjectAttr(subject))
}

// ConsentAllowed logs that the End-User whose Subject is subject allowed
// client scopes on the consent page.
func ConsentAllowed(ctx context.Context, logger *slog.Logger, client *registry.Client, subject string, scopes []string) {
	logger.LogAttrs(ctx, slog.LevelInfo, "consent allowed", clientAttr(client), subjectAttr(subject), slog.Any(scopesKey, scopes))
}

// ConsentDenied logs that client was denied scopes on the consent page,
// while the End-User whose Subject is subject was signed in, or no one if
// it is "".
func ConsentDenied(ctx context.Context, logger *slog.Logger, client *registry.Client, subject string, scopes []string) {
	logger.LogAttrs(ctx, slog.LevelInfo, "consent denied", clientAttr(client), subjectAttr(subject), slog.Any(scopesKey, scopes))
}

// TokensIssued logs that client was issued tokens by grant, for the
// End-User whose Subject is subject, or for itself if it is "": an access
// token for scopes, whose jti is jti, and what the grant gives with it.
func TokensIssued(ctx context.Context, logger *slog.Logger, client *registry.Client, subject string, grant registry.GrantType, scopes []string, jti string) {
	logger.LogAttrs(ctx, slog.LevelInfo, "tokens issued",
		slog.String(grantKey, string(grant)), clientAttr(client), subjectAttr(subject), slog.Any(scopesKey, scopes), slog.String(jtiKey, jti))
}

// AccessTokenRevoked logs that client revoked its access token for scopes,
// whose jti is jti, issued for the End-User whose Subject is subject.
func AccessTokenRevoked(ctx context.Context, logger *slog.Logger, client *registry.Client, subject string, scopes []string, jti string) {
	logger.LogAttrs(ctx, slog.LevelInfo, "access token revoked",
		clientAttr(client), subjectAttr(subject), slog.Any(scopesKey, scopes), slog.String(jtiKey, jti))
}

// RefreshTokenRevoked logs that client revoked its refresh token, and with
// it the Refresh Token Family, for scopes, of the End-User whose Subject is
// subject.
func RefreshTokenRevoked(ctx context.Context, logger *slog.Logger, client *registry.Client, subject string, scopes []string) {
	logger.LogAttrs(ctx, slog.LevelInfo, "refresh token revoked", clientAttr(client), subjectAttr(subject), slog.Any(scopesKey, scopes))
}

// SigningKeyChanged logs that this replica now signs with the key whose
// kid is kid, and did not before.
func SigningKeyChanged(ctx context.Context, logger *slog.Logger, kid string) {
	logger.LogAttrs(ctx, slog.LevelInfo, "signing key changed", slog.String(kidKey, kid))
}

// clientAttr returns the attribute that names client, or, if it is nil,
// the zero Attr, which handlers ignore.
func clientAttr(client *registry.Client) slog.Attr {
	if client == nil {
		return slog.Attr{}
	}
	return slog.String(clientKey, client.ID)
}

// subjectAttr returns the attribute that names the End-User whose Subject
// is subject, or, if it is "", the zero Attr, which handlers ignore.
func subjectAttr(subject string) slog.Attr {
	if subject == "" {
		return slog.Attr{}
	}
	return slog.String(subjectKey, subject)
}
