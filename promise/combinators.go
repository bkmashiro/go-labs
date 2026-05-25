package promise

import "sync"

// Then registers a callback fn to run after p settles successfully.
// If p fails, the error is propagated to the returned Promise without calling fn.
// Returns a new Promise for the callback's result.
func Then[T, U any](p *Promise[T], fn func(T) (U, error)) *Promise[U] {
	return New(func() (U, error) {
		val, err := p.Await()
		if err != nil {
			var zero U
			return zero, err
		}
		return fn(val)
	})
}

// Catch registers an error handler fn.
// If p succeeds, the value is passed through unchanged.
// If p fails, fn is called with the error and its result becomes the new value.
func Catch[T any](p *Promise[T], fn func(error) (T, error)) *Promise[T] {
	return New(func() (T, error) {
		val, err := p.Await()
		if err != nil {
			return fn(err)
		}
		return val, nil
	})
}

// All waits for all promises to settle.
// Returns a Promise containing all values in order, or the first error encountered.
func All[T any](promises ...*Promise[T]) *Promise[[]T] {
	return New(func() ([]T, error) {
		results := make([]T, len(promises))
		for i, p := range promises {
			val, err := p.Await()
			if err != nil {
				return nil, err
			}
			results[i] = val
		}
		return results, nil
	})
}

// Race returns a Promise that settles as soon as any of the input promises settles.
// The result (value or error) of the first settled promise is used.
func Race[T any](promises ...*Promise[T]) *Promise[T] {
	return New(func() (T, error) {
		type result struct {
			val T
			err error
		}
		ch := make(chan result, len(promises))
		var once sync.Once
		for _, p := range promises {
			p := p
			go func() {
				val, err := p.Await()
				once.Do(func() {
					ch <- result{val, err}
				})
			}()
		}
		r := <-ch
		return r.val, r.err
	})
}
