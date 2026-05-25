package lazy_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/bkmashiro/go-labs/lazy"
)

// ---------------------------------------------------------------------------
// Lazy[T] tests
// ---------------------------------------------------------------------------

// 1. TestLazy_Get — factory called once, value returned.
func TestLazy_Get(t *testing.T) {
	l := lazy.New(func() int { return 42 })
	if got := l.Get(); got != 42 {
		t.Fatalf("Get() = %d, want 42", got)
	}
}

// 2. TestLazy_Get_CalledOnce — factory called exactly once under concurrent access.
func TestLazy_Get_CalledOnce(t *testing.T) {
	var calls atomic.Int64
	l := lazy.New(func() int {
		calls.Add(1)
		return 1
	})

	const goroutines = 100
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			l.Get()
		}()
	}
	wg.Wait()

	if n := calls.Load(); n != 1 {
		t.Fatalf("factory called %d times, want 1", n)
	}
}

// 3. TestLazy_IsInitialized — false before Get, true after.
func TestLazy_IsInitialized(t *testing.T) {
	l := lazy.New(func() string { return "hello" })
	if l.IsInitialized() {
		t.Fatal("IsInitialized() = true before Get, want false")
	}
	l.Get()
	if !l.IsInitialized() {
		t.Fatal("IsInitialized() = false after Get, want true")
	}
}

// 4. TestLazy_Reset — factory called again after Reset.
func TestLazy_Reset(t *testing.T) {
	var calls int
	l := lazy.New(func() int {
		calls++
		return calls
	})

	first := l.Get()
	if first != 1 {
		t.Fatalf("first Get() = %d, want 1", first)
	}

	l.Reset()
	if l.IsInitialized() {
		t.Fatal("IsInitialized() = true after Reset, want false")
	}

	second := l.Get()
	if second != 2 {
		t.Fatalf("second Get() after Reset = %d, want 2", second)
	}
	if calls != 2 {
		t.Fatalf("factory called %d times, want 2", calls)
	}
}

// 5. TestLazy_Reset_Concurrent — safe to Reset and Get concurrently.
func TestLazy_Reset_Concurrent(t *testing.T) {
	l := lazy.New(func() int { return 1 })

	var wg sync.WaitGroup
	const goroutines = 50
	wg.Add(goroutines * 2)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			l.Get()
		}()
		go func() {
			defer wg.Done()
			l.Reset()
		}()
	}
	wg.Wait()
	// Just checking it doesn't panic/deadlock; value correctness is best-effort.
}

// 6. TestLazy_FactoryCalledLazily — factory not called at construction.
func TestLazy_FactoryCalledLazily(t *testing.T) {
	called := false
	lazy.New(func() int {
		called = true
		return 0
	})
	if called {
		t.Fatal("factory was called at construction, want lazy evaluation")
	}
}

// ---------------------------------------------------------------------------
// LazyErr[T] tests
// ---------------------------------------------------------------------------

// 7. TestLazyErr_Success — value and nil error returned.
func TestLazyErr_Success(t *testing.T) {
	l := lazy.NewErr(func() (int, error) { return 99, nil })
	v, err := l.Get()
	if err != nil {
		t.Fatalf("Get() error = %v, want nil", err)
	}
	if v != 99 {
		t.Fatalf("Get() value = %d, want 99", v)
	}
}

// 8. TestLazyErr_Error — error propagated.
func TestLazyErr_Error(t *testing.T) {
	sentinel := errors.New("boom")
	l := lazy.NewErr(func() (int, error) { return 0, sentinel })
	_, err := l.Get()
	if !errors.Is(err, sentinel) {
		t.Fatalf("Get() error = %v, want %v", err, sentinel)
	}
}

// 9. TestLazyErr_CalledOnce — factory called once even on error.
func TestLazyErr_CalledOnce(t *testing.T) {
	var calls atomic.Int64
	l := lazy.NewErr(func() (int, error) {
		calls.Add(1)
		return 0, errors.New("err")
	})

	const goroutines = 50
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			l.Get()
		}()
	}
	wg.Wait()

	if n := calls.Load(); n != 1 {
		t.Fatalf("factory called %d times, want 1", n)
	}
}

// 10. TestLazyErr_IsInitialized — false before, true after.
func TestLazyErr_IsInitialized(t *testing.T) {
	l := lazy.NewErr(func() (string, error) { return "x", nil })
	if l.IsInitialized() {
		t.Fatal("IsInitialized() = true before Get, want false")
	}
	l.Get()
	if !l.IsInitialized() {
		t.Fatal("IsInitialized() = false after Get, want true")
	}
}

