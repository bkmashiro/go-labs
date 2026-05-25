package deque

// Deque is a generic double-ended queue backed by a ring buffer.
// All push/pop operations at either end are O(1) amortized.
type Deque[T any] struct {
	buf   []T
	head  int // index of front element
	tail  int // index one past back element
	count int
}

// New returns an empty Deque.
func New[T any]() *Deque[T] {
	return &Deque[T]{}
}

// Of creates a Deque and PushBack each element in order.
func Of[T any](elems ...T) *Deque[T] {
	d := New[T]()
	for _, e := range elems {
		d.PushBack(e)
	}
	return d
}

// grow doubles the underlying buffer capacity.
func (d *Deque[T]) grow() {
	size := len(d.buf) * 2
	if size == 0 {
		size = 4
	}
	newBuf := make([]T, size)
	for i := 0; i < d.count; i++ {
		newBuf[i] = d.buf[(d.head+i)%len(d.buf)]
	}
	d.buf = newBuf
	d.head = 0
	d.tail = d.count
}

// PushBack appends v to the back of the deque.
func (d *Deque[T]) PushBack(v T) {
	if d.count == len(d.buf) {
		d.grow()
	}
	d.buf[d.tail] = v
	d.tail = (d.tail + 1) % len(d.buf)
	d.count++
}

// PushFront prepends v to the front of the deque.
func (d *Deque[T]) PushFront(v T) {
	if d.count == len(d.buf) {
		d.grow()
	}
	d.head = (d.head - 1 + len(d.buf)) % len(d.buf)
	d.buf[d.head] = v
	d.count++
}

// PopFront removes and returns the front element.
// Returns the zero value and false if the deque is empty.
func (d *Deque[T]) PopFront() (T, bool) {
	if d.count == 0 {
		var zero T
		return zero, false
	}
	v := d.buf[d.head]
	var zero T
	d.buf[d.head] = zero // clear reference
	d.head = (d.head + 1) % len(d.buf)
	d.count--
	return v, true
}

// PopBack removes and returns the back element.
// Returns the zero value and false if the deque is empty.
func (d *Deque[T]) PopBack() (T, bool) {
	if d.count == 0 {
		var zero T
		return zero, false
	}
	d.tail = (d.tail - 1 + len(d.buf)) % len(d.buf)
	v := d.buf[d.tail]
	var zero T
	d.buf[d.tail] = zero // clear reference
	d.count--
	return v, true
}

// PeekFront returns the front element without removing it.
// Returns the zero value and false if the deque is empty.
func (d *Deque[T]) PeekFront() (T, bool) {
	if d.count == 0 {
		var zero T
		return zero, false
	}
	return d.buf[d.head], true
}

// PeekBack returns the back element without removing it.
// Returns the zero value and false if the deque is empty.
func (d *Deque[T]) PeekBack() (T, bool) {
	if d.count == 0 {
		var zero T
		return zero, false
	}
	idx := (d.tail - 1 + len(d.buf)) % len(d.buf)
	return d.buf[idx], true
}

// Len returns the number of elements in the deque.
func (d *Deque[T]) Len() int {
	return d.count
}

// IsEmpty reports whether the deque contains no elements.
func (d *Deque[T]) IsEmpty() bool {
	return d.count == 0
}

// Clear removes all elements from the deque.
func (d *Deque[T]) Clear() {
	d.buf = nil
	d.head = 0
	d.tail = 0
	d.count = 0
}

// At returns the element at position i (0 = front).
// Panics if i is out of range.
func (d *Deque[T]) At(i int) T {
	if i < 0 || i >= d.count {
		panic("deque: index out of range")
	}
	return d.buf[(d.head+i)%len(d.buf)]
}

// Collect returns all elements from front to back as a slice.
func (d *Deque[T]) Collect() []T {
	result := make([]T, d.count)
	for i := 0; i < d.count; i++ {
		result[i] = d.buf[(d.head+i)%len(d.buf)]
	}
	return result
}
