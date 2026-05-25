package semaphore_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bkmashiro/go-labs/semaphore"
)

// 1. TestNew_Basic — create and check Max/Available
func TestNew_Basic(t *testing.T) {
	s := semaphore.New(10)
	if s.Max() != 10 {
		t.Fatalf("expected Max()=10, got %d", s.Max())
	}
	if s.Available() != 10 {
		t.Fatalf("expected Available()=10, got %d", s.Available())
	}
}

// 2. TestNew_Panic — New(0) panics
func TestNew_Panic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for New(0)")
		}
	}()
	semaphore.New(0)
}

// 3. TestAcquire_Simple — acquire 1, available decreases
func TestAcquire_Simple(t *testing.T) {
	s := semaphore.New(5)
	if err := s.Acquire(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Available() != 4 {
		t.Fatalf("expected Available()=4, got %d", s.Available())
	}
}

// 4. TestRelease_Simple — release restores available
func TestRelease_Simple(t *testing.T) {
	s := semaphore.New(5)
	if err := s.Acquire(context.Background(), 3); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s.Release(3)
	if s.Available() != 5 {
		t.Fatalf("expected Available()=5 after release, got %d", s.Available())
	}
}

// 5. TestTryAcquire_Success — enough capacity → true
func TestTryAcquire_Success(t *testing.T) {
	s := semaphore.New(5)
	if !s.TryAcquire(3) {
		t.Fatal("expected TryAcquire to succeed")
	}
	if s.Available() != 2 {
		t.Fatalf("expected Available()=2, got %d", s.Available())
	}
}

// 6. TestTryAcquire_Fail — no capacity → false
func TestTryAcquire_Fail(t *testing.T) {
	s := semaphore.New(5)
	if !s.TryAcquire(5) {
		t.Fatal("expected first TryAcquire to succeed")
	}
	if s.TryAcquire(1) {
		t.Fatal("expected second TryAcquire to fail")
	}
}

// 7. TestAcquire_Weighted — acquire 3 of 5, then try 3 more (fails)
func TestAcquire_Weighted(t *testing.T) {
	s := semaphore.New(5)
	if err := s.Acquire(context.Background(), 3); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Only 2 left — a TryAcquire of 3 should fail
	if s.TryAcquire(3) {
		t.Fatal("expected TryAcquire(3) to fail with only 2 available")
	}
}

// 8. TestIsIdle — idle after release
func TestIsIdle(t *testing.T) {
	s := semaphore.New(5)
	if !s.IsIdle() {
		t.Fatal("expected IsIdle()=true on fresh semaphore")
	}
	if err := s.Acquire(context.Background(), 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.IsIdle() {
		t.Fatal("expected IsIdle()=false after acquire")
	}
	s.Release(2)
	if !s.IsIdle() {
		t.Fatal("expected IsIdle()=true after release")
	}
}

// 9. TestAcquire_Blocks_Then_Proceeds — goroutine blocks on Acquire until Release frees capacity
func TestAcquire_Blocks_Then_Proceeds(t *testing.T) {
	s := semaphore.New(1)
	// Hold the semaphore
	if err := s.Acquire(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	done := make(chan struct{})
	go func() {
		if err := s.Acquire(context.Background(), 1); err != nil {
			t.Errorf("goroutine Acquire failed: %v", err)
		}
		close(done)
	}()

	// Give the goroutine a moment to block
	time.Sleep(50 * time.Millisecond)
	select {
	case <-done:
		t.Fatal("goroutine should still be blocked")
	default:
	}

	s.Release(1)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("goroutine did not proceed after release")
	}
}

// 10. TestAcquire_ContextCancelled — ctx cancelled returns error
func TestAcquire_ContextCancelled(t *testing.T) {
	s := semaphore.New(1)
	// Fill the semaphore
	if err := s.Acquire(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Acquire(ctx, 1)
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()

	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("expected error after ctx cancel, got nil")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Acquire did not return after ctx cancel")
	}
}

// 11. TestConcurrent_Bounded — 20 goroutines acquire/process/release, verify max concurrency ≤ N
func TestConcurrent_Bounded(t *testing.T) {
	const N = 5
	const goroutines = 20

	s := semaphore.New(N)
	var current atomic.Int64
	var maxSeen atomic.Int64
	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.Acquire(context.Background(), 1); err != nil {
				t.Errorf("Acquire failed: %v", err)
				return
			}
			c := current.Add(1)
			// Update max seen
			for {
				old := maxSeen.Load()
				if c <= old || maxSeen.CompareAndSwap(old, c) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			current.Add(-1)
			s.Release(1)
		}()
	}

	wg.Wait()

	if m := maxSeen.Load(); m > N {
		t.Fatalf("max concurrent goroutines was %d, expected <= %d", m, N)
	}
}

// 12. TestRelease_PanicsOnOverRelease — releasing more than acquired panics
func TestRelease_PanicsOnOverRelease(t *testing.T) {
	s := semaphore.New(5)
	if err := s.Acquire(context.Background(), 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on over-release")
		}
	}()
	s.Release(3)
}

// 13. TestAcquire_PanicsOnNegative — Acquire(ctx, -1) panics
func TestAcquire_PanicsOnNegative(t *testing.T) {
	s := semaphore.New(5)
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for Acquire with n=-1")
		}
	}()
	_ = s.Acquire(context.Background(), -1)
}

// 14. TestAcquire_PanicsOnExceedsMax — Acquire(ctx, max+1) panics
func TestAcquire_PanicsOnExceedsMax(t *testing.T) {
	s := semaphore.New(5)
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for Acquire with n > max")
		}
	}()
	_ = s.Acquire(context.Background(), 6)
}

// 15. TestTryAcquire_PanicsOnNegative — TryAcquire(-1) panics
func TestTryAcquire_PanicsOnNegative(t *testing.T) {
	s := semaphore.New(5)
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for TryAcquire with n=-1")
		}
	}()
	s.TryAcquire(-1)
}

// 16. TestTryAcquire_BinaryBehavior — max=1 acts like mutex
func TestTryAcquire_BinaryBehavior(t *testing.T) {
	s := semaphore.New(1)
	if !s.TryAcquire(1) {
		t.Fatal("expected first TryAcquire(1) to succeed on max=1 semaphore")
	}
	if s.TryAcquire(1) {
		t.Fatal("expected second TryAcquire(1) to fail — acts like mutex")
	}
	s.Release(1)
	if !s.TryAcquire(1) {
		t.Fatal("expected TryAcquire(1) to succeed after release")
	}
}

// 17. TestAcquire_MaxWeight — acquire full capacity at once
func TestAcquire_MaxWeight(t *testing.T) {
	s := semaphore.New(10)
	if err := s.Acquire(context.Background(), 10); err != nil {
		t.Fatalf("unexpected error acquiring full capacity: %v", err)
	}
	if s.Available() != 0 {
		t.Fatalf("expected Available()=0, got %d", s.Available())
	}
	s.Release(10)
	if s.Available() != 10 {
		t.Fatalf("expected Available()=10 after release, got %d", s.Available())
	}
}

// 18. TestAvailable_AfterPartial — partial acquire shows correct Available
func TestAvailable_AfterPartial(t *testing.T) {
	s := semaphore.New(10)
	if err := s.Acquire(context.Background(), 7); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Available() != 3 {
		t.Fatalf("expected Available()=3, got %d", s.Available())
	}
	if err := s.Acquire(context.Background(), 3); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Available() != 0 {
		t.Fatalf("expected Available()=0, got %d", s.Available())
	}
}
