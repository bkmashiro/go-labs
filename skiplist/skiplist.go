package skiplist

import (
	"math/rand"
	"time"
)

const maxLevel = 16
const probability = 0.5

type node[K, V any] struct {
	key     K
	value   V
	forward []*node[K, V] // forward[i] = next node at level i
}

// SkipList is a sorted key-value map implemented as a probabilistic skip list.
// Keys are ordered by a user-supplied comparison function.
type SkipList[K, V any] struct {
	head   *node[K, V]    // sentinel head (no key/value)
	level  int            // current max level in use (1-based)
	length int
	cmp    func(K, K) int
	rng    *rand.Rand
}

// New creates an empty SkipList with the given comparison function.
// cmp(a, b) should return negative if a < b, 0 if a == b, positive if a > b.
func New[K, V any](cmp func(a, b K) int) *SkipList[K, V] {
	head := &node[K, V]{
		forward: make([]*node[K, V], maxLevel),
	}
	return &SkipList[K, V]{
		head:  head,
		level: 1,
		cmp:   cmp,
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// randomLevel returns a random level in [1, maxLevel].
func (s *SkipList[K, V]) randomLevel() int {
	lvl := 1
	for lvl < maxLevel && s.rng.Float64() < probability {
		lvl++
	}
	return lvl
}

// Set inserts or updates the value for key.
func (s *SkipList[K, V]) Set(key K, value V) {
	update := make([]*node[K, V], maxLevel)
	cur := s.head

	for i := s.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil && s.cmp(cur.forward[i].key, key) < 0 {
			cur = cur.forward[i]
		}
		update[i] = cur
	}

	// Check if key already exists
	next := cur.forward[0]
	if next != nil && s.cmp(next.key, key) == 0 {
		next.value = value
		return
	}

	// Insert new node
	lvl := s.randomLevel()
	if lvl > s.level {
		for i := s.level; i < lvl; i++ {
			update[i] = s.head
		}
		s.level = lvl
	}

	newNode := &node[K, V]{
		key:     key,
		value:   value,
		forward: make([]*node[K, V], lvl),
	}

	for i := 0; i < lvl; i++ {
		newNode.forward[i] = update[i].forward[i]
		update[i].forward[i] = newNode
	}

	s.length++
}

// Get returns the value for key and true if key exists.
func (s *SkipList[K, V]) Get(key K) (V, bool) {
	cur := s.head
	for i := s.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil && s.cmp(cur.forward[i].key, key) < 0 {
			cur = cur.forward[i]
		}
	}
	next := cur.forward[0]
	if next != nil && s.cmp(next.key, key) == 0 {
		return next.value, true
	}
	var zero V
	return zero, false
}

// Delete removes key. Returns true if key was present.
func (s *SkipList[K, V]) Delete(key K) bool {
	update := make([]*node[K, V], maxLevel)
	cur := s.head

	for i := s.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil && s.cmp(cur.forward[i].key, key) < 0 {
			cur = cur.forward[i]
		}
		update[i] = cur
	}

	target := cur.forward[0]
	if target == nil || s.cmp(target.key, key) != 0 {
		return false
	}

	for i := 0; i < s.level; i++ {
		if update[i].forward[i] != target {
			break
		}
		update[i].forward[i] = target.forward[i]
	}

	// Shrink level if top levels are now empty
	for s.level > 1 && s.head.forward[s.level-1] == nil {
		s.level--
	}

	s.length--
	return true
}

// Has reports whether key exists.
func (s *SkipList[K, V]) Has(key K) bool {
	_, ok := s.Get(key)
	return ok
}

// Len returns the number of elements.
func (s *SkipList[K, V]) Len() int {
	return s.length
}

// IsEmpty reports whether the skip list has no elements.
func (s *SkipList[K, V]) IsEmpty() bool {
	return s.length == 0
}

// Min returns the minimum key and its value. Returns false if empty.
func (s *SkipList[K, V]) Min() (K, V, bool) {
	first := s.head.forward[0]
	if first == nil {
		var zk K
		var zv V
		return zk, zv, false
	}
	return first.key, first.value, true
}

// Max returns the maximum key and its value. Returns false if empty.
func (s *SkipList[K, V]) Max() (K, V, bool) {
	cur := s.head
	for i := s.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil {
			cur = cur.forward[i]
		}
	}
	if cur == s.head {
		var zk K
		var zv V
		return zk, zv, false
	}
	return cur.key, cur.value, true
}

// Keys returns all keys in sorted order.
func (s *SkipList[K, V]) Keys() []K {
	keys := make([]K, 0, s.length)
	cur := s.head.forward[0]
	for cur != nil {
		keys = append(keys, cur.key)
		cur = cur.forward[0]
	}
	return keys
}

// Values returns all values in key-sorted order.
func (s *SkipList[K, V]) Values() []V {
	values := make([]V, 0, s.length)
	cur := s.head.forward[0]
	for cur != nil {
		values = append(values, cur.value)
		cur = cur.forward[0]
	}
	return values
}

// Each calls fn for each (key, value) pair in ascending key order.
// If fn returns false, iteration stops.
func (s *SkipList[K, V]) Each(fn func(key K, value V) bool) {
	cur := s.head.forward[0]
	for cur != nil {
		if !fn(cur.key, cur.value) {
			return
		}
		cur = cur.forward[0]
	}
}

// Range calls fn for all keys in [lo, hi] (inclusive).
// If fn returns false, stops early.
func (s *SkipList[K, V]) Range(lo, hi K, fn func(key K, value V) bool) {
	// Position to the first node >= lo
	cur := s.head
	for i := s.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil && s.cmp(cur.forward[i].key, lo) < 0 {
			cur = cur.forward[i]
		}
	}
	cur = cur.forward[0]
	for cur != nil && s.cmp(cur.key, hi) <= 0 {
		if !fn(cur.key, cur.value) {
			return
		}
		cur = cur.forward[0]
	}
}

// Floor returns the largest key <= target, its value, and true.
// Returns zero values and false if no such key exists.
func (s *SkipList[K, V]) Floor(target K) (K, V, bool) {
	cur := s.head
	for i := s.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil && s.cmp(cur.forward[i].key, target) <= 0 {
			cur = cur.forward[i]
		}
	}
	if cur == s.head {
		var zk K
		var zv V
		return zk, zv, false
	}
	return cur.key, cur.value, true
}

// Ceiling returns the smallest key >= target, its value, and true.
// Returns zero values and false if no such key exists.
func (s *SkipList[K, V]) Ceiling(target K) (K, V, bool) {
	cur := s.head
	for i := s.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil && s.cmp(cur.forward[i].key, target) < 0 {
			cur = cur.forward[i]
		}
	}
	next := cur.forward[0]
	if next == nil {
		var zk K
		var zv V
		return zk, zv, false
	}
	return next.key, next.value, true
}
