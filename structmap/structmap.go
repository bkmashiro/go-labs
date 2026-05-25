// Package structmap converts Go structs to/from map[string]any using reflection and struct tags.
package structmap

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// config holds options controlling ToMap/FromMap behavior.
type config struct {
	omitEmpty       bool
	tag             string
	flattenEmbedded bool
	transformKey    func(string) string
}

func defaultConfig() *config {
	return &config{
		tag: "map",
	}
}

// Option configures ToMap/FromMap behavior.
type Option func(*config)

// WithOmitEmpty skips zero-value fields in ToMap output.
func WithOmitEmpty() Option {
	return func(c *config) {
		c.omitEmpty = true
	}
}

// WithTag changes the struct tag name (default "map").
func WithTag(name string) Option {
	return func(c *config) {
		c.tag = name
	}
}

// WithFlattenEmbedded flattens embedded (anonymous) struct fields into the top level.
func WithFlattenEmbedded() Option {
	return func(c *config) {
		c.flattenEmbedded = true
	}
}

// WithTransformKey applies a function to each key name (e.g., strings.ToLower).
func WithTransformKey(fn func(string) string) Option {
	return func(c *config) {
		c.transformKey = fn
	}
}

// fieldInfo holds parsed tag information for a struct field.
type fieldInfo struct {
	name      string // resolved key name
	omitEmpty bool   // per-field omitempty
	skip      bool   // "-" tag
}

// parseTag parses a struct tag value for the configured tag name.
func parseTag(f reflect.StructField, tagName string) fieldInfo {
	tag := f.Tag.Get(tagName)
	if tag == "" {
		return fieldInfo{name: f.Name}
	}
	if tag == "-" {
		return fieldInfo{skip: true}
	}
	parts := strings.Split(tag, ",")
	info := fieldInfo{name: parts[0]}
	if info.name == "" {
		info.name = f.Name
	}
	for _, opt := range parts[1:] {
		if opt == "omitempty" {
			info.omitEmpty = true
		}
	}
	return info
}

// isZero reports whether v is the zero value for its type.
func isZero(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface, reflect.Ptr:
		return v.IsNil()
	case reflect.Struct:
		// A struct is zero if all its fields are zero
		for i := 0; i < v.NumField(); i++ {
			if !isZero(v.Field(i)) {
				return false
			}
		}
		return true
	}
	return false
}

// ToMap converts a struct to map[string]any.
// Uses "map" struct tag for field name override; "-" skips the field.
// Nested structs are recursively converted.
func ToMap(v any, opts ...Option) (map[string]any, error) {
	cfg := defaultConfig()
	for _, o := range opts {
		o(cfg)
	}

	rv := reflect.ValueOf(v)
	// Dereference pointer
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return nil, fmt.Errorf("structmap: ToMap received nil pointer")
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("structmap: ToMap requires a struct, got %s", rv.Kind())
	}

	return toMapValue(rv, cfg)
}

func toMapValue(rv reflect.Value, cfg *config) (map[string]any, error) {
	rt := rv.Type()
	result := make(map[string]any)

	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		fv := rv.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// Handle embedded (anonymous) structs with FlattenEmbedded
		if field.Anonymous && cfg.flattenEmbedded {
			// Dereference pointer to embedded struct
			efv := fv
			for efv.Kind() == reflect.Ptr {
				if efv.IsNil() {
					break
				}
				efv = efv.Elem()
			}
			if efv.Kind() == reflect.Struct {
				sub, err := toMapValue(efv, cfg)
				if err != nil {
					return nil, err
				}
				for k, val := range sub {
					result[k] = val
				}
				continue
			}
		}

		info := parseTag(field, cfg.tag)
		if info.skip {
			continue
		}

		// Determine if we should omit this field
		shouldOmit := cfg.omitEmpty || info.omitEmpty
		if shouldOmit && isZero(fv) {
			continue
		}

		key := info.name
		if cfg.transformKey != nil {
			key = cfg.transformKey(key)
		}

		val, err := toValue(fv, cfg)
		if err != nil {
			return nil, err
		}
		result[key] = val
	}

	return result, nil
}

// toValue converts a reflect.Value to a plain Go value suitable for map[string]any.
func toValue(v reflect.Value, cfg *config) (any, error) {
	// Dereference pointers
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, nil
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Struct:
		return toMapValue(v, cfg)
	case reflect.Slice:
		if v.IsNil() {
			return nil, nil
		}
		result := make([]any, v.Len())
		for i := 0; i < v.Len(); i++ {
			elem, err := toValue(v.Index(i), cfg)
			if err != nil {
				return nil, err
			}
			result[i] = elem
		}
		return result, nil
	case reflect.Map:
		// Pass through map[string]any directly
		return v.Interface(), nil
	case reflect.String:
		return v.String(), nil
	case reflect.Bool:
		return v.Bool(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint(), nil
	case reflect.Float32, reflect.Float64:
		return v.Float(), nil
	case reflect.Interface:
		if v.IsNil() {
			return nil, nil
		}
		return v.Elem().Interface(), nil
	default:
		return v.Interface(), nil
	}
}

// FromMap populates a struct pointer from map[string]any.
// Uses "map" struct tag for field name matching.
// Returns error for type mismatches.
func FromMap(m map[string]any, dest any, opts ...Option) error {
	cfg := defaultConfig()
	for _, o := range opts {
		o(cfg)
	}

	if dest == nil {
		return fmt.Errorf("structmap: FromMap dest must not be nil")
	}
	rv := reflect.ValueOf(dest)
	if rv.Kind() != reflect.Ptr {
		return fmt.Errorf("structmap: FromMap dest must be a pointer, got %s", rv.Kind())
	}
	if rv.IsNil() {
		return fmt.Errorf("structmap: FromMap dest must not be a nil pointer")
	}
	rv = rv.Elem()
	if rv.Kind() != reflect.Struct {
		return fmt.Errorf("structmap: FromMap dest must be a pointer to struct, got pointer to %s", rv.Kind())
	}

	return fromMapValue(m, rv, cfg)
}

