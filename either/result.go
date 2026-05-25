package either

// Result[T] is Either[error, T] — a common specialisation for error handling.
// Because Go 1.22 does not support generic type aliases, Result is defined as
// a named wrapper so that the helper functions below can be typed cleanly.
// It embeds Either[error, T] so all Either methods are promoted.
type Result[T any] struct {
	Either[error, T]
}

// Ok creates a successful Result holding v.
func Ok[T any](v T) Result[T] {
	return Result[T]{Either: Right[error, T](v)}
}

// Err creates a failed Result holding err.
func Err[T any](err error) Result[T] {
	return Result[T]{Either: Left[error, T](err)}
}

// IsOk reports whether r is a successful Result.
func IsOk[T any](r Result[T]) bool { return r.IsRight() }

// IsErr reports whether r is a failed Result.
func IsErr[T any](r Result[T]) bool { return r.IsLeft() }

// Unwrap returns the value from a successful Result. Panics if the Result holds
// an error.
func Unwrap[T any](r Result[T]) T {
	if !r.IsRight() {
		panic("either: Unwrap called on an Err result: " + r.left.Error())
	}
	return r.right
}

// UnwrapErr returns the error from a failed Result. Panics if the Result is Ok.
func UnwrapErr[T any](r Result[T]) error {
	if r.IsRight() {
		panic("either: UnwrapErr called on an Ok result")
	}
	return r.left
}

// UnwrapOr returns the value if Ok, or defaultVal if Err.
func UnwrapOr[T any](r Result[T], defaultVal T) T {
	if r.IsRight() {
		return r.right
	}
	return defaultVal
}
