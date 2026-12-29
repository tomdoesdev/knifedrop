package sim

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// written is a deed as it is in a file, such as heal(4). It could be for a fight or for the
// row, so it isn't worked out until something reads the list that it's in.
type written struct {
	name  string
	args  []lua.LValue
	where string // the file and line
}

// given is what a file gave a deed, such as the 4 in damage(4).
type given struct {
	written
	spec    *ActionSpec
	allow   bool
	change  handChange
	L       *lua.LState
	read    int // how many of them it's looked at
	options *definition
	calc    *Rule
	uses    []relative // the ones that depend on the moment
}

// fail is a mistake on the line that the deed is on.
func (g *given) fail(format string, args ...any) {
	g.L.Error(lua.LString(g.where+" "+fmt.Sprintf(format, args...)), 0)
}

// reject keeps independent constraints together, using the same diagnostic
// and source location as errors encountered while reading a value.
func (g *given) reject(invalid bool, format string, args ...any) {
	if invalid {
		g.fail(format, args...)
	}
}

// finish makes sure it used everything it was given.
func (g *given) finish() {
	g.reject(g.more(), "%s was given too much", g.name)
}

// deedWords is what each deed is called, and the numbers they can use. They only mean
// something in a file, because a script does things for itself.
func (in *interpreter) deedWords() map[string]lua.LValue {
	means := map[string]lua.LValue{}
	number := in.L.NewTable()
	in.L.SetFuncs(number, map[string]lua.LGFunction{"__mul": multiply(number), "__div": divide(number)})
	means["exertion"] = &lua.LUserData{Value: modifier{read: func(f *Fight, _ moment) int { return f.Exertion }}, Metatable: number}
	means["attacks"] = &lua.LUserData{Value: modifier{read: func(f *Fight, _ moment) int { return f.attacks }}, Metatable: number}
	for _, r := range []relative{byStrength, bySize} {
		means[string(r)] = &lua.LUserData{Value: quantity{fixed: 1, by: []relative{r}}, Metatable: number}
	}
	for _, name := range slices.Concat(slices.Collect(maps.Keys(deeds)), slices.Collect(maps.Keys(rowDeeds))) {
		means[name] = in.L.NewFunction(func(L *lua.LState) int {
			w := written{name: name, where: L.Where(1)}
			for i := range L.GetTop() {
				w.args = append(w.args, L.Get(i+1))
			}
			return answer(L, &lua.LUserData{Value: w, Metatable: lua.LNil})
		})
	}
	return means
}

// multiply is for a deed that needs n * size, or n * 2.
func multiply(number *lua.LTable) lua.LGFunction {
	return func(L *lua.LState) int {
		a, b := quantityIn(L.Get(1)), quantityIn(L.Get(2))
		if a.fixed > 0 && b.fixed > 0 {
			return answer(L, &lua.LUserData{Value: quantity{fixed: a.fixed * b.fixed, by: slices.Concat(a.by, b.by)}, Metatable: number})
		}
		x, y := modifierIn(L.Get(1)), modifierIn(L.Get(2))
		if x.read == nil || y.read == nil {
			L.RaiseError("n and size can only be multiplied by a whole number, 1 or more, or by another modifier")
		}
		m := modifier{uses: slices.Concat(x.uses, y.uses), read: func(f *Fight, m moment) int { return x.read(f, m) * y.read(f, m) }}
		return answer(L, &lua.LUserData{Value: m, Metatable: number})
	}
}

// quantityIn reads a number, or something made from n and size. It's nothing if it isn't
// either.
func quantityIn(v lua.LValue) quantity {
	switch v := v.(type) {
	case lua.LNumber:
		if n, ok := whole(v); ok {
			return quantity{fixed: n}
		}
	case *lua.LUserData:
		q, _ := v.Value.(quantity)
		return q
	}
	return quantity{}
}

func (g *given) next() lua.LValue {
	if !g.more() {
		return lua.LNil
	}
	g.read++
	return g.args[g.read-1]
}

