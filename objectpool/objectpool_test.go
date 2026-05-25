package objectpool

import (
	"sync"
	"testing"
)

// 1. TestBorrow_CreatesNew — empty pool creates new object
func TestBorrow_CreatesNew(t *testing.T) {
	p := NewPool(Config[int]{
		New: func() int { return 42 },
	})
	v := p.Borrow()
	if v != 42 {
		t.Fatalf("expected 42, got %d", v)
	}
	if p.Stats().Creates != 1 {
		t.Fatalf("expected 1 create, got %d", p.Stats().Creates)
	}
}

// 2. TestBorrow_ReusesObject — after Return, Borrow gets same object
func TestBorrow_ReusesObject(t *testing.T) {
	counter := 0
	p := NewPool(Config[int]{
		New: func() int {
			counter++
			return counter
		},
	})
	v1 := p.Borrow()    // creates 1
	p.Return(v1)        // back to pool
	v2 := p.Borrow()    // should reuse
	if v2 != v1 {
		t.Fatalf("expected reuse of %d, got %d", v1, v2)
	}
	if p.Stats().Creates != 1 {
		t.Fatalf("expected 1 create total, got %d", p.Stats().Creates)
	}
}

// 3. TestReturn_ResetsObject — Reset func called before returning to pool
func TestReturn_ResetsObject(t *testing.T) {
	resetCalled := false
	p := NewPool(Config[int]{
		New: func() int { return 10 },
		Reset: func(v int) int {
			resetCalled = true
			return 0
		},
	})
	v := p.Borrow()
	p.Return(v)
	if !resetCalled {
		t.Fatal("expected Reset to be called")
	}
	// The pooled object should now be the reset value
	v2 := p.Borrow()
	if v2 != 0 {
		t.Fatalf("expected reset value 0, got %d", v2)
	}
}

// 4. TestMaxSize_Enforced — excess objects discarded
func TestMaxSize_Enforced(t *testing.T) {
	p := NewPool(Config[int]{
		New:     func() int { return 1 },
		MaxSize: 2,
	})
	// Return 3 objects; only 2 should be kept
	p.Return(1)
	p.Return(2)
	p.Return(3) // discarded
	if p.Len() != 2 {
		t.Fatalf("expected Len 2, got %d", p.Len())
	}
	if p.Stats().Discards != 1 {
		t.Fatalf("expected 1 discard, got %d", p.Stats().Discards)
	}
}

// 5. TestMaxSize_Zero_Unlimited — MaxSize=0 keeps all
func TestMaxSize_Zero_Unlimited(t *testing.T) {
	p := NewPool(Config[int]{
		New:     func() int { return 1 },
		MaxSize: 0,
	})
	for i := 0; i < 100; i++ {
		p.Return(i)
	}
	if p.Len() != 100 {
		t.Fatalf("expected 100 idle objects, got %d", p.Len())
	}
	if p.Stats().Discards != 0 {
		t.Fatalf("expected 0 discards, got %d", p.Stats().Discards)
	}
}

// 6. TestPrewarm — Len() after prewarm matches n
func TestPrewarm(t *testing.T) {
	p := NewPool(Config[int]{
		New: func() int { return 0 },
	})
	p.Prewarm(5)
	if p.Len() != 5 {
		t.Fatalf("expected Len 5, got %d", p.Len())
	}
	if p.Stats().Creates != 5 {
		t.Fatalf("expected 5 creates, got %d", p.Stats().Creates)
	}
}

// 7. TestPrewarm_CapsAtMaxSize — prewarm respects MaxSize
func TestPrewarm_CapsAtMaxSize(t *testing.T) {
	p := NewPool(Config[int]{
		New:     func() int { return 0 },
		MaxSize: 3,
	})
	p.Prewarm(10)
	if p.Len() != 3 {
		t.Fatalf("expected Len 3 (capped), got %d", p.Len())
	}
}

// 8. TestDiscard — all idle objects removed
func TestDiscard(t *testing.T) {
	p := NewPool(Config[int]{
		New: func() int { return 0 },
	})
	p.Prewarm(5)
	p.Discard()
	if p.Len() != 0 {
		t.Fatalf("expected Len 0 after Discard, got %d", p.Len())
	}
}

// 9. TestLen_Empty — zero initially
func TestLen_Empty(t *testing.T) {
	p := NewPool(Config[int]{
		New: func() int { return 0 },
	})
	if p.Len() != 0 {
		t.Fatalf("expected 0, got %d", p.Len())
	}
}

