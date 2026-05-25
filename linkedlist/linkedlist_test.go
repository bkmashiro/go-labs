package linkedlist

import (
	"testing"
)

// TestNew_Empty verifies a new list is empty.
func TestNew_Empty(t *testing.T) {
	l := New[int]()
	if l.Len() != 0 {
		t.Fatalf("expected Len 0, got %d", l.Len())
	}
	if !l.IsEmpty() {
		t.Fatal("expected IsEmpty true")
	}
}

// TestPushFront verifies elements are pushed to the front.
func TestPushFront(t *testing.T) {
	l := New[int]()
	l.PushFront(1)
	l.PushFront(2)
	l.PushFront(3)
	got := l.Collect()
	want := []int{3, 2, 1}
	assertSliceEqual(t, want, got)
}

// TestPushBack verifies elements are pushed to the back.
func TestPushBack(t *testing.T) {
	l := New[int]()
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	got := l.Collect()
	want := []int{1, 2, 3}
	assertSliceEqual(t, want, got)
}

// TestPopFront removes from the front.
func TestPopFront(t *testing.T) {
	l := Of(10, 20, 30)
	v, ok := l.PopFront()
	if !ok || v != 10 {
		t.Fatalf("expected (10, true), got (%v, %v)", v, ok)
	}
	if l.Len() != 2 {
		t.Fatalf("expected Len 2, got %d", l.Len())
	}
}

// TestPopFront_Empty returns false on empty list.
func TestPopFront_Empty(t *testing.T) {
	l := New[string]()
	v, ok := l.PopFront()
	if ok {
		t.Fatalf("expected false, got true with value %q", v)
	}
}

// TestPopBack removes from the back.
func TestPopBack(t *testing.T) {
	l := Of(10, 20, 30)
	v, ok := l.PopBack()
	if !ok || v != 30 {
		t.Fatalf("expected (30, true), got (%v, %v)", v, ok)
	}
	if l.Len() != 2 {
		t.Fatalf("expected Len 2, got %d", l.Len())
	}
}

// TestPopBack_Empty returns false on empty list.
func TestPopBack_Empty(t *testing.T) {
	l := New[float64]()
	v, ok := l.PopBack()
	if ok {
		t.Fatalf("expected false, got true with value %v", v)
	}
}

// TestFront peeks at the front without removing.
func TestFront(t *testing.T) {
	l := Of(5, 6, 7)
	nd, ok := l.Front()
	if !ok {
		t.Fatal("expected ok=true")
	}
	if nd.Value != 5 {
		t.Fatalf("expected Value 5, got %d", nd.Value)
	}
	if l.Len() != 3 {
		t.Fatal("Front should not remove element")
	}
	// empty list
	l2 := New[int]()
	_, ok2 := l2.Front()
	if ok2 {
		t.Fatal("expected ok=false on empty list")
	}
}

// TestBack peeks at the back without removing.
func TestBack(t *testing.T) {
	l := Of(5, 6, 7)
	nd, ok := l.Back()
	if !ok {
		t.Fatal("expected ok=true")
	}
	if nd.Value != 7 {
		t.Fatalf("expected Value 7, got %d", nd.Value)
	}
	if l.Len() != 3 {
		t.Fatal("Back should not remove element")
	}
	// empty list
	l2 := New[int]()
	_, ok2 := l2.Back()
	if ok2 {
		t.Fatal("expected ok=false on empty list")
	}
}

// TestLen verifies Len tracks correctly.
func TestLen(t *testing.T) {
	l := New[int]()
	if l.Len() != 0 {
		t.Fatalf("want 0, got %d", l.Len())
	}
	l.PushBack(1)
	l.PushBack(2)
	if l.Len() != 2 {
		t.Fatalf("want 2, got %d", l.Len())
	}
	l.PopFront()
	if l.Len() != 1 {
		t.Fatalf("want 1, got %d", l.Len())
	}
}

// TestIsEmpty checks IsEmpty.
func TestIsEmpty(t *testing.T) {
	l := New[int]()
	if !l.IsEmpty() {
		t.Fatal("expected empty")
	}
	l.PushBack(42)
	if l.IsEmpty() {
		t.Fatal("expected not empty")
	}
	l.PopBack()
	if !l.IsEmpty() {
		t.Fatal("expected empty after pop")
	}
}

// TestClear empties the list.
func TestClear(t *testing.T) {
	l := Of(1, 2, 3, 4, 5)
	l.Clear()
	if l.Len() != 0 {
		t.Fatalf("expected Len 0, got %d", l.Len())
	}
	if !l.IsEmpty() {
		t.Fatal("expected IsEmpty true")
	}
	// should be usable after clear
	l.PushBack(99)
	if l.Len() != 1 {
		t.Fatalf("expected Len 1 after push post-clear, got %d", l.Len())
	}
}

// TestOf builds a list from elements.
func TestOf(t *testing.T) {
	l := Of("a", "b", "c")
	assertSliceEqual(t, []string{"a", "b", "c"}, l.Collect())
}

