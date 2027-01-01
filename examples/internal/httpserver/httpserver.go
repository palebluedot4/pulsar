// Package httpserver runs the HTTP servers of the examples.
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Run serves h at addr until ctx is done, and then gives the requests in flight
// up to ten seconds to finish.
func Run(ctx context.Context, addr string, h http.Handler) error {
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second}
	// ListenAndServe returns as soon as Shutdown begins, so Run waits for
	// Shutdown to finish the requests in flight before it returns.
	shutdown := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		shutdown <- srv.Shutdown(shutdownCtx)
	}()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %v", err)
	}
	if err := <-shutdown; err != nil {
		return fmt.Errorf("shut down: %v", err)
	}
	return nil
}
