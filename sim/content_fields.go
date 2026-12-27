package sim

import (
	"cmp"
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// definition reads one table of fields, and remembers which ones it knew.
type definition struct {
	L      *lua.LState
	fields *lua.LTable
	read   map[string]lua.LValueType // includes optional fields even when omitted
	kind   string
	id     string
	what   string // for errors, such as: card "punch"
	where  string // the file and line
	debug  bool   // it's only for testing
	wrong  string // the first problem found
}

// fail waits until finish to report the problem, in case a spelling mistake
// explains it better.
func (d *definition) fail(format string, args ...any) {
	if d.wrong == "" {
		d.wrong = fmt.Sprintf(format, args...)
	}
}

func (d *definition) has(field string) bool { return d.fields.RawGetString(field) != lua.LNil }

func (d *definition) need(fields ...string) {
	for _, field := range fields {
		if !d.has(field) {
			d.fail("needs %s", field)
		}
	}
}

func (d *definition) get(field string, want lua.LValueType) lua.LValue {
	d.read[field] = want
	v := d.fields.RawGetString(field)
	if v != lua.LNil && v.Type() != want {
		d.fail("%s should be a %s, not a %s", field, want, v.Type())
	}
	return v
}

func (d *definition) text(field string) string {
	s, _ := d.get(field, lua.LTString).(lua.LString)
	return string(s)
}

func (d *definition) flag(field string) bool { return lua.LVAsBool(d.get(field, lua.LTBool)) }

// number is 0 if it's left out.
func (d *definition) number(field string, least int) int {
	v, ok := d.get(field, lua.LTNumber).(lua.LNumber)
	if !ok {
		return 0
	}
	n, ok := whole(v)
	if !ok || n < least {
		d.fail("%s should be a whole number, %d or more", field, least)
	}
	return n
}

func (d *definition) list(field string) []string {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	var items []string
	t.ForEach(func(_, v lua.LValue) {
		s, ok := v.(lua.LString)
		if !ok {
			d.fail("%s should be a list of names", field)
		}
		items = append(items, string(s))
	})
	if len(items) == 0 {
		d.fail("%s is empty", field)
	}
	return items
}

// lists reads a list of lists of names.
func (d *definition) lists(field string) [][]string {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	var all [][]string
	t.ForEach(func(_, v lua.LValue) {
		inside, ok := v.(*lua.LTable)
		if !ok {
			d.fail("%s should be a list of lists", field)
			return
		}
		all = append(all, d.namesIn(inside, field))
	})
	return all
}

// namedLists reads lists of names that each have a name of their own.
func (d *definition) namedLists(field string) map[string][]string {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	all := map[string][]string{}
	t.ForEach(func(k, v lua.LValue) {
		inside, ok := v.(*lua.LTable)
		if !ok || k.Type() != lua.LTString {
			d.fail("%s should be lists, each with a name", field)
			return
		}
		all[k.String()] = d.namesIn(inside, field)
	})
	return all
}

// pairs reads names that each stand for another, in order.
func (d *definition) pairs(field string) [][2]string {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	var all [][2]string
	t.ForEach(func(k, v lua.LValue) {
		if k.Type() != lua.LTString || v.Type() != lua.LTString {
			d.fail("%s should be names that each stand for another", field)
		}
		all = append(all, [2]string{k.String(), v.String()})
	})
	slices.SortFunc(all, func(a, b [2]string) int { return cmp.Compare(a[0], b[0]) }) // because Lua has no order
	return all
}

// namesIn reads one of those lists.
func (d *definition) namesIn(t *lua.LTable, field string) []string {
	var names []string
	t.ForEach(func(_, v lua.LValue) {
		name, ok := v.(lua.LString)
		if !ok {
			d.fail("%s should be a list of lists of names", field)
		}
		names = append(names, string(name))
	})
	if len(names) == 0 {
		d.fail("%s has an empty list in it", field)
	}
	return names
}

// tables reads either one table of fields, or a list of them. Finish each one.
func (d *definition) tables(field, each string) []*definition {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	inside := func(fields *lua.LTable, id, what string) *definition { // each needs its own id, because scripts are kept by it
		return &definition{L: d.L, fields: fields, read: map[string]lua.LValueType{}, kind: d.kind, id: d.id + "." + id, what: d.what + ", " + what, where: d.where}
	}
	if t.Len() == 0 {
		return []*definition{inside(t, field, each)}
	}
	var all []*definition
	t.ForEach(func(k, v lua.LValue) {
		fields, ok := v.(*lua.LTable)
		if !ok {
			d.fail("%s should be a list of tables", field)
			return
		}
		what := fmt.Sprintf("%s %v", each, k)
		all = append(all, inside(fields, what, what))
	})
	return all
}

// finish reports the first problem. Fields nobody asked for come before
// anything else, because they're usually spelling mistakes.
func (d *definition) finish() {
	d.fields.ForEach(func(k, _ lua.LValue) {
		if _, known := d.read[k.String()]; !known {
			d.stop(k.String() + " isn't something this can have")
		}
	})
	if d.wrong != "" {
		d.stop(d.wrong)
	}
}

// stop gives up on everything, and says where to look.
func (d *definition) stop(why string) {
	d.L.Error(lua.LString(fmt.Sprintf("%s %s: %s", d.where, d.what, why)), 0)
}

// whole says whether a Lua number is a whole one, and what it is.
func whole(v lua.LNumber) (int, bool) { return int(v), lua.LNumber(int(v)) == v }

// ids turns names into IDs.
func ids[ID ~string](names []string) []ID {
	var all []ID
	for _, name := range names {
		all = append(all, ID(name))
	}
	return all
}
