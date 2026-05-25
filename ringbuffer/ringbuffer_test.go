package ringbuffer

import (
	"testing"
)

// 1. TestNew_Cap — capacity set correctly
func TestNew_Cap(t *testing.T) {
	r := New[int](5)
	if r.Cap() != 5 {
		t.Fatalf("expected Cap=5, got %d", r.Cap())
	}
}

// 2. TestPush_Pop_Order — FIFO order
func TestPush_Pop_Order(t *testing.T) {
	r := New[int](4)
	for i := 1; i <= 4; i++ {
		if err := r.Push(i); err != nil {
			t.Fatalf("unexpected error on Push(%d): %v", i, err)
		}
	}
	for i := 1; i <= 4; i++ {
		v, err := r.Pop()
		if err != nil {
			t.Fatalf("unexpected error on Pop: %v", err)
		}
		if v != i {
			t.Fatalf("expected %d, got %d", i, v)
		}
	}
}

// 3. TestPush_Full_StrictMode — returns ErrFull
func TestPush_Full_StrictMode(t *testing.T) {
	r := New[int](2)
	_ = r.Push(1)
	_ = r.Push(2)
	err := r.Push(3)
	if err != ErrFull {
		t.Fatalf("expected ErrFull, got %v", err)
	}
}

// 4. TestPush_Full_OverwriteMode — oldest overwritten
func TestPush_Full_OverwriteMode(t *testing.T) {
	r := NewOverwrite[int](3)
	_ = r.Push(1)
	_ = r.Push(2)
	_ = r.Push(3)
	// Buffer full: [1, 2, 3]
	_ = r.Push(4) // overwrites 1 → [2, 3, 4]
	v, err := r.Pop()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != 2 {
		t.Fatalf("expected 2 (oldest after overwrite), got %d", v)
	}
}

// 5. TestPop_Empty — returns ErrEmpty
func TestPop_Empty(t *testing.T) {
	r := New[int](3)
	_, err := r.Pop()
	if err != ErrEmpty {
		t.Fatalf("expected ErrEmpty, got %v", err)
	}
}

// 6. TestPeek_Empty — returns ErrEmpty
func TestPeek_Empty(t *testing.T) {
	r := New[string](2)
	_, err := r.Peek()
	if err != ErrEmpty {
		t.Fatalf("expected ErrEmpty, got %v", err)
	}
}

// 7. TestPeek — returns oldest without removing
func TestPeek(t *testing.T) {
	r := New[int](3)
	_ = r.Push(10)
	_ = r.Push(20)
	v, err := r.Peek()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != 10 {
		t.Fatalf("expected 10, got %d", v)
	}
	if r.Len() != 2 {
		t.Fatalf("Peek should not remove element; expected Len=2, got %d", r.Len())
	}
}

// 8. TestPeekLast — returns newest without removing
func TestPeekLast(t *testing.T) {
	r := New[int](3)
	_ = r.Push(10)
	_ = r.Push(20)
	_ = r.Push(30)
	v, err := r.PeekLast()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != 30 {
		t.Fatalf("expected 30, got %d", v)
	}
	if r.Len() != 3 {
		t.Fatalf("PeekLast should not remove element; expected Len=3, got %d", r.Len())
	}
}

// 9. TestLen_Empty — zero initially
func TestLen_Empty(t *testing.T) {
	r := New[float64](5)
	if r.Len() != 0 {
		t.Fatalf("expected Len=0, got %d", r.Len())
	}
}

// 10. TestLen_AfterOps — correct after push/pop
func TestLen_AfterOps(t *testing.T) {
	r := New[int](5)
	_ = r.Push(1)
	_ = r.Push(2)
	_ = r.Push(3)
	if r.Len() != 3 {
		t.Fatalf("expected Len=3, got %d", r.Len())
	}
	_, _ = r.Pop()
	if r.Len() != 2 {
		t.Fatalf("expected Len=2 after Pop, got %d", r.Len())
	}
}

// 11. TestIsEmpty_True — empty buffer
func TestIsEmpty_True(t *testing.T) {
	r := New[int](3)
	if !r.IsEmpty() {
		t.Fatal("expected IsEmpty=true")
	}
}

