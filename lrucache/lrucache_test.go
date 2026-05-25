package lrucache

import (
	"testing"
	"time"
)

// 1. TestNew_CapacityOne — single-entry cache
func TestNew_CapacityOne(t *testing.T) {
	t.Parallel()
	c := New[string, int](1)
	c.Set("a", 1)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("expected (1, true), got (%d, %v)", v, ok)
	}
	c.Set("b", 2) // evicts "a"
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected a to be evicted")
	}
	if v, ok := c.Get("b"); !ok || v != 2 {
		t.Fatalf("expected (2, true), got (%d, %v)", v, ok)
	}
}

// 2. TestSet_Get — basic set and get
func TestSet_Get(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	c.Set("hello", 42)
	v, ok := c.Get("hello")
	if !ok || v != 42 {
		t.Fatalf("expected (42, true), got (%d, %v)", v, ok)
	}
}

// 3. TestGet_Missing — returns false
func TestGet_Missing(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	v, ok := c.Get("nope")
	if ok || v != 0 {
		t.Fatalf("expected (0, false), got (%d, %v)", v, ok)
	}
}

// 4. TestSet_Evicts_LRU — oldest evicted when full
func TestSet_Evicts_LRU(t *testing.T) {
	t.Parallel()
	c := New[string, int](2)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3) // evicts "a"
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected a to be evicted")
	}
	if v, ok := c.Get("b"); !ok || v != 2 {
		t.Fatalf("expected b=2, got (%d, %v)", v, ok)
	}
	if v, ok := c.Get("c"); !ok || v != 3 {
		t.Fatalf("expected c=3, got (%d, %v)", v, ok)
	}
}

// 5. TestSet_UpdateExisting — update moves to front
func TestSet_UpdateExisting(t *testing.T) {
	t.Parallel()
	c := New[string, int](2)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("a", 99) // update "a" → moves to MRU; "b" is now LRU
	c.Set("c", 3)  // evicts "b"
	if _, ok := c.Get("b"); ok {
		t.Fatal("expected b to be evicted after a was updated")
	}
	if v, ok := c.Get("a"); !ok || v != 99 {
		t.Fatalf("expected a=99, got (%d, %v)", v, ok)
	}
}

// 6. TestGet_MovesToFront — get updates recency
func TestGet_MovesToFront(t *testing.T) {
	t.Parallel()
	c := New[string, int](2)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Get("a")    // promotes "a" to MRU; "b" becomes LRU
	c.Set("c", 3) // evicts "b"
	if _, ok := c.Get("b"); ok {
		t.Fatal("expected b to be evicted")
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("expected a=1, got (%d, %v)", v, ok)
	}
}

// 7. TestPeek_NoRecencyUpdate — peek doesn't update LRU order
func TestPeek_NoRecencyUpdate(t *testing.T) {
	t.Parallel()
	c := New[string, int](2)
	c.Set("a", 1)
	c.Set("b", 2)
	// "b" is MRU, "a" is LRU
	c.Peek("a")   // should NOT promote "a"
	c.Set("c", 3) // "a" should still be LRU → evicted
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected a to be evicted (Peek must not update recency)")
	}
	if v, ok := c.Get("b"); !ok || v != 2 {
		t.Fatalf("expected b=2, got (%d, %v)", v, ok)
	}
}

// 8. TestPeek_Missing — returns false
func TestPeek_Missing(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	v, ok := c.Peek("ghost")
	if ok || v != 0 {
		t.Fatalf("expected (0, false), got (%d, %v)", v, ok)
	}
}

// 9. TestDelete — removes entry
func TestDelete(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	c.Set("a", 1)
	removed := c.Delete("a")
	if !removed {
		t.Fatal("expected Delete to return true")
	}
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected a to be gone after Delete")
	}
}

// 10. TestDelete_Absent — returns false
func TestDelete_Absent(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	removed := c.Delete("nonexistent")
	if removed {
		t.Fatal("expected Delete to return false for absent key")
	}
}

// 11. TestHas_True — exists
func TestHas_True(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	c.Set("x", 7)
	if !c.Has("x") {
		t.Fatal("expected Has to return true")
	}
}

// 12. TestHas_False — not found
func TestHas_False(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	if c.Has("y") {
		t.Fatal("expected Has to return false")
	}
}

// 13. TestLen — count
func TestLen(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	if c.Len() != 0 {
		t.Fatalf("expected 0, got %d", c.Len())
	}
	c.Set("a", 1)
	c.Set("b", 2)
	if c.Len() != 2 {
		t.Fatalf("expected 2, got %d", c.Len())
	}
	c.Delete("a")
	if c.Len() != 1 {
		t.Fatalf("expected 1, got %d", c.Len())
	}
}

