package promise_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/bkmashiro/go-labs/promise"
)

var errTest = errors.New("test error")

// --- New ---

func TestNew_Success(t *testing.T) {
	p := promise.New(func() (int, error) {
		return 42, nil
	})
	val, err := p.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 42 {
		t.Fatalf("expected 42, got %d", val)
	}
}

func TestNew_Error(t *testing.T) {
	p := promise.New(func() (int, error) {
		return 0, errTest
	})
	val, err := p.Await()
	if !errors.Is(err, errTest) {
		t.Fatalf("expected errTest, got %v", err)
	}
	if val != 0 {
		t.Fatalf("expected zero value, got %d", val)
	}
}

// --- Resolve / Reject ---

func TestResolve(t *testing.T) {
	p := promise.Resolve("hello")
	val, err := p.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "hello" {
		t.Fatalf("expected hello, got %s", val)
	}
}

func TestReject(t *testing.T) {
	p := promise.Reject[string](errTest)
	_, err := p.Await()
	if !errors.Is(err, errTest) {
		t.Fatalf("expected errTest, got %v", err)
	}
}

// --- Await ---

func TestAwait_Blocks(t *testing.T) {
	started := make(chan struct{})
	p := promise.New(func() (int, error) {
		close(started)
		time.Sleep(50 * time.Millisecond)
		return 7, nil
	})
	<-started
	val, err := p.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 7 {
		t.Fatalf("expected 7, got %d", val)
	}
}

// --- AwaitContext ---

func TestAwaitContext_Cancels(t *testing.T) {
	p := promise.New(func() (int, error) {
		time.Sleep(500 * time.Millisecond)
		return 1, nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := p.AwaitContext(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
}

func TestAwaitContext_BeforeCancel(t *testing.T) {
	p := promise.Resolve(99)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	val, err := p.AwaitContext(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 99 {
		t.Fatalf("expected 99, got %d", val)
	}
}

// --- Then ---

func TestThen_Success(t *testing.T) {
	p := promise.Resolve(10)
	p2 := promise.Then(p, func(v int) (string, error) {
		return fmt.Sprintf("val=%d", v), nil
	})
	val, err := p2.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "val=10" {
		t.Fatalf("expected val=10, got %s", val)
	}
}

func TestThen_PropagatesError(t *testing.T) {
	p := promise.Reject[int](errTest)
	called := false
	p2 := promise.Then(p, func(v int) (string, error) {
		called = true
		return "should not reach", nil
	})
	_, err := p2.Await()
	if !errors.Is(err, errTest) {
		t.Fatalf("expected errTest, got %v", err)
	}
	if called {
		t.Fatal("Then callback should not be called when promise is rejected")
	}
}

func TestThen_ChainError(t *testing.T) {
	chainErr := errors.New("chain error")
	p := promise.Resolve(5)
	p2 := promise.Then(p, func(v int) (int, error) {
		return 0, chainErr
	})
	_, err := p2.Await()
	if !errors.Is(err, chainErr) {
		t.Fatalf("expected chainErr, got %v", err)
	}
}

// --- Catch ---

func TestCatch_OnError(t *testing.T) {
	p := promise.Reject[int](errTest)
	p2 := promise.Catch(p, func(err error) (int, error) {
		return -1, nil
	})
	val, err := p2.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != -1 {
		t.Fatalf("expected -1, got %d", val)
	}
}

func TestCatch_OnSuccess(t *testing.T) {
	p := promise.Resolve(42)
	p2 := promise.Catch(p, func(err error) (int, error) {
		return -999, nil // should not be called
	})
	val, err := p2.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 42 {
		t.Fatalf("expected 42, got %d", val)
	}
}

// --- All ---

func TestAll_AllSucceed(t *testing.T) {
	p1 := promise.Resolve(1)
	p2 := promise.Resolve(2)
	p3 := promise.Resolve(3)
	all := promise.All(p1, p2, p3)
	vals, err := all.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vals) != 3 || vals[0] != 1 || vals[1] != 2 || vals[2] != 3 {
		t.Fatalf("unexpected values: %v", vals)
	}
}

func TestAll_OneError(t *testing.T) {
	p1 := promise.Resolve(1)
	p2 := promise.Reject[int](errTest)
	p3 := promise.Resolve(3)
	all := promise.All(p1, p2, p3)
	_, err := all.Await()
	if !errors.Is(err, errTest) {
		t.Fatalf("expected errTest, got %v", err)
	}
}

func TestAll_Empty(t *testing.T) {
	all := promise.All[int]()
	vals, err := all.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vals) != 0 {
		t.Fatalf("expected empty slice, got %v", vals)
	}
}

// --- Race ---

func TestRace_FirstWins(t *testing.T) {
	fast := promise.New(func() (string, error) {
		return "fast", nil
	})
	slow := promise.New(func() (string, error) {
		time.Sleep(200 * time.Millisecond)
		return "slow", nil
	})
	result := promise.Race(fast, slow)
	val, err := result.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "fast" {
		t.Fatalf("expected fast, got %s", val)
	}
}

func TestRace_FastestSettles(t *testing.T) {
	delays := []time.Duration{100 * time.Millisecond, 10 * time.Millisecond, 200 * time.Millisecond}
	promises := make([]*promise.Promise[int], len(delays))
	for i, d := range delays {
		d := d
		i := i
		promises[i] = promise.New(func() (int, error) {
			time.Sleep(d)
			return i, nil
		})
	}
	result := promise.Race(promises...)
	val, err := result.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 1 {
		t.Fatalf("expected index 1 (fastest), got %d", val)
	}
}

// --- Concurrent ---

func TestConcurrent_MultipleAwait(t *testing.T) {
	p := promise.New(func() (int, error) {
		time.Sleep(20 * time.Millisecond)
		return 100, nil
	})

	const goroutines = 50
	results := make([]int, goroutines)
	errs := make([]error, goroutines)

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		i := i
		go func() {
			defer wg.Done()
			results[i], errs[i] = p.Await()
		}()
	}
	wg.Wait()

	for i := 0; i < goroutines; i++ {
		if errs[i] != nil {
			t.Errorf("goroutine %d got error: %v", i, errs[i])
		}
		if results[i] != 100 {
			t.Errorf("goroutine %d got %d, want 100", i, results[i])
		}
	}
}

func TestResolve_ImmediateAwait(t *testing.T) {
	p := promise.Resolve(55)
	// Call Await multiple times — must always return same result
	for i := 0; i < 10; i++ {
		val, err := p.Await()
		if err != nil {
			t.Fatalf("iteration %d: unexpected error: %v", i, err)
		}
		if val != 55 {
			t.Fatalf("iteration %d: expected 55, got %d", i, val)
		}
	}
}

func TestThen_Chained(t *testing.T) {
	p := promise.Resolve(1)
	p2 := promise.Then(p, func(v int) (int, error) {
		return v + 1, nil
	})
	p3 := promise.Then(p2, func(v int) (int, error) {
		return v * 10, nil
	})
	val, err := p3.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 20 {
		t.Fatalf("expected 20, got %d", val)
	}
}