// 12. TestIsEmpty_False — after push
func TestIsEmpty_False(t *testing.T) {
	r := New[int](3)
	_ = r.Push(1)
	if r.IsEmpty() {
		t.Fatal("expected IsEmpty=false after Push")
	}
}

// 13. TestIsFull_True — after filling
func TestIsFull_True(t *testing.T) {
	r := New[int](3)
	_ = r.Push(1)
	_ = r.Push(2)
	_ = r.Push(3)
	if !r.IsFull() {
		t.Fatal("expected IsFull=true")
	}
}

// 14. TestIsFull_False — not full
func TestIsFull_False(t *testing.T) {
	r := New[int](3)
	_ = r.Push(1)
	if r.IsFull() {
		t.Fatal("expected IsFull=false when not full")
	}
}

// 15. TestClear — all elements gone
func TestClear(t *testing.T) {
	r := New[int](3)
	_ = r.Push(1)
	_ = r.Push(2)
	r.Clear()
	if r.Len() != 0 {
		t.Fatalf("expected Len=0 after Clear, got %d", r.Len())
	}
	if !r.IsEmpty() {
		t.Fatal("expected IsEmpty=true after Clear")
	}
	// Should be able to push again
	if err := r.Push(99); err != nil {
		t.Fatalf("unexpected error after Clear: %v", err)
	}
}

// 16. TestSlice — correct FIFO order
func TestSlice(t *testing.T) {
	r := New[int](5)
	_ = r.Push(1)
	_ = r.Push(2)
	_ = r.Push(3)
	s := r.Slice()
	expected := []int{1, 2, 3}
	if len(s) != len(expected) {
		t.Fatalf("expected len=%d, got %d", len(expected), len(s))
	}
	for i, v := range expected {
		if s[i] != v {
			t.Fatalf("at index %d: expected %d, got %d", i, v, s[i])
		}
	}
}

// 17. TestSlice_Wrapped — correct when head > 0 (buffer has wrapped)
func TestSlice_Wrapped(t *testing.T) {
	r := New[int](3)
	_ = r.Push(1)
	_ = r.Push(2)
	_ = r.Push(3)
	_, _ = r.Pop() // removes 1, head=1
	_ = r.Push(4)  // tail wraps to 1, buffer = [4,2,3] with head=1
	// FIFO order: 2, 3, 4
	s := r.Slice()
	expected := []int{2, 3, 4}
	if len(s) != len(expected) {
		t.Fatalf("expected len=%d, got %d", len(expected), len(s))
	}
	for i, v := range expected {
		if s[i] != v {
			t.Fatalf("at index %d: expected %d, got %d", i, v, s[i])
		}
	}
}

// 18. TestEach_StopsOnFalse — fn returning false stops iteration
func TestEach_StopsOnFalse(t *testing.T) {
	r := New[int](5)
	for i := 1; i <= 5; i++ {
		_ = r.Push(i)
	}
	count := 0
	r.Each(func(v int) bool {
		count++
		return v < 3 // stop after visiting 3
	})
	if count != 3 {
		t.Fatalf("expected Each to visit 3 elements before stopping, visited %d", count)
	}
}

// 19. TestOverwrite_Order — after overwrite, head advances correctly
func TestOverwrite_Order(t *testing.T) {
	r := NewOverwrite[int](3)
	_ = r.Push(1)
	_ = r.Push(2)
	_ = r.Push(3)
	_ = r.Push(4) // overwrites 1
	_ = r.Push(5) // overwrites 2
	// Should have: [3, 4, 5]
	s := r.Slice()
	expected := []int{3, 4, 5}
	if len(s) != len(expected) {
		t.Fatalf("expected len=%d, got %d", len(expected), len(s))
	}
	for i, v := range expected {
		if s[i] != v {
			t.Fatalf("at index %d: expected %d, got %d", i, v, s[i])
		}
	}
}

// 20. TestNew_PanicsOnZeroCapacity — New(0) panics
func TestNew_PanicsOnZeroCapacity(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on New(0)")
		}
	}()
	New[int](0)
}
