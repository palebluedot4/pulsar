// Pulsar is an OpenID Provider.
//
// It reads its Clients and End-Users from the registry file, and refuses
// to start if the file is invalid. It serves HTTP from the start, and
// meanwhile applies any pending database migrations, holding a lock so
// that replicas starting together migrate once, and then loads its signing
// keys, generating the first if there is none. /readyz and the JWK Set
// answer 503 until both are done, and pulsar exits if either fails. It
// then reloads the signing keys once a minute, deletes the records due
// every 15 minutes, and serves until it receives an interrupt or SIGTERM.
// It then stops accepting connections and gives the requests in flight up
// to ten seconds to finish; a second signal ends it at once.
//
// Usage:
//
//	pulsar
//	pulsar keys rotate
//	pulsar client-secret
//	pulsar version
//	pulsar --help
//
// `pulsar keys rotate` stores a new signing key and exits. Every replica
// publishes the key in its JWK Set at its next reload, and signs with it
// from two minutes after it is stored: one reload interval plus the JWK
// Set's cache lifetime, so that every replica and every cached JWK Set
// has it first. The key it replaces stays in the JWK Set until every
// token it signed has expired. The command reads the same environment as
// the server, and refuses a database pulsar has never started against.
// Run it on a host whose clock agrees with the replicas', since it dates
// the key by its own clock.
//
// `pulsar client-secret` prints a new Client secret, 256 bits from
// crypto/rand in unpadded base64url, and its SHA-256 hash, as a JSON
// object whose members are named as in the registry file:
// client_secret, for the Client to authenticate with, and
// client_secret_hash, for the registry file. It reads no configuration,
// and nothing but its output holds the secret.
//
// `pulsar version` prints the version pulsar was built as, and the server
// logs it when it starts listening.
//
// `pulsar --help` prints the commands above.
//
// Configuration is read from the environment:
//
//	PULSAR_ADDR		address to listen on (default ":8080")
//	PULSAR_ISSUER		the Issuer Identifier, an https URL; http only on a loopback host (required)
//	PULSAR_DATABASE_URL	PostgreSQL connection string; pulsar opens at most 10 connections unless its
//				pool_max_conns says otherwise (required)
//	PULSAR_SECRET		32 random bytes in standard, padded base64, e.g. from `openssl rand -base64 32`,
//				from which are derived the key encrypting the stored signing keys and the
//				key naming what failed logins are counted against; every start against a
//				database needs the same value (required)
//	PULSAR_REGISTRY		path of the registry file listing the Clients and End-Users (required)
//	PULSAR_TLS_CERT		PEM certificate chain to serve TLS with (with PULSAR_TLS_KEY)
//	PULSAR_TLS_KEY		PEM private key for PULSAR_TLS_CERT
package main

import (
	"context"
	"crypto/tls"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"github.com/palebluedot4/pulsar/internal/config"
	"github.com/palebluedot4/pulsar/internal/guessing"
	"github.com/palebluedot4/pulsar/internal/login"
	"github.com/palebluedot4/pulsar/internal/oidc"
	"github.com/palebluedot4/pulsar/internal/postgres"
	"github.com/palebluedot4/pulsar/internal/registry"
	"github.com/palebluedot4/pulsar/internal/server"
	"github.com/palebluedot4/pulsar/internal/signing"
)

// Server timeouts. Without them a slow or stalled client holds a connection,
// and its goroutine, indefinitely.
const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 120 * time.Second
)

// version is what an image build stamps with -ldflags "-X main.version=...":
// the Dockerfile stamps its VERSION build argument, which make conformance
// and make examples set to `git describe --tags --always --dirty`. Other
// builds leave it empty; buildVersion is what to report.
var version string

// shutdownTimeout bounds how long in-flight requests may take to finish once
// shutdown begins.
const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(context.Background(), os.Args, os.Getenv, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "pulsar: %v\n", err)
		os.Exit(1)
	}
}

