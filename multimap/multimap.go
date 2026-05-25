package multimap

import "sync"

// MultiMap maps a key K to a set of values V.
type MultiMap[K comparable, V comparable] struct {
	mu   sync.RWMutex
	data map[K]map[V]struct{}
	len  int
}

// New creates an empty MultiMap.
func New[K comparable, V comparable]() *MultiMap[K, V] {
	return &MultiMap[K, V]{
		data: make(map[K]map[V]struct{}),
	}
}

// Put adds value v for key k (no-op if already present).
func (m *MultiMap[K, V]) Put(k K, v V) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.data[k]; !ok {
		m.data[k] = make(map[V]struct{})
	}
	if _, exists := m.data[k][v]; !exists {
		m.data[k][v] = struct{}{}
		m.len++
	}
}

// PutAll adds all values for key k.
func (m *MultiMap[K, V]) PutAll(k K, values []V) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.data[k]; !ok {
		m.data[k] = make(map[V]struct{})
	}
	for _, v := range values {
		if _, exists := m.data[k][v]; !exists {
			m.data[k][v] = struct{}{}
			m.len++
		}
	}
}

// Get returns all values for key k (nil if key absent).
func (m *MultiMap[K, V]) Get(k K) []V {
	m.mu.RLock()
	defer m.mu.RUnlock()
	set, ok := m.data[k]
	if !ok {
		return nil
	}
	result := make([]V, 0, len(set))
	for v := range set {
		result = append(result, v)
	}
	return result
}

// Remove removes value v from key k. Returns true if removed.
func (m *MultiMap[K, V]) Remove(k K, v V) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	set, ok := m.data[k]
	if !ok {
		return false
	}
	if _, exists := set[v]; !exists {
		return false
	}
	delete(set, v)
	m.len--
	if len(set) == 0 {
		delete(m.data, k)
	}
	return true
}

// RemoveKey removes key k and all its values. Returns true if key existed.
func (m *MultiMap[K, V]) RemoveKey(k K) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	set, ok := m.data[k]
	if !ok {
		return false
	}
	m.len -= len(set)
	delete(m.data, k)
	return true
}

// Contains reports whether key k has value v.
func (m *MultiMap[K, V]) Contains(k K, v V) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	set, ok := m.data[k]
	if !ok {
		return false
	}
	_, exists := set[v]
	return exists
}

// ContainsKey reports whether key k exists.
func (m *MultiMap[K, V]) ContainsKey(k K) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.data[k]
	return ok
}

// Keys returns all keys (order not guaranteed).
func (m *MultiMap[K, V]) Keys() []K {
	m.mu.RLock()
	defer m.mu.RUnlock()
	keys := make([]K, 0, len(m.data))
	for k := range m.data {
		keys = append(keys, k)
	}
	return keys
}

// Values returns all values across all keys (order not guaranteed).
func (m *MultiMap[K, V]) Values() []V {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]V, 0, m.len)
	for _, set := range m.data {
		for v := range set {
			result = append(result, v)
		}
	}
	return result
}

// Len returns the total number of key-value associations.
func (m *MultiMap[K, V]) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.len
}

// KeyCount returns the number of distinct keys.
func (m *MultiMap[K, V]) KeyCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.data)
}

// IsEmpty reports whether the map has no associations.
func (m *MultiMap[K, V]) IsEmpty() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.len == 0
}

// Clear removes all entries.
func (m *MultiMap[K, V]) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = make(map[K]map[V]struct{})
	m.len = 0
}

// Each calls fn for each (key, value) pair.
// If fn returns false, iteration stops.
func (m *MultiMap[K, V]) Each(fn func(k K, v V) bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for k, set := range m.data {
		for v := range set {
			if !fn(k, v) {
				return
			}
		}
	}
}

// EachKey calls fn for each key along with its slice of values.
// If fn returns false, iteration stops.
func (m *MultiMap[K, V]) EachKey(fn func(k K, values []V) bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for k, set := range m.data {
		values := make([]V, 0, len(set))
		for v := range set {
			values = append(values, v)
		}
		if !fn(k, values) {
			return
		}
	}
}

// AsMap returns a copy of the internal map (key → []V).
func (m *MultiMap[K, V]) AsMap() map[K][]V {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[K][]V, len(m.data))
	for k, set := range m.data {
		values := make([]V, 0, len(set))
		for v := range set {
			values = append(values, v)
		}
		result[k] = values
	}
	return result
}

// Invert returns a new MultiMap with keys and values swapped.
func (m *MultiMap[K, V]) Invert() *MultiMap[V, K] {
	m.mu.RLock()
	defer m.mu.RUnlock()
	inv := New[V, K]()
	for k, set := range m.data {
		for v := range set {
			inv.Put(v, k)
		}
	}
	return inv
}
