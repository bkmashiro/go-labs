package set_test

import (
	"sort"
	"testing"

	"github.com/bkmashiro/go-labs/set"
)

// sortedInts is a helper to sort Members() for deterministic comparison.
func sortedInts(s *set.Set[int]) []int {
	m := s.Members()
	sort.Ints(m)
	return m
}

// TestNew_Empty verifies that New returns an empty set.
func TestNew_Empty(t *testing.T) {
	s := set.New[int]()
	if !s.IsEmpty() {
		t.Fatal("expected new set to be empty")
	}
	if s.Len() != 0 {
		t.Fatalf("expected Len 0, got %d", s.Len())
	}
}

// TestOf verifies that Of creates a set with the given elements.
func TestOf(t *testing.T) {
	s := set.Of(1, 2, 3)
	if s.Len() != 3 {
		t.Fatalf("expected Len 3, got %d", s.Len())
	}
	for _, v := range []int{1, 2, 3} {
		if !s.Has(v) {
			t.Errorf("expected Has(%d) to be true", v)
		}
	}
}

// TestAdd verifies that Add inserts elements and ignores duplicates.
func TestAdd(t *testing.T) {
	s := set.New[string]()
	s.Add("a", "b", "a")
	if s.Len() != 2 {
		t.Fatalf("expected Len 2 after adding duplicates, got %d", s.Len())
	}
	if !s.Has("a") || !s.Has("b") {
		t.Fatal("expected both 'a' and 'b' to be present")
	}
}

// TestRemove verifies that Remove deletes elements (and ignores missing ones).
func TestRemove(t *testing.T) {
	s := set.Of(1, 2, 3)
	s.Remove(2, 99) // 99 doesn't exist, should not panic
	if s.Has(2) {
		t.Fatal("expected 2 to be removed")
	}
	if s.Len() != 2 {
		t.Fatalf("expected Len 2, got %d", s.Len())
	}
}

// TestHas verifies membership reporting.
func TestHas(t *testing.T) {
	s := set.Of(10, 20)
	if !s.Has(10) {
		t.Fatal("expected Has(10) true")
	}
	if s.Has(30) {
		t.Fatal("expected Has(30) false")
	}
}

// TestLen verifies element count.
func TestLen(t *testing.T) {
	s := set.Of(1, 2, 3, 4)
	if s.Len() != 4 {
		t.Fatalf("expected 4, got %d", s.Len())
	}
}

// TestIsEmpty verifies empty detection.
func TestIsEmpty(t *testing.T) {
	s := set.New[int]()
	if !s.IsEmpty() {
		t.Fatal("expected empty")
	}
	s.Add(1)
	if s.IsEmpty() {
		t.Fatal("expected not empty after Add")
	}
}

// TestClear verifies that Clear removes all elements.
func TestClear(t *testing.T) {
	s := set.Of(1, 2, 3)
	s.Clear()
	if !s.IsEmpty() {
		t.Fatal("expected empty after Clear")
	}
	if s.Len() != 0 {
		t.Fatalf("expected Len 0 after Clear, got %d", s.Len())
	}
}

// TestMembers verifies that Members returns all elements.
func TestMembers(t *testing.T) {
	s := set.Of(3, 1, 2)
	got := sortedInts(s)
	want := []int{1, 2, 3}
	for i, v := range want {
		if got[i] != v {
			t.Fatalf("Members mismatch at index %d: got %d want %d", i, got[i], v)
		}
	}
}

// TestEach_StopsOnFalse verifies early termination in Each.
func TestEach_StopsOnFalse(t *testing.T) {
	s := set.Of(1, 2, 3, 4, 5)
	count := 0
	s.Each(func(v int) bool {
		count++
		return count < 3 // stop after 3 iterations
	})
	if count != 3 {
		t.Fatalf("expected Each to stop after 3 calls, got %d", count)
	}
}

// TestClone verifies that Clone produces an independent copy.
func TestClone(t *testing.T) {
	s := set.Of(1, 2, 3)
	c := s.Clone()

	// Verify same contents.
	if !s.Equal(c) {
		t.Fatal("clone should equal original")
	}

	// Modify clone — original must be unaffected.
	c.Add(4)
	if s.Has(4) {
		t.Fatal("original should not be affected by changes to clone")
	}

	// Modify original — clone must be unaffected.
	s.Remove(1)
	if !c.Has(1) {
		t.Fatal("clone should not be affected by changes to original")
	}
}

// TestUnion verifies that Union contains all elements from both sets.
func TestUnion(t *testing.T) {
	a := set.Of(1, 2, 3)
	b := set.Of(3, 4, 5)
	u := a.Union(b)

	got := sortedInts(u)
	want := []int{1, 2, 3, 4, 5}
	if len(got) != len(want) {
		t.Fatalf("Union Len: got %d want %d", len(got), len(want))
	}
	for i, v := range want {
		if got[i] != v {
			t.Fatalf("Union mismatch at index %d: got %d want %d", i, got[i], v)
		}
	}
}

