package multimap

import (
	"sort"
	"testing"
)

func sortedStrings(s []string) []string {
	cp := make([]string, len(s))
	copy(cp, s)
	sort.Strings(cp)
	return cp
}

// 1. TestPut_Get — put and get values
func TestPut_Get(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Put("a", 2)
	vals := m.Get("a")
	if len(vals) != 2 {
		t.Fatalf("expected 2 values, got %d", len(vals))
	}
}

// 2. TestPut_Dedup — duplicate put is no-op
func TestPut_Dedup(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Put("a", 1)
	m.Put("a", 1)
	if m.Len() != 1 {
		t.Fatalf("expected Len=1, got %d", m.Len())
	}
}

// 3. TestPutAll — PutAll adds multiple
func TestPutAll(t *testing.T) {
	m := New[string, string]()
	m.PutAll("fruits", []string{"apple", "banana", "cherry"})
	if m.Len() != 3 {
		t.Fatalf("expected Len=3, got %d", m.Len())
	}
	if !m.Contains("fruits", "banana") {
		t.Fatal("expected banana")
	}
}

// 4. TestGet_Absent — missing key → nil
func TestGet_Absent(t *testing.T) {
	m := New[string, int]()
	if v := m.Get("missing"); v != nil {
		t.Fatalf("expected nil, got %v", v)
	}
}

// 5. TestRemove_Existing — returns true, value gone
func TestRemove_Existing(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 10)
	if !m.Remove("a", 10) {
		t.Fatal("expected true")
	}
	if m.Contains("a", 10) {
		t.Fatal("value should be gone")
	}
}

// 6. TestRemove_Absent — returns false, no panic
func TestRemove_Absent(t *testing.T) {
	m := New[string, int]()
	if m.Remove("nonexistent", 99) {
		t.Fatal("expected false")
	}
}

// 7. TestRemove_LastValue — key removed when empty
func TestRemove_LastValue(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Remove("a", 1)
	if m.ContainsKey("a") {
		t.Fatal("key should be removed after last value deleted")
	}
}

// 8. TestRemoveKey — key and all values gone
func TestRemoveKey(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Put("a", 2)
	m.Put("a", 3)
	if !m.RemoveKey("a") {
		t.Fatal("expected true")
	}
	if m.ContainsKey("a") {
		t.Fatal("key should be gone")
	}
	if m.Len() != 0 {
		t.Fatalf("expected Len=0, got %d", m.Len())
	}
}

// 9. TestContains — key+value present
func TestContains(t *testing.T) {
	m := New[int, string]()
	m.Put(1, "hello")
	if !m.Contains(1, "hello") {
		t.Fatal("expected true")
	}
}

// 10. TestContains_False — value not in key
func TestContains_False(t *testing.T) {
	m := New[int, string]()
	m.Put(1, "hello")
	if m.Contains(1, "world") {
		t.Fatal("expected false")
	}
}

// 11. TestContainsKey — key exists
func TestContainsKey(t *testing.T) {
	m := New[string, int]()
	m.Put("x", 42)
	if !m.ContainsKey("x") {
		t.Fatal("expected true")
	}
}

// 12. TestContainsKey_False — key absent
func TestContainsKey_False(t *testing.T) {
	m := New[string, int]()
	if m.ContainsKey("absent") {
		t.Fatal("expected false")
	}
}

// 13. TestKeys — all distinct keys returned
func TestKeys(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Put("b", 2)
	m.Put("c", 3)
	keys := sortedStrings(func() []string {
		raw := m.Keys()
		s := make([]string, len(raw))
		copy(s, raw)
		return s
	}())
	expected := []string{"a", "b", "c"}
	for i, k := range expected {
		if keys[i] != k {
			t.Fatalf("expected key %s at index %d, got %s", k, i, keys[i])
		}
	}
}

// 14. TestValues — all values returned
func TestValues(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Put("a", 2)
	m.Put("b", 3)
	vals := m.Values()
	if len(vals) != 3 {
		t.Fatalf("expected 3 values, got %d", len(vals))
	}
}

// 15. TestLen — total association count
func TestLen(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Put("a", 2)
	m.Put("b", 3)
	if m.Len() != 3 {
		t.Fatalf("expected Len=3, got %d", m.Len())
	}
}

// 16. TestKeyCount — distinct key count
func TestKeyCount(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Put("a", 2)
	m.Put("b", 3)
	if m.KeyCount() != 2 {
		t.Fatalf("expected KeyCount=2, got %d", m.KeyCount())
	}
}

// 17. TestIsEmpty — true initially, false after put
func TestIsEmpty(t *testing.T) {
	m := New[string, int]()
	if !m.IsEmpty() {
		t.Fatal("expected IsEmpty=true initially")
	}
	m.Put("a", 1)
	if m.IsEmpty() {
		t.Fatal("expected IsEmpty=false after put")
	}
}

// 18. TestEach_StopsOnFalse — fn returning false stops iteration
func TestEach_StopsOnFalse(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Put("b", 2)
	m.Put("c", 3)
	count := 0
	m.Each(func(k string, v int) bool {
		count++
		return false // stop after first
	})
	if count != 1 {
		t.Fatalf("expected iteration to stop after 1, got %d", count)
	}
}

// 19. TestInvert — keys and values swapped
func TestInvert(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Put("b", 1)
	m.Put("c", 2)
	inv := m.Invert()
	// key 1 should map to "a" and "b"
	if !inv.Contains(1, "a") {
		t.Fatal("inverted map should contain (1, a)")
	}
	if !inv.Contains(1, "b") {
		t.Fatal("inverted map should contain (1, b)")
	}
	if !inv.Contains(2, "c") {
		t.Fatal("inverted map should contain (2, c)")
	}
	if inv.KeyCount() != 2 {
		t.Fatalf("expected 2 keys in inverted map, got %d", inv.KeyCount())
	}
}

// 20. TestClear — all entries removed
func TestClear(t *testing.T) {
	m := New[string, int]()
	m.Put("a", 1)
	m.Put("b", 2)
	m.Clear()
	if !m.IsEmpty() {
		t.Fatal("expected IsEmpty=true after Clear")
	}
	if m.Len() != 0 {
		t.Fatalf("expected Len=0 after Clear, got %d", m.Len())
	}
	if m.KeyCount() != 0 {
		t.Fatalf("expected KeyCount=0 after Clear, got %d", m.KeyCount())
	}
}
