package ratelimiter

import (
	"context"
	"sync"
	"time"
)

// Limiter is a token bucket rate limiter.
type Limiter struct {
	mu       sync.Mutex
	rate     float64
	capacity float64
	tokens   float64
	lastTime time.Time
}

// New creates a Limiter with the given rate (tokens/sec) and capacity.
func New(rate float64, capacity float64) *Limiter {
	return &Limiter{
		rate:     rate,
		capacity: capacity,
		tokens:   capacity,
		lastTime: time.Now(),
	}
}

// refill adds tokens based on elapsed time. Must be called with mu held.
func (l *Limiter) refill() {
	now := time.Now()
	elapsed := now.Sub(l.lastTime).Seconds()
	l.tokens += elapsed * l.rate
	if l.tokens > l.capacity {
		l.tokens = l.capacity
	}
	l.lastTime = now
}

// Allow reports whether n tokens are available now. If yes, consumes them.
func (l *Limiter) Allow(n float64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refill()
	if l.tokens >= n {
		l.tokens -= n
		return true
	}
	return false
}

// AllowOne is a convenience method for Allow(1).
func (l *Limiter) AllowOne() bool {
	return l.Allow(1)
}

// Reserve reserves n tokens and returns how long the caller must wait (0 = immediate).
func (l *Limiter) Reserve(n float64) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refill()
	if l.tokens >= n {
		l.tokens -= n
		return 0
	}
	deficit := n - l.tokens
	wait := time.Duration(deficit / l.rate * float64(time.Second))
	l.tokens -= n // tokens may go negative
	return wait
}

// Wait blocks until n tokens are available or ctx is cancelled.
func (l *Limiter) Wait(ctx context.Context, n float64) error {
	wait := l.Reserve(n)
	if wait == 0 {
		return nil
	}
	select {
	case <-time.After(wait):
		return nil
	case <-ctx.Done():
		// Return the reserved tokens since we're not proceeding.
		l.mu.Lock()
		l.tokens += n
		l.mu.Unlock()
		return ctx.Err()
	}
}

// WaitOne is a convenience method for Wait(ctx, 1).
func (l *Limiter) WaitOne(ctx context.Context) error {
	return l.Wait(ctx, 1)
}

// Tokens returns the current number of available tokens.
func (l *Limiter) Tokens() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refill()
	return l.tokens
}

// Rate returns the current rate in tokens/sec.
func (l *Limiter) Rate() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.rate
}

// Capacity returns the bucket capacity.
func (l *Limiter) Capacity() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.capacity
}

// SetRate updates the token generation rate.
func (l *Limiter) SetRate(rate float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refill()
	l.rate = rate
}

// Burst adds n tokens immediately, capped at capacity.
func (l *Limiter) Burst(n float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refill()
	l.tokens += n
	if l.tokens > l.capacity {
		l.tokens = l.capacity
	}
}
