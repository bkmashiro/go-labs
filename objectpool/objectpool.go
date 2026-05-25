package objectpool

import (
	"sync"
	"sync/atomic"
)

// Stats holds pool usage statistics.
type Stats struct {
	Borrows  int64 // total Borrow calls
	Returns  int64 // total Return calls
	Creates  int64 // total New() calls
	Discards int64 // total discarded (not returned to pool)
}

// Config configures the pool.
type Config[T any] struct {
	// New creates a fresh object. Required.
	New func() T
	// Reset optionally resets an object before returning it to the pool.
	// Called by Return before placing object back.
	Reset func(T) T
	// MaxSize is the maximum number of idle objects to keep. 0 = unlimited.
	MaxSize int
}

// Pool is a typed generic object pool.
type Pool[T any] struct {
	cfg     Config[T]
	objects []T
	mu      sync.Mutex
	borrows int64
	returns int64
	creates int64
	discards int64
}

// NewPool creates a Pool with the given config.
// Panics if cfg.New is nil.
func NewPool[T any](cfg Config[T]) *Pool[T] {
	if cfg.New == nil {
		panic("objectpool: Config.New must not be nil")
	}
	return &Pool[T]{
		cfg: cfg,
	}
}

// Borrow retrieves an object from the pool, creating one if necessary.
func (p *Pool[T]) Borrow() T {
	atomic.AddInt64(&p.borrows, 1)

	p.mu.Lock()
	if len(p.objects) > 0 {
		last := len(p.objects) - 1
		obj := p.objects[last]
		p.objects = p.objects[:last]
		p.mu.Unlock()
		return obj
	}
	p.mu.Unlock()

	atomic.AddInt64(&p.creates, 1)
	return p.cfg.New()
}

// Return places an object back into the pool.
// If Reset is configured, it's called first.
// If MaxSize is set and the pool is full, the object is discarded.
func (p *Pool[T]) Return(obj T) {
	if p.cfg.Reset != nil {
		obj = p.cfg.Reset(obj)
	}

	p.mu.Lock()
	if p.cfg.MaxSize == 0 || len(p.objects) < p.cfg.MaxSize {
		p.objects = append(p.objects, obj)
		p.mu.Unlock()
		atomic.AddInt64(&p.returns, 1)
		return
	}
	p.mu.Unlock()
	atomic.AddInt64(&p.discards, 1)
}

// Len returns the number of idle objects currently in the pool.
func (p *Pool[T]) Len() int {
	p.mu.Lock()
	n := len(p.objects)
	p.mu.Unlock()
	return n
}

// Discard removes all idle objects from the pool.
func (p *Pool[T]) Discard() {
	p.mu.Lock()
	p.objects = p.objects[:0]
	p.mu.Unlock()
}

// Prewarm creates n objects and places them in the pool.
// Respects MaxSize if set.
func (p *Pool[T]) Prewarm(n int) {
	for i := 0; i < n; i++ {
		obj := p.cfg.New()
		atomic.AddInt64(&p.creates, 1)

		p.mu.Lock()
		if p.cfg.MaxSize == 0 || len(p.objects) < p.cfg.MaxSize {
			p.objects = append(p.objects, obj)
			p.mu.Unlock()
		} else {
			p.mu.Unlock()
			atomic.AddInt64(&p.discards, 1)
			break
		}
	}
}

// Stats returns pool usage statistics.
func (p *Pool[T]) Stats() Stats {
	return Stats{
		Borrows:  atomic.LoadInt64(&p.borrows),
		Returns:  atomic.LoadInt64(&p.returns),
		Creates:  atomic.LoadInt64(&p.creates),
		Discards: atomic.LoadInt64(&p.discards),
	}
}
