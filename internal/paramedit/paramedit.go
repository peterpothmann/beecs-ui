// Package paramedit reads and writes beecs parameters by path, e.g. "Nursing.MaxEggsPerDay".
package paramedit

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/mlange-42/beecs/params"
)

// field returns the addressable field at path. A leading "params." is ignored.
func field(p *params.DefaultParams, path string) (reflect.Value, error) {
	parts := strings.Split(strings.TrimPrefix(path, "params."), ".")
	v := reflect.ValueOf(p).Elem()
	for _, name := range parts {
		if v.Kind() != reflect.Struct {
			return reflect.Value{}, fmt.Errorf("parameter %s: %s is not a group", path, v.Type())
		}
		v = v.FieldByName(name)
		if !v.IsValid() {
			return reflect.Value{}, fmt.Errorf("parameter %s does not exist", path)
		}
	}
	return v, nil
}

// Get returns the value at path as float64, int, bool or string.
func Get(p *params.DefaultParams, path string) (any, error) {
	v, err := field(p, path)
	if err != nil {
		return nil, err
	}
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		return v.Float(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return int(v.Int()), nil
	case reflect.Bool:
		return v.Bool(), nil
	case reflect.String:
		return v.String(), nil
	}
	return nil, fmt.Errorf("parameter %s has unsupported type %s", path, v.Type())
}

// Set sets the value at path. Numbers are converted to the field type.
func Set(p *params.DefaultParams, path string, value any) error {
	v, err := field(p, path)
	if err != nil {
		return err
	}
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		f, ok := toFloat(value)
		if !ok {
			return fmt.Errorf("parameter %s needs a number, got %T", path, value)
		}
		v.SetFloat(f)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		f, ok := toFloat(value)
		if !ok || f != float64(int64(f)) {
			return fmt.Errorf("parameter %s needs a whole number, got %v", path, value)
		}
		v.SetInt(int64(f))
	case reflect.Bool:
		b, ok := value.(bool)
		if !ok {
			return fmt.Errorf("parameter %s needs true or false, got %v", path, value)
		}
		v.SetBool(b)
	case reflect.String:
		s, ok := value.(string)
		if !ok {
			return fmt.Errorf("parameter %s needs text, got %v", path, value)
		}
		v.SetString(s)
	default:
		return fmt.Errorf("parameter %s has unsupported type %s", path, v.Type())
	}
	return nil
}

func toFloat(value any) (float64, bool) {
	switch x := value.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	}
	return 0, false
}
