// Package server assembles pulsar's HTTP handler.
package server

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/palebluedot4/pulsar/internal/guessing"
	"github.com/palebluedot4/pulsar/internal/oidc"
	"github.com/palebluedot4/pulsar/internal/registry"
	"github.com/palebluedot4/pulsar/internal/signing"
)

// New returns the handler that serves every pulsar endpoint for the OP
// whose Issuer Identifier is issuer, backed by the PostgreSQL database
// behind pool, signing with keys, serving the Clients and End-Users of
// reg, and counting attempts to sign in by limiter, logging to logger.
// ready is closed once the database's schema is migrated and keys is
// loaded; until then the replica reports itself not ready.
func New(logger *slog.Logger, issuer *oidc.Issuer, pool *pgxpool.Pool, keys *signing.KeySet, reg *registry.Registry, limiter *guessing.Limiter, ready <-chan struct{}) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux, logger, issuer, pool, keys, reg, limiter, ready)
	return noSniff(mux)
}

// noSniff has every response of h, errors included, tell the browser to
// take its Content-Type as given rather than guess another from its body.
func noSniff(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		h.ServeHTTP(w, r)
	})
}
