package deque

import (
	"testing"
)

// TestNew_Empty verifies that a new deque is empty.
func TestNew_Empty(t *testing.T) {
	d := New[int]()
	if d.Len() != 0 {
		t.Fatalf("expected len 0, got %d", d.Len())
	}
	if !d.IsEmpty() {
		t.Fatal("expected IsEmpty true")
	}
}

// TestPushBack verifies PushBack adds elements to the back.
func TestPushBack(t *testing.T) {
	d := New[int]()
	d.PushBack(1)
	d.PushBack(2)
	d.PushBack(3)
	if d.Len() != 3 {
		t.Fatalf("expected len 3, got %d", d.Len())
	}
	v, ok := d.PeekFront()
	if !ok || v != 1 {
		t.Fatalf("expected front 1, got %d", v)
	}
	v, ok = d.PeekBack()
	if !ok || v != 3 {
		t.Fatalf("expected back 3, got %d", v)
	}
}

// TestPushFront verifies PushFront adds elements to the front.
func TestPushFront(t *testing.T) {
	d := New[int]()
	d.PushFront(1)
	d.PushFront(2)
	d.PushFront(3)
	if d.Len() != 3 {
		t.Fatalf("expected len 3, got %d", d.Len())
	}
	v, ok := d.PeekFront()
	if !ok || v != 3 {
		t.Fatalf("expected front 3, got %d", v)
	}
	v, ok = d.PeekBack()
	if !ok || v != 1 {
		t.Fatalf("expected back 1, got %d", v)
	}
}

// TestPopFront verifies PopFront removes and returns the front element.
func TestPopFront(t *testing.T) {
	d := Of(10, 20, 30)
	v, ok := d.PopFront()
	if !ok || v != 10 {
		t.Fatalf("expected 10, got %d", v)
	}
	if d.Len() != 2 {
		t.Fatalf("expected len 2, got %d", d.Len())
	}
}

// TestPopFront_Empty verifies PopFront on empty deque returns false.
func TestPopFront_Empty(t *testing.T) {
	d := New[int]()
	v, ok := d.PopFront()
	if ok {
		t.Fatal("expected false from empty deque")
	}
	if v != 0 {
		t.Fatalf("expected zero value, got %d", v)
	}
}

// TestPopBack verifies PopBack removes and returns the back element.
func TestPopBack(t *testing.T) {
	d := Of(10, 20, 30)
	v, ok := d.PopBack()
	if !ok || v != 30 {
		t.Fatalf("expected 30, got %d", v)
	}
	if d.Len() != 2 {
		t.Fatalf("expected len 2, got %d", d.Len())
	}
}

// TestPopBack_Empty verifies PopBack on empty deque returns false.
func TestPopBack_Empty(t *testing.T) {
	d := New[int]()
	v, ok := d.PopBack()
	if ok {
		t.Fatal("expected false from empty deque")
	}
	if v != 0 {
		t.Fatalf("expected zero value, got %d", v)
	}
}

// TestPeekFront verifies PeekFront returns the front element without removal.
func TestPeekFront(t *testing.T) {
	d := Of(5, 10, 15)
	v, ok := d.PeekFront()
	if !ok || v != 5 {
		t.Fatalf("expected 5, got %d", v)
	}
	if d.Len() != 3 {
		t.Fatal("PeekFront should not remove element")
	}
}

// TestPeekBack verifies PeekBack returns the back element without removal.
func TestPeekBack(t *testing.T) {
	d := Of(5, 10, 15)
	v, ok := d.PeekBack()
	if !ok || v != 15 {
		t.Fatalf("expected 15, got %d", v)
	}
	if d.Len() != 3 {
		t.Fatal("PeekBack should not remove element")
	}
}

// TestLen verifies Len returns the correct count.
func TestLen(t *testing.T) {
	d := New[string]()
	if d.Len() != 0 {
		t.Fatal("expected 0")
	}
	d.PushBack("a")
	d.PushBack("b")
	if d.Len() != 2 {
		t.Fatalf("expected 2, got %d", d.Len())
	}
	d.PopFront()
	if d.Len() != 1 {
		t.Fatalf("expected 1, got %d", d.Len())
	}
}

// TestIsEmpty verifies IsEmpty reflects deque state correctly.
func TestIsEmpty(t *testing.T) {
	d := New[int]()
	if !d.IsEmpty() {
		t.Fatal("expected empty")
	}
	d.PushBack(1)
	if d.IsEmpty() {
		t.Fatal("expected not empty")
	}
	d.PopFront()
	if !d.IsEmpty() {
		t.Fatal("expected empty after pop")
	}
}

// TestClear verifies Clear removes all elements.
func TestClear(t *testing.T) {
	d := Of(1, 2, 3, 4, 5)
	d.Clear()
	if d.Len() != 0 {
		t.Fatalf("expected 0 after Clear, got %d", d.Len())
	}
	if !d.IsEmpty() {
		t.Fatal("expected IsEmpty true after Clear")
	}
	// Should be usable after clear
	d.PushBack(99)
	if d.Len() != 1 {
		t.Fatal("should be usable after Clear")
	}
}

