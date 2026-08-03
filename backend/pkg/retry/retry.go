package retry

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/soorimess/JJE/pkg/logger"
)

type Config struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
}

func DefaultConfig() Config {
	return Config{
		MaxAttempts: 3,
		BaseDelay:   500 * time.Millisecond,
		MaxDelay:    10 * time.Second,
	}
}

// Do executes fn up to cfg.MaxAttempts times with exponential backoff.
// Returns the last error if all attempts fail.
func Do(ctx context.Context, cfg Config, operation string, fn func() error) error {
	var lastErr error
	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		lastErr = fn()
		if lastErr == nil {
			return nil
		}
		if attempt == cfg.MaxAttempts {
			break
		}
		delay := time.Duration(float64(cfg.BaseDelay) * math.Pow(2, float64(attempt-1)))
		if delay > cfg.MaxDelay {
			delay = cfg.MaxDelay
		}
		logger.Log.Warnw("retrying operation",
			"operation", operation, "attempt", attempt,
			"max_attempts", cfg.MaxAttempts, "next_delay", delay, "error", lastErr)
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s: context cancelled during retry: %w", operation, ctx.Err())
		case <-time.After(delay):
		}
	}
	return fmt.Errorf("%s: all %d attempts failed: %w", operation, cfg.MaxAttempts, lastErr)
}

// DoWithResult executes fn and returns a result value along with retry logic.
func DoWithResult[T any](ctx context.Context, cfg Config, operation string, fn func() (T, error)) (T, error) {
	var (
		lastErr error
		zero    T
		result  T
	)
	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		result, lastErr = fn()
		if lastErr == nil {
			return result, nil
		}
		if attempt == cfg.MaxAttempts {
			break
		}
		delay := time.Duration(float64(cfg.BaseDelay) * math.Pow(2, float64(attempt-1)))
		if delay > cfg.MaxDelay {
			delay = cfg.MaxDelay
		}
		logger.Log.Warnw("retrying operation",
			"operation", operation, "attempt", attempt,
			"max_attempts", cfg.MaxAttempts, "next_delay", delay, "error", lastErr)
		select {
		case <-ctx.Done():
			return zero, fmt.Errorf("%s: context cancelled during retry: %w", operation, ctx.Err())
		case <-time.After(delay):
		}
	}
	return zero, fmt.Errorf("%s: all %d attempts failed: %w", operation, cfg.MaxAttempts, lastErr)
}
