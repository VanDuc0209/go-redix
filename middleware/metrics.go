package middleware

import (
	"time"

	redix "github.com/VanDuc0209/go-redix"
)

// MetricsCollector is the interface for collecting Redis command metrics.
// Implement this interface to integrate with your metrics backend
// (e.g., Prometheus, Datadog, StatsD, OpenTelemetry).
type MetricsCollector interface {
	// IncrCounter increments a counter metric.
	// name: metric name (e.g., "redis.commands.total")
	// labels: key-value pairs (e.g., "cmd", "GET", "type", "read")
	IncrCounter(name string, labels map[string]string)

	// ObserveDuration records a duration observation for a histogram metric.
	// name: metric name (e.g., "redis.commands.duration")
	// duration: command execution time
	// labels: key-value pairs
	ObserveDuration(name string, duration time.Duration, labels map[string]string)
}

// MetricsConfig configures the metrics middleware behavior.
type MetricsConfig struct {
	// Collector is the metrics backend implementation.
	Collector MetricsCollector

	// Prefix is the metric name prefix.
	// Default: "redis".
	Prefix string
}

// Metrics creates a middleware that collects command execution metrics.
// It tracks command count, duration histogram, and error rate,
// labeled by command name and read/write type.
func Metrics(cfg *MetricsConfig) redix.Middleware {
	if cfg == nil || cfg.Collector == nil {
		// No-op middleware if no collector is configured.
		return func(next redix.Handler) redix.Handler {
			return next
		}
	}

	prefix := cfg.Prefix
	if prefix == "" {
		prefix = "redis"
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

			labels := map[string]string{
				"cmd":  info.Cmd,
				"type": cmdType,
			}

			// Track total commands.
			cfg.Collector.IncrCounter(prefix+".commands.total", labels)

			// Track duration.
			cfg.Collector.ObserveDuration(prefix+".commands.duration", duration, labels)

			// Track errors.
			if result.Err != nil {
				errorLabels := map[string]string{
					"cmd":  info.Cmd,
					"type": cmdType,
				}
				cfg.Collector.IncrCounter(prefix+".commands.errors", errorLabels)
			}

			return result
		}
	}
}
