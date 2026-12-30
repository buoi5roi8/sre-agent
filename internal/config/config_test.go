package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func envMap(m map[string]string) LookupEnv {
	return func(key string) (string, bool) {
		value, ok := m[key]
		return value, ok
	}
}

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name string
		file string
		env  map[string]string
		want Config
	}{
		{
			name: "defaults",
			file: "cluster_name: staging\n",
			want: Config{ClusterName: "staging", HTTPAddr: ":8080", LogLevel: slog.LevelInfo},
		},
		{
			name: "environment wins over the file",
			file: "cluster_name: staging\nhttp_addr: 127.0.0.1:9000\nlog_level: warn\n",
			env:  map[string]string{"SRE_AGENT_CLUSTER_NAME": "prod", "SRE_AGENT_LOG_LEVEL": "debug"},
			want: Config{ClusterName: "prod", HTTPAddr: "127.0.0.1:9000", LogLevel: slog.LevelDebug},
		},
		{
			name: "an empty file is allowed",
			file: "",
			env:  map[string]string{"SRE_AGENT_CLUSTER_NAME": "prod"},
			want: Config{ClusterName: "prod", HTTPAddr: ":8080", LogLevel: slog.LevelInfo},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(write(t, tt.file), envMap(tt.env))
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadWithoutFile(t *testing.T) {
	got, err := Load("", envMap(map[string]string{"SRE_AGENT_CLUSTER_NAME": "prod"}))
	if err != nil || got.ClusterName != "prod" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name string
		file string
		want []string
	}{
		{"every problem is listed", "http_addr: nope\nlog_level: loud\n", []string{"cluster_name is required", `http_addr "nope"`, `log_level "loud"`}},
		{"blank name", "cluster_name: '  '\n", []string{"cluster_name is required"}},
		{"misspelled setting", "cluster_name: a\nlog_levels: info\n", []string{"log_levels"}},
		{"broken YAML", "cluster_name: [\n", []string{"config.yaml"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(write(t, tt.file), envMap(nil))
			if err == nil {
				t.Fatal("want an error")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
		})
	}
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml"), envMap(nil)); err == nil {
		t.Error("a missing file must be an error")
	}
}