// 11. TestLazyErr_Reset — allows retry after reset.
func TestLazyErr_Reset(t *testing.T) {
	var calls int
	errFirst := errors.New("first error")
	l := lazy.NewErr(func() (int, error) {
		calls++
		if calls == 1 {
			return 0, errFirst
		}
		return 42, nil
	})

	_, err := l.Get()
	if !errors.Is(err, errFirst) {
		t.Fatalf("first Get() error = %v, want %v", err, errFirst)
	}

	l.Reset()

	v, err := l.Get()
	if err != nil {
		t.Fatalf("second Get() error = %v, want nil", err)
	}
	if v != 42 {
		t.Fatalf("second Get() value = %d, want 42", v)
	}
}

// ---------------------------------------------------------------------------
// Memoize tests
// ---------------------------------------------------------------------------

// 12. TestMemoize_CachesResult — same key returns same value.
func TestMemoize_CachesResult(t *testing.T) {
	fn := lazy.Memoize(func(k int) int { return k * 2 })
	if fn(5) != 10 {
		t.Fatalf("fn(5) = %d, want 10", fn(5))
	}
	if fn(5) != 10 {
		t.Fatalf("fn(5) second call = %d, want 10", fn(5))
	}
}

// 13. TestMemoize_DifferentKeys — different keys independently computed.
func TestMemoize_DifferentKeys(t *testing.T) {
	fn := lazy.Memoize(func(k string) int { return len(k) })
	if fn("hi") != 2 {
		t.Fatalf("fn(\"hi\") = %d, want 2", fn("hi"))
	}
	if fn("hello") != 5 {
		t.Fatalf("fn(\"hello\") = %d, want 5", fn("hello"))
	}
}

// 14. TestMemoize_FactoryCalledOnce — factory not called twice for same key.
func TestMemoize_FactoryCalledOnce(t *testing.T) {
	calls := map[int]int{}
	fn := lazy.Memoize(func(k int) int {
		calls[k]++
		return k
	})
	fn(1)
	fn(1)
	fn(2)
	if calls[1] != 1 {
		t.Fatalf("factory called %d times for key 1, want 1", calls[1])
	}
	if calls[2] != 1 {
		t.Fatalf("factory called %d times for key 2, want 1", calls[2])
	}
}

// 15. TestMemoize_Concurrent — safe under concurrent access.
func TestMemoize_Concurrent(t *testing.T) {
	fn := lazy.Memoize(func(k int) int { return k * k })
	var wg sync.WaitGroup
	const goroutines = 100
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		i := i
		go func() {
			defer wg.Done()
			fn(i % 10)
		}()
	}
	wg.Wait()
}

// 16. TestMemoize_ZeroKey — works with zero value as key.
func TestMemoize_ZeroKey(t *testing.T) {
	fn := lazy.Memoize(func(k int) string {
		if k == 0 {
			return "zero"
		}
		return "nonzero"
	})
	if got := fn(0); got != "zero" {
		t.Fatalf("fn(0) = %q, want \"zero\"", got)
	}
}

// ---------------------------------------------------------------------------
// MemoizeErr tests
// ---------------------------------------------------------------------------

// 17. TestMemoizeErr_Success — caches (value, nil).
func TestMemoizeErr_Success(t *testing.T) {
	fn := lazy.MemoizeErr(func(k int) (int, error) { return k * 3, nil })
	v, err := fn(4)
	if err != nil || v != 12 {
		t.Fatalf("fn(4) = (%d, %v), want (12, nil)", v, err)
	}
}

// 18. TestMemoizeErr_Error — caches (zero, err).
func TestMemoizeErr_Error(t *testing.T) {
	sentinel := errors.New("fail")
	fn := lazy.MemoizeErr(func(k int) (int, error) { return 0, sentinel })
	_, err := fn(1)
	if !errors.Is(err, sentinel) {
		t.Fatalf("fn(1) error = %v, want %v", err, sentinel)
	}
}

// 19. TestMemoizeErr_CachesError — error not retried.
func TestMemoizeErr_CachesError(t *testing.T) {
	var calls atomic.Int64
	sentinel := errors.New("oops")
	fn := lazy.MemoizeErr(func(k string) (string, error) {
		calls.Add(1)
		return "", sentinel
	})
	fn("x")
	fn("x")
	fn("x")
	if n := calls.Load(); n != 1 {
		t.Fatalf("factory called %d times, want 1", n)
	}
}

// 20. TestMemoizeErr_DifferentKeys — keys independent.
func TestMemoizeErr_DifferentKeys(t *testing.T) {
	fn := lazy.MemoizeErr(func(k int) (int, error) {
		if k < 0 {
			return 0, errors.New("negative")
		}
		return k * 2, nil
	})
	v, err := fn(5)
	if err != nil || v != 10 {
		t.Fatalf("fn(5) = (%d, %v), want (10, nil)", v, err)
	}
	_, err = fn(-1)
	if err == nil {
		t.Fatal("fn(-1) error = nil, want non-nil")
	}
	// Ensure positive key not polluted.
	v, err = fn(5)
	if err != nil || v != 10 {
		t.Fatalf("fn(5) second call = (%d, %v), want (10, nil)", v, err)
	}
}