func (g *given) more() bool { return len(g.args) > g.read }

// Optional quantities default to one. A formula still requires an explicit
// multiplier so that a missing quantity cannot attach it to a later argument.
func (g *given) amount() quantity {
	arg := g.spec.Args[g.read]
	if arg.Optional && !g.more() {
		return quantity{fixed: 1}
	}
	what := arg.Key
	if what == "times" {
		what = "how many times"
	}
	q := quantityIn(g.next())
	g.reject(q.fixed < 1, "%s needs %s: a whole number, 1 or more", g.name, what)
	if g.calc != nil && arg.Scale {
		g.reject(len(q.by) > 0 || q.fixed > 1000, "use a multiplier from 1 to 1000")
		g.calc.Times = q.fixed
		q.calc = g.calc
		g.calc = nil
	}
	g.uses = append(g.uses, q.by...)
	return q
}

// times is once, if it's left out. A type of damage could come next instead.
func (g *given) times() int {
	if !g.more() || g.args[g.read].Type() == lua.LTString {
		return 1
	}
	q := g.amount()
	if len(q.by) > 0 {
		g.fail("%s can't happen %s times. It has to be a number", g.name, q.by[0])
	}
	g.reject(q.fixed > 100, "use at most 100 hits")
	return q.fixed
}

func (g *given) id(what string) string {
	s, ok := g.next().(lua.LString)
	g.reject(!ok, "%s needs the name of %s", g.name, what)
	return string(s)
}

// gift is an aura that a deed gives someone: which one, how much of it, and for how long.
type gift struct {
	aura AuraID
	n    quantity
	term Term
}

// gift is one stack, for as long as it usually lasts, if the rest is left out.
func (g *given) gift() gift {
	return gift{aura: AuraID(g.id("an aura")), n: g.amount(), term: g.term()}
}

// term is a number of turns, or the name of something else that ends it.
func (g *given) term() Term {
	if !g.more() {
		return Term{}
	}
	switch v := g.next().(type) {
	case lua.LNumber:
		if n, ok := whole(v); ok && n > 0 {
			return Term{Turns: n}
		}
	case lua.LString:
		if u := Until(v); u.Known() {
			return Term{Until: u}
		}
	}
	g.fail("%s needs how long it's for: a number of turns, or one of these: %s", g.name, untilNames())
	return Term{}
}

// ofType is what kind of damage it is, which is physical if it's left out.
func (g *given) ofType() DamageType {
	if !g.more() {
		return Physical
	}
	s, _ := g.next().(lua.LString)
	t := DamageType(s)
	g.reject(!t.Known(), "%s: there's no damage called %q", g.name, t)
	return t
}

// readDeeds reads a list of things to do in a fight.
func (in *interpreter) readDeeds(d *definition, field string) []deed {
	var all []deed
	for _, w := range d.writtenIn(d.get(field, lua.LTTable), field) {
		op, ok := deeds[w.name]
		if !ok {
			d.fail("%s: %s is only for the board", field, w.name)
			return nil
		}
		all = append(all, op.bind(d.L, w))
	}
	return all
}

// Strip options before reading positional arguments. In particular, a
// movement exception can occupy the slot of an omitted second rank.
func (op *deedBuilder) bind(L *lua.LState, w written) deed {
	g := &given{written: w, L: L, spec: &op.ActionSpec}
	g.readOptions()
	g.allow = op.Movement && g.allowImmobilized()
	if op.Discount {
		g.change = g.handChange()
	}
	do := op.build(g)
	g.configure(&do)
	g.finish()
	do.name, do.uses = g.name, g.uses
	return do
}

// writtenIn is every deed in a list, if there is one.
func (d *definition) writtenIn(list lua.LValue, field string) []written {
	t, ok := list.(*lua.LTable)
	if !ok {
		return nil
	}
	var all []written
	t.ForEach(func(_, v lua.LValue) {
		w, ok := deedIn(v)
		if !ok {
			d.fail("%s should be a list of things to do, such as { heal(1) }", field)
			return
		}
		all = append(all, w)
	})
	d.reject(len(all) == 0, "%s is empty", field)
	return all
}

