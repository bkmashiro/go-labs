package interval

import (
	"testing"
)

// 1. TestNew_Valid
func TestNew_Valid(t *testing.T) {
	iv := New(1, 5)
	if iv.Lo != 1 || iv.Hi != 5 {
		t.Fatalf("expected [1,5], got %v", iv)
	}
}

// 2. TestNew_Panic
func TestNew_Panic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for lo > hi")
		}
	}()
	New(5, 1)
}

// 3. TestPoint
func TestPoint(t *testing.T) {
	iv := Point(42)
	if iv.Lo != 42 || iv.Hi != 42 {
		t.Fatalf("expected [42,42], got %v", iv)
	}
}

// 4. TestContains_Inside
func TestContains_Inside(t *testing.T) {
	iv := New(1, 10)
	if !iv.Contains(5) {
		t.Fatal("expected 5 to be inside [1,10]")
	}
}

// 5. TestContains_Boundary
func TestContains_Boundary(t *testing.T) {
	iv := New(1, 10)
	if !iv.Contains(1) {
		t.Fatal("expected Lo boundary 1 to be contained")
	}
	if !iv.Contains(10) {
		t.Fatal("expected Hi boundary 10 to be contained")
	}
}

// 6. TestContains_Outside
func TestContains_Outside(t *testing.T) {
	iv := New(1, 10)
	if iv.Contains(0) {
		t.Fatal("expected 0 to be outside [1,10]")
	}
	if iv.Contains(11) {
		t.Fatal("expected 11 to be outside [1,10]")
	}
}

// 7. TestContainsInterval_Subset
func TestContainsInterval_Subset(t *testing.T) {
	outer := New(1, 10)
	inner := New(3, 7)
	if !outer.ContainsInterval(inner) {
		t.Fatal("expected [1,10] to contain [3,7]")
	}
}

// 8. TestContainsInterval_Equal
func TestContainsInterval_Equal(t *testing.T) {
	iv := New(1, 10)
	if !iv.ContainsInterval(New(1, 10)) {
		t.Fatal("expected interval to contain itself")
	}
}

// 9. TestContainsInterval_False
func TestContainsInterval_False(t *testing.T) {
	iv := New(3, 7)
	if iv.ContainsInterval(New(1, 10)) {
		t.Fatal("expected [3,7] NOT to contain [1,10]")
	}
}

// 10. TestOverlaps_True
func TestOverlaps_True(t *testing.T) {
	a := New(1, 5)
	b := New(3, 8)
	if !a.Overlaps(b) {
		t.Fatal("expected [1,5] and [3,8] to overlap")
	}
}

// 11. TestOverlaps_Touching
func TestOverlaps_Touching(t *testing.T) {
	a := New(1, 5)
	b := New(5, 10)
	if !a.Overlaps(b) {
		t.Fatal("expected [1,5] and [5,10] to overlap at point 5")
	}
}

// 12. TestOverlaps_False
func TestOverlaps_False(t *testing.T) {
	a := New(1, 3)
	b := New(5, 8)
	if a.Overlaps(b) {
		t.Fatal("expected [1,3] and [5,8] NOT to overlap")
	}
}

// 13. TestIntersect_Overlap
func TestIntersect_Overlap(t *testing.T) {
	a := New(1, 5)
	b := New(3, 8)
	got, ok := a.Intersect(b)
	if !ok {
		t.Fatal("expected intersection to exist")
	}
	want := New(3, 5)
	if !got.Equal(want) {
		t.Fatalf("expected intersection [3,5], got %v", got)
	}
}

// 14. TestIntersect_NoOverlap
func TestIntersect_NoOverlap(t *testing.T) {
	a := New(1, 3)
	b := New(5, 8)
	_, ok := a.Intersect(b)
	if ok {
		t.Fatal("expected no intersection for disjoint intervals")
	}
}

// 15. TestUnion
func TestUnion(t *testing.T) {
	a := New(1, 4)
	b := New(3, 8)
	got := a.Union(b)
	want := New(1, 8)
	if !got.Equal(want) {
		t.Fatalf("expected union [1,8], got %v", got)
	}
}

// 16. TestEqual
func TestEqual(t *testing.T) {
	a := New(1, 5)
	b := New(1, 5)
	c := New(1, 6)
	if !a.Equal(b) {
		t.Fatal("expected [1,5] == [1,5]")
	}
	if a.Equal(c) {
		t.Fatal("expected [1,5] != [1,6]")
	}
}

// 17. TestMerge_Overlapping
func TestMerge_Overlapping(t *testing.T) {
	intervals := []Interval[int]{
		New(1, 5),
		New(3, 8),
		New(10, 15),
	}
	got := Merge(intervals)
	if len(got) != 2 {
		t.Fatalf("expected 2 merged intervals, got %d: %v", len(got), got)
	}
	if !got[0].Equal(New(1, 8)) {
		t.Fatalf("expected first merged interval [1,8], got %v", got[0])
	}
	if !got[1].Equal(New(10, 15)) {
		t.Fatalf("expected second merged interval [10,15], got %v", got[1])
	}
}

// 18. TestMerge_Adjacent
func TestMerge_Adjacent(t *testing.T) {
	intervals := []Interval[int]{
		New(1, 3),
		New(3, 5),
	}
	got := Merge(intervals)
	if len(got) != 1 {
		t.Fatalf("expected 1 merged interval for adjacent, got %d: %v", len(got), got)
	}
	if !got[0].Equal(New(1, 5)) {
		t.Fatalf("expected merged [1,5], got %v", got[0])
	}
}

// 19. TestMerge_Disjoint
func TestMerge_Disjoint(t *testing.T) {
	intervals := []Interval[int]{
		New(1, 2),
		New(5, 7),
		New(10, 12),
	}
	got := Merge(intervals)
	if len(got) != 3 {
		t.Fatalf("expected 3 separate intervals, got %d: %v", len(got), got)
	}
}

// 20. TestSubtract_Middle
func TestSubtract_Middle(t *testing.T) {
	iv := New(1, 10)
	sub := New(4, 6)
	got := Subtract(iv, sub)
	if len(got) != 2 {
		t.Fatalf("expected 2 pieces after subtracting middle, got %d: %v", len(got), got)
	}
	if !got[0].Equal(New(1, 4)) {
		t.Fatalf("expected left piece [1,4], got %v", got[0])
	}
	if !got[1].Equal(New(6, 10)) {
		t.Fatalf("expected right piece [6,10], got %v", got[1])
	}
}

// 21. TestCover_True
func TestCover_True(t *testing.T) {
	intervals := []Interval[int]{
		New(1, 5),
		New(4, 10),
	}
	target := New(1, 10)
	if !Cover(intervals, target) {
		t.Fatal("expected intervals to fully cover [1,10]")
	}
}

// 22. TestGaps
func TestGaps(t *testing.T) {
	intervals := []Interval[int]{
		New(3, 5),
		New(7, 9),
	}
	got := Gaps(intervals, 1, 12)
	if len(got) != 3 {
		t.Fatalf("expected 3 gaps, got %d: %v", len(got), got)
	}
	if !got[0].Equal(New(1, 3)) {
		t.Fatalf("expected first gap [1,3], got %v", got[0])
	}
	if !got[1].Equal(New(5, 7)) {
		t.Fatalf("expected second gap [5,7], got %v", got[1])
	}
	if !got[2].Equal(New(9, 12)) {
		t.Fatalf("expected third gap [9,12], got %v", got[2])
	}
}
