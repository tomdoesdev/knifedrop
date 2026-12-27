// Package luafile reads Lua files that only describe things, such as how you move, or what
// a card's effects are worth. The rules have a reader of their own, in sim.
package luafile

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// Words is what each word in a file means. It gets the table that was written after it, as JSON.
type Words map[string]func([]byte) error

// Run is one file. It gets nothing to use but the words, so all it can do is describe things.
// The error says where to look.
func Run(files fs.FS, name string, words Words) error {
	text, err := fs.ReadFile(files, name)
	if err != nil {
		return err
	}
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	for word, means := range words {
		L.SetGlobal(word, L.NewFunction(func(L *lua.LState) int {
			if err := written(L.CheckTable(1), means); err != nil {
				L.RaiseError("%s: %v", word, err)
			}
			return 0
		}))
	}
	f, err := L.Load(strings.NewReader(string(text)), name)
	if err != nil {
		return err
	}
	L.Push(f)
	if err := L.PCall(0, 0, nil); err != nil {
		return plain(err)
	}
	return nil
}

// Strictly reads what came after a word, and doesn't let a spelling mistake go past.
func Strictly(b []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(into)
}

func written(table *lua.LTable, means func([]byte) error) error {
	b, err := json.Marshal(plainly(table))
	if err != nil {
		return err
	}
	return means(b)
}

// plain is what went wrong, without the whole of what Lua was doing.
func plain(err error) error {
	if e, ok := errors.AsType[*lua.ApiError](err); ok {
		return errors.New(e.Object.String())
	}
	return err
}

// plainly is something from Lua as Go would have it.
func plainly(v lua.LValue) any {
	switch v := v.(type) {
	case *lua.LTable:
		return fromTable(v)
	case lua.LNumber:
		return float64(v)
	case lua.LString:
		return string(v)
	case lua.LBool:
		return bool(v)
	}
	return nil
}

// fromTable gives nothing for an empty one, because Lua can't say if it's a list.
func fromTable(t *lua.LTable) any {
	if t.Len() > 0 {
		var list []any
		for i := range t.Len() {
			list = append(list, plainly(t.RawGetInt(i+1)))
		}
		return list
	}
	named := map[string]any{}
	t.ForEach(func(k, v lua.LValue) { named[k.String()] = plainly(v) })
	if len(named) == 0 {
		return nil
	}
	return named
}
