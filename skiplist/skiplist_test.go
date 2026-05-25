package skiplist

import (
	"cmp"
	"slices"
	"testing"
)

func intCmp(a, b int) int {
	return cmp.Compare(a, b)
}

func newIntList() *SkipList[int, string] {
	return New[int, string](intCmp)
}

// 1. TestNew_Empty — new list is empty
func TestNew_Empty(t *testing.T) {
	sl := newIntList()
	if !sl.IsEmpty() {
		t.Fatal("expected empty list")
	}
	if sl.Len() != 0 {
		t.Fatalf("expected length 0, got %d", sl.Len())
	}
}

// 2. TestSet_Get — set and get
func TestSet_Get(t *testing.T) {
	sl := newIntList()
	sl.Set(1, "one")
	v, ok := sl.Get(1)
	if !ok {
		t.Fatal("expected key to exist")
	}
	if v != "one" {
		t.Fatalf("expected 'one', got %q", v)
	}
}

// 3. TestSet_Update — update existing key
func TestSet_Update(t *testing.T) {
	sl := newIntList()
	sl.Set(1, "one")
	sl.Set(1, "uno")
	v, ok := sl.Get(1)
	if !ok {
		t.Fatal("expected key to exist")
	}
	if v != "uno" {
		t.Fatalf("expected 'uno', got %q", v)
	}
	if sl.Len() != 1 {
		t.Fatalf("expected length 1, got %d", sl.Len())
	}
}

// 4. TestGet_Absent — missing key
func TestGet_Absent(t *testing.T) {
	sl := newIntList()
	_, ok := sl.Get(42)
	if ok {
		t.Fatal("expected key to be absent")
	}
}

// 5. TestDelete_Existing — returns true, gone
func TestDelete_Existing(t *testing.T) {
	sl := newIntList()
	sl.Set(5, "five")
	deleted := sl.Delete(5)
	if !deleted {
		t.Fatal("expected Delete to return true")
	}
	if sl.Has(5) {
		t.Fatal("expected key to be gone after delete")
	}
	if sl.Len() != 0 {
		t.Fatalf("expected length 0, got %d", sl.Len())
	}
}

// 6. TestDelete_Absent — returns false
func TestDelete_Absent(t *testing.T) {
	sl := newIntList()
	deleted := sl.Delete(99)
	if deleted {
		t.Fatal("expected Delete to return false for absent key")
	}
}

// 7. TestHas — presence check
func TestHas(t *testing.T) {
	sl := newIntList()
	sl.Set(10, "ten")
	if !sl.Has(10) {
		t.Fatal("expected Has to return true for existing key")
	}
	if sl.Has(11) {
		t.Fatal("expected Has to return false for missing key")
	}
}

// 8. TestLen — count tracks correctly
func TestLen(t *testing.T) {
	sl := newIntList()
	if sl.Len() != 0 {
		t.Fatalf("expected 0, got %d", sl.Len())
	}
	sl.Set(1, "a")
	sl.Set(2, "b")
	sl.Set(3, "c")
	if sl.Len() != 3 {
		t.Fatalf("expected 3, got %d", sl.Len())
	}
	sl.Delete(2)
	if sl.Len() != 2 {
		t.Fatalf("expected 2, got %d", sl.Len())
	}
	sl.Set(1, "updated") // update, not insert
	if sl.Len() != 2 {
		t.Fatalf("expected 2 after update, got %d", sl.Len())
	}
}

// 9. TestIsEmpty — empty initially
func TestIsEmpty(t *testing.T) {
	sl := newIntList()
	if !sl.IsEmpty() {
		t.Fatal("new list should be empty")
	}
	sl.Set(1, "a")
	if sl.IsEmpty() {
		t.Fatal("non-empty list should not be empty")
	}
	sl.Delete(1)
	if !sl.IsEmpty() {
		t.Fatal("list should be empty after deleting only element")
	}
}

// 10. TestMin_Empty — false on empty
func TestMin_Empty(t *testing.T) {
	sl := newIntList()
	_, _, ok := sl.Min()
	if ok {
		t.Fatal("expected Min to return false on empty list")
	}
}