// TestOf verifies Of creates a deque with elements in order.
func TestOf(t *testing.T) {
	d := Of(1, 2, 3, 4, 5)
	if d.Len() != 5 {
		t.Fatalf("expected len 5, got %d", d.Len())
	}
	got := d.Collect()
	want := []int{1, 2, 3, 4, 5}
	for i, v := range want {
		if got[i] != v {
			t.Fatalf("index %d: expected %d, got %d", i, v, got[i])
		}
	}
}

// TestAt verifies At returns correct element by index.
func TestAt(t *testing.T) {
	d := Of(10, 20, 30, 40, 50)
	tests := []struct {
		i    int
		want int
	}{
		{0, 10},
		{1, 20},
		{2, 30},
		{3, 40},
		{4, 50},
	}
	for _, tt := range tests {
		if got := d.At(tt.i); got != tt.want {
			t.Fatalf("At(%d): expected %d, got %d", tt.i, tt.want, got)
		}
	}
}

// TestAt_Panics verifies At panics on out-of-range index.
func TestAt_Panics(t *testing.T) {
	d := Of(1, 2, 3)
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for out-of-range index")
		}
	}()
	d.At(5)
}

// TestCollect verifies Collect returns all elements front-to-back.
func TestCollect(t *testing.T) {
	d := Of(7, 8, 9)
	got := d.Collect()
	if len(got) != 3 {
		t.Fatalf("expected 3 elements, got %d", len(got))
	}
	if got[0] != 7 || got[1] != 8 || got[2] != 9 {
		t.Fatalf("unexpected collect result: %v", got)
	}
}

// TestGrow_AutoResize verifies the deque grows correctly beyond initial capacity.
func TestGrow_AutoResize(t *testing.T) {
	d := New[int]()
	const n = 1000
	for i := 0; i < n; i++ {
		d.PushBack(i)
	}
	if d.Len() != n {
		t.Fatalf("expected len %d, got %d", n, d.Len())
	}
	for i := 0; i < n; i++ {
		v, ok := d.PopFront()
		if !ok || v != i {
			t.Fatalf("index %d: expected %d, got %d", i, i, v)
		}
	}
}

// TestFIFO_Queue verifies the deque can be used as a FIFO queue.
func TestFIFO_Queue(t *testing.T) {
	d := New[int]()
	for i := 1; i <= 5; i++ {
		d.PushBack(i)
	}
	for i := 1; i <= 5; i++ {
		v, ok := d.PopFront()
		if !ok || v != i {
			t.Fatalf("FIFO: expected %d, got %d", i, v)
		}
	}
}

// TestLIFO_Stack verifies the deque can be used as a LIFO stack.
func TestLIFO_Stack(t *testing.T) {
	d := New[int]()
	for i := 1; i <= 5; i++ {
		d.PushBack(i)
	}
	for i := 5; i >= 1; i-- {
		v, ok := d.PopBack()
		if !ok || v != i {
			t.Fatalf("LIFO: expected %d, got %d", i, v)
		}
	}
}

// TestMixedOps verifies interleaved front/back push and pop operations.
func TestMixedOps(t *testing.T) {
	d := New[int]()
	d.PushBack(3)   // [3]
	d.PushFront(2)  // [2, 3]
	d.PushFront(1)  // [1, 2, 3]
	d.PushBack(4)   // [1, 2, 3, 4]
	d.PushBack(5)   // [1, 2, 3, 4, 5]

	v, _ := d.PopFront() // [2, 3, 4, 5]
	if v != 1 {
		t.Fatalf("expected 1, got %d", v)
	}
	v, _ = d.PopBack() // [2, 3, 4]
	if v != 5 {
		t.Fatalf("expected 5, got %d", v)
	}

	got := d.Collect()
	want := []int{2, 3, 4}
	for i, w := range want {
		if got[i] != w {
			t.Fatalf("index %d: expected %d, got %d", i, w, got[i])
		}
	}
}

// TestOf_PushFrontOrder verifies PushFront order is correct.
func TestOf_PushFrontOrder(t *testing.T) {
	d := New[int]()
	// Push 1, 2, 3 to front; expected order: [3, 2, 1]
	d.PushFront(1)
	d.PushFront(2)
	d.PushFront(3)
	got := d.Collect()
	want := []int{3, 2, 1}
	for i, w := range want {
		if got[i] != w {
			t.Fatalf("index %d: expected %d, got %d", i, w, got[i])
		}
	}
}

// TestLargeDeque verifies correct ordering for 10000 elements.
func TestLargeDeque(t *testing.T) {
	const n = 10000
	d := New[int]()
	for i := 0; i < n; i++ {
		d.PushBack(i)
	}
	if d.Len() != n {
		t.Fatalf("expected len %d, got %d", n, d.Len())
	}
	for i := 0; i < n; i++ {
		v := d.At(i)
		if v != i {
			t.Fatalf("At(%d): expected %d, got %d", i, i, v)
		}
	}
	collected := d.Collect()
	for i, v := range collected {
		if v != i {
			t.Fatalf("Collect[%d]: expected %d, got %d", i, i, v)
		}
	}
}