// TestIntersect verifies that Intersect contains only shared elements.
func TestIntersect(t *testing.T) {
	a := set.Of(1, 2, 3)
	b := set.Of(2, 3, 4)
	inter := a.Intersect(b)

	got := sortedInts(inter)
	want := []int{2, 3}
	if len(got) != len(want) {
		t.Fatalf("Intersect Len: got %d want %d", len(got), len(want))
	}
	for i, v := range want {
		if got[i] != v {
			t.Fatalf("Intersect mismatch at index %d: got %d want %d", i, got[i], v)
		}
	}
}

// TestDifference verifies that Difference returns elements in s but not other.
func TestDifference(t *testing.T) {
	a := set.Of(1, 2, 3, 4)
	b := set.Of(3, 4, 5)
	diff := a.Difference(b)

	got := sortedInts(diff)
	want := []int{1, 2}
	if len(got) != len(want) {
		t.Fatalf("Difference Len: got %d want %d", len(got), len(want))
	}
	for i, v := range want {
		if got[i] != v {
			t.Fatalf("Difference mismatch at index %d: got %d want %d", i, got[i], v)
		}
	}
}

// TestSymmetricDifference verifies elements in exactly one set.
func TestSymmetricDifference(t *testing.T) {
	a := set.Of(1, 2, 3)
	b := set.Of(2, 3, 4)
	sd := a.SymmetricDifference(b)

	got := sortedInts(sd)
	want := []int{1, 4}
	if len(got) != len(want) {
		t.Fatalf("SymmetricDifference Len: got %d want %d", len(got), len(want))
	}
	for i, v := range want {
		if got[i] != v {
			t.Fatalf("SymmetricDifference mismatch at index %d: got %d want %d", i, got[i], v)
		}
	}
}

// TestIsSubsetOf_True verifies a proper subset.
func TestIsSubsetOf_True(t *testing.T) {
	sub := set.Of(1, 2)
	sup := set.Of(1, 2, 3)
	if !sub.IsSubsetOf(sup) {
		t.Fatal("expected {1,2} to be a subset of {1,2,3}")
	}
	// A set is a subset of itself.
	if !sup.IsSubsetOf(sup) {
		t.Fatal("expected a set to be a subset of itself")
	}
}

// TestIsSubsetOf_False verifies a non-subset.
func TestIsSubsetOf_False(t *testing.T) {
	a := set.Of(1, 2, 4)
	b := set.Of(1, 2, 3)
	if a.IsSubsetOf(b) {
		t.Fatal("expected {1,2,4} to NOT be a subset of {1,2,3}")
	}
}

// TestIsSupersetOf verifies superset check.
func TestIsSupersetOf(t *testing.T) {
	sup := set.Of(1, 2, 3)
	sub := set.Of(1, 2)
	if !sup.IsSupersetOf(sub) {
		t.Fatal("expected {1,2,3} to be a superset of {1,2}")
	}
	if sub.IsSupersetOf(sup) {
		t.Fatal("expected {1,2} to NOT be a superset of {1,2,3}")
	}
}

// TestIsDisjoint_True verifies sets with no common elements.
func TestIsDisjoint_True(t *testing.T) {
	a := set.Of(1, 2, 3)
	b := set.Of(4, 5, 6)
	if !a.IsDisjoint(b) {
		t.Fatal("expected {1,2,3} and {4,5,6} to be disjoint")
	}
}

// TestIsDisjoint_False verifies sets that share elements.
func TestIsDisjoint_False(t *testing.T) {
	a := set.Of(1, 2, 3)
	b := set.Of(3, 4, 5)
	if a.IsDisjoint(b) {
		t.Fatal("expected {1,2,3} and {3,4,5} to NOT be disjoint")
	}
}

// TestEqual_True verifies that sets with the same elements are equal.
func TestEqual_True(t *testing.T) {
	a := set.Of(1, 2, 3)
	b := set.Of(3, 1, 2)
	if !a.Equal(b) {
		t.Fatal("expected {1,2,3} and {3,1,2} to be equal")
	}
	c := set.Of(1, 2)
	if a.Equal(c) {
		t.Fatal("expected {1,2,3} and {1,2} to NOT be equal")
	}
}

// TestPop verifies that Pop removes and returns an element, and returns false when empty.
func TestPop(t *testing.T) {
	s := set.Of(42)
	v, ok := s.Pop()
	if !ok {
		t.Fatal("expected Pop to return ok=true on non-empty set")
	}
	if v != 42 {
		t.Fatalf("expected popped value 42, got %d", v)
	}
	if !s.IsEmpty() {
		t.Fatal("expected set to be empty after popping last element")
	}

	// Pop from empty set.
	_, ok = s.Pop()
	if ok {
		t.Fatal("expected Pop to return ok=false on empty set")
	}
}