// 11. TestMax_Empty — false on empty
func TestMax_Empty(t *testing.T) {
	sl := newIntList()
	_, _, ok := sl.Max()
	if ok {
		t.Fatal("expected Max to return false on empty list")
	}
}

// 12. TestMin — minimum key
func TestMin(t *testing.T) {
	sl := newIntList()
	sl.Set(5, "five")
	sl.Set(3, "three")
	sl.Set(8, "eight")
	k, v, ok := sl.Min()
	if !ok {
		t.Fatal("expected Min to return true")
	}
	if k != 3 {
		t.Fatalf("expected min key 3, got %d", k)
	}
	if v != "three" {
		t.Fatalf("expected min value 'three', got %q", v)
	}
}

// 13. TestMax — maximum key
func TestMax(t *testing.T) {
	sl := newIntList()
	sl.Set(5, "five")
	sl.Set(3, "three")
	sl.Set(8, "eight")
	k, v, ok := sl.Max()
	if !ok {
		t.Fatal("expected Max to return true")
	}
	if k != 8 {
		t.Fatalf("expected max key 8, got %d", k)
	}
	if v != "eight" {
		t.Fatalf("expected max value 'eight', got %q", v)
	}
}

// 14. TestKeys_Sorted — keys in ascending order
func TestKeys_Sorted(t *testing.T) {
	sl := newIntList()
	inputs := []int{7, 2, 9, 1, 5, 3}
	for _, k := range inputs {
		sl.Set(k, "v")
	}
	keys := sl.Keys()
	if !slices.IsSorted(keys) {
		t.Fatalf("keys not sorted: %v", keys)
	}
	if len(keys) != len(inputs) {
		t.Fatalf("expected %d keys, got %d", len(inputs), len(keys))
	}
}

// 15. TestValues_Sorted — values in key-ascending order
func TestValues_Sorted(t *testing.T) {
	sl := New[int, int](intCmp)
	pairs := [][2]int{{3, 30}, {1, 10}, {4, 40}, {2, 20}}
	for _, p := range pairs {
		sl.Set(p[0], p[1])
	}
	values := sl.Values()
	expected := []int{10, 20, 30, 40}
	for i, v := range values {
		if v != expected[i] {
			t.Fatalf("values[%d] = %d, want %d", i, v, expected[i])
		}
	}
}

// 16. TestEach_Order — ascending order iteration
func TestEach_Order(t *testing.T) {
	sl := newIntList()
	for _, k := range []int{5, 1, 9, 3, 7} {
		sl.Set(k, "v")
	}
	var got []int
	sl.Each(func(key int, value string) bool {
		got = append(got, key)
		return true
	})
	if !slices.IsSorted(got) {
		t.Fatalf("Each did not visit in sorted order: %v", got)
	}
	if len(got) != 5 {
		t.Fatalf("expected 5 elements, got %d", len(got))
	}
}

// 17. TestEach_StopsOnFalse — early termination
func TestEach_StopsOnFalse(t *testing.T) {
	sl := newIntList()
	for _, k := range []int{1, 2, 3, 4, 5} {
		sl.Set(k, "v")
	}
	count := 0
	sl.Each(func(key int, value string) bool {
		count++
		return count < 3 // stop after 3
	})
	if count != 3 {
		t.Fatalf("expected iteration to stop at 3, got %d", count)
	}
}

// 18. TestRange — range query inclusive
func TestRange(t *testing.T) {
	sl := newIntList()
	for _, k := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10} {
		sl.Set(k, "v")
	}
	var got []int
	sl.Range(3, 7, func(key int, value string) bool {
		got = append(got, key)
		return true
	})
	expected := []int{3, 4, 5, 6, 7}
	if len(got) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
	for i, v := range got {
		if v != expected[i] {
			t.Fatalf("got[%d] = %d, want %d", i, v, expected[i])
		}
	}
}

