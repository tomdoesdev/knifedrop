package content

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strings"
)

const scene = "the scene" // where its parts are from, in place of a file

// Plus is a copy of this pack with more in it, for one scene. It only adds.
// Recast changes what classes start with. The fingerprint is never the same as
// the pack's, so a run from a scene can't pass for a player's save.
func (p *Pack) Plus(more Pack, recast map[string]Class) (*Pack, error) {
	if len(more.Files)+len(more.Belt)+len(more.Recipes) > 0 || more.Rules != (Rules{}) {
		return nil, errors.New("a scene can add named things, such as cards and enemies, but it can’t change files, rules, belt or recipes")
	}
	out := *p
	out.from = maps.Clone(p.from)
	out.revision = "scene of " + p.revision
	var wrong []error
	to, from := reflect.ValueOf(&out).Elem(), reflect.ValueOf(more)
	for field, v := range from.Fields() {
		if field.IsExported() && v.Kind() == reflect.Map {
			wrong = append(wrong, out.include(strings.ToLower(field.Name), to.FieldByIndex(field.Index), v))
		}
	}
	if err := errors.Join(wrong...); err != nil {
		return nil, err
	}
	maps.Copy(out.Classes, recast)
	return &out, out.validate()
}

// Include copies a table even if nothing joins it, because checking a pack
// writes to its tables, and the first pack can be in use.
func (p *Pack) include(table string, to, more reflect.Value) error {
	all := reflect.MakeMap(to.Type())
	for key, v := range to.Seq2() {
		all.SetMapIndex(key, v)
	}
	for key, v := range more.Seq2() {
		name := table + "." + key.String()
		if all.MapIndex(key).IsValid() {
			return fmt.Errorf("%s is already in the pack. Give yours another name", name)
		}
		all.SetMapIndex(key, v)
		p.from[name] = scene
	}
	to.Set(all)
	return nil
}
