// Package logging writes JSON logs that carry the incident they belong to.
package logging

import (
	"context"
	"io"
	"log/slog"
)

type incidentKey struct{}

// WithIncident returns a context whose log lines carry the incident ID.
// Use the logger's Context methods, such as InfoContext, to include it.
func WithIncident(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, incidentKey{}, id)
}

// New returns a JSON logger that adds "incident_id" from the context.
func New(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(handler{slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})})
}

type handler struct{ slog.Handler }

func (h handler) Handle(ctx context.Context, record slog.Record) error {
	if id, ok := ctx.Value(incidentKey{}).(string); ok {
		record = record.Clone()
		record.AddAttrs(slog.String("incident_id", id))
	}
	return h.Handler.Handle(ctx, record)
}

func (h handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return handler{h.Handler.WithAttrs(attrs)}
}

func (h handler) WithGroup(name string) slog.Handler {
	return handler{h.Handler.WithGroup(name)}
}
