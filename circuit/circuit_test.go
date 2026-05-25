package circuit

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// failN returns a function that fails n times then succeeds.
func failN(n int) func() error {
	count := 0
	return func() error {
		count++
		if count <= n {
			return errors.New("fail")
		}
		return nil
	}
}

func TestNew_InitialState(t *testing.T) {
	cb := New(Config{})
	if cb.State() != StateClosed {
		t.Fatalf("expected StateClosed, got %s", cb.State())
	}
}

func TestDo_Success(t *testing.T) {
	cb := New(Config{})
	err := cb.Do(func() error { return nil })
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestDo_Failure(t *testing.T) {
	cb := New(Config{MaxFailures: 5})
	sentinel := errors.New("boom")
	err := cb.Do(func() error { return sentinel })
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel error, got %v", err)
	}
	if cb.Failures() != 1 {
		t.Fatalf("expected 1 failure, got %d", cb.Failures())
	}
}

func TestDo_OpensAfterMaxFailures(t *testing.T) {
	cb := New(Config{MaxFailures: 3})
	fn := failN(3)
	for i := 0; i < 3; i++ {
		cb.Do(fn) //nolint
	}
	if cb.State() != StateOpen {
		t.Fatalf("expected StateOpen, got %s", cb.State())
	}
}

func TestDo_RejectsWhenOpen(t *testing.T) {
	cb := New(Config{MaxFailures: 1, OpenTimeout: time.Hour})
	cb.Do(failN(1)) //nolint
	err := cb.Do(func() error { return nil })
	if !errors.Is(err, ErrOpen) {
		t.Fatalf("expected ErrOpen, got %v", err)
	}
}

func TestDo_HalfOpen_Success(t *testing.T) {
	cb := New(Config{MaxFailures: 1, OpenTimeout: 10 * time.Millisecond})
	cb.Do(failN(1)) //nolint
	time.Sleep(20 * time.Millisecond)
	// Probe succeeds.
	err := cb.Do(func() error { return nil })
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if cb.State() != StateClosed {
		t.Fatalf("expected StateClosed, got %s", cb.State())
	}
}

func TestDo_HalfOpen_Failure(t *testing.T) {
	cb := New(Config{MaxFailures: 1, OpenTimeout: 10 * time.Millisecond})
	cb.Do(failN(1)) //nolint
	time.Sleep(20 * time.Millisecond)
	// Probe fails.
	cb.Do(failN(1)) //nolint
	if cb.State() != StateOpen {
		t.Fatalf("expected StateOpen after half-open failure, got %s", cb.State())
	}
}

func TestSuccessResetsFailures(t *testing.T) {
	cb := New(Config{MaxFailures: 5})
	cb.Do(failN(2)) //nolint
	cb.Do(failN(2)) //nolint
	if cb.Failures() != 2 {
		t.Fatalf("expected 2 failures, got %d", cb.Failures())
	}
	cb.Do(func() error { return nil })
	if cb.Failures() != 0 {
		t.Fatalf("expected 0 failures after success, got %d", cb.Failures())
	}
}

func TestFailures_Counter(t *testing.T) {
	cb := New(Config{MaxFailures: 10})
	fn := failN(4)
	for i := 0; i < 4; i++ {
		cb.Do(fn) //nolint
	}
	if cb.Failures() != 4 {
		t.Fatalf("expected 4, got %d", cb.Failures())
	}
}

func TestState_Transitions(t *testing.T) {
	cb := New(Config{MaxFailures: 2, OpenTimeout: 10 * time.Millisecond})
	if cb.State() != StateClosed {
		t.Fatalf("expected closed initially")
	}
	cb.Do(failN(1)) //nolint
	cb.Do(failN(1)) //nolint
	if cb.State() != StateOpen {
		t.Fatalf("expected open after max failures")
	}
	time.Sleep(20 * time.Millisecond)
	// Peek at state by calling Do with a success.
	cb.Do(func() error { return nil })
	if cb.State() != StateClosed {
		t.Fatalf("expected closed after successful half-open probe")
	}
}

func TestOnStateChange_Callback(t *testing.T) {
	var mu sync.Mutex
	var transitions []string
	record := func(from, to State) {
		mu.Lock()
		transitions = append(transitions, from.String()+"->"+to.String())
		mu.Unlock()
	}
	cb := New(Config{MaxFailures: 1, OpenTimeout: 10 * time.Millisecond, OnStateChange: record})
	cb.Do(failN(1)) //nolint  closed->open
	time.Sleep(20 * time.Millisecond)
	cb.Do(func() error { return nil }) // open->half-open, half-open->closed

	mu.Lock()
	defer mu.Unlock()
	if len(transitions) < 2 {
		t.Fatalf("expected at least 2 transitions, got %v", transitions)
	}
	if transitions[0] != "closed->open" {
		t.Errorf("first transition: want closed->open, got %s", transitions[0])
	}
}

func TestReset_ManualClose(t *testing.T) {
	cb := New(Config{MaxFailures: 1, OpenTimeout: time.Hour})
	cb.Do(failN(1)) //nolint
	if cb.State() != StateOpen {
		t.Fatalf("expected open")
	}
	cb.Reset()
	if cb.State() != StateClosed {
		t.Fatalf("expected closed after Reset()")
	}
	if cb.Failures() != 0 {
		t.Fatalf("expected 0 failures after Reset(), got %d", cb.Failures())
	}
}

func TestTrip_ManualOpen(t *testing.T) {
	cb := New(Config{})
	cb.Trip()
	if cb.State() != StateOpen {
		t.Fatalf("expected open after Trip()")
	}
	err := cb.Do(func() error { return nil })
	if !errors.Is(err, ErrOpen) {
		t.Fatalf("expected ErrOpen, got %v", err)
	}
}

func TestDoVal(t *testing.T) {
	cb := New(Config{})
	val, err := DoVal(cb, func() (int, error) { return 42, nil })
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if val != 42 {
		t.Fatalf("expected 42, got %d", val)
	}
}

func TestDoVal_Error(t *testing.T) {
	cb := New(Config{})
	sentinel := errors.New("val error")
	val, err := DoVal(cb, func() (string, error) { return "", sentinel })
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel, got %v", err)
	}
	if val != "" {
		t.Fatalf("expected zero value, got %q", val)
	}
}

func TestConfig_Defaults(t *testing.T) {
	cb := New(Config{})
	if cb.cfg.MaxFailures != 5 {
		t.Fatalf("expected default MaxFailures=5, got %d", cb.cfg.MaxFailures)
	}
	if cb.cfg.OpenTimeout != 30*time.Second {
		t.Fatalf("expected default OpenTimeout=30s, got %v", cb.cfg.OpenTimeout)
	}
}

func TestConcurrent_Safe(t *testing.T) {
	cb := New(Config{MaxFailures: 100})
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				cb.Do(func() error { return nil }) //nolint
			}
		}()
	}
	wg.Wait()
	if cb.State() != StateClosed {
		t.Fatalf("expected closed after concurrent successes, got %s", cb.State())
	}
}

func TestOpen_DoesntCountFailures(t *testing.T) {
	cb := New(Config{MaxFailures: 3, OpenTimeout: time.Hour})
	fn := failN(3)
	for i := 0; i < 3; i++ {
		cb.Do(fn) //nolint
	}
	// Circuit is open. Failures should stay at 3, not increase.
	before := cb.Failures()
	cb.Do(func() error { return errors.New("irrelevant") }) //nolint
	after := cb.Failures()
	if after != before {
		t.Fatalf("failures changed while open: %d -> %d", before, after)
	}
}
