package run

import (
	"fmt"
	"reflect"
	"testing"

	"knifedrop/internal/check"
)

// Fill gives every field something to hold, so that a copy has to deal with
// it. A field added later is filled too.
func fill(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem())
	case reflect.Struct:
		for i := range v.NumField() {
			fill(v.Field(i))
		}
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fill(v.Index(0))
	case reflect.Array:
		for i := range v.Len() {
			fill(v.Index(i))
		}
	case reflect.Map:
		key, value := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
		fill(value)
		v.Set(reflect.MakeMap(v.Type()))
		v.SetMapIndex(key, value)
	}
}

// Shared lists what two values both point to, so changing one would change
// the other.
func shared(path string, a, b reflect.Value) (found []string) {
	switch a.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map:
		if a.Pointer() == b.Pointer() {
			return []string{path}
		}
	}
	return sharedInside(path, a, b)
}

func sharedInside(path string, a, b reflect.Value) (found []string) {
	switch a.Kind() {
	case reflect.Pointer:
		return shared(path, a.Elem(), b.Elem())
	case reflect.Struct:
		for i := range a.NumField() {
			found = append(found, shared(path+"."+a.Type().Field(i).Name, a.Field(i), b.Field(i))...)
		}
	case reflect.Slice, reflect.Array:
		for i := range a.Len() {
			found = append(found, shared(fmt.Sprintf("%s[%d]", path, i), a.Index(i), b.Index(i))...)
		}
	case reflect.Map:
		return sharedEntries(path, a, b)
	}
	return found
}

func sharedEntries(path string, a, b reflect.Value) (found []string) {
	for _, key := range a.MapKeys() {
		found = append(found, shared(fmt.Sprintf("%s[%v]", path, key), a.MapIndex(key), b.MapIndex(key))...)
	}
	return found
}

// A forecast plays on a copy. If the copy shared a list with the real run,
// pointing at a card could change that run.
func TestCopySharesNothing(t *testing.T) {
	var s state
	fill(reflect.ValueOf(&s).Elem())
	other := s.clone()
	check.ErrorIf(t, !reflect.DeepEqual(s, other), "the copy is different")
	for _, path := range shared("state", reflect.ValueOf(s), reflect.ValueOf(other)) {
		t.Errorf("a copy of the run still shares %s", path)
	}
}
