// Package lazy provides generic lazy initialization utilities.
// Values are computed on first access and cached thereafter.
// All types are safe for concurrent use.
package lazy

import "sync"

// Lazy holds a value that is computed once on first access.
type Lazy[T any] struct {
	mu      sync.Mutex
	done    bool
	value   T
	factory func() T
}

// New creates a Lazy[T] with the given factory function.
// factory is called at most once.
func New[T any](factory func() T) *Lazy[T] {
	return &Lazy[T]{factory: factory}
}

// Get returns the value, computing it via factory if not yet initialized.
// Safe for concurrent use.
func (l *Lazy[T]) Get() T {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.done {
		l.value = l.factory()
		l.done = true
	}
	return l.value
}

// IsInitialized reports whether the value has been computed.
func (l *Lazy[T]) IsInitialized() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.done
}

// Reset clears the cached value, allowing factory to be called again on next Get.
func (l *Lazy[T]) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.done = false
	var zero T
	l.value = zero
}

// LazyErr holds a value that is computed once, with error propagation.
type LazyErr[T any] struct {
	mu      sync.Mutex
	done    bool
	value   T
	err     error
	factory func() (T, error)
}

// NewErr creates a LazyErr with an error-returning factory.
func NewErr[T any](factory func() (T, error)) *LazyErr[T] {
	return &LazyErr[T]{factory: factory}
}

// Get returns the cached value and error after the first call to factory.
// Factory is called at most once; subsequent calls return the same (value, error).
// Safe for concurrent use.
func (l *LazyErr[T]) Get() (T, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.done {
		l.value, l.err = l.factory()
		l.done = true
	}
	return l.value, l.err
}

// IsInitialized reports whether the factory has been called.
func (l *LazyErr[T]) IsInitialized() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.done
}

// Reset clears the cached result, allowing factory to be called again on next Get.
func (l *LazyErr[T]) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.done = false
	var zero T
	l.value = zero
	l.err = nil
}
