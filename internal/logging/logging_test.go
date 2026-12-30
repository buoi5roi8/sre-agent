package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestIncidentID(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, slog.LevelInfo).With("component", "controller")
	line := func() map[string]any {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
			t.Fatalf("not one JSON line: %q", buf.String())
		}
		buf.Reset()
		return m
	}

	logger.InfoContext(WithIncident(context.Background(), "INC-7"), "acting")
	if got := line(); got["incident_id"] != "INC-7" || got["component"] != "controller" || got["msg"] != "acting" {
		t.Errorf("unexpected line %v", got)
	}

	logger.InfoContext(context.Background(), "idle")
	if got, ok := line()["incident_id"]; ok {
		t.Errorf("incident_id must be absent, got %v", got)
	}

	logger.DebugContext(context.Background(), "hidden")
	if buf.Len() != 0 {
		t.Errorf("debug must be filtered, got %q", buf.String())
	}
}
