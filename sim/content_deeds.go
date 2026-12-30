package sim

import (
	"cmp"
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
	L       *lua.LState
	read    int // how many of them it's looked at
	options *definition
	formula *Formula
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
	means["dice_used"] = &lua.LUserData{Value: modifier{read: func(f *Fight, _ moment) int { return f.DiceUsed() }}, Metatable: number}
	means["die_shows"] = &lua.LUserData{Value: modifier{read: func(f *Fight, _ moment) int { return f.DieShows() }}, Metatable: number}
	means["attacks"] = &lua.LUserData{Value: modifier{read: func(f *Fight, _ moment) int { return f.attacks }}, Metatable: number}
	for _, r := range []relative{byStrength, bySize} {
		means[string(r)] = &lua.LUserData{Value: quantity{Fixed: 1, By: []relative{r}}, Metatable: number}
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
		if a.Fixed > 0 && b.Fixed > 0 {
			return answer(L, &lua.LUserData{Value: quantity{Fixed: a.Fixed * b.Fixed, By: slices.Concat(a.By, b.By)}, Metatable: number})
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
			return quantity{Fixed: n}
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

// fill reads the next argument. What kind it is says where it goes, so a new deed only has
// to list what it's given.
func (g *given) fill(d *Deed, arg ActionArg) {
	switch arg.Kind {
	case "number":
		g.fillNumber(d, arg)
	case "rank":
		g.fillRank(d, arg)
	case "aura":
		d.Aura = AuraID(g.id("an aura"))
	case "card":
		d.Card = CardID(g.id("a card of yours"))
	case "negative_card":
		d.Card = CardID(g.id("a negative card"))
	case "effect":
		d.Effect = EffectID(g.id("an effect"))
	case "enchantment":
		d.Enchantment = EnchantmentID(g.id("an enchantment"))
	case "enemy":
		d.Enemy = EnemyID(g.id("an enemy"))
	case "term":
		d.Term = g.term()
	case "damage_type":
		d.Type = g.ofType()
	default:
		g.fail("%s can't be given a %s", g.name, arg.Kind)
	}
}

func (g *given) fillNumber(d *Deed, arg ActionArg) {
	switch arg.Key {
	case "times":
		d.Times = g.times(arg)
	case "distance":
		d.Distance = g.distance(arg, d.Allow)
	case "first_rank", "second_rank":
		g.fillRank(d, arg)
	default:
		d.Amount = g.amount(arg)
	}
}

// amount is one if it's optional and left out. A formula still requires an explicit
// multiplier so that a missing quantity cannot attach it to a later argument.
func (g *given) amount(arg ActionArg) quantity {
	if arg.Optional && !g.more() {
		return quantity{Fixed: 1}
	}
	q := quantityIn(g.next())
	g.reject(q.Fixed < 1, "%s needs %s: a whole number, 1 or more", g.name, pick(arg.Key == "times", "how many times", arg.Key))
	if g.formula != nil && arg.Scale {
		g.reject(len(q.By) > 0 || q.Fixed > 1000, "use a multiplier from 1 to 1000")
		g.formula.Times = q.Fixed
		q.Formula, g.formula = g.formula, nil
	}
	if len(q.By) > 0 && g.name == "shuffle_in" {
		g.fail("shuffle_in can't use %s, because it happens once for every stack", q.By[0])
	}
	return q
}

// times is once, if it's left out. A type of damage could come next instead.
func (g *given) times(arg ActionArg) int {
	if !g.more() || g.args[g.read].Type() == lua.LTString {
		return 1
	}
	q := g.amount(arg)
	if len(q.By) > 0 {
		g.fail("%s can't happen %s times. It has to be a number", g.name, q.By[0])
	}
	g.reject(q.Fixed > 100, "use at most 100 hits")
	return q.Fixed
}

// distance is a number of ranks, and not which one. The original push() doesn't need one.
func (g *given) distance(arg ActionArg, allow bool) Rank {
	if arg.Optional && !g.more() && !allow {
		return 0
	}
	q := quantityIn(g.next())
	g.reject(len(q.By) > 0 || q.Fixed < 1 || q.Fixed >= Ranks, "%s needs a distance from 1 to %d ranks", g.name, Ranks-1)
	return Rank(q.Fixed)
}

func (g *given) id(what string) string {
	s, ok := g.next().(lua.LString)
	g.reject(!ok, "%s needs the name of %s", g.name, what)
	return string(s)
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
func (in *interpreter) readDeeds(d *definition, field string) []Deed {
	var all []Deed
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
func (k *deedKind) bind(L *lua.LState, w written) Deed {
	g := &given{written: w, L: L, spec: &k.ActionSpec}
	g.readOptions()
	d := Deed{Do: w.name}
	d.Allow = k.Movement && g.allowImmobilized()
	if k.Discount {
		d.Discount = g.readDiscount()
	}
	if k.delays {
		d.Delay = g.readDelay()
	}
	if k.Enchants {
		g.readEnchanting(&d)
	}
	if k.ActionSpec.Target == "all" {
		d.Ranks = everyRank
	}
	for _, arg := range k.Args {
		g.fill(&d, arg)
	}
	g.configure(&d)
	g.finish()
	return d
}

// writtenIn is every deed in a list, if there is one.
func (d *definition) writtenIn(list lua.LValue, field string) []written {
	t, ok := list.(*lua.LTable)
	if !ok {
		return nil
	}
	d.checkList(t, field)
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
func (in *interpreter) readHook(d *definition, k momentKind, of owner) (hook, []Deed) {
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
func (d Deed) fits(k momentKind, of owner) error {
	if err := cmp.Or(d.kind().scope(d.Do, k, of), d.fitsDice(of)); err != nil {
		return err
	}
	switch {
	case d.Target == "aimed" && (d.Do != "apply" || of != aUse):
		return fmt.Errorf("aimed is only for apply on a direct use")
	case d.to() == toThem && k.nobody:
		return fmt.Errorf("%s needs an enemy, and this isn't about one", d.Do)
	case k.size == "" && slices.Contains(d.uses(), bySize):
		return fmt.Errorf("%s can't use size, because this doesn't have one", d.Do)
	case of != anAura && of != aStop && slices.Contains(d.uses(), byStrength):
		return fmt.Errorf("%s can't use n, because only an effect has a strength", d.Do)
	}
	return d.checkValues(k, of)
}

// promise is a deed that can name something from a file that hasn't been read yet.
type promise struct {
	kind, id string
	deed     Deed
}

func (in *interpreter) promise(d *definition, all []Deed) {
	for _, do := range all {
		in.promised = append(in.promised, promise{d.kind, d.id, do})
	}
}

func (in *interpreter) checkPromises() error {
	for _, p := range in.promised {
		if err := p.deed.checkNames(&in.content); err != nil {
			return in.wrong(p.kind, p.id, ": %v", err)
		}
		in.hand(p.deed.deals())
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

// user is who a deed is for. Only an ability changes dice, but it can do everything a card does as well.
func (d *definition) user(do Deed) owner {
	return pick(do.kind().bend != nil && d.kind != "card" && d.kind != "item", anAbility, aUse)
}

// onCard makes sure a card can do some deeds. Everything they name has been read by now.
func (in *interpreter) onCard(d *definition, all []Deed) []Deed {
	in.promise(d, all)
	for _, do := range all {
		if uses := do.uses(); len(uses) > 0 {
			d.fail("%s can't use %s, because that's for effects", do.Do, uses[0])
		}
		if err := do.fits(momentKind{when: onUse}, d.user(do)); err != nil {
			d.fail("%v", err)
		}
		if err := do.checkNames(&in.content); err != nil {
			d.fail("%v", err)
		}
	}
	return all
}

// tell validates every deed, even when its grant has no public wording.
func tell(d *definition, all []Deed, say func(Deed) (string, bool)) string {
	var text []string
	for _, do := range all {
		words, ok := say(do)
		d.reject(!ok, "%s can't be used here", do.Do)
		if words != "" {
			text = append(text, words)
		}
	}
	return strings.Join(text, ", ")
}