// 14. TestClear — all gone, usable after
func TestClear(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Clear()
	if c.Len() != 0 {
		t.Fatalf("expected Len=0 after Clear, got %d", c.Len())
	}
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected a absent after Clear")
	}
	// Usable after clear
	c.Set("c", 3)
	if v, ok := c.Get("c"); !ok || v != 3 {
		t.Fatalf("expected c=3 after Clear+Set, got (%d, %v)", v, ok)
	}
}

// 15. TestCap — returns capacity
func TestCap(t *testing.T) {
	t.Parallel()
	c := New[string, int](7)
	if c.Cap() != 7 {
		t.Fatalf("expected Cap=7, got %d", c.Cap())
	}
}

// 16. TestKeys_MRUOrder — keys in MRU order
func TestKeys_MRUOrder(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)
	// MRU → LRU: c, b, a
	keys := c.Keys()
	expected := []string{"c", "b", "a"}
	if len(keys) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, keys)
	}
	for i, k := range expected {
		if keys[i] != k {
			t.Fatalf("keys[%d]: expected %q, got %q", i, k, keys[i])
		}
	}
}

// 17. TestEvict — removes LRU, returns it
func TestEvict(t *testing.T) {
	t.Parallel()
	c := New[string, int](3)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)
	// LRU is "a"
	k, v, ok := c.Evict()
	if !ok {
		t.Fatal("expected Evict to return true")
	}
	if k != "a" || v != 1 {
		t.Fatalf("expected (a, 1), got (%s, %d)", k, v)
	}
	if c.Len() != 2 {
		t.Fatalf("expected Len=2 after Evict, got %d", c.Len())
	}
}

// 18. TestEvict_Empty — returns false
func TestEvict_Empty(t *testing.T) {
	t.Parallel()
	c := New[string, int](5)
	k, v, ok := c.Evict()
	if ok {
		t.Fatalf("expected false on empty cache, got key=%q val=%d", k, v)
	}
}

// 19. TestSetTTL_Expires — expired entry not returned
func TestSetTTL_Expires(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	c.SetTTL("x", 100, 30*time.Millisecond)
	time.Sleep(60 * time.Millisecond)
	if _, ok := c.Get("x"); ok {
		t.Fatal("expected entry to be expired")
	}
}

// 20. TestSetTTL_NotYetExpired — not-yet-expired entry returned
func TestSetTTL_NotYetExpired(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	c.SetTTL("x", 42, 200*time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	v, ok := c.Get("x")
	if !ok || v != 42 {
		t.Fatalf("expected (42, true), got (%d, %v)", v, ok)
	}
}

// 21. TestHas_Expired — Has returns false for expired
func TestHas_Expired(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	c.SetTTL("y", 5, 30*time.Millisecond)
	time.Sleep(60 * time.Millisecond)
	if c.Has("y") {
		t.Fatal("expected Has to return false for expired entry")
	}
}

// 22. TestLen_ExcludesExpired — Len skips expired
func TestLen_ExcludesExpired(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	c.Set("a", 1)
	c.SetTTL("b", 2, 30*time.Millisecond)
	if c.Len() != 2 {
		t.Fatalf("expected Len=2 before expiry, got %d", c.Len())
	}
	time.Sleep(60 * time.Millisecond)
	if c.Len() != 1 {
		t.Fatalf("expected Len=1 after b expires, got %d", c.Len())
	}
}

// 23. TestStats_HitsAndMisses — hit/miss counts
func TestStats_HitsAndMisses(t *testing.T) {
	t.Parallel()
	c := New[string, int](10)
	c.Set("a", 1)
	c.Get("a")       // hit
	c.Get("a")       // hit
	c.Get("missing") // miss
	s := c.Stats()
	if s.Hits != 2 {
		t.Errorf("expected 2 hits, got %d", s.Hits)
	}
	if s.Misses != 1 {
		t.Errorf("expected 1 miss, got %d", s.Misses)
	}
}

// 24. TestStats_Evictions — eviction count
func TestStats_Evictions(t *testing.T) {
	t.Parallel()
	c := New[string, int](2)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3) // evicts "a" → 1 eviction
	c.Set("d", 4) // evicts "b" → 2 evictions
	s := c.Stats()
	if s.Evictions != 2 {
		t.Errorf("expected 2 evictions, got %d", s.Evictions)
	}
}
