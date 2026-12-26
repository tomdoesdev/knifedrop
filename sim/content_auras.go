package sim

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// readEffect reads one thing an aura can do. Its numbers come from the aura.
func (in *interpreter) readEffect(d *definition) Effect {
	d.need("text")
	e := Effect{ID: EffectID(d.id), Name: d.text("name"), text: d.text("text"),
		adds: Stat(d.text("adds")), losesTurn: d.flag("loses_turn"), onceATurn: d.flag("once_a_turn"), harms: d.flag("bad"), only: holder(d.text("only")), own: d.signsIn("signs"), after: ids[EffectID](d.list("after")), hooks: in.readHooks(d)}
	if d.has("adds") && !slices.Contains(stats, e.adds) {
		d.fail("there's nothing called %q to add to", e.adds)
	}
	if !slices.Contains([]holder{"", youHave, theyHave}, e.only) {
		d.fail("only should be %q or %q", youHave, theyHave)
	}
	e.checkDoes(d)
	return e
}

// putInOrder sorts the effects into the order they happen in. That's the order they're
// written in, except that one waits for any it has to come after.
func (in *interpreter) putInOrder() error {
	waiting := in.effects
	for _, e := range waiting {
		if id, ok := lacking(e.after, in.hasEffect); ok {
			return in.wrong("effect", string(e.ID), ": after: there's no effect called %q", id)
		}
	}
	in.effects = nil
	for len(waiting) > 0 {
		i := slices.IndexFunc(waiting, func(e Effect) bool { return !e.waitsFor(waiting) })
		if i < 0 {
			return in.wrong("effect", string(waiting[0].ID), ": after: it ends up waiting for itself")
		}
		next := waiting[i]
		next.order = len(in.effects)
		in.effects = append(in.effects, next)
		waiting = slices.Delete(waiting, i, i+1)
	}
	return nil
}

// waitsFor is whether it comes after any of these.
func (e Effect) waitsFor(others []Effect) bool {
	return slices.ContainsFunc(others, func(other Effect) bool { return slices.Contains(e.after, other.ID) })
}

// checkDoes makes sure an effect does something, or says that it's only a marker.
func (e Effect) checkDoes(d *definition) {
	does := e.adds != "" || e.losesTurn || e.hooks.any()
	switch marker := d.flag("marker"); {
	case marker && does:
		d.fail("does something, so it isn't only a marker")
	case !marker && !does:
		d.fail("does nothing. If other things look for it, make it a marker")
	case e.onceATurn && !e.canBeOnce():
		d.fail("once_a_turn is for something it does at a moment, or before_blow")
	}
}

// canBeOnce is whether everything it does can be counted. Most questions can't, because
// they're asked again and again.
func (h hooks) canBeOnce() bool {
	others := maps.Clone(h.asks)
	delete(others, beforeBlow)
	return h.reacts() && len(others) == 0
}

func (in *interpreter) readAura(d *definition) Aura {
	a := Aura{ID: AuraID(d.id), Name: d.text("name"), MaxStacks: max(1, d.number("max_stacks", 1)), usual: Term{d.number("lasts", 1), Until(d.text("ends"))},
		more: stacking(d.text("more")), spentBy: d.text("spent_by"), card: CardID(d.text("card")), cards: ids[CardID](d.list("cards")), harms: d.flag("bad")}
	in.readParts(d, &a)
	if a.parts == nil && a.card == "" && a.cards == nil {
		d.fail("does nothing")
	}
	if a.cards != nil && (a.parts != nil || a.card != "" || a.usual != (Term{})) {
		d.fail("cards is all it can do, because that happens before the fight starts, and it's for the whole fight")
	}
	checkEndings(d, a)
	a.Text = a.words(1, "")
	return a
}

// readParts reads what an aura does. That's its effects, and then anything it does itself.
func (in *interpreter) readParts(d *definition, a *Aura) {
	strengths := in.readStrengths(d)
	for _, e := range in.effects {
		if n := strengths[e.ID]; n > 0 {
			a.parts = append(a.parts, part{e, n})
		}
	}
	own := in.readHooks(d)
	if own.any() {
		a.parts = append(a.parts, part{Effect{Name: a.Name, order: len(in.effects), hooks: own}, 1})
	}
	switch {
	case own.any() || a.card != "":
		d.need("text")
		a.own = d.text("text")
	case d.text("text") != "":
		d.fail("doesn't need text, because it's written from the effects")
	}
}

