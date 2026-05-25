package sliceutil

import (
	"reflect"
	"testing"
)

func TestFilter(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	got := Filter(s, func(v int) bool { return v%2 == 0 })
	want := []int{2, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Filter() = %v, want %v", got, want)
	}
}

func TestFilter_Empty(t *testing.T) {
	s := []int{1, 3, 5}
	got := Filter(s, func(v int) bool { return v%2 == 0 })
	if len(got) != 0 {
		t.Errorf("Filter() = %v, want empty slice", got)
	}
}

func TestMap(t *testing.T) {
	s := []int{1, 2, 3}
	got := Map(s, func(v int) string {
		return string(rune('a' - 1 + v))
	})
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Map() = %v, want %v", got, want)
	}
}

func TestReduce(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	got := Reduce(s, 0, func(acc, v int) int { return acc + v })
	if got != 15 {
		t.Errorf("Reduce() = %d, want 15", got)
	}
}

func TestContains_True(t *testing.T) {
	s := []string{"a", "b", "c"}
	if !Contains(s, "b") {
		t.Error("Contains() = false, want true")
	}
}

func TestContains_False(t *testing.T) {
	s := []string{"a", "b", "c"}
	if Contains(s, "z") {
		t.Error("Contains() = true, want false")
	}
}

func TestIndexOf_Found(t *testing.T) {
	s := []int{10, 20, 30}
	if got := IndexOf(s, 20); got != 1 {
		t.Errorf("IndexOf() = %d, want 1", got)
	}
}

func TestIndexOf_NotFound(t *testing.T) {
	s := []int{10, 20, 30}
	if got := IndexOf(s, 99); got != -1 {
		t.Errorf("IndexOf() = %d, want -1", got)
	}
}

func TestUnique(t *testing.T) {
	s := []int{1, 2, 2, 3, 1, 4}
	got := Unique(s)
	want := []int{1, 2, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Unique() = %v, want %v", got, want)
	}
}

func TestFlatten(t *testing.T) {
	s := [][]int{{1, 2}, {3}, {4, 5}}
	got := Flatten(s)
	want := []int{1, 2, 3, 4, 5}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Flatten() = %v, want %v", got, want)
	}
}

func TestChunk(t *testing.T) {
	s := []int{1, 2, 3, 4, 6}
	got := Chunk(s, 2)
	want := [][]int{{1, 2}, {3, 4}, {6}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Chunk() = %v, want %v", got, want)
	}
}

func TestChunk_Uneven(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	got := Chunk(s, 3)
	want := [][]int{{1, 2, 3}, {4, 5}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Chunk_Uneven() = %v, want %v", got, want)
	}
}

func TestZip(t *testing.T) {
	a := []int{1, 2, 3}
	b := []string{"a", "b", "c"}
	got := Zip(a, b)
	want := []Pair[int, string]{{1, "a"}, {2, "b"}, {3, "c"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Zip() = %v, want %v", got, want)
	}
}

func TestZip_DifferentLengths(t *testing.T) {
	a := []int{1, 2, 3, 4}
	b := []string{"x", "y"}
	got := Zip(a, b)
	if len(got) != 2 {
		t.Errorf("Zip_DifferentLengths() len = %d, want 2", len(got))
	}
}

func TestReverse(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	got := Reverse(s)
	want := []int{5, 4, 3, 2, 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Reverse() = %v, want %v", got, want)
	}
}

func TestLast(t *testing.T) {
	s := []int{1, 2, 3}
	v, ok := Last(s)
	if !ok || v != 3 {
		t.Errorf("Last() = %d, %v, want 3, true", v, ok)
	}
}

func TestLast_Empty(t *testing.T) {
	var s []int
	_, ok := Last(s)
	if ok {
		t.Error("Last() on empty slice = true, want false")
	}
}

func TestFirst(t *testing.T) {
	s := []int{7, 8, 9}
	v, ok := First(s)
	if !ok || v != 7 {
		t.Errorf("First() = %d, %v, want 7, true", v, ok)
	}
}

func TestCount(t *testing.T) {
	s := []int{1, 2, 3, 4, 5, 6}
	got := Count(s, func(v int) bool { return v%2 == 0 })
	if got != 3 {
		t.Errorf("Count() = %d, want 3", got)
	}
}

func TestAny_All(t *testing.T) {
	s := []int{2, 4, 6}
	if !Any(s, func(v int) bool { return v > 5 }) {
		t.Error("Any() = false, want true")
	}
	if !All(s, func(v int) bool { return v%2 == 0 }) {
		t.Error("All() = false, want true")
	}
	if All(s, func(v int) bool { return v > 5 }) {
		t.Error("All() = true, want false")
	}
}

func TestWithout(t *testing.T) {
	s := []int{1, 2, 3, 2, 4}
	got := Without(s, 2)
	want := []int{1, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Without() = %v, want %v", got, want)
	}
}

func TestCompact(t *testing.T) {
	s := []int{0, 1, 0, 2, 3, 0}
	got := Compact(s)
	want := []int{1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Compact() = %v, want %v", got, want)
	}
}
