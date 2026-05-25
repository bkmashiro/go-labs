package semaphore

import (
	"context"
	"sync"
)

// Semaphore is a weighted counting semaphore.
// A weight of 1 behaves like a traditional binary semaphore / mutex.
type Semaphore struct {
	mu      sync.Mutex
	cond    *sync.Cond
	current int64 // how much is currently held
	max     int64
}

// New creates a semaphore with the given maximum weight.
// Panics if max <= 0.
func New(max int64) *Semaphore {
	if max <= 0 {
		panic("semaphore: max must be > 0")
	}
	s := &Semaphore{max: max}
	s.cond = sync.NewCond(&s.mu)
	return s
}

// Acquire acquires n units of weight, blocking until available or ctx is done.
// Returns ctx.Err() if cancelled.
// Panics if n <= 0 or n > max.
func (s *Semaphore) Acquire(ctx context.Context, n int64) error {
	if n <= 0 {
		panic("semaphore: Acquire called with n <= 0")
	}
	if n > s.max {
		panic("semaphore: Acquire called with n > max")
	}

	if ctx.Done() != nil {
		stop := context.AfterFunc(ctx, func() { s.cond.Broadcast() })
		defer stop()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for s.current+n > s.max {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.cond.Wait()
	}

	// Check ctx one more time after the wait loop exits normally.
	if err := ctx.Err(); err != nil {
		return err
	}

	s.current += n
	return nil
}

// TryAcquire acquires n units without blocking. Returns false if not available.
// Panics if n <= 0 or n > max.
func (s *Semaphore) TryAcquire(n int64) bool {
	if n <= 0 {
		panic("semaphore: TryAcquire called with n <= 0")
	}
	if n > s.max {
		panic("semaphore: TryAcquire called with n > max")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.current+n > s.max {
		return false
	}
	s.current += n
	return true
}

// Release releases n units of weight.
// Panics if n <= 0 or releasing more than acquired (over-release).
func (s *Semaphore) Release(n int64) {
	if n <= 0 {
		panic("semaphore: Release called with n <= 0")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if n > s.current {
		panic("semaphore: Release called with more units than acquired")
	}
	s.current -= n
	s.cond.Broadcast()
}

// Available returns the number of currently available units.
func (s *Semaphore) Available() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.max - s.current
}

// Max returns the maximum capacity.
func (s *Semaphore) Max() int64 {
	return s.max
}

// IsIdle reports whether all units are available (nothing acquired).
func (s *Semaphore) IsIdle() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current == 0
}