// readStrengths reads which effects an aura has, and how strong each one is.
func (in *interpreter) readStrengths(d *definition) map[EffectID]int {
	strengths := map[EffectID]int{}
	t, ok := d.get("effects", lua.LTTable).(*lua.LTable)
	if !ok {
		return strengths
	}
	t.ForEach(func(k, v lua.LValue) {
		id := EffectID(k.String())
		n, _ := v.(lua.LNumber)
		strength, ok := whole(n)
		if v == lua.LTrue {
			strength = 1
		}
		switch {
		case !slices.ContainsFunc(in.effects, func(e Effect) bool { return e.ID == id }):
			d.fail("there's no effect called %q", id)
		case !ok || strength < 1:
			d.fail("%s should be a whole number, 1 or more, or true", id)
		}
		strengths[id] = strength
	})
	return strengths
}

// checkEndings makes sure an aura can end the way it says.
func checkEndings(d *definition, a Aura) {
	if a.usual.Until != "" && !a.usual.Until.Known() {
		d.fail("ends should be one of these: %s", untilNames())
	}
	if !slices.Contains([]stacking{buildsUp, startsAgain, lastsLonger}, a.more) {
		d.fail("more should be %q or %q, or left out if it builds up", startsAgain, lastsLonger)
	}
	switch {
	case a.spentBy == "":
	case a.spentBy != spentByLosingTurn:
		d.fail("spent_by should be %q", spentByLosingTurn)
	case !a.losesTurn():
		d.fail("never loses a turn, so that can't use it up")
	}
	if a.usual.Outlasts() {
		checkOutlasts(d, a)
	} else if a.card != "" {
		d.fail("card needs ends, because it only goes in your deck as the next fight starts")
	}
}

// untilNames is everything that can end an aura, for whoever's writing one.
func untilNames() string {
	var names []string
	for _, u := range slices.Sorted(maps.Keys(untils)) {
		names = append(names, string(u))
	}
	return strings.Join(names, ", ")
}

// checkOutlasts is for an aura that's still there after the fight.
func checkOutlasts(d *definition, a Aura) {
	if a.usual.Turns > 0 {
		d.fail("%q means it outlasts the fight, so it can't also use lasts", a.usual.Until)
	}
	for _, when := range []When{beforeRemoved, onTimeUp, afterRemoved, onGiverDied} {
		if len(a.reactions(when)) > 0 {
			d.fail("can end outside a fight, where nothing can react, so it can't use %s", when)
		}
	}
}

// readHooks reads what happens at each moment.
func (in *interpreter) readHooks(d *definition) hooks {
	h := hooks{on: map[When]hook{}, does: map[When][]deed{}}
	for _, k := range moments {
		do, deeds := in.readHook(d, k, anAura)
		if do != nil {
			h.on[k.when], h.does[k.when] = do, deeds
		}
		in.promise(d, deeds)
	}
	h.beforeApplied, h.onlyIf = in.yesOrNo(d, "before_applied"), in.yesOrNo(d, "only_if")
	h.asks = in.readQuestions(d)
	if h.onlyIf != nil && !h.reacts() {
		d.fail("only_if is for something it does at a moment")
	}
	return h
}

// readQuestions reads whichever of them it answers.
func (in *interpreter) readQuestions(d *definition) map[When]question[int] {
	asks := map[When]question[int]{}
	for _, when := range asked {
		if ask := in.howMuch(d, string(when)); ask != nil {
			asks[when] = ask
		}
	}
	return asks
}

// yesOrNo reads a script that answers with true or false.
func (in *interpreter) yesOrNo(d *definition, field string) question[bool] {
	ask, name := in.script(d, field, looks), d.what
	if ask == nil {
		return nil
	}
	return func(f *Fight, who Subject, m moment) bool {
		answer, ok := ask(f, f.seen(who), m).(lua.LBool)
		if !ok {
			panic(name + ", " + field + ": it has to return true or false")
		}
		return bool(answer)
	}
}

// howMuch reads a script that answers with a number.
func (in *interpreter) howMuch(d *definition, field string) question[int] {
	ask, name := in.script(d, field, looks), d.what
	if ask == nil {
		return nil
	}
	return func(f *Fight, who Subject, m moment) int {
		answer, given := ask(f, f.seen(who), m).(lua.LNumber)
		n, ok := whole(answer)
		if !given || !ok || n < 0 {
			panic(name + ", " + field + ": it has to return a whole number, 0 or more")
		}
		return n
	}
}
func (in *interpreter) checkAuras() error {
	for _, id := range slices.Sorted(maps.Keys(in.auras)) {
		if err := in.checkAura(in.auras[id]); err != nil {
			return in.wrong("aura", string(id), ": %v", err)
		}
	}
	return nil
}

func (in *interpreter) checkAura(a Aura) error {
	if a.card != "" && !in.cards[a.card].Negative() {
		return fmt.Errorf("there's no negative card called %q", a.card)
	}
	if a.cards != nil {
		return in.checkGroundCards(a)
	}
	return nil
}
