// Package luafile reads Lua files that only describe things. Decode is for a file that returns one
// table, such as a window. Join is for a table in several files, such as Core. Run is for a list of
// words, such as how everyone moves.
package luafile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"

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
	proto, err := compile(name, text)
	if err != nil {
		return err
	}
	L := sandbox()
	defer L.Close()
	for word, means := range words {
		L.SetGlobal(word, L.NewFunction(func(L *lua.LState) int {
			if err := written(L.CheckTable(1), means); err != nil {
				L.RaiseError("%s: %v", word, err)
			}
			return 0
		}))
	}
	L.Push(L.NewFunctionFromProto(proto))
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
	v, err := fromTable(table)
	if err != nil {
		return err
	}
	b, err := json.Marshal(v)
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
func plainly(v lua.LValue) (any, error) {
	switch v := v.(type) {
	case *lua.LTable:
		return fromTable(v)
	case lua.LNumber:
		return float64(v), nil
	case lua.LString:
		return string(v), nil
	case lua.LBool:
		return bool(v), nil
	}
	return nil, fmt.Errorf("a %s can’t describe anything", v.Type())
}

// fromTable gives nothing for an empty one, because Lua can't say if it's a list.
func fromTable(t *lua.LTable) (any, error) {
	var list []any
	named := map[string]any{}
	var wrong error
	t.ForEach(func(k, v lua.LValue) {
		each, err := plainly(v)
		wrong = errors.Join(wrong, err)
		if n, ok := k.(lua.LNumber); ok && int(n) == len(list)+1 {
			list = append(list, each)
		} else {
			named[k.String()] = each
		}
	})
	switch {
	case wrong != nil:
		return nil, wrong
	case len(list) > 0 && len(named) > 0:
		return nil, fmt.Errorf("a list can't have a name in it too, such as %q", slices.Min(slices.Collect(maps.Keys(named))))
	case len(list) > 0:
		return list, nil
	case len(named) > 0:
		return named, nil
	}
	return nil, nil
}
