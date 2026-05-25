package bitset

import (
	"reflect"
	"testing"
)

func TestNew(t *testing.T) {
	b := New(128)
	if b.Len() != 128 {
		t.Fatalf("expected Len=128, got %d", b.Len())
	}
	if b.Count() != 0 {
		t.Fatalf("expected Count=0, got %d", b.Count())
	}
}

func TestSet_Test(t *testing.T) {
	b := New(64)
	b.Set(0)
	b.Set(63)
	if !b.Test(0) {
		t.Error("expected bit 0 to be set")
	}
	if !b.Test(63) {
		t.Error("expected bit 63 to be set")
	}
	if b.Test(1) {
		t.Error("expected bit 1 to be clear")
	}
}

func TestClear(t *testing.T) {
	b := New(64)
	b.Set(5)
	b.Clear(5)
	if b.Test(5) {
		t.Error("expected bit 5 to be clear after Clear")
	}
}

func TestToggle(t *testing.T) {
	b := New(64)
	b.Toggle(10)
	if !b.Test(10) {
		t.Error("expected bit 10 set after first Toggle")
	}
	b.Toggle(10)
	if b.Test(10) {
		t.Error("expected bit 10 clear after second Toggle")
	}
}

func TestCount_Empty(t *testing.T) {
	b := New(100)
	if b.Count() != 0 {
		t.Fatalf("expected Count=0, got %d", b.Count())
	}
}

func TestCount_After_Set(t *testing.T) {
	b := New(100)
	b.Set(1)
	b.Set(50)
	b.Set(99)
	if b.Count() != 3 {
		t.Fatalf("expected Count=3, got %d", b.Count())
	}
}

func TestIsEmpty(t *testing.T) {
	b := New(64)
	if !b.IsEmpty() {
		t.Error("expected IsEmpty=true on fresh BitSet")
	}
	b.Set(7)
	if b.IsEmpty() {
		t.Error("expected IsEmpty=false after Set")
	}
}

func TestClearAll(t *testing.T) {
	b := New(64)
	b.Set(0)
	b.Set(63)
	b.ClearAll()
	if !b.IsEmpty() {
		t.Error("expected IsEmpty after ClearAll")
	}
}

func TestSetAll(t *testing.T) {
	b := New(10)
	b.SetAll()
	if b.Count() != 10 {
		t.Fatalf("expected Count=10, got %d", b.Count())
	}
	for i := 0; i < 10; i++ {
		if !b.Test(i) {
			t.Errorf("expected bit %d to be set", i)
		}
	}
}

func TestClone(t *testing.T) {
	b := New(64)
	b.Set(3)
	b.Set(7)
	c := b.Clone()
	if !c.Test(3) || !c.Test(7) {
		t.Error("clone should have same bits set")
	}
	if c.Count() != 2 {
		t.Errorf("expected Count=2 in clone, got %d", c.Count())
	}
}

func TestClone_Isolation(t *testing.T) {
	b := New(64)
	b.Set(3)
	c := b.Clone()
	c.Set(10)
	if b.Test(10) {
		t.Error("modifying clone should not affect original")
	}
	b.Clear(3)
	if !c.Test(3) {
		t.Error("modifying original should not affect clone")
	}
}

func TestFromBits(t *testing.T) {
	b := FromBits(0, 5, 127)
	if !b.Test(0) || !b.Test(5) || !b.Test(127) {
		t.Error("expected bits 0, 5, 127 to be set")
	}
	if b.Test(1) {
		t.Error("expected bit 1 to be clear")
	}
	if b.Count() != 3 {
		t.Errorf("expected Count=3, got %d", b.Count())
	}
}

func TestAnd(t *testing.T) {
	a := FromBits(1, 2, 3)
	b := FromBits(2, 3, 4)
	c := a.And(b)
	if c.Test(1) || !c.Test(2) || !c.Test(3) || c.Test(4) {
		t.Error("And result incorrect")
	}
}

func TestOr(t *testing.T) {
	a := FromBits(1, 2)
	b := FromBits(2, 3)
	c := a.Or(b)
	if !c.Test(1) || !c.Test(2) || !c.Test(3) {
		t.Error("Or result incorrect")
	}
}

func TestXor(t *testing.T) {
	a := FromBits(1, 2, 3)
	b := FromBits(2, 3, 4)
	c := a.Xor(b)
	if !c.Test(1) || c.Test(2) || c.Test(3) || !c.Test(4) {
		t.Error("Xor result incorrect")
	}
}

func TestAndNot(t *testing.T) {
	a := FromBits(1, 2, 3)
	b := FromBits(2, 3)
	c := a.AndNot(b)
	if !c.Test(1) || c.Test(2) || c.Test(3) {
		t.Error("AndNot result incorrect")
	}
}

func TestEqual(t *testing.T) {
	a := FromBits(1, 3, 5)
	b := FromBits(1, 3, 5)
	if !a.Equal(b) {
		t.Error("expected Equal=true for identical BitSets")
	}
}

func TestEqual_Different(t *testing.T) {
	a := FromBits(1, 3, 5)
	b := FromBits(1, 3, 6)
	if a.Equal(b) {
		t.Error("expected Equal=false for different BitSets")
	}
}

func TestEach(t *testing.T) {
	b := FromBits(2, 5, 9)
	var got []int
	b.Each(func(i int) bool {
		got = append(got, i)
		return true
	})
	want := []int{2, 5, 9}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Each: got %v, want %v", got, want)
	}
}

func TestEach_StopsEarly(t *testing.T) {
	b := FromBits(1, 2, 3, 4, 5)
	var got []int
	b.Each(func(i int) bool {
		got = append(got, i)
		return i < 3
	})
	want := []int{1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Each stop early: got %v, want %v", got, want)
	}
}

func TestBits(t *testing.T) {
	b := FromBits(0, 7, 63, 64)
	got := b.Bits()
	want := []int{0, 7, 63, 64}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Bits: got %v, want %v", got, want)
	}
}

func TestString(t *testing.T) {
	b := FromBits(0, 3, 7)
	got := b.String()
	want := "{0, 3, 7}"
	if got != want {
		t.Errorf("String: got %q, want %q", got, want)
	}
}
