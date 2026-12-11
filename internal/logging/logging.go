package logging

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// New creates a structured text logger writing to the supplied destination.
func New(level string, output io.Writer) (*slog.Logger, error) {
	var parsed slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "", "info":
		parsed = slog.LevelInfo
	case "debug":
		parsed = slog.LevelDebug
	case "warn", "warning":
		parsed = slog.LevelWarn
	case "error":
		parsed = slog.LevelError
	default:
		return nil, fmt.Errorf("invalid log level %q: use debug, info, warn, or error", level)
	}
	return slog.New(slog.NewTextHandler(output, &slog.HandlerOptions{Level: parsed})), nil
}
