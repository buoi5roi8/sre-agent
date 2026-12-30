package app

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/buoi5roi8/sre-agent/internal/logging"
)

func noEnv(string) (string, bool) { return "", false }

func TestUsage(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		code           int
		stdout, stderr string
	}{
		{"no command", nil, 2, "", "Usage:"},
		{"help", []string{"--help"}, 0, "sre-agent analyst", ""},
		{"controller help", []string{"controller", "--help"}, 0, "The only process that may hold write permission", ""},
		{"analyst help", []string{"analyst", "--help"}, 0, "Never holds write permission", ""},
		{"help lists the environment", []string{"analyst", "-h"}, 0, "SRE_AGENT_CLUSTER_NAME", ""},
		{"unknown command", []string{"deploy"}, 2, "", `unknown command "deploy"`},
		{"unknown flag", []string{"analyst", "--nope"}, 2, "", "-nope"},
		{"extra argument", []string{"analyst", "x"}, 2, "", `unexpected argument "x"`},
		{"missing configuration", []string{"controller"}, 2, "", "cluster_name is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run(t.Context(), tt.args, noEnv, &stdout, &stderr); code != tt.code {
				t.Errorf("exit code %d, want %d", code, tt.code)
			}
			for _, c := range []struct{ stream, got, want string }{
				{"stdout", stdout.String(), tt.stdout}, {"stderr", stderr.String(), tt.stderr},
			} {
				if c.want == "" && c.got != "" {
					t.Errorf("%s must be empty, got %q", c.stream, c.got)
				}
				if !strings.Contains(c.got, c.want) {
					t.Errorf("%s %q does not contain %q", c.stream, c.got, c.want)
				}
			}
		})
	}
}

func TestServeAnswersHealthChecksAndStops(t *testing.T) {
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, logging.New(io.Discard, slog.LevelInfo), listener) }()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+listener.Addr().String()+"/healthz", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status %d", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("serve returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not stop")
	}
}

func TestRunFailsWhenTheAddressIsTaken(t *testing.T) {
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	env := func(key string) (string, bool) {
		switch key {
		case "SRE_AGENT_CLUSTER_NAME":
			return "test", true
		case "SRE_AGENT_HTTP_ADDR":
			return listener.Addr().String(), true
		}
		return "", false
	}
	var stdout, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"controller"}, env, &stdout, &stderr); code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "cannot listen") {
		t.Errorf("log does not explain the failure: %s", stdout.String())
	}
}
