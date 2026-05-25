// Package either provides an Either[L, R] discriminated union type and a
// Result[T] specialisation for idiomatic error handling without external
// dependencies.
package either

import "fmt"

// Either holds either a Left value or a Right value, never both.
// By convention, Left represents failure/error and Right represents success.
type Either[L, R any] struct {
	left    L
	right   R
	isRight bool
}

// Left creates an Either with a Left value.
func Left[L, R any](v L) Either[L, R] {
	return Either[L, R]{left: v, isRight: false}
}

// Right creates an Either with a Right value.
func Right[L, R any](v R) Either[L, R] {
	return Either[L, R]{right: v, isRight: true}
}

// IsLeft reports whether this is a Left value.
func (e Either[L, R]) IsLeft() bool { return !e.isRight }

// IsRight reports whether this is a Right value.
func (e Either[L, R]) IsRight() bool { return e.isRight }

// GetLeft returns the Left value and true, or the zero value and false if Right.
func (e Either[L, R]) GetLeft() (L, bool) {
	if e.isRight {
		var zero L
		return zero, false
	}
	return e.left, true
}

// GetRight returns the Right value and true, or the zero value and false if Left.
func (e Either[L, R]) GetRight() (R, bool) {
	if !e.isRight {
		var zero R
		return zero, false
	}
	return e.right, true
}

// UnwrapLeft returns the Left value. Panics if this is a Right.
func (e Either[L, R]) UnwrapLeft() L {
	if e.isRight {
		panic("either: UnwrapLeft called on a Right value")
	}
	return e.left
}

// UnwrapRight returns the Right value. Panics if this is a Left.
func (e Either[L, R]) UnwrapRight() R {
	if !e.isRight {
		panic("either: UnwrapRight called on a Left value")
	}
	return e.right
}

// Fold applies leftFn if Left, rightFn if Right.
func (e Either[L, R]) Fold(leftFn func(L), rightFn func(R)) {
	if e.isRight {
		rightFn(e.right)
	} else {
		leftFn(e.left)
	}
}

// String returns "Left(v)" or "Right(v)".
func (e Either[L, R]) String() string {
	if e.isRight {
		return fmt.Sprintf("Right(%v)", e.right)
	}
	return fmt.Sprintf("Left(%v)", e.left)
}
