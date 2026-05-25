package heap

import (
	"math/rand"
	"sort"
	"testing"
)

// TestMinHeap_Push_Pop — min element comes out first
func TestMinHeap_Push_Pop(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	h.Push(5)
	h.Push(2)
	h.Push(8)
	h.Push(1)
	h.Push(4)

	if got := h.Pop(); got != 1 {
		t.Fatalf("expected 1, got %d", got)
	}
	if got := h.Pop(); got != 2 {
		t.Fatalf("expected 2, got %d", got)
	}
}

// TestMaxHeap_Push_Pop — max element comes out first
func TestMaxHeap_Push_Pop(t *testing.T) {
	h := New(func(a, b int) bool { return a > b })
	h.Push(5)
	h.Push(2)
	h.Push(8)
	h.Push(1)
	h.Push(4)

	if got := h.Pop(); got != 8 {
		t.Fatalf("expected 8, got %d", got)
	}
	if got := h.Pop(); got != 5 {
		t.Fatalf("expected 5, got %d", got)
	}
}

// TestPeek — doesn't remove element
func TestPeek(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	h.Push(3)
	h.Push(1)
	h.Push(2)

	if got := h.Peek(); got != 1 {
		t.Fatalf("expected 1, got %d", got)
	}
	if h.Len() != 3 {
		t.Fatalf("Peek should not remove element, len=%d", h.Len())
	}
}

// TestLen — tracks count
func TestLen(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	if h.Len() != 0 {
		t.Fatalf("expected 0, got %d", h.Len())
	}
	h.Push(1)
	h.Push(2)
	if h.Len() != 2 {
		t.Fatalf("expected 2, got %d", h.Len())
	}
	h.Pop()
	if h.Len() != 1 {
		t.Fatalf("expected 1, got %d", h.Len())
	}
}

// TestIsEmpty — empty initially
func TestIsEmpty(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	if !h.IsEmpty() {
		t.Fatal("new heap should be empty")
	}
	h.Push(42)
	if h.IsEmpty() {
		t.Fatal("heap should not be empty after push")
	}
	h.Pop()
	if !h.IsEmpty() {
		t.Fatal("heap should be empty after popping last element")
	}
}

// TestClear — removes all
func TestClear(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	h.Push(1)
	h.Push(2)
	h.Push(3)
	h.Clear()
	if h.Len() != 0 {
		t.Fatalf("expected 0 after Clear, got %d", h.Len())
	}
	if !h.IsEmpty() {
		t.Fatal("heap should be empty after Clear")
	}
}

// TestOf_Heapify — pre-built heap returns elements in order
func TestOf_Heapify(t *testing.T) {
	h := Of(func(a, b int) bool { return a < b }, 5, 3, 8, 1, 4, 2, 7, 6)
	prev := h.Pop()
	for !h.IsEmpty() {
		cur := h.Pop()
		if cur < prev {
			t.Fatalf("out of order: %d came after %d", cur, prev)
		}
		prev = cur
	}
}

// TestOf_Empty — Of with no elements
func TestOf_Empty(t *testing.T) {
	h := Of(func(a, b int) bool { return a < b })
	if !h.IsEmpty() {
		t.Fatal("Of with no elements should be empty")
	}
}

// TestDrain — returns all in priority order
func TestDrain(t *testing.T) {
	h := Of(func(a, b int) bool { return a < b }, 4, 2, 7, 1, 9, 3)
	result := h.Drain()
	if len(result) != 6 {
		t.Fatalf("expected 6 elements, got %d", len(result))
	}
	for i := 1; i < len(result); i++ {
		if result[i] < result[i-1] {
			t.Fatalf("Drain not in order at index %d: %v", i, result)
		}
	}
	if !h.IsEmpty() {
		t.Fatal("heap should be empty after Drain")
	}
}

// TestPop_Panics_Empty — panic on empty pop
func TestPop_Panics_Empty(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on Pop from empty heap")
		}
	}()
	h.Pop()
}

// TestPeek_Panics_Empty — panic on empty peek
func TestPeek_Panics_Empty(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on Peek from empty heap")
		}
	}()
	h.Peek()
}

// TestTryPop_Empty — returns false
func TestTryPop_Empty(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	val, ok := h.TryPop()
	if ok {
		t.Fatal("expected false for TryPop on empty heap")
	}
	if val != 0 {
		t.Fatalf("expected zero value, got %d", val)
	}
}

