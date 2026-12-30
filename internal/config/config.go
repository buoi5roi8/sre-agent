// Package config loads the agent's configuration from a YAML file and
// environment variables. Environment variables win.
package config

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Config is shared by the controller and the analyst. Secrets never belong in
// the file: each one is read from its own environment variable where it is used.
type Config struct {
	// ClusterName identifies the cluster in logs, messages and reports.
	ClusterName string
	// HTTPAddr is the address of the HTTP server.
	HTTPAddr string
	LogLevel slog.Level
}

// LookupEnv has the signature of os.LookupEnv.
type LookupEnv func(string) (string, bool)

type file struct {
	ClusterName string `yaml:"cluster_name"`
	HTTPAddr    string `yaml:"http_addr"`
	LogLevel    string `yaml:"log_level"`
}

type setting struct {
	key, env, help string
	field          func(*file) *string
}

var settings = []setting{
	{"cluster_name", "SRE_AGENT_CLUSTER_NAME", "name of the cluster, required", func(f *file) *string { return &f.ClusterName }},
	{"http_addr", "SRE_AGENT_HTTP_ADDR", `address of the HTTP server, default ":8080"`, func(f *file) *string { return &f.HTTPAddr }},
	{"log_level", "SRE_AGENT_LOG_LEVEL", `debug, info, warn or error, default "info"`, func(f *file) *string { return &f.LogLevel }},
}

// EnvHelp describes every supported environment variable, one per line.
func EnvHelp() string {
	var b strings.Builder
	for _, s := range settings {
		fmt.Fprintf(&b, "  %-24s %s\n", s.env, s.help)
	}
	return b.String()
}

// Load reads the file at path, if path is not empty, applies the environment
// and validates the result. The error lists every problem, not only the first.
func Load(path string, env LookupEnv) (Config, error) {
	raw := file{HTTPAddr: ":8080", LogLevel: "info"}
	if path != "" {
		if err := readFile(path, &raw); err != nil {
			return Config{}, err
		}
	}
	for _, s := range settings {
		if value, ok := env(s.env); ok {
			*s.field(&raw) = value
		}
	}

	cfg := Config{ClusterName: strings.TrimSpace(raw.ClusterName), HTTPAddr: raw.HTTPAddr}
	var problems []error
	if cfg.ClusterName == "" {
		problems = append(problems, errors.New("cluster_name is required: set it in the file or in SRE_AGENT_CLUSTER_NAME"))
	}
	if _, _, err := net.SplitHostPort(cfg.HTTPAddr); err != nil {
		problems = append(problems, fmt.Errorf("http_addr %q must look like \":8080\" or \"127.0.0.1:8080\"", cfg.HTTPAddr))
	}
	switch strings.ToLower(raw.LogLevel) {
	case "debug":
		cfg.LogLevel = slog.LevelDebug
	case "info":
		cfg.LogLevel = slog.LevelInfo
	case "warn":
		cfg.LogLevel = slog.LevelWarn
	case "error":
		cfg.LogLevel = slog.LevelError
	default:
		problems = append(problems, fmt.Errorf("log_level %q must be debug, info, warn or error", raw.LogLevel))
	}
	if len(problems) > 0 {
		return Config{}, errors.Join(problems...)
	}
	return cfg, nil
}

func readFile(path string, into *file) error {
	f, err := os.Open(path) // #nosec G304 -- the operator chooses the path on the command line
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	decoder := yaml.NewDecoder(f)
	decoder.KnownFields(true) // a misspelled setting must not be ignored
	if err := decoder.Decode(into); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
