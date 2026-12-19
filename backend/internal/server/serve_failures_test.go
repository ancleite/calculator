package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestServeWithGracefulShutdownReturnsErrorWhenShutdownTimeoutExpires(t *testing.T) {
	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	t.Cleanup(func() { close(releaseRequest) }) // lets the handler goroutine finish
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(requestStarted)
		<-releaseRequest
	})}
	listener := listenOnRandomLocalPort(t)

	ctx, cancelContext := context.WithCancel(context.Background())
	t.Cleanup(cancelContext)
	serveResult := make(chan error, 1)
	go func() {
		serveResult <- ServeWithGracefulShutdown(ctx, server, listener, 50*time.Millisecond)
	}()

	requestResult := make(chan error, 1)
	go func() {
		response, err := testClient.Get("http://" + listener.Addr().String())
		if err == nil {
			response.Body.Close()
		}
		requestResult <- err
	}()

	<-requestStarted
	cancelContext()

	if err := waitForServeResult(t, serveResult); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got error %v, want one wrapping %v", err, context.DeadlineExceeded)
	}

	// The request that outlived the shutdown timeout must be dropped right
	// away, not when the client gives up.
	select {
	case err := <-requestResult:
		if err == nil {
			t.Error("the request that outlived the shutdown timeout was not dropped")
		}
	case <-time.After(time.Second):
		t.Error("the request that outlived the shutdown timeout is still open")
	}
}

func TestServeWithGracefulShutdownReturnsErrorWhenServingFails(t *testing.T) {
	listener := listenOnRandomLocalPort(t)
	listener.Close() // serving on a closed listener fails right away
	server := &http.Server{Handler: http.NotFoundHandler()}

	_, serveResult := serveInBackground(t, server, listener)

	if err := waitForServeResult(t, serveResult); !errors.Is(err, net.ErrClosed) {
		t.Errorf("got error %v, want one wrapping %v", err, net.ErrClosed)
	}
}