// buildVersion returns the version pulsar was built as: the stamped one, or
// else the one the go command recorded from the module or from Git. It is
// "(devel)" if there is neither, as under go run.
func buildVersion() string {
	if version != "" {
		return version
	}
	// The go command records an empty version when it is given main.go rather
	// than the package.
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

// usage is the command line pulsar accepts.
const usage = "usage: pulsar [keys rotate | client-secret | version | --help]"

// run runs the command that args name: with none, it starts the server
// and blocks until ctx is canceled or a signal arrives. Its parameters
// stand in for the process environment so that tests can drive the whole
// program.
func run(ctx context.Context, args []string, getenv func(string) string, stdout io.Writer) error {
	command := strings.Join(args[min(1, len(args)):], " ")
	switch command {
	case "client-secret":
		// It needs no configuration, and does not wait on anything.
		return printClientSecret(stdout)
	case "version":
		_, err := fmt.Fprintln(stdout, buildVersion())
		return err
	case "--help", "-help", "-h":
		_, err := fmt.Fprintln(stdout, usage)
		return err
	case "", "keys rotate":
	default:
		return fmt.Errorf("unknown command %q; %s", command, usage)
	}
	rotating := command == "keys rotate"

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	// The first signal cancels ctx. Restoring the signals' default behavior
	// then lets a second one end the process at once, rather than be ignored
	// until run returns.
	context.AfterFunc(ctx, stop)

	cfg, err := config.Load(getenv)
	if err != nil {
		return fmt.Errorf("load config: %v", err)
	}
	logger := slog.New(slog.NewJSONHandler(stdout, nil))
	if rotating {
		return rotateKeys(ctx, cfg, logger)
	}

	// The registry and the certificate are loaded before the database is
	// touched, so that a local mistake is reported as such rather than
	// after a connection.
	reg, err := registry.Load(cfg.RegistryFile)
	if err != nil {
		return fmt.Errorf("load the registry at PULSAR_REGISTRY: %v", err)
	}
	// The issuer is the default resource, for UserInfo (RFC 9068 §3). An
	// access token for a Resource Server of that identifier would name the
	// issuer in aud and pass at UserInfo, which no access token for a
	// Resource Server may (RFC 9700 §2.3). UserInfo compares aud with the
	// issuer as this string, exactly, so the registry is checked the same
	// way.
	if issuer := cfg.Issuer.String(); reg.HasResourceServer(issuer) {
		return fmt.Errorf("load the registry at PULSAR_REGISTRY: a Resource Server's identifier is PULSAR_ISSUER, %q, which only UserInfo's access tokens may name in aud", issuer)
	}
	var tlsConfig *tls.Config
	if cfg.TLSCertFile != "" {
		cert, err := tls.LoadX509KeyPair(cfg.TLSCertFile, cfg.TLSKeyFile)
		if err != nil {
			return fmt.Errorf("load PULSAR_TLS_CERT and PULSAR_TLS_KEY: %v", err)
		}
		tlsConfig = &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		}
	}

	// Errors name the setting, so an operator knows where to look. pgx's
	// connection errors give the user, database and host, never the
	// password; config.Load has already parsed the string, so postgres.Open
	// cannot fail with a parse error that would quote it. Open does not
	// wait for a connection.
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open the database at PULSAR_DATABASE_URL: %v", err)
	}
	// Close waits for every connection to be given back: by the goroutines
	// below, which have returned by then, and by the requests still running
	// if the shutdown timed out, whose contexts are canceled first.
	defer pool.Close()

	keys := signing.New(pool, cfg.Secret)

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", cfg.Addr)
	if err != nil {
		return fmt.Errorf("PULSAR_ADDR: %v", err)
	}
	// Requests' contexts derive from requestCtx, which a signal does not
	// cancel, so that the requests in flight then can finish. It is canceled
	// when run returns, before the pool closes, since a deferred call runs
	// before those deferred earlier: a request that outlasts the shutdown
	// stops waiting for the database and gives its connection back.
	requestCtx, cancelRequests := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelRequests()

	// pulsar serves before it migrates, which may wait minutes for another
	// replica's lock: /livez answers meanwhile, and /readyz answers 503
	// until ready is closed, once the signing keys are loaded too. Why, and
	// why the shutdown below is as it is: docs/research/server-lifecycle.md.
	ready := make(chan struct{})
	srv := &http.Server{
		Handler:           server.New(logger, cfg.Issuer, pool, keys, reg, guessing.New(pool, cfg.Secret[:]), ready),
		BaseContext:       func(net.Listener) context.Context { return requestCtx },
		TLSConfig:         tlsConfig,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
	logger.InfoContext(ctx, "listening", "addr", ln.Addr().String(), "tls", tlsConfig != nil, "version", buildVersion())

	// The run ends when a signal cancels ctx, or when the server or the
	// start fails: either cancels runCtx, which stops the goroutines below.
	// Wait returns once all have, with the first failure.
	g, runCtx := errgroup.WithContext(ctx)
	g.Go(func() error {
		serve := func() error { return srv.Serve(ln) }
		if tlsConfig != nil {
			// The certificate is already in srv.TLSConfig.
			serve = func() error { return srv.ServeTLS(ln, "", "") }
		}
		if err := serve(); !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %v", err)
		}
		return nil
	})
	g.Go(func() error {
		<-runCtx.Done()
		logger.InfoContext(runCtx, "shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(runCtx), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	})
	g.Go(func() error {
		if err := prepare(runCtx, pool, keys, logger); err != nil {
			if ctx.Err() != nil {
				return nil //nolint:nilerr // A start that a signal cancels is a graceful exit, as a signal while serving is.
			}
			return err
		}
		close(ready)
		g.Go(func() error {
			runDeletion(runCtx, pool, logger)
			return nil
		})
		// Logged only once the replica is ready, so that whoever reads the
		// log line, a test included, finds /readyz past its start-up 503,
		// answering as a ping of the database does.
		active, _ := keys.Active() // prepare has loaded the keys, so Active cannot fail.
		logger.InfoContext(runCtx, "signing keys loaded", "kid", active.KID)
		keys.Run(runCtx, logger)
		return nil
	})
	return g.Wait()
}

// rotateKeys stores a new signing key, which serving replicas publish at
// their next reload and sign with once signing.ActivationDelay has passed,
// and reports its kid and when it starts signing.
func rotateKeys(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open the database at PULSAR_DATABASE_URL: %v", err)
	}
	defer pool.Close()
	rotated, err := signing.New(pool, cfg.Secret).Rotate(ctx)
	if err != nil {
		return fmt.Errorf("rotate the signing key: %v", err)
	}
	logger.InfoContext(ctx, "signing key stored", "kid", rotated.KID, "signs_from", rotated.SignsFrom)
	return nil
}

// printClientSecret writes a new Client secret and its hash to w, as a
// JSON object whose client_secret_hash member can be copied into the
// registry file.
func printClientSecret(w io.Writer) error {
	secret, hash := registry.NewClientSecret()
	b, err := json.Marshal(struct {
		Secret string `json:"client_secret"`
		Hash   string `json:"client_secret_hash"`
	}{secret, hash})
	if err != nil {
		return err
	}
	_, err = w.Write(append(b, '\n'))
	return err
}

// deletionInterval is how often a replica deletes the records due:
// Keycloak's default for its scheduled deletion, the one provider
// surveyed in docs/research/refresh-tokens.md that schedules deletion
// in-process. Every endpoint checks a record's expiry itself, so the
// interval bounds only how long a record stays past it, not what pulsar
// accepts.
const deletionInterval = 15 * time.Minute

// runDeletion deletes the records due, every [deletionInterval] until ctx
// is done: internal/oidc's codes, tokens and client assertions,
// internal/login's Login Sessions, and internal/guessing's forgotten
// counts of login attempts. Every replica runs it, with no lock
// between them, since each deletion is idempotent and skips the rows
// another transaction, such as another replica's deletion, has locked. One
// that fails is logged and left for the next run.
func runDeletion(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) {
	ticker := time.NewTicker(deletionInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now()
			if err := oidc.DeleteDue(ctx, pool, now); err != nil && ctx.Err() == nil {
				logger.ErrorContext(ctx, "delete due codes and tokens", "error", err)
			}
			if err := login.DeleteEndedSessions(ctx, pool, now); err != nil && ctx.Err() == nil {
				logger.ErrorContext(ctx, "delete ended login sessions", "error", err)
			}
			if err := guessing.DeleteDue(ctx, pool, now); err != nil && ctx.Err() == nil {
				logger.ErrorContext(ctx, "delete forgotten login attempts", "error", err)
			}
		}
	}
}

// prepare migrates the database and then loads the signing keys,
// generating the first one if there is none. A failure of either ends the
// run: a replica that cannot serve tokens must not stay up looking healthy to
// its liveness probe.
func prepare(ctx context.Context, pool *pgxpool.Pool, keys *signing.KeySet, logger *slog.Logger) error {
	applied, err := postgres.Migrate(ctx, pool)
	if err != nil {
		return fmt.Errorf("migrate the database at PULSAR_DATABASE_URL: %v", err)
	}
	logger.InfoContext(ctx, "migrated", "applied", applied)
	if err := keys.Load(ctx); err != nil {
		return fmt.Errorf("load the signing keys: %v", err)
	}
	return nil
}
