// Package server configures and runs the calculator HTTP server.
package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"sezzle/backend/internal/api"
)

const (
	portEnvironmentVariable = "PORT"
	defaultPort             = "8080"

	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
)

// ListenAddressFromEnvironment returns the address to listen on, built from
// the PORT environment variable. It uses port 8080 when PORT is unset or empty.
func ListenAddressFromEnvironment() string {
	port := os.Getenv(portEnvironmentVariable)
	if port == "" {
		port = defaultPort
	}
	return ":" + port
}

// CalculatorHTTPServer returns an HTTP server that listens on address and
// serves the calculate endpoint. The timeouts keep slow or stalled clients
// from holding connections open forever.
func CalculatorHTTPServer(address string) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           api.CalculateEndpointHandler(),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
}

// ServeWithGracefulShutdown serves requests on listener until ctx is canceled.
// It then stops accepting connections and waits up to shutdownTimeout for the
// requests in progress to finish. It returns nil after a successful shutdown.
func ServeWithGracefulShutdown(ctx context.Context, server *http.Server, listener net.Listener, shutdownTimeout time.Duration) error {
	// Buffered, so the goroutine can always deliver its result and exit.
	serveResult := make(chan error, 1)
	go func() {
		serveResult <- server.Serve(listener)
	}()

	select {
	case err := <-serveResult:
		// The server stopped by itself, before any shutdown was requested.
		return fmt.Errorf("serving HTTP: %w", err)
	case <-ctx.Done():
	}

	// ctx is already canceled, so the shutdown deadline needs a fresh context.
	shutdownCtx, cancelShutdownDeadline := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancelShutdownDeadline()

	if err := server.Shutdown(shutdownCtx); err != nil {
		// The deadline passed with requests still running: drop them. Close can
		// only fail on listeners that Shutdown already closed.
		_ = server.Close()
		return fmt.Errorf("shutting down HTTP server: %w", err)
	}

	// Serve returns http.ErrServerClosed once Shutdown has been called.
	if err := <-serveResult; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serving HTTP: %w", err)
	}
	return nil
}
