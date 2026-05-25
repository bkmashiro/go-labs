package counter

import (
	"testing"
)

func TestAdd_Count(t *testing.T) {
	c := New[string]()
	c.Add("apple")
	c.Add("apple")
	c.Add("banana")
	if got := c.Count("apple"); got != 2 {
		t.Errorf("expected 2, got %d", got)
	}
	if got := c.Count("banana"); got != 1 {
		t.Errorf("expected 1, got %d", got)
	}
}

func TestAddN(t *testing.T) {
	c := New[string]()
	c.AddN("apple", 5)
	if got := c.Count("apple"); got != 5 {
		t.Errorf("expected 5, got %d", got)
	}
	c.AddN("apple", -2)
	if got := c.Count("apple"); got != 3 {
		t.Errorf("expected 3, got %d", got)
	}
}

func TestCount_Absent(t *testing.T) {
	c := New[string]()
	if got := c.Count("missing"); got != 0 {
		t.Errorf("expected 0, got %d", got)
	}
}

func TestHas(t *testing.T) {
	c := New[int]()
	c.Add(42)
	if !c.Has(42) {
		t.Error("expected Has(42) to be true")
	}
	if c.Has(99) {
		t.Error("expected Has(99) to be false")
	}
}

func TestRemove(t *testing.T) {
	c := New[string]()
	c.AddN("apple", 3)
	c.Remove("apple")
	if got := c.Count("apple"); got != 2 {
		t.Errorf("expected 2, got %d", got)
	}
}

func TestRemove_ToZero(t *testing.T) {
	c := New[string]()
	c.Add("apple")
	c.Remove("apple")
	if c.Has("apple") {
		t.Error("expected apple to be deleted after count reached 0")
	}
	if got := c.Count("apple"); got != 0 {
		t.Errorf("expected 0, got %d", got)
	}
}

func TestDelete(t *testing.T) {
	c := New[string]()
	c.AddN("apple", 10)
	c.Delete("apple")
	if c.Has("apple") {
		t.Error("expected apple to be deleted")
	}
	if got := c.Total(); got != 0 {
		t.Errorf("expected total 0 after delete, got %d", got)
	}
}

func TestTotal(t *testing.T) {
	c := New[string]()
	c.AddN("a", 3)
	c.AddN("b", 7)
	if got := c.Total(); got != 10 {
		t.Errorf("expected 10, got %d", got)
	}
}

func TestLen(t *testing.T) {
	c := New[string]()
	c.Add("a")
	c.Add("b")
	c.Add("a")
	if got := c.Len(); got != 2 {
		t.Errorf("expected 2, got %d", got)
	}
}

func TestIsEmpty(t *testing.T) {
	c := New[string]()
	if !c.IsEmpty() {
		t.Error("expected empty counter")
	}
	c.Add("x")
	if c.IsEmpty() {
		t.Error("expected non-empty counter after Add")
	}
}

func TestClear(t *testing.T) {
	c := New[string]()
	c.AddN("a", 5)
	c.AddN("b", 3)
	c.Clear()
	if !c.IsEmpty() {
		t.Error("expected counter to be empty after Clear")
	}
	if got := c.Total(); got != 0 {
		t.Errorf("expected total 0 after Clear, got %d", got)
	}
}

func TestTopN(t *testing.T) {
	c := New[string]()
	c.AddN("a", 1)
	c.AddN("b", 3)
	c.AddN("c", 2)
	top := c.TopN(2)
	if len(top) != 2 {
		t.Fatalf("expected 2 items, got %d", len(top))
	}
	if top[0].Value != "b" || top[0].Count != 3 {
		t.Errorf("expected b:3 first, got %v:%d", top[0].Value, top[0].Count)
	}
	if top[1].Value != "c" || top[1].Count != 2 {
		t.Errorf("expected c:2 second, got %v:%d", top[1].Value, top[1].Count)
	}
}

func TestTopN_All(t *testing.T) {
	c := New[string]()
	c.AddN("a", 1)
	c.AddN("b", 3)
	c.AddN("c", 2)
	all := c.TopN(10)
	if len(all) != 3 {
		t.Errorf("expected 3 items, got %d", len(all))
	}
}

