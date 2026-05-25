package retry

import (
	"context"
	"math/rand"
	"time"
)

// Policy defines a retry strategy.
type Policy struct {
	// MaxAttempts is the maximum number of total attempts (including the first).
	// 0 = unlimited.
	MaxAttempts int

	// InitialDelay is the delay before the second attempt.
	InitialDelay time.Duration

	// MaxDelay caps the delay (0 = no cap).
	MaxDelay time.Duration

	// Multiplier is the backoff factor (e.g., 2.0 for exponential).
	// Must be >= 1.0. Default 2.0.
	Multiplier float64

	// Jitter adds a random fraction of the current delay (0.0–1.0).
	// E.g., 0.2 means ±20% random jitter.
	Jitter float64

	// Retryable is an optional predicate; if non-nil, only retries when it returns true.
	// If nil, all errors are retried.
	Retryable func(err error) bool
}

// Attempt holds information about a single attempt.
type Attempt struct {
	Number int   // 1-based
	Err    error // error from this attempt (nil if succeeded)
}

// IsRetryable is a helper that returns true for all errors (default behavior).
func IsRetryable(err error) bool {
	return true
}

// Fixed returns a Policy that retries maxAttempts times with fixed delay.
func Fixed(maxAttempts int, delay time.Duration) Policy {
	return Policy{
		MaxAttempts:  maxAttempts,
		InitialDelay: delay,
		MaxDelay:     0,
		Multiplier:   1.0,
		Jitter:       0,
	}
}

// Exponential returns a Policy with exponential backoff.
func Exponential(maxAttempts int, initialDelay, maxDelay time.Duration) Policy {
	return Policy{
		MaxAttempts:  maxAttempts,
		InitialDelay: initialDelay,
		MaxDelay:     maxDelay,
		Multiplier:   2.0,
		Jitter:       0,
	}
}

// WithJitter returns a copy of p with jitter set to the given fraction.
func (p Policy) WithJitter(fraction float64) Policy {
	p.Jitter = fraction
	return p
}

// WithRetryable returns a copy of p with the given Retryable predicate.
func (p Policy) WithRetryable(fn func(error) bool) Policy {
	p.Retryable = fn
	return p
}

// Do calls fn, retrying according to p until fn returns nil or the policy is exhausted.
// Returns the last error.
func Do(ctx context.Context, p Policy, fn func(ctx context.Context) error) error {
	// normalize: Multiplier defaults to 2.0 if < 1.0
	mult := p.Multiplier
	if mult < 1.0 {
		mult = 2.0
	}

	delay := p.InitialDelay
	for attempt := 1; ; attempt++ {
		err := fn(ctx)
		if err == nil {
			return nil
		}
		if p.Retryable != nil && !p.Retryable(err) {
			return err
		}
		if p.MaxAttempts > 0 && attempt >= p.MaxAttempts {
			return err
		}

		// compute sleep
		sleep := delay
		if p.Jitter > 0 {
			// add random jitter: sleep ± (jitter * delay)
			jitterAmount := time.Duration(float64(delay) * p.Jitter * (rand.Float64()*2 - 1))
			sleep += jitterAmount
			if sleep < 0 {
				sleep = 0
			}
		}
		if p.MaxDelay > 0 && sleep > p.MaxDelay {
			sleep = p.MaxDelay
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(sleep):
		}

		// grow delay
		delay = time.Duration(float64(delay) * mult)
		if p.MaxDelay > 0 && delay > p.MaxDelay {
			delay = p.MaxDelay
		}
	}
}

// DoWithResult calls fn which returns (T, error), retrying according to p.
// Returns the last (T, error).
func DoWithResult[T any](ctx context.Context, p Policy, fn func(ctx context.Context) (T, error)) (T, error) {
	var result T
	err := Do(ctx, p, func(ctx context.Context) error {
		var e error
		result, e = fn(ctx)
		return e
	})
	return result, err
}