func fromMapValue(m map[string]any, rv reflect.Value, cfg *config) error {
	rt := rv.Type()

	// Build a lookup: key -> field index
	keyToField := make(map[string]int)
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		if !field.IsExported() {
			continue
		}

		// Handle embedded anonymous structs
		if field.Anonymous && cfg.flattenEmbedded {
			fv := rv.Field(i)
			for fv.Kind() == reflect.Ptr {
				if fv.IsNil() {
					fv.Set(reflect.New(fv.Type().Elem()))
				}
				fv = fv.Elem()
			}
			if fv.Kind() == reflect.Struct {
				if err := fromMapValue(m, fv, cfg); err != nil {
					return err
				}
				continue
			}
		}

		info := parseTag(field, cfg.tag)
		if info.skip {
			continue
		}
		key := info.name
		if cfg.transformKey != nil {
			key = cfg.transformKey(key)
		}
		keyToField[key] = i
	}

	for key, val := range m {
		lookupKey := key
		if cfg.transformKey != nil {
			lookupKey = cfg.transformKey(key)
		}
		idx, ok := keyToField[lookupKey]
		if !ok {
			// Also try untransformed
			idx, ok = keyToField[key]
			if !ok {
				continue
			}
		}
		field := rv.Field(idx)
		if err := setField(field, val, cfg); err != nil {
			return fmt.Errorf("structmap: field %q: %w", key, err)
		}
	}
	return nil
}

// setField sets field f to value val, performing type coercion as needed.
func setField(f reflect.Value, val any, cfg *config) error {
	if val == nil {
		// Leave field at zero value
		return nil
	}

	// Handle pointer fields: allocate if nil
	if f.Kind() == reflect.Ptr {
		if f.IsNil() {
			f.Set(reflect.New(f.Type().Elem()))
		}
		f = f.Elem()
	}

	rv := reflect.ValueOf(val)

	// Nested struct from map
	if f.Kind() == reflect.Struct {
		subMap, ok := val.(map[string]any)
		if !ok {
			return fmt.Errorf("expected map[string]any for struct field, got %T", val)
		}
		return fromMapValue(subMap, f, cfg)
	}

	// Slice
	if f.Kind() == reflect.Slice {
		srcSlice, ok := val.([]any)
		if !ok {
			// Try direct assignment if types match
			if rv.Type().AssignableTo(f.Type()) {
				f.Set(rv)
				return nil
			}
			return fmt.Errorf("expected []any for slice field, got %T", val)
		}
		newSlice := reflect.MakeSlice(f.Type(), len(srcSlice), len(srcSlice))
		for i, elem := range srcSlice {
			if err := setField(newSlice.Index(i), elem, cfg); err != nil {
				return fmt.Errorf("slice[%d]: %w", i, err)
			}
		}
		f.Set(newSlice)
		return nil
	}

	// Try direct assignment
	if rv.Type().AssignableTo(f.Type()) {
		f.Set(rv)
		return nil
	}

	// Type coercion
	switch f.Kind() {
	case reflect.String:
		switch v := val.(type) {
		case string:
			f.SetString(v)
		default:
			f.SetString(fmt.Sprintf("%v", val))
		}
		return nil

	case reflect.Bool:
		switch v := val.(type) {
		case bool:
			f.SetBool(v)
		default:
			return fmt.Errorf("cannot coerce %T to bool", val)
		}
		return nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		switch v := val.(type) {
		case int:
			f.SetInt(int64(v))
		case int8:
			f.SetInt(int64(v))
		case int16:
			f.SetInt(int64(v))
		case int32:
			f.SetInt(int64(v))
		case int64:
			f.SetInt(v)
		case float32:
			f.SetInt(int64(v))
		case float64:
			f.SetInt(int64(v))
		case string:
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return fmt.Errorf("cannot parse %q as int: %w", v, err)
			}
			f.SetInt(n)
		default:
			return fmt.Errorf("cannot coerce %T to %s", val, f.Kind())
		}
		return nil

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		switch v := val.(type) {
		case uint:
			f.SetUint(uint64(v))
		case uint8:
			f.SetUint(uint64(v))
		case uint16:
			f.SetUint(uint64(v))
		case uint32:
			f.SetUint(uint64(v))
		case uint64:
			f.SetUint(v)
		case int:
			f.SetUint(uint64(v))
		case int64:
			f.SetUint(uint64(v))
		case float64:
			f.SetUint(uint64(v))
		case string:
			n, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				return fmt.Errorf("cannot parse %q as uint: %w", v, err)
			}
			f.SetUint(n)
		default:
			return fmt.Errorf("cannot coerce %T to %s", val, f.Kind())
		}
		return nil

	case reflect.Float32, reflect.Float64:
		switch v := val.(type) {
		case float32:
			f.SetFloat(float64(v))
		case float64:
			f.SetFloat(v)
		case int:
			f.SetFloat(float64(v))
		case int64:
			f.SetFloat(float64(v))
		case string:
			n, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return fmt.Errorf("cannot parse %q as float: %w", v, err)
			}
			f.SetFloat(n)
		default:
			return fmt.Errorf("cannot coerce %T to %s", val, f.Kind())
		}
		return nil
	}

	// Try convertible types
	if rv.Type().ConvertibleTo(f.Type()) {
		f.Set(rv.Convert(f.Type()))
		return nil
	}

	return fmt.Errorf("cannot assign %T to %s", val, f.Type())
}