// TestInsertBefore inserts before a given node.
func TestInsertBefore(t *testing.T) {
	l := Of(1, 3)
	nd, _ := l.Back() // node with value 3
	l.InsertBefore(nd, 2)
	assertSliceEqual(t, []int{1, 2, 3}, l.Collect())
	if l.Len() != 3 {
		t.Fatalf("expected Len 3, got %d", l.Len())
	}
}

// TestInsertAfter inserts after a given node.
func TestInsertAfter(t *testing.T) {
	l := Of(1, 3)
	nd, _ := l.Front() // node with value 1
	l.InsertAfter(nd, 2)
	assertSliceEqual(t, []int{1, 2, 3}, l.Collect())
	if l.Len() != 3 {
		t.Fatalf("expected Len 3, got %d", l.Len())
	}
}

// TestRemove removes a specific node.
func TestRemove(t *testing.T) {
	l := Of(1, 2, 3)
	nd, _ := l.Front() // node with value 1
	nxt := nd.Next()   // node with value 2
	l.Remove(nxt)
	assertSliceEqual(t, []int{1, 3}, l.Collect())
	if l.Len() != 2 {
		t.Fatalf("expected Len 2, got %d", l.Len())
	}
}

// TestEach iterates all elements.
func TestEach(t *testing.T) {
	l := Of(1, 2, 3, 4)
	var got []int
	l.Each(func(v int) bool {
		got = append(got, v)
		return true
	})
	assertSliceEqual(t, []int{1, 2, 3, 4}, got)
}

// TestEach_StopsEarly stops when fn returns false.
func TestEach_StopsEarly(t *testing.T) {
	l := Of(1, 2, 3, 4, 5)
	var got []int
	l.Each(func(v int) bool {
		got = append(got, v)
		return v < 3 // stop after 3
	})
	assertSliceEqual(t, []int{1, 2, 3}, got)
}

// TestCollect returns all values as a slice.
func TestCollect(t *testing.T) {
	l := Of(10, 20, 30)
	got := l.Collect()
	assertSliceEqual(t, []int{10, 20, 30}, got)
}

// TestReverse reverses the list in-place.
func TestReverse(t *testing.T) {
	l := Of(1, 2, 3, 4, 5)
	l.Reverse()
	assertSliceEqual(t, []int{5, 4, 3, 2, 1}, l.Collect())

	// single element — no panic
	l2 := Of(42)
	l2.Reverse()
	assertSliceEqual(t, []int{42}, l2.Collect())

	// empty — no panic
	l3 := New[int]()
	l3.Reverse()
	if !l3.IsEmpty() {
		t.Fatal("empty list should stay empty after Reverse")
	}
}

// TestNodeNavigation walks Next/Prev through the list.
func TestNodeNavigation(t *testing.T) {
	l := Of(10, 20, 30)
	front, _ := l.Front()

	// walk forward
	if front.Value != 10 {
		t.Fatalf("expected 10, got %d", front.Value)
	}
	mid := front.Next()
	if mid == nil || mid.Value != 20 {
		t.Fatalf("expected 20, got %v", mid)
	}
	last := mid.Next()
	if last == nil || last.Value != 30 {
		t.Fatalf("expected 30, got %v", last)
	}
	if last.Next() != nil {
		t.Fatal("Next() of last should be nil")
	}

	// walk backward
	if last.Prev().Value != 20 {
		t.Fatalf("expected 20 going back, got %d", last.Prev().Value)
	}
	if mid.Prev().Value != 10 {
		t.Fatalf("expected 10 going back, got %d", mid.Prev().Value)
	}
	if front.Prev() != nil {
		t.Fatal("Prev() of first should be nil")
	}
}

// TestMixedOps verifies push/pop mix preserves correct order.
func TestMixedOps(t *testing.T) {
	l := New[int]()
	l.PushBack(1)
	l.PushBack(2)
	l.PushFront(0)
	// list: 0 1 2
	assertSliceEqual(t, []int{0, 1, 2}, l.Collect())

	v, _ := l.PopFront()
	if v != 0 {
		t.Fatalf("expected 0, got %d", v)
	}
	// list: 1 2
	l.PushBack(3)
	// list: 1 2 3
	v2, _ := l.PopBack()
	if v2 != 3 {
		t.Fatalf("expected 3, got %d", v2)
	}
	// list: 1 2
	l.PushFront(99)
	// list: 99 1 2
	assertSliceEqual(t, []int{99, 1, 2}, l.Collect())
	if l.Len() != 3 {
		t.Fatalf("expected Len 3, got %d", l.Len())
	}
}

// assertSliceEqual is a test helper comparing two slices.
func assertSliceEqual[T comparable](t *testing.T, want, got []T) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("length mismatch: want %v, got %v", want, got)
	}
	for i := range want {
		if want[i] != got[i] {
			t.Fatalf("mismatch at index %d: want %v, got %v (full: want %v, got %v)", i, want[i], got[i], want, got)
		}
	}
}
