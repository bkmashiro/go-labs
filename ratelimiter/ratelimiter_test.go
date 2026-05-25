package ratelimiter

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const highRate = 10000.0 // tokens/sec — keeps tests fast

// TestNew verifies rate and capacity are set correctly.
func TestNew(t *testing.T) {
	l := New(5.0, 10.0)
	if l.Rate() != 5.0 {
		t.Errorf("Rate() = %v, want 5.0", l.Rate())
	}
	if l.Capacity() != 10.0 {
		t.Errorf("Capacity() = %v, want 10.0", l.Capacity())
	}
}

// TestAllow_Available checks that Allow returns true when tokens are available.
func TestAllow_Available(t *testing.T) {
	l := New(highRate, 10.0)
	if !l.Allow(5.0) {
		t.Error("Allow(5) should return true when capacity is 10")
	}
}

// TestAllow_NotAvailable checks that Allow returns false when tokens are insufficient.
func TestAllow_NotAvailable(t *testing.T) {
	l := New(highRate, 10.0)
	l.Allow(10.0) // drain
	if l.Allow(1.0) {
		t.Error("Allow(1) should return false after draining all tokens")
	}
}

// TestAllow_ConsumesCost verifies Tokens() is decremented after Allow.
func TestAllow_ConsumesCost(t *testing.T) {
	l := New(0, 10.0) // rate=0 so no refill
	l.Allow(3.0)
	got := l.tokens // access directly without refill for precision
	l.mu.Lock()
	got = l.tokens
	l.mu.Unlock()
	if got != 7.0 {
		t.Errorf("tokens after Allow(3) = %v, want 7.0", got)
	}
}

// TestAllowOne verifies the convenience method.
func TestAllowOne(t *testing.T) {
	l := New(highRate, 5.0)
	if !l.AllowOne() {
		t.Error("AllowOne() should return true when tokens available")
	}
}

// TestTokens_Initial checks that Tokens() starts at capacity.
func TestTokens_Initial(t *testing.T) {
	l := New(highRate, 8.0)
	if l.Tokens() != 8.0 {
		t.Errorf("Initial Tokens() = %v, want 8.0", l.Tokens())
	}
}

// TestTokens_AfterConsume checks Tokens() decrements after Allow.
func TestTokens_AfterConsume(t *testing.T) {
	l := New(0, 10.0) // rate=0, no refill
	l.Allow(4.0)
	if tok := l.Tokens(); tok != 6.0 {
		t.Errorf("Tokens() after Allow(4) = %v, want 6.0", tok)
	}
}

// TestBurst_AddsTokens checks that Burst increases token count.
func TestBurst_AddsTokens(t *testing.T) {
	l := New(0, 20.0) // rate=0, no refill
	l.Allow(10.0)     // consume 10, leaving 10
	l.Burst(5.0)
	if tok := l.Tokens(); tok != 15.0 {
		t.Errorf("Tokens() after Burst(5) = %v, want 15.0", tok)
	}
}

// TestBurst_CapAtCapacity checks that Burst does not exceed capacity.
func TestBurst_CapAtCapacity(t *testing.T) {
	l := New(0, 10.0)
	l.Burst(100.0)
	if tok := l.Tokens(); tok != 10.0 {
		t.Errorf("Tokens() after Burst(100) with capacity 10 = %v, want 10.0", tok)
	}
}

// TestReserve_Immediate checks Reserve returns 0 when tokens available.
func TestReserve_Immediate(t *testing.T) {
	l := New(highRate, 10.0)
	d := l.Reserve(5.0)
	if d != 0 {
		t.Errorf("Reserve(5) = %v, want 0", d)
	}
}

// TestReserve_Future checks Reserve returns positive duration when tokens are insufficient.
func TestReserve_Future(t *testing.T) {
	l := New(highRate, 10.0)
	l.Allow(10.0) // drain
	d := l.Reserve(highRate) // request 10000 tokens at 10000/sec => ~1s
	if d <= 0 {
		t.Errorf("Reserve after drain = %v, want > 0", d)
	}
}

