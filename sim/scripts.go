package sim

import (
	"context"
	"errors"
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

const (
	acts  = true  // a script that changes the fight
	looks = false // a script that answers a question, which can be asked at any time
)

// script calls a Lua function with the fight, and anything else it gets to see.
type script func(f *Fight, args ...any) lua.LValue

// script reads a function, or nil if there isn't one.
func (in *interpreter) script(d *definition, field string, acts bool) script {
	call := in.callback(d, field)
	if call == nil {
		return nil
	}
	return func(f *Fight, args ...any) lua.LValue {
		return call(append([]any{game{f, acts}}, args...)...)
	}
}

// game is a fight, as a script gets to see it.
type game struct {
	*Fight
	acts bool
}

// callback calls a Lua function that isn't about a fight, with whatever it gets to see.
type callback func(args ...any) lua.LValue

// callback reads one, or nil if there isn't one.
func (in *interpreter) callback(d *definition, field string) callback {
	fn, ok := d.get(field, lua.LTFunction).(*lua.LFunction)
	if !ok {
		return nil
	}
	name := d.kind + " " + d.id + "." + field
	if _, taken := in.scripts[name]; taken {
		d.fail("there are two scripts called %q", name)
	}
	in.scripts[name] = fn
	lib := in.lib // any interpreter can run it, not just this one
	return func(args ...any) lua.LValue { return lib.run(name, args...) }
}

// run calls a script. If it goes wrong, that's a mistake in our own files, so
// it stops the game like any other bug.
func (lib *library) run(name string, args ...any) lua.LValue {
	in := lib.spare.take()
	if in == nil {
		var err error
		if in, err = lib.interpreter(); err != nil {
			panic(err)
		}
	}
	var values []lua.LValue
	for _, arg := range args {
		values = append(values, in.value(arg))
	}
	in.limit.used = 0
	if err := in.L.CallByParam(lua.P{Fn: in.scripts[name], NRet: 1, Protect: true}, values...); err != nil {
		panic(fmt.Sprintf("%s: %v", name, plain(err)))
	}
	answer := in.L.Get(-1)
	in.L.Pop(1)
	lib.spare.put(in)
	return answer
}

// value is how a script sees something from the rules. It can only look inside
// the kinds of thing that have a view. Anything else, such as a target, it can just pass on.
func (in *interpreter) value(v any) lua.LValue {
	switch v := v.(type) {
	case int:
		return lua.LNumber(v)
	case game:
		if v.acts {
			return &lua.LUserData{Value: v.Fight, Metatable: in.acts}
		}
		return &lua.LUserData{Value: v.Fight, Metatable: in.looks}
	case Enemy:
		return &lua.LUserData{Value: v, Metatable: in.enemy}
	case moment:
		return &lua.LUserData{Value: v, Metatable: in.moment}
	}
	return in.boardValue(v)
}

// boardValue is for the scripts that aren't about a fight.
func (in *interpreter) boardValue(v any) lua.LValue {
	switch v := v.(type) {
	case *delver:
		return &lua.LUserData{Value: v, Metatable: in.row}
	case *Person:
		return &lua.LUserData{Value: v, Metatable: in.you}
	case asking:
		return &lua.LUserData{Value: v, Metatable: in.offer}
	case Victory:
		return &lua.LUserData{Value: v, Metatable: in.victory}
	case floorCards:
		return &lua.LUserData{Value: v, Metatable: in.floor}
	}
	return &lua.LUserData{Value: v, Metatable: lua.LNil}
}

// limit stops a script that never ends. Lua asks whether it's done before every
// instruction, so this counts them. A time limit would depend on the computer,
// and the same fight has to go the same way everywhere.
type limit struct {
	context.Context
	used int
}

func newLimit() *limit { return &limit{Context: context.Background()} }

const mostInstructions = 100_000 // far more than any real script needs

var alreadyDone = func() chan struct{} {
	c := make(chan struct{})
	close(c)
	return c
}()

func (l *limit) Done() <-chan struct{} {
	if l.used++; l.used > mostInstructions {
		return alreadyDone
	}
	return nil
}

func (l *limit) Err() error { return errors.New("this script never ends") }

// view decides what a script sees of something: values it can read, and
// functions it can call. It can never change either.
func view[T any](L *lua.LState, name string, fields map[string]func(T) lua.LValue, functions map[string]lua.LGFunction, why string) *lua.LTable {
	calls := L.SetFuncs(L.NewTable(), functions)
	if why != "" {
		why = ", because " + why
	}
	return L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{
		"__index": func(L *lua.LState) int {
			key := L.Get(2).String()
			if read, ok := fields[key]; ok {
				L.Push(read(L.CheckUserData(1).Value.(T)))
				return 1
			}
			call := calls.RawGetString(key)
			if call == lua.LNil {
				L.RaiseError("%s has nothing called %q here%s", name, key, why)
			}
			L.Push(call)
			return 1
		},
		"__newindex": func(L *lua.LState) int {
			L.RaiseError("a script can't set %s.%s", name, L.Get(2).String())
			return 0
		},
	})
}

// remembersNothing refuses a script that could behave differently the second
// time. Each interpreter has its own variables, so replays would drift apart,
// and working out what a card would do could change the real fight.
func remembersNothing(fn *lua.LFunction, seen map[*lua.LFunction]bool) error {
	if seen[fn] || fn.IsG {
		return nil
	}
	seen[fn] = true
	if changesOutside(fn.Proto) {
		return errors.New("a script can't change a variable from outside it")
	}
	for i, up := range fn.Upvalues {
		if err := cannotChange(up.Value(), fn.Proto.DbgUpvalues[i], seen); err != nil {
			return err
		}
	}
	return nil
}

// cannotChange is for something that a script uses from outside it.
func cannotChange(v lua.LValue, name string, seen map[*lua.LFunction]bool) error {
	switch v := v.(type) {
	case *lua.LTable:
		return fmt.Errorf("a script can't use the table %q from outside it, because it could change it", name)
	case *lua.LFunction:
		return remembersNothing(v, seen)
	}
	return nil
}

func changesOutside(p *lua.FunctionProto) bool {
	return slices.ContainsFunc(p.Code, func(instruction uint32) bool { return int(instruction>>26) == lua.OP_SETUPVAL }) ||
		slices.ContainsFunc(p.FunctionPrototypes, changesOutside)
}

// plain drops the stack trace from an error. The file and line are enough.
func plain(err error) error {
	if e, ok := errors.AsType[*lua.ApiError](err); ok {
		return errors.New(e.Object.String())
	}
	return err
}
