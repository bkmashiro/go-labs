package bitset

import (
	"fmt"
	"math/bits"
	"strings"
)

// BitSet is a compact bitset backed by []uint64.
type BitSet struct {
	words []uint64
	size  int // number of bits (capacity)
}

// New creates a BitSet with size bits, all cleared.
func New(size int) *BitSet {
	if size <= 0 {
		return &BitSet{}
	}
	nwords := (size + 63) / 64
	return &BitSet{
		words: make([]uint64, nwords),
		size:  size,
	}
}

// FromBits creates a BitSet with each given bit index set; auto-grows as needed.
func FromBits(bits ...int) *BitSet {
	b := &BitSet{}
	for _, i := range bits {
		b.grow(i)
		b.words[i/64] |= 1 << uint(i%64)
	}
	return b
}

// grow ensures the BitSet has capacity for bit index i.
func (b *BitSet) grow(i int) {
	needed := i/64 + 1
	for len(b.words) < needed {
		b.words = append(b.words, 0)
	}
	if i >= b.size {
		b.size = i + 1
	}
}

// Set sets bit i.
func (b *BitSet) Set(i int) {
	b.grow(i)
	b.words[i/64] |= 1 << uint(i%64)
}

// Clear clears bit i.
func (b *BitSet) Clear(i int) {
	if i < 0 || i >= b.size {
		return
	}
	b.words[i/64] &^= 1 << uint(i%64)
}

// Toggle flips bit i.
func (b *BitSet) Toggle(i int) {
	b.grow(i)
	b.words[i/64] ^= 1 << uint(i%64)
}

// Test reports whether bit i is set.
func (b *BitSet) Test(i int) bool {
	if i < 0 || i >= b.size {
		return false
	}
	return b.words[i/64]&(1<<uint(i%64)) != 0
}

// Len returns the number of bits in the set (capacity).
func (b *BitSet) Len() int {
	return b.size
}

// Count returns the number of set bits (popcount).
func (b *BitSet) Count() int {
	n := 0
	for _, w := range b.words {
		n += bits.OnesCount64(w)
	}
	return n
}

// IsEmpty reports whether no bits are set.
func (b *BitSet) IsEmpty() bool {
	for _, w := range b.words {
		if w != 0 {
			return false
		}
	}
	return true
}

// ClearAll clears all bits.
func (b *BitSet) ClearAll() {
	for i := range b.words {
		b.words[i] = 0
	}
}

// SetAll sets all bits up to b.size.
func (b *BitSet) SetAll() {
	if b.size == 0 {
		return
	}
	for i := range b.words {
		b.words[i] = ^uint64(0)
	}
	// Mask out bits beyond b.size in the last word
	tail := b.size % 64
	if tail != 0 {
		b.words[len(b.words)-1] = (1 << uint(tail)) - 1
	}
}

// Clone returns a deep copy of b.
func (b *BitSet) Clone() *BitSet {
	words := make([]uint64, len(b.words))
	copy(words, b.words)
	return &BitSet{words: words, size: b.size}
}

// maxLen returns the larger of a and b lengths (in words).
func maxWords(a, b *BitSet) int {
	if len(a.words) > len(b.words) {
		return len(a.words)
	}
	return len(b.words)
}

func maxSize(a, b *BitSet) int {
	if a.size > b.size {
		return a.size
	}
	return b.size
}

func wordAt(b *BitSet, idx int) uint64 {
	if idx < len(b.words) {
		return b.words[idx]
	}
	return 0
}

// And returns a new BitSet that is the AND of b and other.
func (b *BitSet) And(other *BitSet) *BitSet {
	size := maxSize(b, other)
	nwords := maxWords(b, other)
	result := &BitSet{words: make([]uint64, nwords), size: size}
	for i := 0; i < nwords; i++ {
		result.words[i] = wordAt(b, i) & wordAt(other, i)
	}
	return result
}

// Or returns a new BitSet that is the OR of b and other.
func (b *BitSet) Or(other *BitSet) *BitSet {
	size := maxSize(b, other)
	nwords := maxWords(b, other)
	result := &BitSet{words: make([]uint64, nwords), size: size}
	for i := 0; i < nwords; i++ {
		result.words[i] = wordAt(b, i) | wordAt(other, i)
	}
	return result
}

// Xor returns a new BitSet that is the XOR of b and other.
func (b *BitSet) Xor(other *BitSet) *BitSet {
	size := maxSize(b, other)
	nwords := maxWords(b, other)
	result := &BitSet{words: make([]uint64, nwords), size: size}
	for i := 0; i < nwords; i++ {
		result.words[i] = wordAt(b, i) ^ wordAt(other, i)
	}
	return result
}

// AndNot returns a new BitSet that is b AND NOT other (difference).
func (b *BitSet) AndNot(other *BitSet) *BitSet {
	size := maxSize(b, other)
	nwords := maxWords(b, other)
	result := &BitSet{words: make([]uint64, nwords), size: size}
	for i := 0; i < nwords; i++ {
		result.words[i] = wordAt(b, i) &^ wordAt(other, i)
	}
	return result
}

// Equal reports whether b and other have the same set bits.
func (b *BitSet) Equal(other *BitSet) bool {
	nwords := maxWords(b, other)
	for i := 0; i < nwords; i++ {
		if wordAt(b, i) != wordAt(other, i) {
			return false
		}
	}
	return true
}

// Each iterates over set bits in ascending order.
// fn returns false to stop early.
func (b *BitSet) Each(fn func(i int) bool) {
	for wi, w := range b.words {
		for w != 0 {
			bit := bits.TrailingZeros64(w)
			idx := wi*64 + bit
			if !fn(idx) {
				return
			}
			w &^= 1 << uint(bit)
		}
	}
}

// Bits returns all set bit indices in ascending order.
func (b *BitSet) Bits() []int {
	out := make([]int, 0, b.Count())
	b.Each(func(i int) bool {
		out = append(out, i)
		return true
	})
	return out
}

// String returns a human-readable representation, e.g. "{0, 3, 7}".
func (b *BitSet) String() string {
	indices := b.Bits()
	parts := make([]string, len(indices))
	for i, idx := range indices {
		parts[i] = fmt.Sprintf("%d", idx)
	}
	return "{" + strings.Join(parts, ", ") + "}"
}