func deedIn(v lua.LValue) (written, bool) {
	u, ok := v.(*lua.LUserData)
	if !ok {
		return written{}, false
	}
	w, ok := u.Value.(written)
	return w, ok
}

// readHook reads what something of someone's does at a moment: a list of deeds, or a
// script. It also returns the deeds, so that whatever they name can be checked.
func (in *interpreter) readHook(d *definition, k momentKind, of owner) (hook, []deed) {
	field := string(k.when)
	switch d.fields.RawGetString(field).(type) {
	case *lua.LNilType:
		return nil, nil
	case *lua.LFunction:
		script := in.script(d, field, acts)
		return func(f *Fight, who Subject, m moment) { script(f, f.seen(who), m) }, nil
	}
	all := in.readDeeds(d, field)
	for _, do := range all {
		if err := do.fits(k, of); err != nil {
			d.fail("%s: %v", field, err)
		}
	}
	// Enemy plans report errors by step instead of by card or aura.
	if of != aMove {
		in.promise(d, all)
	}
	return func(f *Fight, who Subject, m moment) { m.run(f, who, all) }, all
}

// seen is what a script gets to know about someone. It can look inside an enemy.
func (f *Fight) seen(who Subject) any {
	if i := f.enemyNumbered(who); i >= 0 {
		return f.Enemies[i]
	}
	return who
}

// fits looks for a deed that needs something this moment doesn't have.
func (d deed) fits(k momentKind, of owner) error {
	if err := deeds[d.name].scope(d.name, k, of); err != nil {
		return err
	}
	switch {
	case d.to == toThem && k.nobody:
		return fmt.Errorf("%s needs an enemy, and this isn't about one", d.name)
	case k.size == "" && slices.Contains(d.uses, bySize):
		return fmt.Errorf("%s can't use size, because this doesn't have one", d.name)
	case of != anAura && of != aStop && slices.Contains(d.uses, byStrength):
		return fmt.Errorf("%s can't use n, because only an effect has a strength", d.name)
	}
	return d.checkValues(k, of)
}

// promise is a deed that can name something from a file that hasn't been read yet.
type promise struct {
	kind, id string
	deed     deed
}

func (in *interpreter) promise(d *definition, all []deed) {
	for _, do := range all {
		in.promised = append(in.promised, promise{d.kind, d.id, do})
	}
}

func (in *interpreter) checkPromises() error {
	for _, p := range in.promised {
		if err := p.deed.checkNames(&in.content); err != nil {
			return in.wrong(p.kind, p.id, ": %v", err)
		}
		in.hand(p.deed.deals)
	}
	return nil
}

// hand remembers that something puts a card in your hand.
func (in *interpreter) hand(id CardID) {
	if c, ok := in.cards[id]; ok {
		c.handed = true
		in.cards[id] = c
	}
}

// onCard makes sure a card can do some deeds. Everything they name has been read by now.
func (in *interpreter) onCard(d *definition, all []deed) []deed {
	in.promise(d, all)
	for _, do := range all {
		if len(do.uses) > 0 {
			d.fail("%s can't use %s, because that's for effects", do.name, do.uses[0])
		}
		if err := do.fits(momentKind{when: onUse}, aUse); err != nil {
			d.fail("%v", err)
		}
		if err := do.checkNames(&in.content); err != nil {
			d.fail("%v", err)
		}
	}
	return all
}

// tell validates every deed, even when its grant has no public wording.
func tell(d *definition, all []deed, say func(deed) (string, bool)) string {
	var text []string
	for _, do := range all {
		words, ok := say(do)
		d.reject(!ok, "%s can't be used here", do.name)
		if words != "" {
			text = append(text, words)
		}
	}
	return strings.Join(text, ", ")
}
