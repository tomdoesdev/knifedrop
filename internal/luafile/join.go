package luafile

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// File is the text of one Lua file.
type File struct {
	Name string
	Data []byte
}

// Join reads files that each return part of one table, in any order. Named
// tables such as cards are put together. Only one file can set anything else.
// It also says which file each part is from, such as cards.jab.
func Join(files []File, to any) (map[string]string, error) {
	whole := reflect.ValueOf(to).Elem()
	usual := reflect.New(whole.Type()).Elem()
	usual.Set(whole)
	j := joiner{whole: whole, usual: usual, from: map[string]string{}}
	var wrong []error
	for _, f := range files {
		wrong = append(wrong, j.add(f))
	}
	return j.from, errors.Join(wrong...)
}

type joiner struct {
	whole, usual reflect.Value // everything so far, and what it was to begin with
	from         map[string]string
}

func (j *joiner) add(f File) error {
	v, err := evaluate(f.Name, f.Data)
	if err != nil {
		return err
	}
	t, ok := v.(*lua.LTable)
	if !ok {
		return fmt.Errorf("%s: a file has to return a table", f.Name)
	}
	part := reflect.New(j.whole.Type()).Elem()
	part.Set(j.usual)
	if err := read("", t, part.Addr().Interface()); err != nil {
		return fmt.Errorf("%s: %w", f.Name, err)
	}
	// Look at what the file wrote. The rest of the part is only the usual values.
	var keys []string
	t.ForEach(func(k, _ lua.LValue) { keys = append(keys, k.String()) })
	slices.Sort(keys) // Lua has no order of its own
	var wrong []error
	for _, key := range keys {
		wrong = append(wrong, j.merge(f.Name, key, part))
	}
	return errors.Join(wrong...)
}

func (j *joiner) merge(file, key string, part reflect.Value) error {
	to, v := member(j.whole, key), member(part, key)
	if to.Kind() != reflect.Map {
		to.Set(v)
		return j.claim(file, key)
	}
	if to.IsNil() {
		to.Set(reflect.MakeMap(to.Type()))
	}
	var wrong []error
	keys := v.MapKeys()
	slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
	for _, name := range keys {
		to.SetMapIndex(name, v.MapIndex(name))
		wrong = append(wrong, j.claim(file, key+"."+name.String()))
	}
	return errors.Join(wrong...)
}

// Claim makes sure that nothing in one file quietly replaces part of another.
func (j *joiner) claim(file, path string) error {
	if other, ok := j.from[path]; ok {
		return fmt.Errorf("%s is in both %s and %s", path, other, file)
	}
	j.from[path] = file
	return nil
}