// 19. TestFloor — largest key <= target
func TestFloor(t *testing.T) {
	sl := newIntList()
	for _, k := range []int{1, 3, 5, 7, 9} {
		sl.Set(k, "v")
	}

	// exact match
	k, _, ok := sl.Floor(5)
	if !ok || k != 5 {
		t.Fatalf("Floor(5): expected 5, got %d, ok=%v", k, ok)
	}

	// between values
	k, _, ok = sl.Floor(6)
	if !ok || k != 5 {
		t.Fatalf("Floor(6): expected 5, got %d, ok=%v", k, ok)
	}

	// below all keys
	_, _, ok = sl.Floor(0)
	if ok {
		t.Fatal("Floor(0): expected false, got true")
	}

	// above all keys
	k, _, ok = sl.Floor(100)
	if !ok || k != 9 {
		t.Fatalf("Floor(100): expected 9, got %d, ok=%v", k, ok)
	}
}

// 20. TestCeiling — smallest key >= target
func TestCeiling(t *testing.T) {
	sl := newIntList()
	for _, k := range []int{1, 3, 5, 7, 9} {
		sl.Set(k, "v")
	}

	// exact match
	k, _, ok := sl.Ceiling(5)
	if !ok || k != 5 {
		t.Fatalf("Ceiling(5): expected 5, got %d, ok=%v", k, ok)
	}

	// between values
	k, _, ok = sl.Ceiling(4)
	if !ok || k != 5 {
		t.Fatalf("Ceiling(4): expected 5, got %d, ok=%v", k, ok)
	}

	// above all keys
	_, _, ok = sl.Ceiling(100)
	if ok {
		t.Fatal("Ceiling(100): expected false, got true")
	}

	// below all keys
	k, _, ok = sl.Ceiling(0)
	if !ok || k != 1 {
		t.Fatalf("Ceiling(0): expected 1, got %d, ok=%v", k, ok)
	}
}

// 21. TestLargeInsert — insert 1000 elements, verify sort order
func TestLargeInsert(t *testing.T) {
	sl := New[int, int](intCmp)
	// Insert in non-sequential order using a simple shuffle-like pattern
	n := 1000
	for i := 0; i < n; i++ {
		// interleave: insert even numbers first then odd, creating non-sorted inserts
		key := (i*37 + 13) % n
		sl.Set(key, key*2)
	}
	if sl.Len() != n {
		t.Fatalf("expected %d elements, got %d", n, sl.Len())
	}
	keys := sl.Keys()
	if !slices.IsSorted(keys) {
		t.Fatal("keys not in sorted order after large insert")
	}
	// verify values match keys
	for _, k := range keys {
		v, ok := sl.Get(k)
		if !ok {
			t.Fatalf("key %d not found", k)
		}
		if v != k*2 {
			t.Fatalf("key %d: expected value %d, got %d", k, k*2, v)
		}
	}
}

// 22. TestDelete_RebalancedCorrectly — delete middle elements, remaining sorted
func TestDelete_RebalancedCorrectly(t *testing.T) {
	sl := New[int, int](intCmp)
	n := 50
	for i := 0; i < n; i++ {
		sl.Set(i, i*10)
	}
	// Delete every other element (the "middle" ones)
	for i := 1; i < n; i += 2 {
		deleted := sl.Delete(i)
		if !deleted {
			t.Fatalf("expected Delete(%d) to return true", i)
		}
	}
	expectedLen := n / 2
	if sl.Len() != expectedLen {
		t.Fatalf("expected %d elements after deletions, got %d", expectedLen, sl.Len())
	}
	keys := sl.Keys()
	if !slices.IsSorted(keys) {
		t.Fatalf("keys not sorted after deletions: %v", keys)
	}
	// verify only even keys remain
	for _, k := range keys {
		if k%2 != 0 {
			t.Fatalf("unexpected odd key %d after deleting all odd keys", k)
		}
	}
	// verify deleted keys are gone
	for i := 1; i < n; i += 2 {
		if sl.Has(i) {
			t.Fatalf("key %d should have been deleted", i)
		}
	}
}
