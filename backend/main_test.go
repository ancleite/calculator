package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	runMainEnvironmentVariable = "CALCULATOR_TEST_RUN_MAIN"
	testWaitTimeout            = 5 * time.Second
)

// TestMain lets the tests run main() in a separate process: when
// runMainEnvironmentVariable is set, the test binary runs main() instead of
// the tests.
func TestMain(m *testing.M) {
	if os.Getenv(runMainEnvironmentVariable) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// occupyPort listens on a free port of host until the test ends and returns
// the port. An empty host means all interfaces.
func occupyPort(t *testing.T, host string) string {
	t.Helper()

	listener, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		t.Fatalf("occupying a port: %v", err)
	}
	t.Cleanup(func() { listener.Close() })
	return portOf(t, listener)
}

// unusedPort returns a local port that nothing is listening on.
func unusedPort(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("looking for an unused port: %v", err)
	}
	defer listener.Close()
	return portOf(t, listener)
}

func portOf(t *testing.T, listener net.Listener) string {
	t.Helper()

	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatalf("reading the port of %q: %v", listener.Addr(), err)
	}
	return port
}

func waitUntilAcceptingConnections(t *testing.T, address string) {
	t.Helper()

	deadline := time.Now().Add(testWaitTimeout)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", address, 100*time.Millisecond)
		if err == nil {
			connection.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("nothing accepted connections on %s within %v", address, testWaitTimeout)
}

// startMainInSubprocess runs main() in a new process that listens on the port
// given through the PORT environment variable.
func startMainInSubprocess(t *testing.T, port string) (process *exec.Cmd, stderr *bytes.Buffer) {
	t.Helper()

	process = exec.Command(os.Args[0])
	process.Env = append(os.Environ(), runMainEnvironmentVariable+"=1", "PORT="+port)
	stderr = &bytes.Buffer{}
	process.Stderr = stderr
	if err := process.Start(); err != nil {
		t.Fatalf("starting main() in a subprocess: %v", err)
	}
	t.Cleanup(func() { process.Process.Kill() }) // no-op if it already exited
	return process, stderr
}

func waitForProcessExit(t *testing.T, process *exec.Cmd) error {
	t.Helper()

	exited := make(chan error, 1)
	go func() { exited <- process.Wait() }()

	select {
	case err := <-exited:
		return err
	case <-time.After(testWaitTimeout):
		t.Fatalf("the process did not exit within %v", testWaitTimeout)
		return nil
	}
}

func TestRunCalculatorServerReturnsErrorNamingTheAddressWhenItCannotListen(t *testing.T) {
	address := "127.0.0.1:" + occupyPort(t, "127.0.0.1")
	ctx, cancelContext := context.WithTimeout(context.Background(), testWaitTimeout)
	defer cancelContext()

	err := runCalculatorServer(ctx, address)

	if err == nil {
		t.Fatal("expected an error because the address is already in use")
	}
	if !strings.Contains(err.Error(), address) {
		t.Errorf("the error should name the address %s, got: %v", address, err)
	}
}

func TestRunCalculatorServerServesCalculateEndpointUntilContextIsCanceled(t *testing.T) {
	address := "127.0.0.1:" + unusedPort(t)
	ctx, cancelContext := context.WithCancel(context.Background())
	t.Cleanup(cancelContext)
	runResult := make(chan error, 1)
	go func() { runResult <- runCalculatorServer(ctx, address) }()
	waitUntilAcceptingConnections(t, address)

	response, err := http.Post("http://"+address+"/api/calculate", "application/json",
		strings.NewReader(`{"operation":"add","a":10,"b":5}`))
	if err != nil {
		t.Fatalf("POST /api/calculate: %v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("reading the response body: %v", err)
	}
	if response.StatusCode != http.StatusOK || strings.TrimSpace(string(body)) != `{"result":15}` {
		t.Errorf("got status %d and body %s, want 200 and {\"result\":15}", response.StatusCode, body)
	}

	cancelContext()

	select {
	case err := <-runResult:
		if err != nil {
			t.Errorf("a graceful shutdown must return nil, got %v", err)
		}
	case <-time.After(testWaitTimeout):
		t.Fatal("runCalculatorServer did not return after the context was canceled")
	}
}

func TestMainExitsWithErrorWhenItCannotListen(t *testing.T) {
	port := occupyPort(t, "") // all interfaces, like the address main() listens on
	process, stderr := startMainInSubprocess(t, port)

	err := waitForProcessExit(t, process)

	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || exitError.ExitCode() != 1 {
		t.Errorf("got %v, want exit code 1", err)
	}
	if !strings.Contains(stderr.String(), ":"+port) {
		t.Errorf("stderr should name the address :%s, got %q", port, stderr.String())
	}
}

func TestMainShutsDownGracefullyOnShutdownSignals(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot send SIGINT or SIGTERM to another process")
	}

	for _, shutdownSignal := range []os.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(shutdownSignal.String(), func(t *testing.T) {
			port := unusedPort(t)
			process, _ := startMainInSubprocess(t, port)
			waitUntilAcceptingConnections(t, "127.0.0.1:"+port)

			if err := process.Process.Signal(shutdownSignal); err != nil {
				t.Fatalf("sending %v: %v", shutdownSignal, err)
			}

			if err := waitForProcessExit(t, process); err != nil {
				t.Errorf("after %v the process must exit with code 0, got %v", shutdownSignal, err)
			}
		})
	}
}
