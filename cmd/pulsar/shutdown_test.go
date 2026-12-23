package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

// runMainEnv, when set in the environment, makes the test binary run main
// instead of the tests, so that a test can signal pulsar as a process of
// its own.
const runMainEnv = "PULSAR_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMainEnv) != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

// blockedRequest is a request that pulsar cannot answer until the lock its
// query waits for is released.
type blockedRequest struct {
	release func()   // releases the lock
	status  chan int // receives the response's status code, or 0 if none came
}

// blockRequest sends the pulsar at addr, whose database is at databaseURL,
// a request, and returns once its query waits for a lock that the test
// holds: a GET of the login page with a Login Session cookie, which reads
// login_sessions.
func blockRequest(t *testing.T, addr, databaseURL string) blockedRequest {
	t.Helper()
	b := blockedRequest{
		release: postgrestest.Hold(t, databaseURL, "LOCK TABLE login_sessions IN ACCESS EXCLUSIVE MODE"),
		status:  make(chan int, 1),
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/login", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Cookie", "__Host-pulsar-session=token")
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			b.status <- 0
			return
		}
		_ = resp.Body.Close() // Only the status matters.
		b.status <- resp.StatusCode
	}()
	postgrestest.WaitBlocked(t, postgrestest.Open(t, databaseURL), 1)
	return b
}

// A signal stops pulsar from accepting connections, but a request then in
// flight is answered as it would have been, and pulsar exits without an
// error.
func TestRunFinishesRequestInFlight(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.NewDatabase(t)
	p := start(t, map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": databaseURL,
	})
	addr := p.waitListening()
	p.waitKeysLoaded()
	request := blockRequest(t, addr, databaseURL)

	stopped := make(chan error, 1)
	go func() { stopped <- p.stop() }()
	waitRefused(t, addr)
	request.release()

	if got := <-request.status; got != http.StatusOK {
		t.Errorf("GET /login in flight when pulsar was stopped status = %d, want %d", got, http.StatusOK)
	}
	if err := <-stopped; err != nil {
		t.Errorf("run() = %v, want nil once the request in flight finished", err)
	}
}

// waitRefused waits until addr refuses connections.
func waitRefused(t *testing.T, addr string) {
	t.Helper()
	var d net.Dialer
	for deadline := time.Now().Add(logWait); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		conn, err := d.DialContext(t.Context(), "tcp", addr)
		if errors.Is(err, syscall.ECONNREFUSED) {
			return
		}
		if err == nil {
			_ = conn.Close() // Only the dial mattered.
		}
	}
	t.Fatalf("%s still accepts connections %v after pulsar was stopped", addr, logWait)
}

// A request that outlasts the shutdown, here one whose query waits for a
// lock that is never released, does not keep pulsar from exiting: run
// returns with an error once shutdownTimeout has passed. It has then
// canceled the request, and closed the pool with every connection in it.
//
// The timeout passes on the real clock: in a testing/synctest bubble a
// goroutine waiting for PostgreSQL is not durably blocked.
func TestRunShutdownTimesOut(t *testing.T) {
	t.Parallel()

	const applicationName = "pulsar-under-test"
	databaseURL := postgrestest.NewDatabase(t)
	p := start(t, map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": withParam(t, databaseURL, "application_name", applicationName),
	})
	addr := p.waitListening()
	p.waitKeysLoaded()
	request := blockRequest(t, addr, databaseURL)
	// The ping cannot use the request's connection, so it leaves a second
	// one idle in the pool, which only closing the pool closes.
	if got := status(t, "http://"+addr+"/readyz"); got != http.StatusOK {
		t.Fatalf("GET /readyz while a request waits for a lock status = %d, want %d", got, http.StatusOK)
	}

	stopped := make(chan error, 1)
	go func() { stopped <- p.stop() }()
	select {
	case err := <-stopped:
		if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "shutdown") {
			t.Errorf("run() with a request that outlasts the shutdown = %v, want the shutdown's %v", err, context.DeadlineExceeded)
		}
	case <-time.After(shutdownTimeout + logWait):
		t.Fatalf("run() has not returned %v after the shutdown timed out", logWait)
	}
	if got := <-request.status; got != http.StatusInternalServerError {
		t.Errorf("GET /login that outlasts the shutdown status = %d, want %d", got, http.StatusInternalServerError)
	}

	// PostgreSQL ends a backend a moment after its connection closes.
	observer := connect(t, databaseURL)
	for deadline := time.Now().Add(logWait); ; time.Sleep(5 * time.Millisecond) {
		var open int
		err := observer.QueryRow(t.Context(), "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND application_name = $1", applicationName).Scan(&open)
		if err != nil {
			t.Fatal(err)
		}
		if open == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("run() left %d connections to the database open, want 0", open)
		}
	}
}

// A second signal ends the process at once, by the signal's default action,
// while the first one's shutdown still waits for a request.
func TestSecondSignalEndsProcess(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.NewDatabase(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), exe)
	cmd.Env = append(os.Environ(), runMainEnv+"=1")
	for key, value := range complete(map[string]string{
		"PULSAR_ISSUER":       loopbackIssuer,
		"PULSAR_DATABASE_URL": databaseURL,
	}) {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	logs, stdout := io.Pipe()
	cmd.Stdout, cmd.Stderr = stdout, t.Output()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	p := &pulsar{t: t, done: make(chan error, 1), lines: make(chan []byte, 64)}
	go p.readLines(logs)
	go func() {
		p.done <- cmd.Wait()
		_ = stdout.Close() // An io.PipeWriter's Close always returns nil.
	}()

	addr := p.waitListening()
	p.waitKeysLoaded()
	blockRequest(t, addr, databaseURL)
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	p.waitFor("shutting down")

	// The signal's default action is restored a moment after the first one
	// arrives, so the second is sent until the process ends. If every one
	// were ignored, it would end by itself, with status 1, when the
	// shutdown times out.
	for {
		_ = cmd.Process.Signal(syscall.SIGTERM) // It fails once the process has ended, which done reports.
		select {
		case err := <-p.done:
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatalf("pulsar ended with %v after a second SIGTERM, want it ended by the signal", err)
			}
			if status, ok := exit.Sys().(syscall.WaitStatus); !ok || !status.Signaled() || status.Signal() != syscall.SIGTERM {
				t.Errorf("pulsar ended with %v after a second SIGTERM, want it ended by the signal", err)
			}
			return
		case <-time.After(10 * time.Millisecond):
		}
	}
}
