package singleflight_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bkmashiro/go-labs/singleflight"
)

// TestDo_SingleCaller — fn called, result returned.
func TestDo_SingleCaller(t *testing.T) {
	var g singleflight.Group[int]
	res := g.Do("key", func() (int, error) { return 42, nil })
	if res.Val != 42 {
		t.Fatalf("expected 42, got %d", res.Val)
	}
	if res.Err != nil {
		t.Fatalf("unexpected error: %v", res.Err)
	}
}

// TestDo_Error — error returned correctly.
func TestDo_Error(t *testing.T) {
	var g singleflight.Group[int]
	want := errors.New("boom")
	res := g.Do("key", func() (int, error) { return 0, want })
	if res.Err != want {
		t.Fatalf("expected error %v, got %v", want, res.Err)
	}
}

// TestDo_Concurrent_SameKey — only one fn execution for N concurrent callers.
func TestDo_Concurrent_SameKey(t *testing.T) {
	const N = 50
	var g singleflight.Group[int]
	var calls atomic.Int64

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(N)
	for i := 0; i < N; i++ {
		go func() {
			defer wg.Done()
			<-start
			g.Do("key", func() (int, error) {
				calls.Add(1)
				time.Sleep(20 * time.Millisecond)
				return 1, nil
			})
		}()
	}
	close(start)
	wg.Wait()

	if calls.Load() != 1 {
		t.Fatalf("expected 1 fn call, got %d", calls.Load())
	}
}

// TestDo_Concurrent_DifferentKeys — each key calls fn independently.
func TestDo_Concurrent_DifferentKeys(t *testing.T) {
	var g singleflight.Group[string]
	var calls atomic.Int64

	var wg sync.WaitGroup
	for _, key := range []string{"a", "b", "c"} {
		key := key
		wg.Add(1)
		go func() {
			defer wg.Done()
			g.Do(key, func() (string, error) {
				calls.Add(1)
				return key, nil
			})
		}()
	}
	wg.Wait()

	if calls.Load() != 3 {
		t.Fatalf("expected 3 fn calls, got %d", calls.Load())
	}
}

// TestDo_Shared_True — Result.Shared true when multiple callers.
func TestDo_Shared_True(t *testing.T) {
	var g singleflight.Group[int]

	ready := make(chan struct{})
	started := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		g.Do("key", func() (int, error) {
			close(started)
			<-ready
			return 1, nil
		})
	}()

	<-started // first goroutine is executing fn

	var res singleflight.Result[int]
	wg.Add(1)
	go func() {
		defer wg.Done()
		res = g.Do("key", func() (int, error) { return 1, nil })
	}()

	// Give the second goroutine time to register as a waiter.
	time.Sleep(20 * time.Millisecond)
	close(ready)
	wg.Wait()

	if !res.Shared {
		t.Fatal("expected Shared to be true for second caller")
	}
}

// TestDo_Shared_False — Result.Shared false for sole caller.
func TestDo_Shared_False(t *testing.T) {
	var g singleflight.Group[int]
	res := g.Do("key", func() (int, error) { return 1, nil })
	if res.Shared {
		t.Fatal("expected Shared to be false for sole caller")
	}
}

// TestDo_SequentialCallsExecuteAgain — after first completes, next call runs fn again.
func TestDo_SequentialCallsExecuteAgain(t *testing.T) {
	var g singleflight.Group[int]
	var calls atomic.Int64

	for i := 0; i < 3; i++ {
		g.Do("key", func() (int, error) {
			calls.Add(1)
			return 0, nil
		})
	}

	if calls.Load() != 3 {
		t.Fatalf("expected 3 sequential fn calls, got %d", calls.Load())
	}
}

// TestDoChan_SingleCaller — receives result via channel.
func TestDoChan_SingleCaller(t *testing.T) {
	var g singleflight.Group[int]
	ch := g.DoChan("key", func() (int, error) { return 99, nil })

	select {
	case res := <-ch:
		if res.Val != 99 {
			t.Fatalf("expected 99, got %d", res.Val)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for DoChan result")
	}
}

// TestDoChan_Concurrent — all callers receive same result.
func TestDoChan_Concurrent(t *testing.T) {
	const N = 20
	var g singleflight.Group[int]
	var calls atomic.Int64

	ready := make(chan struct{})
	var wg sync.WaitGroup
	channels := make([]<-chan singleflight.Result[int], N)

	for i := 0; i < N; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-ready
			channels[idx] = g.DoChan("key", func() (int, error) {
				calls.Add(1)
				time.Sleep(20 * time.Millisecond)
				return 7, nil
			})
		}(i)
	}
	close(ready)
	wg.Wait()

	for i, ch := range channels {
		select {
		case res := <-ch:
			if res.Val != 7 {
				t.Fatalf("goroutine %d: expected 7, got %d", i, res.Val)
			}
		case <-time.After(time.Second):
			t.Fatalf("goroutine %d: timed out", i)
		}
	}

	if calls.Load() != 1 {
		t.Fatalf("expected 1 fn call, got %d", calls.Load())
	}
}