func TestBottomN(t *testing.T) {
	c := New[string]()
	c.AddN("a", 1)
	c.AddN("b", 3)
	c.AddN("c", 2)
	bottom := c.BottomN(2)
	if len(bottom) != 2 {
		t.Fatalf("expected 2 items, got %d", len(bottom))
	}
	if bottom[0].Value != "a" || bottom[0].Count != 1 {
		t.Errorf("expected a:1 first, got %v:%d", bottom[0].Value, bottom[0].Count)
	}
	if bottom[1].Value != "c" || bottom[1].Count != 2 {
		t.Errorf("expected c:2 second, got %v:%d", bottom[1].Value, bottom[1].Count)
	}
}

func TestMostCommon(t *testing.T) {
	c := New[string]()
	c.AddN("a", 1)
	c.AddN("b", 5)
	c.AddN("c", 3)
	v, n, ok := c.MostCommon()
	if !ok {
		t.Fatal("expected ok=true")
	}
	if v != "b" || n != 5 {
		t.Errorf("expected b:5, got %v:%d", v, n)
	}
}

func TestLeastCommon(t *testing.T) {
	c := New[string]()
	c.AddN("a", 1)
	c.AddN("b", 5)
	c.AddN("c", 3)
	v, n, ok := c.LeastCommon()
	if !ok {
		t.Fatal("expected ok=true")
	}
	if v != "a" || n != 1 {
		t.Errorf("expected a:1, got %v:%d", v, n)
	}
}

func TestMostCommon_Empty(t *testing.T) {
	c := New[string]()
	_, _, ok := c.MostCommon()
	if ok {
		t.Error("expected ok=false for empty counter")
	}
}

func TestMerge(t *testing.T) {
	c1 := New[string]()
	c1.AddN("a", 2)
	c1.AddN("b", 3)
	c2 := New[string]()
	c2.AddN("b", 1)
	c2.AddN("c", 4)
	c1.Merge(c2)
	if got := c1.Count("a"); got != 2 {
		t.Errorf("expected a:2, got %d", got)
	}
	if got := c1.Count("b"); got != 4 {
		t.Errorf("expected b:4, got %d", got)
	}
	if got := c1.Count("c"); got != 4 {
		t.Errorf("expected c:4, got %d", got)
	}
	if got := c1.Total(); got != 10 {
		t.Errorf("expected total 10, got %d", got)
	}
}

func TestSubtract(t *testing.T) {
	c1 := New[string]()
	c1.AddN("a", 5)
	c1.AddN("b", 3)
	c1.AddN("c", 2)
	c2 := New[string]()
	c2.AddN("a", 2)
	c2.AddN("b", 5) // will delete b (3-5 <= 0)
	c1.Subtract(c2)
	if got := c1.Count("a"); got != 3 {
		t.Errorf("expected a:3, got %d", got)
	}
	if c1.Has("b") {
		t.Error("expected b to be deleted after subtract to 0 or below")
	}
	if got := c1.Count("c"); got != 2 {
		t.Errorf("expected c:2, got %d", got)
	}
}

func TestFilter(t *testing.T) {
	c := New[string]()
	c.AddN("a", 1)
	c.AddN("b", 5)
	c.AddN("c", 3)
	c.Filter(func(item string, count int) bool {
		return count >= 3
	})
	if c.Has("a") {
		t.Error("expected a to be removed")
	}
	if !c.Has("b") {
		t.Error("expected b to remain")
	}
	if !c.Has("c") {
		t.Error("expected c to remain")
	}
	if got := c.Total(); got != 8 {
		t.Errorf("expected total 8, got %d", got)
	}
}

func TestFromSlice(t *testing.T) {
	c := FromSlice([]string{"a", "b", "a", "c", "a", "b"})
	if got := c.Count("a"); got != 3 {
		t.Errorf("expected a:3, got %d", got)
	}
	if got := c.Count("b"); got != 2 {
		t.Errorf("expected b:2, got %d", got)
	}
	if got := c.Count("c"); got != 1 {
		t.Errorf("expected c:1, got %d", got)
	}
	if got := c.Total(); got != 6 {
		t.Errorf("expected total 6, got %d", got)
	}
}

func TestFromMap(t *testing.T) {
	m := map[string]int{"x": 4, "y": 2, "z": 7}
	c := FromMap(m)
	if got := c.Count("x"); got != 4 {
		t.Errorf("expected x:4, got %d", got)
	}
	if got := c.Count("y"); got != 2 {
		t.Errorf("expected y:2, got %d", got)
	}
	if got := c.Count("z"); got != 7 {
		t.Errorf("expected z:7, got %d", got)
	}
	if got := c.Total(); got != 13 {
		t.Errorf("expected total 13, got %d", got)
	}
}
