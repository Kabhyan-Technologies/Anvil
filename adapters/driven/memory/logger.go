// Package memory provides thread-safe in-memory adapters for built-in ports,
// enabling fast unit tests and zero-dependency local prototyping.
package memory

import (
	"log/slog"
	"os"
	"sync"

	"github.com/Kabhyan-Technologies/Anvil/ports"
)

// SlogLogger wraps Go's standard log/slog as a ports.Logger adapter.
type SlogLogger struct {
	l *slog.Logger
}

// NewSlogLogger creates a structured stdout logger ("text" or "json").
func NewSlogLogger(format, level string) ports.Logger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: lvl}
	var handler slog.Handler
	if format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	return &SlogLogger{l: slog.New(handler)}
}

func (s *SlogLogger) Debug(msg string, args ...any) { s.l.Debug(msg, args...) }
func (s *SlogLogger) Info(msg string, args ...any)  { s.l.Info(msg, args...) }
func (s *SlogLogger) Warn(msg string, args ...any)  { s.l.Warn(msg, args...) }
func (s *SlogLogger) Error(msg string, args ...any) { s.l.Error(msg, args...) }
func (s *SlogLogger) With(args ...any) ports.Logger { return &SlogLogger{l: s.l.With(args...)} }

// LogEntry captures a single log record in tests.
type LogEntry struct {
	Level   string
	Message string
	Args    []any
}

// RecordingLogger captures all log calls in memory for assertions.
type RecordingLogger struct {
	mu      sync.Mutex
	entries []LogEntry
	base    []any
}

// NewRecordingLogger creates an empty in-memory logger.
func NewRecordingLogger() *RecordingLogger {
	return &RecordingLogger{}
}

func (r *RecordingLogger) record(level, msg string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	combined := append(append([]any(nil), r.base...), args...)
	r.entries = append(r.entries, LogEntry{Level: level, Message: msg, Args: combined})
}

func (r *RecordingLogger) Debug(msg string, args ...any) { r.record("debug", msg, args...) }
func (r *RecordingLogger) Info(msg string, args ...any)  { r.record("info", msg, args...) }
func (r *RecordingLogger) Warn(msg string, args ...any)  { r.record("warn", msg, args...) }
func (r *RecordingLogger) Error(msg string, args ...any) { r.record("error", msg, args...) }

func (r *RecordingLogger) With(args ...any) ports.Logger {
	return &RecordingLogger{
		base: append(append([]any(nil), r.base...), args...),
	}
}

// Entries returns a copy of all recorded log entries.
func (r *RecordingLogger) Entries() []LogEntry {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]LogEntry(nil), r.entries...)
}
