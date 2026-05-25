// Package set provides a generic, concurrency-safe unordered collection of unique comparable values,
// along with standard mathematical set operations.
package set

import "sync"

// Set is a generic unordered collection of unique comparable values.
type Set[T comparable] struct {
	mu      sync.RWMutex
	members map[T]struct{}
}

// New creates an empty Set.
func New[T comparable]() *Set[T] {
	return &Set[T]{members: make(map[T]struct{})}
}

// Of creates a Set containing the given elements.
func Of[T comparable](elems ...T) *Set[T] {
	s := New[T]()
	for _, e := range elems {
		s.members[e] = struct{}{}
	}
	return s
}

// Add adds elements to the set.
func (s *Set[T]) Add(elems ...T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range elems {
		s.members[e] = struct{}{}
	}
}

// Remove removes elements from the set.
func (s *Set[T]) Remove(elems ...T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range elems {
		delete(s.members, e)
	}
}

// Has reports whether the element is in the set.
func (s *Set[T]) Has(elem T) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.members[elem]
	return ok
}

// Len returns the number of elements.
func (s *Set[T]) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.members)
}

// IsEmpty reports whether the set is empty.
func (s *Set[T]) IsEmpty() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.members) == 0
}

// Clear removes all elements.
func (s *Set[T]) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.members = make(map[T]struct{})
}

// Members returns all elements (order not guaranteed).
func (s *Set[T]) Members() []T {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]T, 0, len(s.members))
	for e := range s.members {
		out = append(out, e)
	}
	return out
}

// Each calls fn for each element. If fn returns false, stops early.
func (s *Set[T]) Each(fn func(T) bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for e := range s.members {
		if !fn(e) {
			return
		}
	}
}

// Clone returns a shallow copy.
func (s *Set[T]) Clone() *Set[T] {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c := New[T]()
	for e := range s.members {
		c.members[e] = struct{}{}
	}
	return c
}

// Union returns a new set with all elements from both sets.
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	s.mu.RLock()
	defer s.mu.RUnlock()
	other.mu.RLock()
	defer other.mu.RUnlock()

	out := New[T]()
	for e := range s.members {
		out.members[e] = struct{}{}
	}
	for e := range other.members {
		out.members[e] = struct{}{}
	}
	return out
}

// Intersect returns a new set with elements in both sets.
func (s *Set[T]) Intersect(other *Set[T]) *Set[T] {
	s.mu.RLock()
	defer s.mu.RUnlock()
	other.mu.RLock()
	defer other.mu.RUnlock()

	out := New[T]()
	for e := range s.members {
		if _, ok := other.members[e]; ok {
			out.members[e] = struct{}{}
		}
	}
	return out
}

// Difference returns a new set with elements in s but not in other.
func (s *Set[T]) Difference(other *Set[T]) *Set[T] {
	s.mu.RLock()
	defer s.mu.RUnlock()
	other.mu.RLock()
	defer other.mu.RUnlock()

	out := New[T]()
	for e := range s.members {
		if _, ok := other.members[e]; !ok {
			out.members[e] = struct{}{}
		}
	}
	return out
}

// SymmetricDifference returns elements in either set but not both.
func (s *Set[T]) SymmetricDifference(other *Set[T]) *Set[T] {
	s.mu.RLock()
	defer s.mu.RUnlock()
	other.mu.RLock()
	defer other.mu.RUnlock()

	out := New[T]()
	for e := range s.members {
		if _, ok := other.members[e]; !ok {
			out.members[e] = struct{}{}
		}
	}
	for e := range other.members {
		if _, ok := s.members[e]; !ok {
			out.members[e] = struct{}{}
		}
	}
	return out
}

// IsSubsetOf reports whether every element of s is in other.
func (s *Set[T]) IsSubsetOf(other *Set[T]) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	other.mu.RLock()
	defer other.mu.RUnlock()

	for e := range s.members {
		if _, ok := other.members[e]; !ok {
			return false
		}
	}
	return true
}

// IsSupersetOf reports whether s contains every element of other.
func (s *Set[T]) IsSupersetOf(other *Set[T]) bool {
	return other.IsSubsetOf(s)
}

// IsDisjoint reports whether s and other share no elements.
func (s *Set[T]) IsDisjoint(other *Set[T]) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	other.mu.RLock()
	defer other.mu.RUnlock()

	// Iterate over the smaller set for efficiency.
	small, large := s.members, other.members
	if len(small) > len(large) {
		small, large = large, small
	}
	for e := range small {
		if _, ok := large[e]; ok {
			return false
		}
	}
	return true
}

// Equal reports whether s and other contain exactly the same elements.
func (s *Set[T]) Equal(other *Set[T]) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	other.mu.RLock()
	defer other.mu.RUnlock()

	if len(s.members) != len(other.members) {
		return false
	}
	for e := range s.members {
		if _, ok := other.members[e]; !ok {
			return false
		}
	}
	return true
}

// Pop removes and returns an arbitrary element. Returns zero value and false if empty.
func (s *Set[T]) Pop() (T, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for e := range s.members {
		delete(s.members, e)
		return e, true
	}
	var zero T
	return zero, false
}
