// Package app parses the command line and runs one of the agent's two processes.
package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/buoi5roi8/sre-agent/internal/config"
	"github.com/buoi5roi8/sre-agent/internal/logging"
)

const usage = `sre-agent is the on-call agent for one Kubernetes cluster.

Usage:
  sre-agent controller [flags]   Receives alerts, decides, acts, and talks to Telegram.
                                 The only process that may hold write permission.
  sre-agent analyst [flags]      Finds root causes with AI. Never holds write permission.

Run "sre-agent <command> --help" for the flags of a command.
`

var commands = map[string]string{
	"controller": "Receives alerts, decides, acts, and talks to Telegram.\nThe only process that may hold write permission. Makes no AI calls.",
	"analyst":    "Finds root causes with AI. Never holds write permission.",
}

const shutdownTimeout = 10 * time.Second

// Run executes the command line and returns the process exit code: 0 for
// success, 1 for a runtime failure, and 2 for wrong usage or configuration.
func Run(ctx context.Context, args []string, env config.LookupEnv, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	name := args[0]
	switch name {
	case "help", "-h", "-help", "--help":
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	}
	about, ok := commands[name]
	if !ok {
		_, _ = fmt.Fprintf(stderr, "unknown command %q\n\n%s", name, usage)
		return 2
	}

	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	configPath := flags.String("config", "", "path to the YAML configuration file")
	printUsage := func(w io.Writer) {
		_, _ = fmt.Fprintf(w, "%s\n\nUsage:\n  sre-agent %s [flags]\n\nFlags:\n", about, name)
		flags.SetOutput(w)
		flags.PrintDefaults()
		_, _ = fmt.Fprintf(w, "\nEnvironment variables, which override the file:\n%s", config.EnvHelp())
	}
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(stdout)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "%v\n\n", err)
		printUsage(stderr)
		return 2
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "unexpected argument %q\n", flags.Arg(0))
		return 2
	}

	cfg, err := config.Load(*configPath, env)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "configuration error:\n%v\n", err)
		return 2
	}
	logger := logging.New(stdout, cfg.LogLevel).With("component", name, "cluster", cfg.ClusterName)

	listener, err := new(net.ListenConfig).Listen(ctx, "tcp", cfg.HTTPAddr)
	if err != nil {
		logger.ErrorContext(ctx, "cannot listen", "addr", cfg.HTTPAddr, "error", err)
		return 1
	}
	if err := serve(ctx, logger, listener); err != nil {
		logger.ErrorContext(ctx, "stopped with an error", "error", err)
		return 1
	}
	return 0
}

// serve answers health checks until ctx is cancelled.
func serve(ctx context.Context, logger *slog.Logger, listener net.Listener) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok\n")
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	logger.InfoContext(ctx, "started", "addr", listener.Addr().String())

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	logger.InfoContext(ctx, "stopping")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