// 10. TestLen_AfterBorrowReturn — correct count
func TestLen_AfterBorrowReturn(t *testing.T) {
	p := NewPool(Config[int]{
		New: func() int { return 0 },
	})
	v1 := p.Borrow()
	v2 := p.Borrow()
	if p.Len() != 0 {
		t.Fatalf("expected 0 after borrowing, got %d", p.Len())
	}
	p.Return(v1)
	if p.Len() != 1 {
		t.Fatalf("expected 1 after one return, got %d", p.Len())
	}
	p.Return(v2)
	if p.Len() != 2 {
		t.Fatalf("expected 2 after two returns, got %d", p.Len())
	}
}

// 11. TestStats_Borrows — borrows tracked
func TestStats_Borrows(t *testing.T) {
	p := NewPool(Config[int]{New: func() int { return 0 }})
	p.Borrow()
	p.Borrow()
	p.Borrow()
	if p.Stats().Borrows != 3 {
		t.Fatalf("expected 3 borrows, got %d", p.Stats().Borrows)
	}
}

// 12. TestStats_Creates — creates tracked
func TestStats_Creates(t *testing.T) {
	p := NewPool(Config[int]{New: func() int { return 0 }})
	p.Borrow()
	p.Borrow()
	if p.Stats().Creates != 2 {
		t.Fatalf("expected 2 creates, got %d", p.Stats().Creates)
	}
}

// 13. TestStats_Returns — returns tracked
func TestStats_Returns(t *testing.T) {
	p := NewPool(Config[int]{New: func() int { return 0 }})
	v1 := p.Borrow()
	v2 := p.Borrow()
	p.Return(v1)
	p.Return(v2)
	if p.Stats().Returns != 2 {
		t.Fatalf("expected 2 returns, got %d", p.Stats().Returns)
	}
}

// 14. TestStats_Discards — discards tracked (when MaxSize exceeded)
func TestStats_Discards(t *testing.T) {
	p := NewPool(Config[int]{New: func() int { return 0 }, MaxSize: 1})
	p.Return(1)
	p.Return(2) // discarded
	p.Return(3) // discarded
	if p.Stats().Discards != 2 {
		t.Fatalf("expected 2 discards, got %d", p.Stats().Discards)
	}
}

// 15. TestConcurrent_BorrowReturn — 100 goroutines borrow/return safely
func TestConcurrent_BorrowReturn(t *testing.T) {
	p := NewPool(Config[int]{New: func() int { return 0 }})
	var wg sync.WaitGroup
	const goroutines = 100
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			v := p.Borrow()
			p.Return(v)
		}()
	}
	wg.Wait()
	stats := p.Stats()
	if stats.Borrows != goroutines {
		t.Fatalf("expected %d borrows, got %d", goroutines, stats.Borrows)
	}
}

// 16. TestNilNew_Panics — NewPool with nil New panics
func TestNilNew_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for nil New, got none")
		}
	}()
	NewPool(Config[int]{New: nil})
}

// 17. TestPool_WithBytes — pool of []byte, reset clears data
func TestPool_WithBytes(t *testing.T) {
	p := NewPool(Config[[]byte]{
		New: func() []byte { return make([]byte, 64) },
		Reset: func(b []byte) []byte {
			for i := range b {
				b[i] = 0
			}
			return b
		},
	})
	buf := p.Borrow()
	buf[0] = 0xFF
	buf[63] = 0xAB
	p.Return(buf)

	// Borrow same buffer; should be reset
	buf2 := p.Borrow()
	if buf2[0] != 0 || buf2[63] != 0 {
		t.Fatalf("expected buffer to be zeroed, got [0]=%x [63]=%x", buf2[0], buf2[63])
	}
}

// 18. TestLIFO_Order — objects returned in LIFO order
func TestLIFO_Order(t *testing.T) {
	counter := 0
	p := NewPool(Config[int]{
		New: func() int {
			counter++
			return counter
		},
	})
	// Borrow and return in sequence so we have a known stack
	a := p.Borrow() // creates 1
	b := p.Borrow() // creates 2
	c := p.Borrow() // creates 3

	p.Return(a) // stack: [1]
	p.Return(b) // stack: [1, 2]
	p.Return(c) // stack: [1, 2, 3]

	// LIFO: should get 3, then 2, then 1
	got1 := p.Borrow()
	got2 := p.Borrow()
	got3 := p.Borrow()

	if got1 != 3 || got2 != 2 || got3 != 1 {
		t.Fatalf("expected LIFO order 3,2,1 got %d,%d,%d", got1, got2, got3)
	}
}
