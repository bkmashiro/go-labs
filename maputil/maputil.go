package maputil

// Entry holds a key-value pair from a map.
type Entry[K comparable, V any] struct {
	Key K
	Val V
}

// Keys returns all keys in m (order unspecified).
func Keys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Values returns all values in m (order unspecified).
func Values[K comparable, V any](m map[K]V) []V {
	vals := make([]V, 0, len(m))
	for _, v := range m {
		vals = append(vals, v)
	}
	return vals
}

// Entries returns key-value pairs as a slice of Entry.
func Entries[K comparable, V any](m map[K]V) []Entry[K, V] {
	entries := make([]Entry[K, V], 0, len(m))
	for k, v := range m {
		entries = append(entries, Entry[K, V]{Key: k, Val: v})
	}
	return entries
}

// Copy returns a shallow copy of m.
func Copy[K comparable, V any](m map[K]V) map[K]V {
	out := make(map[K]V, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// Merge returns a new map with all entries from all maps. Later maps win on key collision.
func Merge[K comparable, V any](maps ...map[K]V) map[K]V {
	out := make(map[K]V)
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// Filter returns a new map with only entries for which fn(k, v) returns true.
func Filter[K comparable, V any](m map[K]V, fn func(K, V) bool) map[K]V {
	out := make(map[K]V)
	for k, v := range m {
		if fn(k, v) {
			out[k] = v
		}
	}
	return out
}

// Map applies fn to each value and returns a new map with the same keys.
func Map[K comparable, V, U any](m map[K]V, fn func(K, V) U) map[K]U {
	out := make(map[K]U, len(m))
	for k, v := range m {
		out[k] = fn(k, v)
	}
	return out
}

// Invert swaps keys and values. Panics if values are not unique.
func Invert[K, V comparable](m map[K]V) map[V]K {
	out := make(map[V]K, len(m))
	for k, v := range m {
		if _, exists := out[v]; exists {
			panic("maputil.Invert: duplicate value")
		}
		out[v] = k
	}
	return out
}

// Contains reports whether key k is in m.
func Contains[K comparable, V any](m map[K]V, k K) bool {
	_, ok := m[k]
	return ok
}

// GetOr returns m[k] or defaultVal if k is not present.
func GetOr[K comparable, V any](m map[K]V, k K, defaultVal V) V {
	if v, ok := m[k]; ok {
		return v
	}
	return defaultVal
}

// GroupBy groups values of a slice by a key function.
func GroupBy[K comparable, V any](items []V, fn func(V) K) map[K][]V {
	out := make(map[K][]V)
	for _, item := range items {
		k := fn(item)
		out[k] = append(out[k], item)
	}
	return out
}

// CountBy counts items in a slice by key.
func CountBy[K comparable, V any](items []V, fn func(V) K) map[K]int {
	out := make(map[K]int)
	for _, item := range items {
		out[fn(item)]++
	}
	return out
}

// ToMap converts a slice to a map using a key function.
func ToMap[K comparable, V any](items []V, fn func(V) K) map[K]V {
	out := make(map[K]V, len(items))
	for _, item := range items {
		out[fn(item)] = item
	}
	return out
}

// Equal reports whether two maps have identical keys and values.
func Equal[K, V comparable](a, b map[K]V) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || va != vb {
			return false
		}
	}
	return true
}
