package luafile

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// A budget counts VM instructions, so stopping a runaway script is independent
// of rendering speed. GopherLua polls Done at each instruction.
type budget struct {
	context.Context
	remaining int
	stop      chan struct{}
}

func (b *budget) Done() <-chan struct{} {
	b.remaining--
	if b.remaining == 0 {
		close(b.stop)
	}
	return b.stop
}

func (b *budget) Err() error {
	if b.remaining <= 0 {
		return errors.New("content instruction limit exceeded")
	}
	return nil
}

// Each evaluation gets an empty environment. No file, clock, package loader,
// math.random, mutable shared globals or live engine handles cross the boundary.
func sandbox() *lua.LState {
	l := lua.NewState(lua.Options{SkipOpenLibs: true, CallStackSize: 64, RegistrySize: 2048})
	l.SetContext(&budget{context.Background(), 50000, make(chan struct{})})
	return l
}

// Check even unexecuted branches. In v1.1.2 the high six bits hold the
// opcode. In particular, concatenation permits exponential string growth.
func restrict(p *lua.FunctionProto) error {
	for _, word := range p.Code {
		switch int(word >> 26) {
		case lua.OP_GETGLOBAL, lua.OP_SETGLOBAL, lua.OP_CONCAT:
			return fmt.Errorf("%s near line %d: globals and concatenation are unavailable", p.SourceName, p.LineDefined)
		}
	}
	for _, sub := range p.FunctionPrototypes {
		if err := restrict(sub); err != nil {
			return err
		}
	}
	return nil
}

// Decode reads a returned table into a typed destination. UI definitions
// and Core share validation and limits, but only Core declares Script fields.
func Decode(name string, data []byte, to any) error {
	v, err := evaluate(name, data)
	if err != nil {
		return err
	}
	return read(name, v, to)
}

// Evaluate runs a file and gives back what it returns.
func evaluate(name string, data []byte) (lua.LValue, error) {
	l := sandbox()
	defer l.Close()
	proto, err := compile(name, data)
	if err != nil {
		return nil, err
	}
	if err = restrict(proto); err != nil {
		return nil, err
	}
	if err = l.CallByParam(lua.P{Fn: l.NewFunctionFromProto(proto), NRet: 1, Protect: true}); err != nil {
		return nil, plain(err)
	}
	return l.Get(-1), nil
}

// Script keeps validated bytecode independent of the short-lived loader.
type Script struct{ proto *lua.FunctionProto }

// Call evaluates a hook in a fresh sandbox, returning only typed data. It gets
// copies, so nothing that it changes can reach the game.
func (s Script) Call(to any, args ...any) error {
	l := sandbox()
	defer l.Close()
	f := l.NewFunctionFromProto(s.proto)
	values := make([]lua.LValue, len(args))
	for i, arg := range args {
		values[i] = give(l, arg)
	}
	if err := l.CallByParam(lua.P{Fn: f, NRet: 1, Protect: true}, values...); err != nil {
		return plain(err)
	}
	return read("request", l.Get(-1), to)
}

// Lazy is a table that works out each entry when a script first asks for it.
type Lazy map[string]func() any

func (z Lazy) table(l *lua.LState) *lua.LTable {
	t, meta := l.NewTable(), l.NewTable()
	meta.RawSetString("__index", l.NewFunction(func(l *lua.LState) int {
		value := lua.LValue(lua.LNil)
		if find, ok := z[lua.LVAsString(l.Get(2))]; ok {
			value = give(l, find())
			l.CheckTable(1).RawSet(l.Get(2), value)
		}
		l.Push(value)
		return 1
	}))
	t.Metatable = meta
	return t
}

// Give turns words, whole numbers, lists and named tables into Lua's own.
func give(l *lua.LState, v any) lua.LValue {
	switch v := v.(type) {
	case string:
		return lua.LString(v)
	case int:
		return lua.LNumber(v)
	case Lazy:
		return v.table(l)
	case []any:
		t := l.NewTable()
		for _, item := range v {
			t.Append(give(l, item))
		}
		return t
	case map[string]any:
		t := l.NewTable()
		for key, item := range v {
			t.RawSetString(key, give(l, item))
		}
		return t
	}
	return lua.LNil
}

// One strict reader for pack definitions and hook results. Destination types
// distinguish lists from keyed records, even for empty tables. Bound expansion
// because a script can share a table through many references.
func read(name string, v lua.LValue, to any) error {
	d := decoder{left: 20000}
	return d.value(name, v, reflect.ValueOf(to).Elem())
}

type decoder struct{ left, depth int }

