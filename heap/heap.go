// Package heap provides a generic binary min/max heap (priority queue).
// Zero external dependencies.
package heap

// Heap is a generic heap (priority queue).
// Use New with a less function to create min or max heaps.
type Heap[T any] struct {
	data []T
	less func(a, b T) bool
}

// New creates a new empty Heap.
// less(a, b) returns true if a has higher priority than b.
// For a min-heap: less = func(a, b T) bool { return a < b }
// For a max-heap: less = func(a, b T) bool { return a > b }
func New[T any](less func(a, b T) bool) *Heap[T] {
	return &Heap[T]{less: less}
}

// Of creates a Heap pre-populated with the given elements (heapify in O(n)).
func Of[T any](less func(a, b T) bool, elems ...T) *Heap[T] {
	data := make([]T, len(elems))
	copy(data, elems)
	h := &Heap[T]{data: data, less: less}
	// heapify: sift down from last non-leaf to root
	for i := len(data)/2 - 1; i >= 0; i-- {
		h.down(i)
	}
	return h
}

// up sifts element at i toward the root.
func (h *Heap[T]) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if h.less(h.data[i], h.data[parent]) {
			h.data[i], h.data[parent] = h.data[parent], h.data[i]
			i = parent
		} else {
			break
		}
	}
}

// down sifts element at i toward the leaves.
func (h *Heap[T]) down(i int) {
	n := len(h.data)
	for {
		best := i
		left := 2*i + 1
		right := 2*i + 2
		if left < n && h.less(h.data[left], h.data[best]) {
			best = left
		}
		if right < n && h.less(h.data[right], h.data[best]) {
			best = right
		}
		if best == i {
			break
		}
		h.data[i], h.data[best] = h.data[best], h.data[i]
		i = best
	}
}

// Push adds an element to the heap.
func (h *Heap[T]) Push(v T) {
	h.data = append(h.data, v)
	h.up(len(h.data) - 1)
}

// Pop removes and returns the highest-priority element.
// Panics if empty.
func (h *Heap[T]) Pop() T {
	if len(h.data) == 0 {
		panic("heap: Pop called on empty heap")
	}
	n := len(h.data)
	root := h.data[0]
	h.data[0] = h.data[n-1]
	h.data = h.data[:n-1]
	if len(h.data) > 0 {
		h.down(0)
	}
	return root
}

// Peek returns the highest-priority element without removing it.
// Panics if empty.
func (h *Heap[T]) Peek() T {
	if len(h.data) == 0 {
		panic("heap: Peek called on empty heap")
	}
	return h.data[0]
}

// TryPop removes and returns the highest-priority element and true,
// or zero value and false if empty.
func (h *Heap[T]) TryPop() (T, bool) {
	if len(h.data) == 0 {
		var zero T
		return zero, false
	}
	return h.Pop(), true
}

// TryPeek returns the highest-priority element and true, or zero and false if empty.
func (h *Heap[T]) TryPeek() (T, bool) {
	if len(h.data) == 0 {
		var zero T
		return zero, false
	}
	return h.data[0], true
}

// Len returns the number of elements.
func (h *Heap[T]) Len() int {
	return len(h.data)
}

// IsEmpty reports whether the heap is empty.
func (h *Heap[T]) IsEmpty() bool {
	return len(h.data) == 0
}

// Clear removes all elements.
func (h *Heap[T]) Clear() {
	h.data = h.data[:0]
}

// PushPop pushes v then pops the highest-priority element.
// More efficient than separate Push + Pop.
func (h *Heap[T]) PushPop(v T) T {
	if len(h.data) > 0 && h.less(h.data[0], v) {
		// root has higher priority than v; swap and sift down
		v, h.data[0] = h.data[0], v
		h.down(0)
	}
	return v
}

// PopPush pops the highest-priority element then pushes v (replace root).
// Panics if empty.
func (h *Heap[T]) PopPush(v T) T {
	if len(h.data) == 0 {
		panic("heap: PopPush called on empty heap")
	}
	root := h.data[0]
	h.data[0] = v
	h.down(0)
	return root
}

// Drain removes and returns all elements in priority order (highest first).
func (h *Heap[T]) Drain() []T {
	result := make([]T, 0, len(h.data))
	for len(h.data) > 0 {
		result = append(result, h.Pop())
	}
	return result
}

// MinInt returns a min-heap for integers.
func MinInt() *Heap[int] {
	return New(func(a, b int) bool { return a < b })
}

// MaxInt returns a max-heap for integers.
func MaxInt() *Heap[int] {
	return New(func(a, b int) bool { return a > b })
}
