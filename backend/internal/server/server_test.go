package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	testShutdownTimeout = 5 * time.Second
	testWaitTimeout     = 5 * time.Second
)

var testClient = &http.Client{Timeout: testWaitTimeout}

// unsetPortVariable removes PORT for the test. The t.Setenv call makes the
// test framework restore the original value afterwards.
func unsetPortVariable(t *testing.T) {
	t.Helper()

	t.Setenv("PORT", "")
	if err := os.Unsetenv("PORT"); err != nil {
		t.Fatalf("unsetting PORT: %v", err)
	}
}

func listenOnRandomLocalPort(t *testing.T) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listening on a random local port: %v", err)
	}
	return listener
}

// serveInBackground runs ServeWithGracefulShutdown in a goroutine. Canceling
// the returned function's context starts the shutdown, and the result channel
// receives the error returned by ServeWithGracefulShutdown.
func serveInBackground(t *testing.T, server *http.Server, listener net.Listener) (cancelContext context.CancelFunc, result <-chan error) {
	t.Helper()

	ctx, cancelContext := context.WithCancel(context.Background())
	t.Cleanup(cancelContext)

	serveResult := make(chan error, 1)
	go func() {
		serveResult <- ServeWithGracefulShutdown(ctx, server, listener, testShutdownTimeout)
	}()
	return cancelContext, serveResult
}

func waitForServeResult(t *testing.T, result <-chan error) error {
	t.Helper()

	select {
	case err := <-result:
		return err
	case <-time.After(testWaitTimeout):
		t.Fatal("ServeWithGracefulShutdown did not return in time")
		return nil
	}
}

func TestListenAddressFromEnvironmentUsesDefaultPortWhenVariableIsNotSet(t *testing.T) {
	unsetPortVariable(t)

	if got, want := ListenAddressFromEnvironment(), ":8080"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestListenAddressFromEnvironmentUsesDefaultPortWhenVariableIsEmpty(t *testing.T) {
	t.Setenv("PORT", "")

	if got, want := ListenAddressFromEnvironment(), ":8080"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestListenAddressFromEnvironmentUsesConfiguredPort(t *testing.T) {
	t.Setenv("PORT", "9090")

	if got, want := ListenAddressFromEnvironment(), ":9090"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCalculatorHTTPServerListensOnGivenAddress(t *testing.T) {
	server := CalculatorHTTPServer("127.0.0.1:9999")

	if server.Addr != "127.0.0.1:9999" {
		t.Errorf("Addr: got %q, want %q", server.Addr, "127.0.0.1:9999")
	}
	if server.Handler == nil {
		t.Error("Handler must be set")
	}
}

// Without timeouts, slow or stalled clients can hold connections open forever.
func TestCalculatorHTTPServerSetsTimeouts(t *testing.T) {
	server := CalculatorHTTPServer(":0")

	timeouts := []struct {
		name  string
		value time.Duration
	}{
		{"ReadHeaderTimeout", server.ReadHeaderTimeout},
		{"ReadTimeout", server.ReadTimeout},
		{"WriteTimeout", server.WriteTimeout},
		{"IdleTimeout", server.IdleTimeout},
	}

	for _, timeout := range timeouts {
		if timeout.value <= 0 {
			t.Errorf("%s must be a positive duration, got %v", timeout.name, timeout.value)
		}
	}
}

func TestCalculatorHTTPServerServesCalculateEndpoint(t *testing.T) {
	listener := listenOnRandomLocalPort(t)
	server := CalculatorHTTPServer(listener.Addr().String())
	cancelContext, serveResult := serveInBackground(t, server, listener)

	response, err := testClient.Post(
		"http://"+listener.Addr().String()+"/api/calculate",
		"application/json",
		strings.NewReader(`{"operation":"add","a":10,"b":5}`),
	)
	if err != nil {
		t.Fatalf("POST /api/calculate: %v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("reading response body: %v", err)
	}

	if response.StatusCode != http.StatusOK {
		t.Errorf("status: got %d, want %d", response.StatusCode, http.StatusOK)
	}
	if got, want := strings.TrimSpace(string(body)), `{"result":15}`; got != want {
		t.Errorf("body: got %s, want %s", got, want)
	}

	cancelContext()
	if err := waitForServeResult(t, serveResult); err != nil {
		t.Errorf("ServeWithGracefulShutdown: %v", err)
	}
}

func TestServeWithGracefulShutdownStopsWhenContextIsCanceled(t *testing.T) {
	listener := listenOnRandomLocalPort(t)
	server := &http.Server{Handler: http.NotFoundHandler()}
	cancelContext, serveResult := serveInBackground(t, server, listener)

	// A completed request proves the server was serving before the shutdown.
	response, err := testClient.Get("http://" + listener.Addr().String())
	if err != nil {
		t.Fatalf("GET before shutdown: %v", err)
	}
	response.Body.Close()

	cancelContext()

	if err := waitForServeResult(t, serveResult); err != nil {
		t.Errorf("a graceful shutdown must return nil, got %v", err)
	}
	if connection, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second); err == nil {
		connection.Close()
		t.Error("the server still accepts connections after shutting down")
	}
}

func TestServeWithGracefulShutdownFinishesInFlightRequests(t *testing.T) {
	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(requestStarted)
		<-releaseRequest
		w.WriteHeader(http.StatusOK)
	})}
	listener := listenOnRandomLocalPort(t)
	cancelContext, serveResult := serveInBackground(t, server, listener)

	type clientOutcome struct {
		statusCode int
		err        error
	}
	clientOutcomes := make(chan clientOutcome, 1)
	go func() {
		response, err := testClient.Get("http://" + listener.Addr().String())
		if err != nil {
			clientOutcomes <- clientOutcome{err: err}
			return
		}
		response.Body.Close()
		clientOutcomes <- clientOutcome{statusCode: response.StatusCode}
	}()

	<-requestStarted
	cancelContext()

	// The shutdown must wait for the request that is still being handled.
	select {
	case err := <-serveResult:
		t.Fatalf("returned while a request was still in flight (error: %v)", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(releaseRequest)

	select {
	case outcome := <-clientOutcomes:
		if outcome.err != nil {
			t.Fatalf("the in-flight request failed: %v", outcome.err)
		}
		if outcome.statusCode != http.StatusOK {
			t.Errorf("status: got %d, want %d", outcome.statusCode, http.StatusOK)
		}
	case <-time.After(testWaitTimeout):
		t.Fatal("the in-flight request did not complete")
	}
	if err := waitForServeResult(t, serveResult); err != nil {
		t.Errorf("a graceful shutdown must return nil, got %v", err)
	}
}
