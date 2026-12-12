// Package logger provides a simple logging utility that wraps around the slog package, allowing for configurable logging levels, output formats (JSON or text), and output destinations.
package logger

import (
	"io"
	"log/slog"
	"os"
)

// Config defines the configuration options for the logger, including the logging level, output format (JSON or text), and output destination.
type Config struct {
	Level  slog.Level
	JSON   bool
	Output io.Writer
}

// DefaultConfig returns a default logger configuration with debug level, text output, and standard output as the destination.
func DefaultConfig() Config {
	return Config{
		Level:  slog.LevelDebug,
		JSON:   false,
		Output: os.Stdout,
	}
}

// ProductionConfig returns a production-ready logger configuration with info level, JSON output, and standard output as the destination.
func ProductionConfig() Config {
	return Config{
		Level:  slog.LevelInfo,
		JSON:   true,
		Output: os.Stdout,
	}
}

// New creates a new instance of slog.Logger based on the provided configuration, allowing for flexible logging behavior in the application.
func New(config Config) *slog.Logger {
	out := config.Output

	if out == nil {
		out = os.Stdout
	}

	opts := &slog.HandlerOptions{
		Level:     config.Level,
		AddSource: config.Level == slog.LevelDebug,
	}

	var handler slog.Handler

	if config.JSON {
		handler = slog.NewJSONHandler(out, opts)
	} else {
		handler = slog.NewTextHandler(out, opts)
	}

	return slog.New(handler)
}
