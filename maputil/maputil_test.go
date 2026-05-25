package maputil

import (
	"sort"
	"testing"
)

// helper: sort []int
func sortedInts(s []int) []int {
	sort.Ints(s)
	return s
}

// helper: sort []string
func sortedStrings(s []string) []string {
	sort.Strings(s)
	return s
}

func TestKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	got := sortedStrings(Keys(m))
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("Keys() len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Keys()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestValues(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	got := sortedInts(Values(m))
	want := []int{1, 2, 3}
	if len(got) != len(want) {
		t.Fatalf("Values() len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Values()[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestEntries(t *testing.T) {
	m := map[string]int{"x": 10, "y": 20}
	entries := Entries(m)
	if len(entries) != 2 {
		t.Fatalf("Entries() len = %d, want 2", len(entries))
	}
	// Rebuild map from entries and verify
	rebuilt := make(map[string]int)
	for _, e := range entries {
		rebuilt[e.Key] = e.Val
	}
	if !Equal(m, rebuilt) {
		t.Errorf("Entries() round-trip failed: got %v, want %v", rebuilt, m)
	}
}

func TestCopy(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	c := Copy(m)
	if !Equal(m, c) {
		t.Errorf("Copy() = %v, want %v", c, m)
	}
}

func TestCopy_Isolation(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	c := Copy(m)
	c["a"] = 999
	if m["a"] != 1 {
		t.Errorf("Copy() is not isolated: original modified to %d", m["a"])
	}
}

func TestMerge_TwoMaps(t *testing.T) {
	a := map[string]int{"a": 1, "b": 2}
	b := map[string]int{"c": 3, "d": 4}
	got := Merge(a, b)
	want := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}
	if !Equal(got, want) {
		t.Errorf("Merge() = %v, want %v", got, want)
	}
}

func TestMerge_Collision(t *testing.T) {
	a := map[string]int{"a": 1, "b": 2}
	b := map[string]int{"b": 99, "c": 3}
	got := Merge(a, b)
	if got["b"] != 99 {
		t.Errorf("Merge() collision: got b=%d, want 99", got["b"])
	}
}

func TestMerge_Empty(t *testing.T) {
	got := Merge[string, int]()
	if len(got) != 0 {
		t.Errorf("Merge() empty: got %v, want empty map", got)
	}
}

func TestFilter(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}
	got := Filter(m, func(_ string, v int) bool { return v%2 == 0 })
	want := map[string]int{"b": 2, "d": 4}
	if !Equal(got, want) {
		t.Errorf("Filter() = %v, want %v", got, want)
	}
}

func TestFilter_None(t *testing.T) {
	m := map[string]int{"a": 1, "b": 3}
	got := Filter(m, func(_ string, v int) bool { return v%2 == 0 })
	if len(got) != 0 {
		t.Errorf("Filter_None() = %v, want empty map", got)
	}
}

func TestFilter_All(t *testing.T) {
	m := map[string]int{"a": 2, "b": 4}
	got := Filter(m, func(_ string, v int) bool { return v%2 == 0 })
	if !Equal(got, m) {
		t.Errorf("Filter_All() = %v, want %v", got, m)
	}
}

func TestMap(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	got := Map(m, func(_ string, v int) int { return v * 2 })
	want := map[string]int{"a": 2, "b": 4, "c": 6}
	if !Equal(got, want) {
		t.Errorf("Map() = %v, want %v", got, want)
	}
}

func TestInvert(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	got := Invert(m)
	want := map[int]string{1: "a", 2: "b", 3: "c"}
	if !Equal(got, want) {
		t.Errorf("Invert() = %v, want %v", got, want)
	}
}

func TestInvert_Panics_Duplicate(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Invert() expected panic on duplicate values, but did not panic")
		}
	}()
	m := map[string]int{"a": 1, "b": 1}
	Invert(m)
}

func TestContains_True(t *testing.T) {
	m := map[string]int{"a": 1}
	if !Contains(m, "a") {
		t.Errorf("Contains() = false, want true")
	}
}

func TestContains_False(t *testing.T) {
	m := map[string]int{"a": 1}
	if Contains(m, "z") {
		t.Errorf("Contains() = true, want false")
	}
}

func TestGetOr_Present(t *testing.T) {
	m := map[string]int{"a": 42}
	if got := GetOr(m, "a", 0); got != 42 {
		t.Errorf("GetOr() = %d, want 42", got)
	}
}

func TestGetOr_Missing(t *testing.T) {
	m := map[string]int{"a": 42}
	if got := GetOr(m, "z", 99); got != 99 {
		t.Errorf("GetOr() = %d, want 99", got)
	}
}

func TestGroupBy(t *testing.T) {
	words := []string{"apple", "banana", "avocado", "blueberry", "cherry"}
	got := GroupBy(words, func(s string) byte { return s[0] })
	if len(got['a']) != 2 {
		t.Errorf("GroupBy() 'a' count = %d, want 2", len(got['a']))
	}
	if len(got['b']) != 2 {
		t.Errorf("GroupBy() 'b' count = %d, want 2", len(got['b']))
	}
	if len(got['c']) != 1 {
		t.Errorf("GroupBy() 'c' count = %d, want 1", len(got['c']))
	}
}

func TestCountBy(t *testing.T) {
	words := []string{"apple", "banana", "avocado", "blueberry", "cherry"}
	got := CountBy(words, func(s string) byte { return s[0] })
	if got['a'] != 2 {
		t.Errorf("CountBy() 'a' = %d, want 2", got['a'])
	}
	if got['b'] != 2 {
		t.Errorf("CountBy() 'b' = %d, want 2", got['b'])
	}
	if got['c'] != 1 {
		t.Errorf("CountBy() 'c' = %d, want 1", got['c'])
	}
}

func TestToMap(t *testing.T) {
	type Person struct {
		ID   int
		Name string
	}
	people := []Person{{1, "Alice"}, {2, "Bob"}, {3, "Carol"}}
	got := ToMap(people, func(p Person) int { return p.ID })
	if len(got) != 3 {
		t.Fatalf("ToMap() len = %d, want 3", len(got))
	}
	if got[1].Name != "Alice" {
		t.Errorf("ToMap()[1].Name = %q, want %q", got[1].Name, "Alice")
	}
	if got[2].Name != "Bob" {
		t.Errorf("ToMap()[2].Name = %q, want %q", got[2].Name, "Bob")
	}
	if got[3].Name != "Carol" {
		t.Errorf("ToMap()[3].Name = %q, want %q", got[3].Name, "Carol")
	}
}

func TestEqual(t *testing.T) {
	a := map[string]int{"a": 1, "b": 2}
	b := map[string]int{"a": 1, "b": 2}
	c := map[string]int{"a": 1, "b": 99}
	d := map[string]int{"a": 1}

	if !Equal(a, b) {
		t.Errorf("Equal(a, b) = false, want true")
	}
	if Equal(a, c) {
		t.Errorf("Equal(a, c) = true, want false (different values)")
	}
	if Equal(a, d) {
		t.Errorf("Equal(a, d) = true, want false (different lengths)")
	}
}