// TestTryPeek_Empty — returns false
func TestTryPeek_Empty(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	val, ok := h.TryPeek()
	if ok {
		t.Fatal("expected false for TryPeek on empty heap")
	}
	if val != 0 {
		t.Fatalf("expected zero value, got %d", val)
	}
}

// TestTryPop_NonEmpty — returns element and true
func TestTryPop_NonEmpty(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	h.Push(7)
	val, ok := h.TryPop()
	if !ok {
		t.Fatal("expected true for TryPop on non-empty heap")
	}
	if val != 7 {
		t.Fatalf("expected 7, got %d", val)
	}
	if !h.IsEmpty() {
		t.Fatal("heap should be empty after TryPop")
	}
}

// TestPushPop — push then pop
func TestPushPop(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	h.Push(5)
	h.Push(3)
	h.Push(7)

	// PushPop(10): heap min is 3, 10 > 3, so 3 should come out
	got := h.PushPop(10)
	if got != 3 {
		t.Fatalf("expected 3, got %d", got)
	}
	if h.Len() != 3 {
		t.Fatalf("expected len 3 after PushPop, got %d", h.Len())
	}
}

// TestPushPop_BetterElement — when pushed element wins
func TestPushPop_BetterElement(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	h.Push(5)
	h.Push(3)
	h.Push(7)

	// PushPop(1): 1 < 3 (current min), so 1 should come out immediately
	got := h.PushPop(1)
	if got != 1 {
		t.Fatalf("expected 1 (pushed element wins), got %d", got)
	}
	if h.Len() != 3 {
		t.Fatalf("expected len 3 after PushPop, got %d", h.Len())
	}
}

// TestPopPush — replace root
func TestPopPush(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	h.Push(5)
	h.Push(3)
	h.Push(7)

	// PopPush(10): pop min (3), push 10
	got := h.PopPush(10)
	if got != 3 {
		t.Fatalf("expected 3 (old root), got %d", got)
	}
	// new min should be 5
	if peek := h.Peek(); peek != 5 {
		t.Fatalf("expected new min 5, got %d", peek)
	}
}

// TestPopPush_Panics_Empty — panic if empty
func TestPopPush_Panics_Empty(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on PopPush from empty heap")
		}
	}()
	h.PopPush(42)
}

// TestMinInt — MinInt convenience constructor
func TestMinInt(t *testing.T) {
	h := MinInt()
	h.Push(9)
	h.Push(1)
	h.Push(5)
	if got := h.Pop(); got != 1 {
		t.Fatalf("MinInt: expected 1, got %d", got)
	}
}

// TestMaxInt — MaxInt convenience constructor
func TestMaxInt(t *testing.T) {
	h := MaxInt()
	h.Push(9)
	h.Push(1)
	h.Push(5)
	if got := h.Pop(); got != 9 {
		t.Fatalf("MaxInt: expected 9, got %d", got)
	}
}

// TestHeap_ManyElements — sort 1000 random ints via heap
func TestHeap_ManyElements(t *testing.T) {
	const n = 1000
	data := make([]int, n)
	for i := range data {
		data[i] = rand.Intn(100000)
	}

	h := Of(func(a, b int) bool { return a < b }, data...)
	result := h.Drain()

	if len(result) != n {
		t.Fatalf("expected %d elements, got %d", n, len(result))
	}

	sorted := make([]int, n)
	copy(sorted, data)
	sort.Ints(sorted)

	for i := range result {
		if result[i] != sorted[i] {
			t.Fatalf("mismatch at index %d: heap=%d, sorted=%d", i, result[i], sorted[i])
		}
	}
}

// TestHeap_CustomStruct — heap of structs sorted by field
func TestHeap_CustomStruct(t *testing.T) {
	type Task struct {
		Priority int
		Name     string
	}

	h := New(func(a, b Task) bool { return a.Priority < b.Priority })
	h.Push(Task{Priority: 5, Name: "low"})
	h.Push(Task{Priority: 1, Name: "urgent"})
	h.Push(Task{Priority: 3, Name: "medium"})
	h.Push(Task{Priority: 2, Name: "high"})

	expected := []string{"urgent", "high", "medium", "low"}
	for _, want := range expected {
		got := h.Pop()
		if got.Name != want {
			t.Fatalf("expected task %q, got %q (priority %d)", want, got.Name, got.Priority)
		}
	}
}
