package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"k8s.io/client-go/rest"

	"github.com/testinfected/kogg/internal/testenv"
)

// noCluster is a configuration for an API server that isn't there, for the
// tests that don't start the manager: its cache asks the API server about
// the pods it filters, so it can't start without one.
func noCluster() (*rest.Config, error) {
	return &rest.Config{Host: "https://127.0.0.1:1"}, nil
}

func TestRunPrintsVersion(t *testing.T) {
	var stdout bytes.Buffer
	if err := run(t.Context(), []string{"--version"}, &stdout, &bytes.Buffer{}, noCluster); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if got, want := stdout.String(), currentVersion().String()+"\n"; got != want {
		t.Errorf("run() printed %q, want %q", got, want)
	}
}

func TestRunServesHealthAndReadinessUntilStopped(t *testing.T) {
	addr, stop := startManager(t)

	for _, path := range []string{"/healthz", "/readyz"} {
		if status := waitForStatus(t, "http://"+addr+path); status != http.StatusOK {
			t.Errorf("GET %s: status %d, want %d", path, status, http.StatusOK)
		}
	}

	logs := stop()
	messages := logMessages(t, logs)
	if messages["Started Kogg"] == nil || messages["Stopped Kogg"] == nil {
		t.Errorf("logs %q, want a start and a stop line", logs)
	}
	if got := messages["Started Kogg"]["version"]; got != currentVersion().Version {
		t.Errorf("start line version = %v, want %q", got, currentVersion().Version)
	}
}

func TestRunRejectsInvalidSettings(t *testing.T) {
	for _, args := range [][]string{{"--unknown"}, {"--log-level=chatty"}, {"--log-format=xml"}} {
		var stderr bytes.Buffer
		if err := run(t.Context(), args, &bytes.Buffer{}, &stderr, noCluster); !errors.Is(err, errUsage) {
			t.Errorf("run(%q) error = %v, want %v", args, err, errUsage)
		}
		if !strings.Contains(stderr.String(), "Usage of kogg") {
			t.Errorf("run(%q) printed %q, want the usage", args, stderr.String())
		}
	}
}

// startManager runs the manager in the background on an envtest API server,
// with JSON logs, no metrics, and its probes on a free address, which it
// returns. The stop function stops the manager, fails the test if it doesn't
// stop cleanly, and returns its logs. The API server stops with the test.
func startManager(t *testing.T) (addr string, stop func() string) {
	t.Helper()
	cluster := startEnvtest(t)
	addr = freeAddress(t)
	ctx, cancel := context.WithCancel(t.Context())
	var logs bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, []string{
			"--log-format=json",
			"--health-probe-bind-address=" + addr,
			"--metrics-bind-address=0",
		}, &bytes.Buffer{}, &logs, cluster)
	}()

	stop = func() string {
		t.Helper()
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("run() error = %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("run() didn't stop")
		}
		return logs.String()
	}
	return addr, stop
}

// startEnvtest starts an envtest API server until the test ends, and returns
// how to reach it, as the manager asks for its configuration.
func startEnvtest(t *testing.T) func() (*rest.Config, error) {
	t.Helper()
	cfg, stop, err := testenv.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return func() (*rest.Config, error) { return cfg, nil }
}

func freeAddress(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}

// probeClient closes its connections after each request, as kubelet's
// probes do: an idle connection left open would delay the server's shutdown.
var probeClient = &http.Client{
	Transport: &http.Transport{DisableKeepAlives: true},
	Timeout:   time.Second,
}

func waitForStatus(t *testing.T, url string) int {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		resp, err := probeClient.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			return resp.StatusCode
		}
		if time.Now().After(deadline) {
			t.Fatalf("GET %s: %v", url, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// logMessages indexes JSON log lines by message.
func logMessages(t *testing.T, logs string) map[string]map[string]any {
	t.Helper()
	messages := map[string]map[string]any{}
	for line := range strings.SplitSeq(strings.TrimSpace(logs), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line %q is not JSON: %v", line, err)
		}
		messages[fmt.Sprint(entry["msg"])] = entry
	}
	return messages
}
