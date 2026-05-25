package promise

import (
	"context"
)

// state holds the settled value or error of a Promise.
type state[T any] struct {
	val T
	err error
}

// Promise represents the result of an asynchronous computation.
type Promise[T any] struct {
	done chan struct{} // closed when settled
	s    state[T]
}

// New starts fn in a goroutine and returns a Promise for its result.
func New[T any](fn func() (T, error)) *Promise[T] {
	p := &Promise[T]{done: make(chan struct{})}
	go func() {
		p.s.val, p.s.err = fn()
		close(p.done)
	}()
	return p
}

// Resolve creates an already-resolved Promise with val.
func Resolve[T any](val T) *Promise[T] {
	p := &Promise[T]{done: make(chan struct{})}
	p.s.val = val
	close(p.done)
	return p
}

// Reject creates an already-rejected Promise with err.
func Reject[T any](err error) *Promise[T] {
	p := &Promise[T]{done: make(chan struct{})}
	p.s.err = err
	close(p.done)
	return p
}

// Await blocks until the promise is settled and returns (val, err).
func (p *Promise[T]) Await() (T, error) {
	<-p.done
	return p.s.val, p.s.err
}

// AwaitContext blocks until settled or ctx is cancelled.
// If ctx is cancelled before the promise settles, it returns the context error.
func (p *Promise[T]) AwaitContext(ctx context.Context) (T, error) {
	select {
	case <-p.done:
		return p.s.val, p.s.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}
