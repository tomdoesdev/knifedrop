// Package content compiles the required Core pack. Only the engine sees definitions
// and hook bytecode. A client receives presentation data for the current decision.
package content

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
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

// Load validates before publishing the pack. Its fingerprint prevents silently
// changing the meaning of a saved command when a designer edits the source.
func Load(files fs.FS) (*Pack, error) {
	data, err := fs.ReadFile(files, "core.lua")
	if err != nil {
		return nil, fmt.Errorf("load Core: %w", err)
	}
	return Decode(data)
}

// Decode checks in-memory drafts with exactly the same restrictions as disk.
func Decode(data []byte) (*Pack, error) {
	l := sandbox()
	defer l.Close()
	fn, err := l.Load(bytes.NewReader(data), "core.lua")
	if err != nil {
		return nil, err
	}
	if err = restrict(fn.Proto); err != nil {
		return nil, err
	}
	if err = l.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}); err != nil {
		return nil, err
	}
	var p Pack
	if err = read(l.Get(-1), &p); err != nil {
		return nil, err
	}
	p.revision = fmt.Sprintf("%x", sha256.Sum256(data))
	return &p, p.validate()
}

// Call evaluates a named, capture-free function with one value. It may
// propose an operation. Go still chooses the receiver and validates the result.
func (p *Pack) Call(name string, amount int) (Request, error) {
	script, ok := p.Scripts[name]
	if !ok {
		return Request{}, fmt.Errorf("unknown hook %s", name)
	}
	l := sandbox()
	defer l.Close()
	f := l.NewFunctionFromProto(script.proto)
	if err := l.CallByParam(lua.P{Fn: f, NRet: 1, Protect: true}, lua.LNumber(amount)); err != nil {
		return Request{}, err
	}
	var req Request
	if err := read(l.Get(-1), &req); err != nil {
		return Request{}, err
	}
	if err := p.checkRequest(req); err != nil {
		return Request{}, fmt.Errorf("invalid operation from %s: %v", name, req)
	}
	return req, nil
}

// One strict reader for pack definitions and hook results. Destination types
// distinguish lists from keyed records, even for empty tables. Bound expansion
// because a script can share a table through many references.
func read(v lua.LValue, to any) error {
	d := decoder{left: 20000}
	return d.value("Core", v, reflect.ValueOf(to).Elem())
}

type decoder struct{ left int }

func (d *decoder) value(path string, v lua.LValue, to reflect.Value) error {
	d.left--
	if d.left < 0 {
		return errors.New("content definition size limit exceeded")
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
	if to.Type() != reflect.TypeFor[Script]() || f.Proto.NumUpvalues != 0 {
		return fmt.Errorf("%s: only named hooks without captures are allowed", path)
	}
	to.Set(reflect.ValueOf(Script{f.Proto}))
	return nil
}

func (d *decoder) table(path string, t *lua.LTable, to reflect.Value) error {
	switch to.Kind() {
	case reflect.Map:
		to.Set(reflect.MakeMap(to.Type()))
	case reflect.Slice:
		to.Set(reflect.MakeSlice(to.Type(), t.Len(), t.Len()))
	case reflect.Struct:
		if to.Type() == reflect.TypeFor[Script]() {
			return fmt.Errorf("%s: expected function", path)
		}
	default:
		return fmt.Errorf("%s: unexpected table", path)
	}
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
		return fmt.Errorf("%s: expected a name", path)
	}
	path += "." + string(k)
	if to.Kind() == reflect.Map {
		a := reflect.New(to.Type().Elem()).Elem()
		if err := d.value(path, v, a); err != nil {
			return err
		}
		to.SetMapIndex(reflect.ValueOf(string(k)), a)
		return nil
	}
	f := to.FieldByNameFunc(func(s string) bool { return strings.ToLower(s) == string(k) })
	if !f.CanSet() {
		return fmt.Errorf("%s: unknown field", path)
	}
	return d.value(path, v, f)
}

func (d *decoder) index(path string, key, v lua.LValue, to reflect.Value) error {
	n, ok := key.(lua.LNumber)
	if !ok || n < 1 || int(n) > to.Len() || n != lua.LNumber(int(n)) {
		return fmt.Errorf("%s: expected a list", path)
	}
	return d.value(fmt.Sprintf("%s[%d]", path, int(n)), v, to.Index(int(n)-1))
}
