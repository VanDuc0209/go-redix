package middleware

import (
	"math"
	"math/rand"
	"net"
	"strings"
	"time"

	redix "github.com/VanDuc0209/go-redix"
)

// RetryConfig configures the retry middleware behavior.
type RetryConfig struct {
	// MaxRetries is the maximum number of retry attempts.
	// Default: 3.
	MaxRetries int

	// MinBackoff is the minimum backoff duration between retries.
	// Default: 8ms.
	MinBackoff time.Duration

	// MaxBackoff is the maximum backoff duration between retries.
	// Default: 512ms.
	MaxBackoff time.Duration

	// RetryableFunc determines whether an error is retryable.
	// If nil, defaults to isRetryableError.
	RetryableFunc func(err error) bool
}

// DefaultRetryConfig returns a RetryConfig with sensible defaults.
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxRetries: 3,
		MinBackoff: 8 * time.Millisecond,
		MaxBackoff: 512 * time.Millisecond,
	}
}

// Retry creates a middleware that retries failed commands with exponential backoff.
// Only transient errors (connection errors, timeouts) are retried by default.
func Retry(cfg *RetryConfig) redix.Middleware {
	if cfg == nil {
		cfg = DefaultRetryConfig()
	}

	isRetryable := cfg.RetryableFunc
	if isRetryable == nil {
		isRetryable = isRetryableError
	}

	return func(next redix.Handler) redix.Handler {
		return func(info *redix.CommandInfo) *redix.Result {
			var result *redix.Result

			for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
				result = next(info)

				if result.Err == nil || !isRetryable(result.Err) {
					return result
				}

				// Check context cancellation before retrying.
				if info.Ctx.Err() != nil {
					return result
				}

				if attempt < cfg.MaxRetries {
					backoff := calculateBackoff(attempt, cfg.MinBackoff, cfg.MaxBackoff)
					select {
					case <-time.After(backoff):
					case <-info.Ctx.Done():
						return result
					}
				}
			}

			return result
		}
	}
}

// isRetryableError determines if an error is transient and worth retrying.
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Network errors are retryable.
	var netErr net.Error
	if ok := isNetError(err, &netErr); ok {
		return true
	}

	errMsg := err.Error()

	// Connection refused / reset errors.
	if strings.Contains(errMsg, "connection refused") ||
		strings.Contains(errMsg, "connection reset") ||
		strings.Contains(errMsg, "broken pipe") ||
		strings.Contains(errMsg, "EOF") {
		return true
	}

	// Redis LOADING / CLUSTERDOWN errors.
	if strings.Contains(errMsg, "LOADING") ||
		strings.Contains(errMsg, "CLUSTERDOWN") ||
		strings.Contains(errMsg, "TRYAGAIN") ||
		strings.Contains(errMsg, "MOVED") ||
		strings.Contains(errMsg, "ASK") {
		return true
	}

	return false
}

// isNetError checks if err is a net.Error using type assertion.
func isNetError(err error, target *net.Error) bool {
	if ne, ok := err.(net.Error); ok {
		*target = ne
		return true
	}
	return false
}

// calculateBackoff returns the backoff duration for the given attempt
// using exponential backoff with jitter.
func calculateBackoff(attempt int, minBackoff, maxBackoff time.Duration) time.Duration {
	if minBackoff == 0 {
		minBackoff = 8 * time.Millisecond
	}
	if maxBackoff == 0 {
		maxBackoff = 512 * time.Millisecond
	}

	base := float64(minBackoff) * math.Pow(2, float64(attempt))
	backoff := time.Duration(base)

	if backoff > maxBackoff {
		backoff = maxBackoff
	}

	// Add jitter: 75% to 125% of calculated backoff.
	jitter := 0.75 + rand.Float64()*0.5
	backoff = time.Duration(float64(backoff) * jitter)

	return backoff
}
