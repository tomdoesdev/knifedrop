package sim

import (
	"fmt"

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

// reject keeps independent constraints together, using the same diagnostic
// and source location as errors encountered while reading a value.
func (d *definition) reject(invalid bool, format string, args ...any) {
	if invalid {
		d.fail(format, args...)
	}
}

func (d *definition) has(field string) bool { return d.fields.RawGetString(field) != lua.LNil }

func (d *definition) need(fields ...string) {
	for _, field := range fields {
		d.reject(!d.has(field), "needs %s", field)
	}
}

func (d *definition) get(field string, want lua.LValueType) lua.LValue {
	d.read[field] = want
	v := d.fields.RawGetString(field)
	d.reject(v != lua.LNil && v.Type() != want, "%s should be a %s, not a %s", field, want, v.Type())
	return v
}

func (d *definition) text(field string) string {
	s, _ := d.get(field, lua.LTString).(lua.LString)
	return string(s)
}

func (d *definition) flag(field string) bool { return lua.LVAsBool(d.get(field, lua.LTBool)) }

// each visits optional Lua tables without confusing a missing field with
// a malformed one. Order-sensitive readers sort the resulting entries.
func (d *definition) each(field string, read func(lua.LValue, lua.LValue)) {
	if t, ok := d.get(field, lua.LTTable).(*lua.LTable); ok {
		t.ForEach(read)
	}
}

// number is 0 if it's left out.
func (d *definition) number(field string, least int) int {
	v := d.get(field, lua.LTNumber)
	if v == lua.LNil {
		return 0
	}
	n, ok := whole(v)
	d.reject(!ok || n < least, "%s should be a whole number, %d or more", field, least)
	return n
}

func (d *definition) list(field string) []string {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	return d.namesIn(t, field, false)
}

// lists reads a list of lists of names.
func (d *definition) lists(field string) [][]string {
	var all [][]string
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	d.checkList(t, field)
	t.ForEach(func(_, v lua.LValue) {
		inside, ok := v.(*lua.LTable)
		if !ok {
			d.fail("%s should be a list of lists", field)
			return
		}
		all = append(all, d.namesIn(inside, field, true))
	})
	return all
}

// namesIn reads one of those lists.
func (d *definition) namesIn(t *lua.LTable, field string, nested bool) []string {
	invalid, empty := "%s should be a list of names", "%s is empty"
	if nested {
		invalid, empty = "%s should be a list of lists of names", "%s has an empty list in it"
	}
	d.checkList(t, field)
	var names []string
	t.ForEach(func(_, v lua.LValue) {
		name, ok := v.(lua.LString)
		d.reject(!ok, invalid, field)
		names = append(names, string(name))
	})
	d.reject(len(names) == 0, empty, field)
	return names
}

// record also accepts an old one-element wrapper. Reject extra records
// before any of their scripts can overwrite the first one's behavior.
func (d *definition) record(field string) *definition {
	all := d.records(field, field)
	if len(all) != 1 {
		d.reject(len(all) > 1, "%s needs a single record", field)
		return nil
	}
	return all[0]
}

// records keeps the shorthand for a single step or offer. A Lua table can
// hold both named fields and array entries, which has no unambiguous order.
func (d *definition) records(field, each string) []*definition {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	if t.Len() == 0 {
		t.ForEach(func(k, _ lua.LValue) {
			d.reject(k.Type() != lua.LTString, "%s needs named fields or a dense list", field)
		})
		return []*definition{d.nested(t, field, each)}
	}
	d.checkList(t, field)
	var all []*definition
	for i := range t.Len() {
		fields, ok := t.RawGetInt(i + 1).(*lua.LTable)
		if !ok {
			d.fail("%s should be a list of tables", field)
			return nil
		}
		what := fmt.Sprintf("%s %d", each, i+1)
		all = append(all, d.nested(fields, what, what))
	}
	return all
}

// Each nested script needs its own stable lookup key in every interpreter.
func (d *definition) nested(fields *lua.LTable, id, what string) *definition {
	return &definition{L: d.L, fields: fields, read: map[string]lua.LValueType{}, kind: d.kind,
		id: d.id + "." + id, what: d.what + ", " + what, where: d.where, debug: d.debug}
}

// Lua's length skips named keys and can include holes. Check the keys as
// well so a list cannot silently lose entries or depend on hash order.
func (d *definition) checkList(t *lua.LTable, field string) {
	d.reject(!denseList(t), "%s needs a dense list without named fields or gaps", field)
}

func denseList(t *lua.LTable) bool {
	length, count := t.Len(), 0
	valid := true
	t.ForEach(func(k, _ lua.LValue) {
		i, ok := whole(k)
		valid = valid && ok && i >= 1 && i <= length
		count++
	})
	return valid && count == length
}

// blank is whether there's nothing in it at all.
func (d *definition) blank() bool {
	k, _ := d.fields.Next(lua.LNil)
	return k == lua.LNil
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

// whole checks both the Lua type and the conversion. Scripts may return
// any value, including a numeric string or a fractional number.
func whole(v lua.LValue) (int, bool) {
	n, ok := v.(lua.LNumber)
	return int(n), ok && lua.LNumber(int(n)) == n
}

func ids[ID ~string](names []string) []ID {
	return project(names, func(name string) ID { return ID(name) })
}
