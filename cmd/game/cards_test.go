package main

import (
	"reflect"
	"testing"

	"knifedrop/sim"
)

// Every part of a card has to be in its key, or it could be drawn as a different one.
func TestCardsThatLookDifferentHaveDifferentKeys(t *testing.T) {
	seen := map[string]string{"": "nothing"}
	check := func(name string, f face) {
		key := string(f.key(nil))
		if other := seen[key]; other != "" {
			t.Errorf("%s has the same key as %s", name, other)
		}
		seen[key] = name
	}
	check("a plain card", face{})
	for i, field := range reflect.VisibleFields(reflect.TypeFor[face]()) {
		var f face
		fill(reflect.ValueOf(&f).Elem().Field(i))
		check(field.Name, f)
	}
	for i, field := range reflect.VisibleFields(reflect.TypeFor[sim.Sign]()) {
		var s sim.Sign
		fill(reflect.ValueOf(&s).Elem().Field(i))
		check("a sign's "+field.Name, face{Lines: []sim.Signs{{s}}})
	}
	check("two signs", face{Lines: []sim.Signs{{{}, {}}}})
	check("two lines", face{Lines: []sim.Signs{{{}}, {{}}}})
}

// fill puts something in a field, whatever kind it is.
func fill(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Int:
		v.SetInt(7)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
	}
}
