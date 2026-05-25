package either

// MapRight transforms the Right value of an Either using fn, leaving Left unchanged.
func MapRight[L, R, U any](e Either[L, R], fn func(R) U) Either[L, U] {
	if e.isRight {
		return Right[L, U](fn(e.right))
	}
	return Left[L, U](e.left)
}

// MapLeft transforms the Left value of an Either using fn, leaving Right unchanged.
func MapLeft[L, R, U any](e Either[L, R], fn func(L) U) Either[U, R] {
	if !e.isRight {
		return Left[U, R](fn(e.left))
	}
	return Right[U, R](e.right)
}

// FlatMapRight applies fn to the Right value and returns the resulting Either.
// If e is Left, it is returned unchanged.
func FlatMapRight[L, R, U any](e Either[L, R], fn func(R) Either[L, U]) Either[L, U] {
	if e.isRight {
		return fn(e.right)
	}
	return Left[L, U](e.left)
}
