package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	redix "github.com/VanDuc0209/go-redix"
	redixmiddleware "github.com/VanDuc0209/go-redix/middleware"
)

// customMetricsCollector implements redixmiddleware.MetricsCollector
type customMetricsCollector struct{}

func (c *customMetricsCollector) IncrCounter(name string, labels map[string]string) {
	fmt.Printf("[Metrics] Metric: %s | Labels: %v | Incred +1\n", name, labels)
}

func (c *customMetricsCollector) ObserveDuration(name string, duration time.Duration, labels map[string]string) {
	// In reality you would send this to Prometheus, Datadog, etc.
	fmt.Printf("[Metrics] Metric: %s | Labels: %v | Duration: %v\n", name, labels, duration)
}

func main() {
	cfg := redix.DefaultConfig("localhost:6379")

	// Setup Slog logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	// Setup middlewares
	retryMW := redixmiddleware.Retry(redixmiddleware.DefaultRetryConfig())
	
	loggingMW := redixmiddleware.Logging(&redixmiddleware.LoggingConfig{
		Logger:        logger,
		SlowThreshold: 50 * time.Millisecond,
		LogArgs:       true, // Be careful not to log sensitive arguments in production
	})
	
	metricsMW := redixmiddleware.Metrics(&redixmiddleware.MetricsConfig{
		Collector: &customMetricsCollector{},
		Prefix:    "myapp.redis",
	})

	// 2. Initialize the client with middlewares
	// Note: Middlewares are executed in the order they are passed.
	client, err := redix.New(cfg, retryMW, loggingMW, metricsMW)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// Execute command. Middlewares will log, collect metrics, and retry if necessary.
	client.Set(ctx, "test_mw_key", "awesome", 10*time.Minute)
	
	// Read back
	val, _ := client.Get(ctx, "test_mw_key").Result()
	fmt.Printf("Get result: %s\n", val)
	
	// Intentional error (non-existent key)
	_, err = client.HGet(ctx, "test_mw_key", "invalid_field").Result()
	if err != nil {
		fmt.Printf("Expected error handled: %v\n", err)
	}
}
