package middleware

import (
	"log/slog"
	"time"

	redix "github.com/VanDuc0209/go-redix"
)

// Logger is the interface for logging middleware.
// It is compatible with slog.Logger and can be implemented
// by any structured logger (zap, logrus, zerolog, etc.).
type Logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
	Debug(msg string, args ...any)
}

// LoggingConfig configures the logging middleware behavior.
type LoggingConfig struct {
	// Logger is the logger implementation.
	// Default: slog.Default().
	Logger Logger

	// SlowThreshold marks commands slower than this as warnings.
	// Default: 100ms.
	SlowThreshold time.Duration

	// LogArgs includes command arguments in log output.
	// Disable for security-sensitive environments.
	// Default: false.
	LogArgs bool
}

// DefaultLoggingConfig returns a LoggingConfig with sensible defaults.
func DefaultLoggingConfig() *LoggingConfig {
	return &LoggingConfig{
		Logger:        slog.Default(),
		SlowThreshold: 100 * time.Millisecond,
		LogArgs:       false,
	}
}

// Logging creates a middleware that logs Redis command executions.
// It records the command name, duration, read/write type, and any errors.
func Logging(cfg *LoggingConfig) redix.Middleware {
	if cfg == nil {
		cfg = DefaultLoggingConfig()
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	return func(next redix.Handler) redix.Handler {
		return func(info *redix.CommandInfo) *redix.Result {
			start := time.Now()
			result := next(info)
			duration := time.Since(start)

			cmdType := "write"
			if info.IsRead {
				cmdType = "read"
			}

			attrs := []any{
				"cmd", info.Cmd,
				"type", cmdType,
				"duration", duration.String(),
			}

			if cfg.LogArgs && len(info.Args) > 1 {
				attrs = append(attrs, "args", info.Args[1:])
			}

			if result.Err != nil {
				attrs = append(attrs, "error", result.Err.Error())
				cfg.Logger.Error("redis command failed", attrs...)
			} else if duration > cfg.SlowThreshold {
				cfg.Logger.Info("redis slow command", attrs...)
			} else {
				cfg.Logger.Debug("redis command", attrs...)
			}

			return result
		}
	}
}
