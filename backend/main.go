// Command backend runs the calculator HTTP server.
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sezzle/backend/internal/server"
)

// shutdownTimeout is how long requests in progress get to finish after a
// shutdown signal. It is longer than the server's write timeout, so a request
// that is still within its limits is not cut off.
const shutdownTimeout = 15 * time.Second

func main() {
	ctx, stopHandlingSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := runCalculatorServer(ctx, server.ListenAddressFromEnvironment())
	stopHandlingSignals()

	if err != nil {
		log.Fatalf("calculator server failed: %v", err)
	}
}

// runCalculatorServer serves the calculator API on listenAddress until ctx is
// canceled, then shuts down gracefully.
func runCalculatorServer(ctx context.Context, listenAddress string) error {
	httpServer := server.CalculatorHTTPServer(listenAddress)

	listener, err := net.Listen("tcp", httpServer.Addr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", httpServer.Addr, err)
	}
	log.Printf("calculator server listening on %s", listener.Addr())

	return server.ServeWithGracefulShutdown(ctx, httpServer, listener, shutdownTimeout)
}
