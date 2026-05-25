// Package singleflight provides duplicate call suppression.
// When multiple goroutines call Do with the same key concurrently,
// only the first executes fn; the others wait and share the result.
package singleflight

import "sync"

// Result holds the outcome of a singleflight call.
type Result[V any] struct {
	Val    V
	Err    error
	Shared bool // true if the result was shared with other callers
}

// call represents an in-flight or completed call.
type call[V any] struct {
	wg     sync.WaitGroup
	val    V
	err    error
	shared bool
	chans  []chan<- Result[V]
}

// Group manages in-flight calls, keyed by string.
type Group[V any] struct {
	mu sync.Mutex
	m  map[string]*call[V]
}

// Do executes fn if no call for key is in-flight, otherwise waits and shares
// the result. The returned Result.Shared is true when the result was shared
// with at least one other concurrent caller.
func (g *Group[V]) Do(key string, fn func() (V, error)) Result[V] {
	g.mu.Lock()
	if g.m == nil {
		g.m = make(map[string]*call[V])
	}
	if c, ok := g.m[key]; ok {
		c.shared = true
		g.mu.Unlock()
		c.wg.Wait()
		return Result[V]{Val: c.val, Err: c.err, Shared: true}
	}
	c := &call[V]{}
	c.wg.Add(1)
	g.m[key] = c
	g.mu.Unlock()

	c.val, c.err = fn()
	c.wg.Done()

	g.mu.Lock()
	delete(g.m, key)
	for _, ch := range c.chans {
		ch <- Result[V]{Val: c.val, Err: c.err, Shared: c.shared}
	}
	g.mu.Unlock()

	return Result[V]{Val: c.val, Err: c.err, Shared: c.shared}
}

// DoChan is like Do but returns a buffered channel of size 1 that will
// receive the result when it is ready.
func (g *Group[V]) DoChan(key string, fn func() (V, error)) <-chan Result[V] {
	ch := make(chan Result[V], 1)

	g.mu.Lock()
	if g.m == nil {
		g.m = make(map[string]*call[V])
	}
	if c, ok := g.m[key]; ok {
		c.shared = true
		c.chans = append(c.chans, ch)
		g.mu.Unlock()
		return ch
	}
	c := &call[V]{}
	c.wg.Add(1)
	g.m[key] = c
	g.mu.Unlock()

	go func() {
		c.val, c.err = fn()
		c.wg.Done()

		g.mu.Lock()
		delete(g.m, key)
		chans := c.chans
		g.mu.Unlock()

		// Send to the originating channel first.
		ch <- Result[V]{Val: c.val, Err: c.err, Shared: c.shared}

		// Send to all waiters that joined via DoChan.
		for _, waiter := range chans {
			waiter <- Result[V]{Val: c.val, Err: c.err, Shared: c.shared}
		}
	}()

	return ch
}

// Forget removes the in-flight record for key so that the next caller will
// start a fresh execution of fn rather than sharing the current in-flight result.
func (g *Group[V]) Forget(key string) {
	g.mu.Lock()
	delete(g.m, key)
	g.mu.Unlock()
}

// InFlight returns the number of currently in-flight calls.
func (g *Group[V]) InFlight() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.m)
}
