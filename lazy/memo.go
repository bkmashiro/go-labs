package lazy

import "sync"

// Memoize wraps fn and returns a new function that caches results by input key.
// K must be comparable. The returned function is safe for concurrent use.
func Memoize[K comparable, V any](fn func(K) V) func(K) V {
	var mu sync.Mutex
	cache := make(map[K]V)
	return func(k K) V {
		mu.Lock()
		defer mu.Unlock()
		if v, ok := cache[k]; ok {
			return v
		}
		v := fn(k)
		cache[k] = v
		return v
	}
}

// MemoizeErr wraps fn (which may return an error) and caches results by key.
// Both the value and error are cached after the first call for a given key.
// The returned function is safe for concurrent use.
func MemoizeErr[K comparable, V any](fn func(K) (V, error)) func(K) (V, error) {
	type entry struct {
		value V
		err   error
	}
	var mu sync.Mutex
	cache := make(map[K]entry)
	return func(k K) (V, error) {
		mu.Lock()
		defer mu.Unlock()
		if e, ok := cache[k]; ok {
			return e.value, e.err
		}
		v, err := fn(k)
		cache[k] = entry{value: v, err: err}
		return v, err
	}
}
