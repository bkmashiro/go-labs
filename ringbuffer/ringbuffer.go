package ringbuffer

import "errors"

var ErrFull = errors.New("ring buffer is full")
var ErrEmpty = errors.New("ring buffer is empty")

// RingBuffer is a fixed-size circular buffer (FIFO).
// When full, Push overwrites the oldest element (lap mode) or returns ErrFull (strict mode).
type RingBuffer[T any] struct {
	buf       []T
	head      int  // index of oldest element
	tail      int  // index where next Push goes
	size      int  // current number of elements
	capacity  int
	overwrite bool // true = lap mode
}

// New creates a RingBuffer with the given capacity in strict mode.
// Panics if capacity <= 0.
func New[T any](capacity int) *RingBuffer[T] {
	if capacity <= 0 {
		panic("ringbuffer: capacity must be > 0")
	}
	return &RingBuffer[T]{
		buf:       make([]T, capacity),
		capacity:  capacity,
		overwrite: false,
	}
}

// NewOverwrite creates a RingBuffer that overwrites oldest on full (lap mode).
// Panics if capacity <= 0.
func NewOverwrite[T any](capacity int) *RingBuffer[T] {
	if capacity <= 0 {
		panic("ringbuffer: capacity must be > 0")
	}
	return &RingBuffer[T]{
		buf:       make([]T, capacity),
		capacity:  capacity,
		overwrite: true,
	}
}

// Push appends an element. In strict mode, returns ErrFull if full.
// In overwrite mode, silently overwrites oldest.
func (r *RingBuffer[T]) Push(v T) error {
	if r.size == r.capacity {
		if !r.overwrite {
			return ErrFull
		}
		// Overwrite mode: write to tail, advance both head and tail
		r.buf[r.tail] = v
		r.tail = (r.tail + 1) % r.capacity
		r.head = (r.head + 1) % r.capacity
		// size stays the same
		return nil
	}
	r.buf[r.tail] = v
	r.tail = (r.tail + 1) % r.capacity
	r.size++
	return nil
}

// Pop removes and returns the oldest element.
// Returns ErrEmpty if empty.
func (r *RingBuffer[T]) Pop() (T, error) {
	var zero T
	if r.size == 0 {
		return zero, ErrEmpty
	}
	v := r.buf[r.head]
	r.buf[r.head] = zero // clear for GC
	r.head = (r.head + 1) % r.capacity
	r.size--
	return v, nil
}

// Peek returns the oldest element without removing it.
// Returns ErrEmpty if empty.
func (r *RingBuffer[T]) Peek() (T, error) {
	var zero T
	if r.size == 0 {
		return zero, ErrEmpty
	}
	return r.buf[r.head], nil
}

// PeekLast returns the most recently pushed element without removing it.
// Returns ErrEmpty if empty.
func (r *RingBuffer[T]) PeekLast() (T, error) {
	var zero T
	if r.size == 0 {
		return zero, ErrEmpty
	}
	return r.buf[(r.tail-1+r.capacity)%r.capacity], nil
}

// Len returns the number of elements currently in the buffer.
func (r *RingBuffer[T]) Len() int {
	return r.size
}

// Cap returns the maximum capacity.
func (r *RingBuffer[T]) Cap() int {
	return r.capacity
}

// IsEmpty reports whether the buffer has no elements.
func (r *RingBuffer[T]) IsEmpty() bool {
	return r.size == 0
}

// IsFull reports whether the buffer is at capacity.
func (r *RingBuffer[T]) IsFull() bool {
	return r.size == r.capacity
}

// Clear removes all elements.
func (r *RingBuffer[T]) Clear() {
	var zero T
	for i := range r.buf {
		r.buf[i] = zero
	}
	r.head = 0
	r.tail = 0
	r.size = 0
}

// Slice returns all elements in FIFO order (oldest first).
func (r *RingBuffer[T]) Slice() []T {
	if r.size == 0 {
		return []T{}
	}
	result := make([]T, r.size)
	for i := 0; i < r.size; i++ {
		result[i] = r.buf[(r.head+i)%r.capacity]
	}
	return result
}

// Each calls fn for each element in FIFO order.
// If fn returns false, stops.
func (r *RingBuffer[T]) Each(fn func(T) bool) {
	for i := 0; i < r.size; i++ {
		if !fn(r.buf[(r.head+i)%r.capacity]) {
			return
		}
	}
}
