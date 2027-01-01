package content

import (
	"reflect"
	"strings"
)

// Field describes the exact shape accepted by decoder.value. Only table
// keys are lower-cased. Names inside authored maps are case-sensitive.
type Field struct {
	Name, Key, Kind string
	Element         *Field
	Children        []Field
}

func Schema() Field { return describe("Pack", reflect.TypeFor[Pack]()) }
func describe(name string, t reflect.Type) Field {
	field := Field{Name: name, Key: strings.ToLower(name), Kind: t.Kind().String()}
	if t == reflect.TypeFor[Script]() {
		field.Kind = "script"
		return field
	}
	switch t.Kind() {
	case reflect.Map, reflect.Slice:
		element := describe(t.Elem().Name(), t.Elem())
		field.Element = &element
	case reflect.Struct:
		field.Children = children(t)
	}
	return field
}
func children(t reflect.Type) []Field {
	var fields []Field
	for i := range t.NumField() {
		child := t.Field(i)
		if child.Anonymous { // Lua sees its fields as if they were here
			fields = append(fields, children(child.Type)...)
			continue
		}
		if child.IsExported() {
			fields = append(fields, describe(child.Name, child.Type))
		}
	}
	return fields
}
