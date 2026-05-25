package sliceutil

// Filter returns elements for which fn returns true.
func Filter[T any](s []T, fn func(T) bool) []T {
	result := make([]T, 0, len(s))
	for _, v := range s {
		if fn(v) {
			result = append(result, v)
		}
	}
	return result
}

// Map applies fn to each element and returns the results.
func Map[T, U any](s []T, fn func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = fn(v)
	}
	return result
}

// Reduce accumulates elements with fn, starting from init.
func Reduce[T, U any](s []T, init U, fn func(U, T) U) U {
	acc := init
	for _, v := range s {
		acc = fn(acc, v)
	}
	return acc
}

// Contains reports whether s contains v (uses ==).
func Contains[T comparable](s []T, v T) bool {
	for _, elem := range s {
		if elem == v {
			return true
		}
	}
	return false
}

// IndexOf returns the first index of v in s, or -1.
func IndexOf[T comparable](s []T, v T) int {
	for i, elem := range s {
		if elem == v {
			return i
		}
	}
	return -1
}

// Unique returns a new slice with duplicate elements removed (preserves first occurrence).
func Unique[T comparable](s []T) []T {
	seen := make(map[T]struct{}, len(s))
	result := make([]T, 0, len(s))
	for _, v := range s {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}

// Flatten flattens a [][]T into []T.
func Flatten[T any](s [][]T) []T {
	total := 0
	for _, inner := range s {
		total += len(inner)
	}
	result := make([]T, 0, total)
	for _, inner := range s {
		result = append(result, inner...)
	}
	return result
}

// Chunk splits s into chunks of size n (last chunk may be smaller).
func Chunk[T any](s []T, n int) [][]T {
	if n <= 0 {
		return nil
	}
	result := make([][]T, 0, (len(s)+n-1)/n)
	for len(s) > 0 {
		size := n
		if size > len(s) {
			size = len(s)
		}
		result = append(result, s[:size])
		s = s[size:]
	}
	return result
}

// Pair holds two associated values.
type Pair[A, B any] struct {
	First  A
	Second B
}

// Zip combines two slices into pairs; length = min(len(a), len(b)).
func Zip[A, B any](a []A, b []B) []Pair[A, B] {
	length := len(a)
	if len(b) < length {
		length = len(b)
	}
	result := make([]Pair[A, B], length)
	for i := range length {
		result[i] = Pair[A, B]{First: a[i], Second: b[i]}
	}
	return result
}

// Reverse returns a new reversed slice.
func Reverse[T any](s []T) []T {
	result := make([]T, len(s))
	for i, v := range s {
		result[len(s)-1-i] = v
	}
	return result
}

// Last returns the last element and true, or zero value and false if empty.
func Last[T any](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	return s[len(s)-1], true
}

// First returns the first element and true, or zero value and false if empty.
func First[T any](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	return s[0], true
}

// Count returns the number of elements for which fn returns true.
func Count[T any](s []T, fn func(T) bool) int {
	n := 0
	for _, v := range s {
		if fn(v) {
			n++
		}
	}
	return n
}

// Any reports whether any element satisfies fn.
func Any[T any](s []T, fn func(T) bool) bool {
	for _, v := range s {
		if fn(v) {
			return true
		}
	}
	return false
}

// All reports whether all elements satisfy fn.
func All[T any](s []T, fn func(T) bool) bool {
	for _, v := range s {
		if !fn(v) {
			return false
		}
	}
	return true
}

// Without returns a new slice with all occurrences of v removed.
func Without[T comparable](s []T, v T) []T {
	result := make([]T, 0, len(s))
	for _, elem := range s {
		if elem != v {
			result = append(result, elem)
		}
	}
	return result
}

// Compact removes zero values from a slice.
func Compact[T comparable](s []T) []T {
	var zero T
	return Without(s, zero)
}