func (d *decoder) value(path string, v lua.LValue, to reflect.Value) error {
	// Recursive UI groups can refer to themselves through a Lua local.
	d.depth++
	defer func() { d.depth-- }()
	d.left--
	if d.left < 0 || d.depth > 48 {
		return fmt.Errorf("%s: definition size limit exceeded", path)
	}
	if to.Kind() == reflect.Pointer { // it tells a zero from nothing at all
		to.Set(reflect.New(to.Type().Elem()))
		to = to.Elem()
	}
	if to.Kind() == reflect.Bool {
		a, ok := v.(lua.LBool)
		if !ok {
			return fmt.Errorf("%s: expected boolean", path)
		}
		to.SetBool(bool(a))
		return nil
	}
	return d.assign(path, v, to)
}

func (d *decoder) assign(path string, v lua.LValue, to reflect.Value) error {
	switch a := v.(type) {
	case *lua.LTable:
		return d.table(path, a, to)
	case lua.LString:
		if to.Kind() == reflect.String {
			to.SetString(string(a))
			return nil
		}
	case lua.LNumber:
		if to.Kind() == reflect.Int && a == lua.LNumber(int(a)) {
			to.SetInt(int64(a))
			return nil
		}
	case *lua.LFunction:
		return script(path, a, to)
	}
	return fmt.Errorf("%s: expected %s, got %s", path, to.Type(), v.Type())
}

func script(path string, f *lua.LFunction, to reflect.Value) error {
	if to.Type() != reflect.TypeFor[Script]() {
		return fmt.Errorf("%s: expected data, got a function", path)
	}
	if f.Proto.NumUpvalues != 0 {
		return fmt.Errorf("%s: only named hooks without captures are allowed", path)
	}
	to.Set(reflect.ValueOf(Script{f.Proto}))
	return nil
}

func (d *decoder) table(path string, t *lua.LTable, to reflect.Value) error {
	if err := d.prepare(path, t, to); err != nil {
		return err
	}
	return d.fields(path, t, to)
}

// Reject a sparse or oversized list before allocating its backing storage.
func (d *decoder) prepare(path string, t *lua.LTable, to reflect.Value) error {
	switch to.Kind() {
	case reflect.Map:
		to.Set(reflect.MakeMap(to.Type()))
	case reflect.Slice:
		if t.Len() > d.left {
			return errors.New("content definition size limit exceeded")
		}
		to.Set(reflect.MakeSlice(to.Type(), t.Len(), t.Len()))
	case reflect.Struct:
		if to.Type() == reflect.TypeFor[Script]() {
			return fmt.Errorf("%s: expected function", path)
		}
	default:
		return fmt.Errorf("%s: unexpected table", path)
	}
	return nil
}

func (d *decoder) fields(path string, t *lua.LTable, to reflect.Value) error {
	var err error
	n := 0
	t.ForEach(func(k, v lua.LValue) {
		if err == nil {
			err = d.field(path, k, v, to)
			n++
		}
	})
	if err == nil && to.Kind() == reflect.Slice && n != to.Len() {
		return fmt.Errorf("%s: list has holes", path)
	}
	return err
}

func (d *decoder) field(path string, key, v lua.LValue, to reflect.Value) error {
	if to.Kind() == reflect.Slice {
		return d.index(path, key, v, to)
	}
	k, ok := key.(lua.LString)
	if !ok || k == "" {
		return errors.New(strings.TrimPrefix(path+": expected a name", ": "))
	}
	path = strings.TrimPrefix(path+"."+string(k), ".") // a joined file has no path of its own
	if to.Kind() == reflect.Map {
		a := reflect.New(to.Type().Elem()).Elem()
		if err := d.value(path, v, a); err != nil {
			return err
		}
		to.SetMapIndex(reflect.ValueOf(string(k)), a)
		return nil
	}
	f := member(to, string(k))
	if !f.CanSet() {
		return fmt.Errorf("%s: unknown field", path)
	}
	return d.value(path, v, f)
}

// Member is the field that a name in Lua is about. Lua sees the fields of an
// embedded struct as if they were here, so its own name means nothing.
func member(to reflect.Value, key string) reflect.Value {
	f, ok := to.Type().FieldByNameFunc(func(s string) bool { return strings.ToLower(s) == key })
	if !ok || f.Anonymous {
		return reflect.Value{}
	}
	return to.FieldByIndex(f.Index)
}

func (d *decoder) index(path string, key, v lua.LValue, to reflect.Value) error {
	n, ok := key.(lua.LNumber)
	if !ok || n < 1 || int(n) > to.Len() || n != lua.LNumber(int(n)) {
		return fmt.Errorf("%s: expected a list", path)
	}
	return d.value(fmt.Sprintf("%s[%d]", path, int(n)), v, to.Index(int(n)-1))
}
