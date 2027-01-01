package luafile

import (
	"bytes"
	"fmt"
	"reflect"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/ast"
	"github.com/yuin/gopher-lua/parse"
)

func compile(name string, data []byte) (*lua.FunctionProto, error) {
	chunk, err := parse.Parse(bytes.NewReader(data), name)
	if err != nil {
		return nil, err
	}
	if err := repeated(name, reflect.ValueOf(chunk)); err != nil {
		return nil, err
	}
	return lua.Compile(chunk, name)
}

// Repeated finds a name that one table has twice. Lua would keep the last one
// and say nothing, so a pasted definition could quietly replace another.
func repeated(name string, v reflect.Value) error {
	if t, ok := v.Interface().(*ast.TableExpr); ok {
		if err := twice(name, t); err != nil {
			return err
		}
	}
	for _, part := range parts(v) {
		if err := repeated(name, part); err != nil {
			return err
		}
	}
	return nil
}

func twice(name string, t *ast.TableExpr) error {
	first := map[string]int{}
	for _, f := range t.Fields {
		key, ok := f.Key.(*ast.StringExpr)
		if !ok {
			continue
		}
		if line := first[key.Value]; line > 0 {
			return fmt.Errorf("%s line %d: this table already has %s on line %d", name, key.Line(), key.Value, line)
		}
		first[key.Value] = key.Line()
	}
	return nil
}

// Parts are what a piece of parsed Lua is made of.
func parts(v reflect.Value) []reflect.Value {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			return []reflect.Value{v.Elem()}
		}
	case reflect.Slice:
		return items(v)
	case reflect.Struct:
		return fields(v)
	}
	return nil
}

func items(v reflect.Value) []reflect.Value {
	out := make([]reflect.Value, v.Len())
	for i := range out {
		out[i] = v.Index(i)
	}
	return out
}

func fields(v reflect.Value) (out []reflect.Value) {
	for field, value := range v.Fields() {
		if field.IsExported() {
			out = append(out, value)
		}
	}
	return out
}
