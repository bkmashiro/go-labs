package lrucache

import (
	"sync"
	"time"
)

type entry[K comparable, V any] struct {
	key        K
	value      V
	expiry     time.Time // zero = no TTL
	prev, next *entry[K, V]
}

// Cache is a generic LRU cache with optional per-entry TTL.
type Cache[K comparable, V any] struct {
	mu    sync.Mutex
	cap   int
	items map[K]*entry[K, V]
	head  *entry[K, V] // most recently used (sentinel)
	tail  *entry[K, V] // least recently used (sentinel)
	stats Stats
}

// Stats holds cache statistics.
type Stats struct {
	Hits      int64
	Misses    int64
	Evictions int64
}

// New creates a new LRU cache with the given capacity.
// capacity must be > 0.
func New[K comparable, V any](capacity int) *Cache[K, V] {
	if capacity <= 0 {
		panic("lrucache: capacity must be > 0")
	}
	c := &Cache[K, V]{
		cap:   capacity,
		items: make(map[K]*entry[K, V]),
	}
	c.head = &entry[K, V]{}
	c.tail = &entry[K, V]{}
	c.head.next = c.tail
	c.tail.prev = c.head
	return c
}

// Set inserts or updates a key-value pair.
// Evicts the least recently used entry if at capacity.
func (c *Cache[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if e, ok := c.items[key]; ok {
		e.value = value
		e.expiry = time.Time{}
		c.moveToFront(e)
		return
	}

	e := &entry[K, V]{key: key, value: value}
	c.items[key] = e
	c.insertAfterHead(e)

	if len(c.items) > c.cap {
		c.removeLRU()
	}
}

// SetTTL inserts or updates a key-value pair with a TTL.
// The entry expires after ttl duration.
func (c *Cache[K, V]) SetTTL(key K, value V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	expiry := time.Now().Add(ttl)

	if e, ok := c.items[key]; ok {
		e.value = value
		e.expiry = expiry
		c.moveToFront(e)
		return
	}

	e := &entry[K, V]{key: key, value: value, expiry: expiry}
	c.items[key] = e
	c.insertAfterHead(e)

	if len(c.items) > c.cap {
		c.removeLRU()
	}
}

// Get returns the value for key and true if found (and not expired).
// Moves the entry to the front (most recently used).
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.items[key]
	if !ok {
		c.stats.Misses++
		var zero V
		return zero, false
	}

	if !e.expiry.IsZero() && time.Now().After(e.expiry) {
		c.stats.Misses++
		var zero V
		return zero, false
	}

	c.moveToFront(e)
	c.stats.Hits++
	return e.value, true
}

// Peek returns the value for key without updating recency.
// Returns false if missing or expired.
func (c *Cache[K, V]) Peek(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}

	if !e.expiry.IsZero() && time.Now().After(e.expiry) {
		var zero V
		return zero, false
	}

	return e.value, true
}

// Delete removes the entry for key. Returns true if it existed.
func (c *Cache[K, V]) Delete(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.items[key]
	if !ok {
		return false
	}
	c.unlink(e)
	delete(c.items, key)
	return true
}

// Has reports whether key exists and is not expired.
func (c *Cache[K, V]) Has(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.items[key]
	if !ok {
		return false
	}
	if !e.expiry.IsZero() && time.Now().After(e.expiry) {
		return false
	}
	return true
}

// Len returns the number of non-expired entries.
func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	count := 0
	for _, e := range c.items {
		if e.expiry.IsZero() || !now.After(e.expiry) {
			count++
		}
	}
	return count
}

// Cap returns the capacity.
func (c *Cache[K, V]) Cap() int {
	return c.cap
}

// Clear removes all entries.
func (c *Cache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[K]*entry[K, V])
	c.head.next = c.tail
	c.tail.prev = c.head
}

// Keys returns all non-expired keys in MRU→LRU order.
func (c *Cache[K, V]) Keys() []K {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	keys := make([]K, 0, len(c.items))
	for e := c.head.next; e != c.tail; e = e.next {
		if e.expiry.IsZero() || !now.After(e.expiry) {
			keys = append(keys, e.key)
		}
	}
	return keys
}

// Evict removes and returns the least recently used entry.
// Returns zero values and false if cache is empty.
func (c *Cache[K, V]) Evict() (K, V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	lru := c.tail.prev
	if lru == c.head {
		var zk K
		var zv V
		return zk, zv, false
	}

	c.unlink(lru)
	delete(c.items, lru.key)
	c.stats.Evictions++
	return lru.key, lru.value, true
}

// Stats returns cache statistics.
func (c *Cache[K, V]) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stats
}

// --- internal linked list helpers ---

// insertAfterHead inserts e right after head (MRU position).
func (c *Cache[K, V]) insertAfterHead(e *entry[K, V]) {
	e.prev = c.head
	e.next = c.head.next
	c.head.next.prev = e
	c.head.next = e
}

// unlink removes e from the doubly-linked list.
func (c *Cache[K, V]) unlink(e *entry[K, V]) {
	e.prev.next = e.next
	e.next.prev = e.prev
}

// moveToFront moves an existing entry to MRU position.
func (c *Cache[K, V]) moveToFront(e *entry[K, V]) {
	c.unlink(e)
	c.insertAfterHead(e)
}

// removeLRU removes the least recently used entry (just before tail).
func (c *Cache[K, V]) removeLRU() {
	lru := c.tail.prev
	if lru == c.head {
		return
	}
	c.unlink(lru)
	delete(c.items, lru.key)
	c.stats.Evictions++
}