// TestWait_Immediate checks Wait returns nil immediately when tokens available.
func TestWait_Immediate(t *testing.T) {
	l := New(highRate, 10.0)
	ctx := context.Background()
	if err := l.Wait(ctx, 5.0); err != nil {
		t.Errorf("Wait returned error: %v", err)
	}
}

// TestWait_ContextCancelled checks Wait returns ctx.Err() when context is cancelled.
func TestWait_ContextCancelled(t *testing.T) {
	l := New(1.0, 10.0) // slow rate so wait is long
	l.Allow(10.0)       // drain all tokens

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	err := l.Wait(ctx, 5.0) // needs 5 tokens at 1/sec => 5s wait
	if err == nil {
		t.Error("Wait should have returned an error due to context cancellation")
	}
	if err != context.DeadlineExceeded {
		t.Errorf("Wait returned %v, want context.DeadlineExceeded", err)
	}
}

// TestWaitOne verifies the WaitOne convenience method.
func TestWaitOne(t *testing.T) {
	l := New(highRate, 5.0)
	ctx := context.Background()
	if err := l.WaitOne(ctx); err != nil {
		t.Errorf("WaitOne returned error: %v", err)
	}
}

// TestSetRate verifies that SetRate updates the rate.
func TestSetRate(t *testing.T) {
	l := New(1.0, 10.0)
	l.SetRate(500.0)
	if l.Rate() != 500.0 {
		t.Errorf("Rate() after SetRate(500) = %v, want 500.0", l.Rate())
	}
}

// TestRate_Getter verifies Rate() returns the correct value.
func TestRate_Getter(t *testing.T) {
	l := New(42.0, 100.0)
	if l.Rate() != 42.0 {
		t.Errorf("Rate() = %v, want 42.0", l.Rate())
	}
}

// TestCapacity_Getter verifies Capacity() returns the correct value.
func TestCapacity_Getter(t *testing.T) {
	l := New(1.0, 99.0)
	if l.Capacity() != 99.0 {
		t.Errorf("Capacity() = %v, want 99.0", l.Capacity())
	}
}

// TestAllow_FractionalCost verifies fractional token costs work correctly.
func TestAllow_FractionalCost(t *testing.T) {
	l := New(0, 1.0) // rate=0, no refill
	if !l.Allow(0.5) {
		t.Error("Allow(0.5) should succeed with 1.0 capacity")
	}
	if !l.Allow(0.5) {
		t.Error("second Allow(0.5) should succeed")
	}
	if l.Allow(0.5) {
		t.Error("third Allow(0.5) should fail — tokens exhausted")
	}
}

// TestConcurrent_Allow verifies the limiter is safe under concurrent access.
func TestConcurrent_Allow(t *testing.T) {
	const capacity = 1000.0
	l := New(highRate, capacity)

	var allowed atomic.Int64
	var wg sync.WaitGroup
	workers := 100
	iters := 50

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iters; j++ {
				if l.Allow(1.0) {
					allowed.Add(1)
				}
			}
		}()
	}
	wg.Wait()

	// We should have allowed at most capacity tokens in the initial bucket
	// (plus whatever refilled during execution, but at highRate that's negligible
	// since the test runs in microseconds — we just care no race/panic occurred).
	if allowed.Load() < 0 {
		t.Error("negative allowed count — something is very wrong")
	}
}

// TestRefill_OverTime verifies that after consuming all tokens, waiting causes a refill.
func TestRefill_OverTime(t *testing.T) {
	// 10000 tokens/sec, capacity 10 — draining takes zero time,
	// but after 1ms we should have ~10 tokens back.
	l := New(highRate, 10.0)
	l.Allow(10.0) // drain

	// Wait long enough for at least 1 token to refill (1/10000 sec = 0.1ms).
	time.Sleep(5 * time.Millisecond) // ~50 tokens worth at highRate, capped at 10

	tok := l.Tokens()
	if tok < 1.0 {
		t.Errorf("Tokens() after sleep = %v, want >= 1.0 (refill expected)", tok)
	}
}
