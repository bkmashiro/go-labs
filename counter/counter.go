package counter

import (
	"fmt"
	"sort"
	"sync"
)

// Item holds a value and its count, used in TopN/BottomN results.
type Item[T any] struct {
	Value T
	Count int
}

// Counter counts occurrences of elements of type T.
type Counter[T comparable] struct {
	mu    sync.RWMutex
	items map[T]int
	total int
}

// New creates an empty Counter.
func New[T comparable]() *Counter[T] {
	return &Counter[T]{items: make(map[T]int)}
}

// Add increments the count of item by 1.
func (c *Counter[T]) Add(item T) {
	c.AddN(item, 1)
}

// AddN increments the count of item by n (n can be negative).
func (c *Counter[T]) AddN(item T, n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[item] += n
	c.total += n
	if c.items[item] <= 0 {
		c.total -= c.items[item] // undo the count that went <=0
		delete(c.items, item)
	}
}

// Count returns the count of item (0 if absent).
func (c *Counter[T]) Count(item T) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.items[item]
}

// Has reports whether item has been counted at least once.
func (c *Counter[T]) Has(item T) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.items[item]
	return ok
}

// Remove decrements item by 1. If count reaches 0, item is deleted.
func (c *Counter[T]) Remove(item T) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.items[item]; ok {
		c.total--
		if v <= 1 {
			delete(c.items, item)
		} else {
			c.items[item] = v - 1
		}
	}
}

// Delete removes item entirely.
func (c *Counter[T]) Delete(item T) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.items[item]; ok {
		c.total -= v
		delete(c.items, item)
	}
}

// Total returns the sum of all counts.
func (c *Counter[T]) Total() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.total
}

// Len returns the number of distinct items.
func (c *Counter[T]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// IsEmpty reports whether no items have been counted.
func (c *Counter[T]) IsEmpty() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items) == 0
}

// Clear removes all counts.
func (c *Counter[T]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[T]int)
	c.total = 0
}

// allSorted returns all items sorted descending by count, then ascending by string representation.
func (c *Counter[T]) allSorted() []Item[T] {
	result := make([]Item[T], 0, len(c.items))
	for k, v := range c.items {
		result = append(result, Item[T]{Value: k, Count: v})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Count != result[j].Count {
			return result[i].Count > result[j].Count
		}
		return fmt.Sprintf("%v", result[i].Value) < fmt.Sprintf("%v", result[j].Value)
	})
	return result
}

// TopN returns the n most frequent items and their counts, sorted descending by count.
// If n <= 0 or n >= Len(), returns all items sorted descending.
func (c *Counter[T]) TopN(n int) []Item[T] {
	c.mu.RLock()
	defer c.mu.RUnlock()
	all := c.allSorted()
	if n <= 0 || n >= len(all) {
		return all
	}
	return all[:n]
}

// BottomN returns the n least frequent items, sorted ascending by count.
func (c *Counter[T]) BottomN(n int) []Item[T] {
	c.mu.RLock()
	defer c.mu.RUnlock()
	all := c.allSorted()
	// Reverse to ascending order, maintaining secondary sort (ascending by string rep for ties).
	for i, j := 0, len(all)-1; i < j; i, j = i+1, j-1 {
		all[i], all[j] = all[j], all[i]
	}
	if n <= 0 || n >= len(all) {
		return all
	}
	return all[:n]
}

// MostCommon returns the single most frequent item. Returns false if empty.
func (c *Counter[T]) MostCommon() (T, int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.items) == 0 {
		var zero T
		return zero, 0, false
	}
	all := c.allSorted()
	return all[0].Value, all[0].Count, true
}

// LeastCommon returns the single least frequent item. Returns false if empty.
func (c *Counter[T]) LeastCommon() (T, int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.items) == 0 {
		var zero T
		return zero, 0, false
	}
	all := c.allSorted()
	last := all[len(all)-1]
	return last.Value, last.Count, true
}

// Elements returns all items in the counter (order not guaranteed).
func (c *Counter[T]) Elements() []T {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]T, 0, len(c.items))
	for k := range c.items {
		result = append(result, k)
	}
	return result
}

// Each calls fn for each (item, count) pair.
// If fn returns false, stops.
func (c *Counter[T]) Each(fn func(item T, count int) bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for k, v := range c.items {
		if !fn(k, v) {
			break
		}
	}
}

// Merge adds all counts from other into c.
func (c *Counter[T]) Merge(other *Counter[T]) {
	other.mu.RLock()
	defer other.mu.RUnlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range other.items {
		c.items[k] += v
		c.total += v
	}
}

// Subtract subtracts counts from other. Items reaching 0 or below are deleted.
func (c *Counter[T]) Subtract(other *Counter[T]) {
	other.mu.RLock()
	defer other.mu.RUnlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range other.items {
		if existing, ok := c.items[k]; ok {
			newVal := existing - v
			if newVal <= 0 {
				c.total -= existing
				delete(c.items, k)
			} else {
				c.items[k] = newVal
				c.total -= v
			}
		}
	}
}

// Filter removes items not satisfying pred.
func (c *Counter[T]) Filter(pred func(item T, count int) bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.items {
		if !pred(k, v) {
			c.total -= v
			delete(c.items, k)
		}
	}
}

// FromSlice creates a Counter by counting elements in the slice.
func FromSlice[T comparable](items []T) *Counter[T] {
	c := New[T]()
	for _, item := range items {
		c.items[item]++
		c.total++
	}
	return c
}

// FromMap creates a Counter from a pre-built frequency map.
func FromMap[T comparable](m map[T]int) *Counter[T] {
	c := New[T]()
	for k, v := range m {
		if v > 0 {
			c.items[k] = v
			c.total += v
		}
	}
	return c
}
