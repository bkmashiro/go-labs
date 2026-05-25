package interval

import "fmt"

// Ordered is a constraint for types that support < comparison.
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64 | ~string
}

// Interval represents a closed interval [Lo, Hi].
// Lo <= Hi is required (panic if violated).
type Interval[T Ordered] struct {
	Lo T
	Hi T
}

// New creates an interval [lo, hi]. Panics if lo > hi.
func New[T Ordered](lo, hi T) Interval[T] {
	if lo > hi {
		panic(fmt.Sprintf("interval: lo (%v) > hi (%v)", lo, hi))
	}
	return Interval[T]{Lo: lo, Hi: hi}
}

// Point creates a single-point interval [v, v].
func Point[T Ordered](v T) Interval[T] {
	return Interval[T]{Lo: v, Hi: v}
}

// Contains reports whether v is within [Lo, Hi].
func (iv Interval[T]) Contains(v T) bool {
	return v >= iv.Lo && v <= iv.Hi
}

// ContainsInterval reports whether iv fully contains other (other ⊆ iv).
func (iv Interval[T]) ContainsInterval(other Interval[T]) bool {
	return other.Lo >= iv.Lo && other.Hi <= iv.Hi
}

// Overlaps reports whether iv and other share any points.
func (iv Interval[T]) Overlaps(other Interval[T]) bool {
	return iv.Lo <= other.Hi && other.Lo <= iv.Hi
}

// Intersect returns the intersection of iv and other.
// Returns (Interval, true) if they overlap, or (zero, false) if not.
func (iv Interval[T]) Intersect(other Interval[T]) (Interval[T], bool) {
	if !iv.Overlaps(other) {
		var zero Interval[T]
		return zero, false
	}
	lo := iv.Lo
	if other.Lo > lo {
		lo = other.Lo
	}
	hi := iv.Hi
	if other.Hi < hi {
		hi = other.Hi
	}
	return Interval[T]{Lo: lo, Hi: hi}, true
}

// Union returns the smallest interval containing both iv and other.
func (iv Interval[T]) Union(other Interval[T]) Interval[T] {
	lo := iv.Lo
	if other.Lo < lo {
		lo = other.Lo
	}
	hi := iv.Hi
	if other.Hi > hi {
		hi = other.Hi
	}
	return Interval[T]{Lo: lo, Hi: hi}
}

// Adjacent reports whether iv and other share a boundary point but don't overlap
// (i.e., one's Hi equals the other's Lo).
func (iv Interval[T]) Adjacent(other Interval[T]) bool {
	return iv.Hi == other.Lo || other.Hi == iv.Lo
}

// Equal reports whether iv == other.
func (iv Interval[T]) Equal(other Interval[T]) bool {
	return iv.Lo == other.Lo && iv.Hi == other.Hi
}

// String returns a human-readable representation like "[1, 5]".
func (iv Interval[T]) String() string {
	return fmt.Sprintf("[%v, %v]", iv.Lo, iv.Hi)
}
