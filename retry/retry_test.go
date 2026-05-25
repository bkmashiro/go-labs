package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errTest = errors.New("test error")

// TestDo_Success — succeeds on first try
func TestDo_Success(t *testing.T) {
	calls := 0
	err := Do(context.Background(), Policy{MaxAttempts: 3, InitialDelay: 1 * time.Millisecond}, func(ctx context.Context) error {
		calls++
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

// TestDo_SucceedsOnRetry — fails first, succeeds second
func TestDo_SucceedsOnRetry(t *testing.T) {
	calls := 0
	err := Do(context.Background(), Policy{MaxAttempts: 3, InitialDelay: 1 * time.Millisecond}, func(ctx context.Context) error {
		calls++
		if calls == 1 {
			return errTest
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 calls, got %d", calls)
	}
}

// TestDo_ExhaustedRetries — returns last error
func TestDo_ExhaustedRetries(t *testing.T) {
	calls := 0
	err := Do(context.Background(), Policy{MaxAttempts: 3, InitialDelay: 1 * time.Millisecond}, func(ctx context.Context) error {
		calls++
		return errTest
	})
	if !errors.Is(err, errTest) {
		t.Fatalf("expected errTest, got %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected 3 calls, got %d", calls)
	}
}

// TestDo_MaxAttempts1 — no retry if MaxAttempts=1
func TestDo_MaxAttempts1(t *testing.T) {
	calls := 0
	err := Do(context.Background(), Policy{MaxAttempts: 1, InitialDelay: 1 * time.Millisecond}, func(ctx context.Context) error {
		calls++
		return errTest
	})
	if !errors.Is(err, errTest) {
		t.Fatalf("expected errTest, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

// TestDo_ContextCancelled — ctx cancel stops retries
func TestDo_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // pre-cancel

	calls := 0
	// With a pre-cancelled context, the first call still runs, then we check ctx on wait
	err := Do(ctx, Policy{MaxAttempts: 5, InitialDelay: 10 * time.Millisecond}, func(ctx context.Context) error {
		calls++
		return errTest
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	// Should have made 1 attempt then hit context cancel on the sleep
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

// TestDo_CancelDuringSleep — cancel during wait returns ctx.Err
func TestDo_CancelDuringSleep(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	err := Do(ctx, Policy{MaxAttempts: 10, InitialDelay: 100 * time.Millisecond}, func(ctx context.Context) error {
		calls++
		if calls == 1 {
			go cancel()
		}
		return errTest
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

// TestDo_RetryableFilters — non-retryable error stops immediately
func TestDo_RetryableFilters(t *testing.T) {
	calls := 0
	p := Policy{
		MaxAttempts:  5,
		InitialDelay: 1 * time.Millisecond,
		Retryable:    func(err error) bool { return false },
	}
	err := Do(context.Background(), p, func(ctx context.Context) error {
		calls++
		return errTest
	})
	if !errors.Is(err, errTest) {
		t.Fatalf("expected errTest, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 call (no retry), got %d", calls)
	}
}

// TestDo_RetryableAllows — retryable predicate allows retry
func TestDo_RetryableAllows(t *testing.T) {
	calls := 0
	p := Policy{
		MaxAttempts:  3,
		InitialDelay: 1 * time.Millisecond,
		Retryable:    func(err error) bool { return errors.Is(err, errTest) },
	}
	err := Do(context.Background(), p, func(ctx context.Context) error {
		calls++
		return errTest
	})
	if !errors.Is(err, errTest) {
		t.Fatalf("expected errTest, got %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected 3 calls, got %d", calls)
	}
}

// TestFixed_ReturnsPolicy — Fixed creates correct policy
func TestFixed_ReturnsPolicy(t *testing.T) {
	p := Fixed(5, 10*time.Millisecond)
	if p.MaxAttempts != 5 {
		t.Errorf("expected MaxAttempts=5, got %d", p.MaxAttempts)
	}
	if p.InitialDelay != 10*time.Millisecond {
		t.Errorf("expected InitialDelay=10ms, got %v", p.InitialDelay)
	}
	if p.Multiplier != 1.0 {
		t.Errorf("expected Multiplier=1.0, got %f", p.Multiplier)
	}
}

// TestExponential_ReturnsPolicy — Exponential sets multiplier
func TestExponential_ReturnsPolicy(t *testing.T) {
	p := Exponential(4, 5*time.Millisecond, 100*time.Millisecond)
	if p.MaxAttempts != 4 {
		t.Errorf("expected MaxAttempts=4, got %d", p.MaxAttempts)
	}
	if p.InitialDelay != 5*time.Millisecond {
		t.Errorf("expected InitialDelay=5ms, got %v", p.InitialDelay)
	}
	if p.MaxDelay != 100*time.Millisecond {
		t.Errorf("expected MaxDelay=100ms, got %v", p.MaxDelay)
	}
	if p.Multiplier != 2.0 {
		t.Errorf("expected Multiplier=2.0, got %f", p.Multiplier)
	}
}

// TestWithJitter — WithJitter copies policy with jitter
func TestWithJitter(t *testing.T) {
	base := Exponential(3, 10*time.Millisecond, 100*time.Millisecond)
	p := base.WithJitter(0.3)
	if p.Jitter != 0.3 {
		t.Errorf("expected Jitter=0.3, got %f", p.Jitter)
	}
	// original unchanged
	if base.Jitter != 0 {
		t.Errorf("expected base Jitter=0, got %f", base.Jitter)
	}
}

// TestWithRetryable — WithRetryable copies policy
func TestWithRetryable(t *testing.T) {
	base := Fixed(3, 1*time.Millisecond)
	fn := func(err error) bool { return false }
	p := base.WithRetryable(fn)
	if p.Retryable == nil {
		t.Error("expected Retryable to be set")
	}
	if base.Retryable != nil {
		t.Error("expected base Retryable to remain nil")
	}
}

// TestDo_MaxDelay_Caps — delay is capped at MaxDelay
func TestDo_MaxDelay_Caps(t *testing.T) {
	calls := 0
	p := Policy{
		MaxAttempts:  4,
		InitialDelay: 1 * time.Millisecond,
		MaxDelay:     2 * time.Millisecond,
		Multiplier:   10.0, // without cap would grow rapidly
	}
	start := time.Now()
	err := Do(context.Background(), p, func(ctx context.Context) error {
		calls++
		return errTest
	})
	elapsed := time.Since(start)

	if !errors.Is(err, errTest) {
		t.Fatalf("expected errTest, got %v", err)
	}
	if calls != 4 {
		t.Fatalf("expected 4 calls, got %d", calls)
	}
	// 3 sleeps, each capped at 2ms → total delay ~6ms; well under 100ms
	if elapsed > 100*time.Millisecond {
		t.Errorf("elapsed %v too long, MaxDelay not working", elapsed)
	}
}

// TestDoWithResult_Success — returns value on success
func TestDoWithResult_Success(t *testing.T) {
	p := Policy{MaxAttempts: 3, InitialDelay: 1 * time.Millisecond}
	val, err := DoWithResult(context.Background(), p, func(ctx context.Context) (int, error) {
		return 42, nil
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if val != 42 {
		t.Fatalf("expected 42, got %d", val)
	}
}

// TestDoWithResult_SucceedsOnRetry — returns value after retry
func TestDoWithResult_SucceedsOnRetry(t *testing.T) {
	calls := 0
	p := Policy{MaxAttempts: 3, InitialDelay: 1 * time.Millisecond}
	val, err := DoWithResult(context.Background(), p, func(ctx context.Context) (string, error) {
		calls++
		if calls == 1 {
			return "", errTest
		}
		return "hello", nil
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if val != "hello" {
		t.Fatalf("expected 'hello', got %q", val)
	}
}

// TestDoWithResult_Exhausted — returns zero + last error
func TestDoWithResult_Exhausted(t *testing.T) {
	p := Policy{MaxAttempts: 2, InitialDelay: 1 * time.Millisecond}
	_, err := DoWithResult(context.Background(), p, func(ctx context.Context) (int, error) {
		return 0, errTest
	})
	if !errors.Is(err, errTest) {
		t.Fatalf("expected errTest, got %v", err)
	}
}

// TestIsRetryable_AlwaysTrue — IsRetryable returns true
func TestIsRetryable_AlwaysTrue(t *testing.T) {
	if !IsRetryable(errTest) {
		t.Error("expected IsRetryable to return true")
	}
	if !IsRetryable(errors.New("anything")) {
		t.Error("expected IsRetryable to return true for any error")
	}
}

// TestDo_ZeroMaxAttempts_Retries — retries multiple times in unlimited mode
func TestDo_ZeroMaxAttempts_Retries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	_ = Do(ctx, Policy{MaxAttempts: 0, InitialDelay: 1 * time.Millisecond}, func(ctx context.Context) error {
		calls++
		if calls >= 5 {
			cancel()
		}
		return errTest
	})
	if calls < 5 {
		t.Fatalf("expected at least 5 calls in unlimited mode, got %d", calls)
	}
}

// TestDo_MultiplierDefaulted — multiplier < 1 treated as 2.0
func TestDo_MultiplierDefaulted(t *testing.T) {
	calls := 0
	p := Policy{
		MaxAttempts:  3,
		InitialDelay: 1 * time.Millisecond,
		Multiplier:   0.5, // invalid, should default to 2.0
	}
	_ = Do(context.Background(), p, func(ctx context.Context) error {
		calls++
		return errTest
	})
	if calls != 3 {
		t.Fatalf("expected 3 calls, got %d", calls)
	}
}

// TestDo_NoDelayForFirstAttempt — first attempt fires immediately
func TestDo_NoDelayForFirstAttempt(t *testing.T) {
	start := time.Now()
	called := false
	_ = Do(context.Background(), Policy{MaxAttempts: 1, InitialDelay: 10 * time.Second}, func(ctx context.Context) error {
		called = true
		return nil
	})
	elapsed := time.Since(start)

	if !called {
		t.Fatal("fn was never called")
	}
	// First attempt should fire with no delay
	if elapsed > 1*time.Second {
		t.Errorf("first attempt delayed too long: %v", elapsed)
	}
}