// TestDoChan_Error — error delivered via channel.
func TestDoChan_Error(t *testing.T) {
	var g singleflight.Group[int]
	want := errors.New("chan-err")
	ch := g.DoChan("key", func() (int, error) { return 0, want })

	select {
	case res := <-ch:
		if res.Err != want {
			t.Fatalf("expected error %v, got %v", want, res.Err)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out")
	}
}

// TestForget — Forget allows next caller to start fresh while original still running.
func TestForget(t *testing.T) {
	var g singleflight.Group[int]
	var calls atomic.Int64

	firstStarted := make(chan struct{})
	firstContinue := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		g.Do("key", func() (int, error) {
			close(firstStarted)
			<-firstContinue
			calls.Add(1)
			return 1, nil
		})
	}()

	<-firstStarted
	g.Forget("key")

	// This call should now start a new fn execution.
	wg.Add(1)
	go func() {
		defer wg.Done()
		g.Do("key", func() (int, error) {
			calls.Add(1)
			return 2, nil
		})
	}()

	// Give the second goroutine time to complete.
	time.Sleep(30 * time.Millisecond)
	close(firstContinue)
	wg.Wait()

	if calls.Load() != 2 {
		t.Fatalf("expected 2 fn calls after Forget, got %d", calls.Load())
	}
}

// TestInFlight_Zero — 0 when idle.
func TestInFlight_Zero(t *testing.T) {
	var g singleflight.Group[int]
	if n := g.InFlight(); n != 0 {
		t.Fatalf("expected 0 in-flight, got %d", n)
	}
}

// TestInFlight_During — > 0 while fn is executing.
func TestInFlight_During(t *testing.T) {
	var g singleflight.Group[int]

	started := make(chan struct{})
	cont := make(chan struct{})

	go func() {
		g.Do("key", func() (int, error) {
			close(started)
			<-cont
			return 0, nil
		})
	}()

	<-started
	if n := g.InFlight(); n != 1 {
		close(cont)
		t.Fatalf("expected 1 in-flight, got %d", n)
	}
	close(cont)
}

// TestInFlight_AfterCompletion — 0 after fn returns.
func TestInFlight_AfterCompletion(t *testing.T) {
	var g singleflight.Group[int]
	g.Do("key", func() (int, error) { return 0, nil })
	if n := g.InFlight(); n != 0 {
		t.Fatalf("expected 0 in-flight after completion, got %d", n)
	}
}

// TestDo_ReturnValue — correct value to all callers.
func TestDo_ReturnValue(t *testing.T) {
	const N = 30
	var g singleflight.Group[string]

	start := make(chan struct{})
	results := make([]singleflight.Result[string], N)
	var wg sync.WaitGroup
	wg.Add(N)
	for i := 0; i < N; i++ {
		i := i
		go func() {
			defer wg.Done()
			<-start
			results[i] = g.Do("key", func() (string, error) {
				time.Sleep(10 * time.Millisecond)
				return "hello", nil
			})
		}()
	}
	close(start)
	wg.Wait()

	for i, r := range results {
		if r.Val != "hello" {
			t.Fatalf("goroutine %d: expected 'hello', got %q", i, r.Val)
		}
	}
}

// TestDo_LargeN — 100 concurrent callers, single fn execution.
func TestDo_LargeN(t *testing.T) {
	const N = 100
	var g singleflight.Group[int]
	var calls atomic.Int64

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(N)
	for i := 0; i < N; i++ {
		go func() {
			defer wg.Done()
			<-start
			g.Do("key", func() (int, error) {
				calls.Add(1)
				time.Sleep(30 * time.Millisecond)
				return 1, nil
			})
		}()
	}
	close(start)
	wg.Wait()

	if calls.Load() != 1 {
		t.Fatalf("expected 1 fn call for 100 callers, got %d", calls.Load())
	}
}

// TestDo_KeyReuse — same key used sequentially multiple times.
func TestDo_KeyReuse(t *testing.T) {
	var g singleflight.Group[int]
	var calls atomic.Int64

	for i := 0; i < 5; i++ {
		res := g.Do("key", func() (int, error) {
			calls.Add(1)
			return int(calls.Load()), nil
		})
		if res.Val != int(calls.Load()) {
			t.Fatalf("iteration %d: unexpected val %d", i, res.Val)
		}
	}

	if calls.Load() != 5 {
		t.Fatalf("expected 5 calls for sequential reuse, got %d", calls.Load())
	}
}

// TestDo_MultipleKeys — A and B in-flight simultaneously.
func TestDo_MultipleKeys(t *testing.T) {
	var g singleflight.Group[string]

	startedA := make(chan struct{})
	startedB := make(chan struct{})
	contA := make(chan struct{})
	contB := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		g.Do("A", func() (string, error) {
			close(startedA)
			<-contA
			return "A", nil
		})
	}()
	go func() {
		defer wg.Done()
		g.Do("B", func() (string, error) {
			close(startedB)
			<-contB
			return "B", nil
		})
	}()

	<-startedA
	<-startedB

	if n := g.InFlight(); n != 2 {
		close(contA)
		close(contB)
		t.Fatalf("expected 2 in-flight, got %d", n)
	}

	close(contA)
	close(contB)
	wg.Wait()
}
