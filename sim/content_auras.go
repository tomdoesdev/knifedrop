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
		adds: Stat(d.text("adds")), onceATurn: d.flag("once_a_turn"), harms: d.flag("bad"), only: holder(d.text("only")), own: d.signsIn("signs"), after: ids[EffectID](d.list("after")), hooks: in.readHooks(d),
		keepsUp: AuraID(d.text("keeps_up")), howMuch: in.howMuch(d, "how_much"), rewords: readRewordings(d)}
	if d.has("adds") && !slices.Contains(stats, e.adds) {
		d.fail("there's nothing called %q to add to", e.adds)
	}
	if !slices.Contains([]holder{"", youHave, theyHave}, e.only) {
		d.fail("only should be %q or %q", youHave, theyHave)
	}
	if (e.keepsUp == "") != (e.howMuch == nil) {
		d.fail("keeps_up and how_much go together")
	}
	e.readRule(d)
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
	does := e.adds != "" || e.keepsUp != "" || e.rewords != nil || e.hooks.any()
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
	a := Aura{ID: AuraID(d.id), Role: readRole(d), Name: d.text("name"), MaxStacks: max(1, d.number("max_stacks", 1)), usual: Term{d.number("lasts", 1), Until(d.text("ends"))},
		more: stacking(d.text("more")), harms: d.flag("bad")}
	in.readParts(d, &a)
	if a.parts == nil {
		d.fail("does nothing")
	}
	checkEndings(d, a)
	a.Text = a.words(1, "")
	return a
}

// passive registers an optional aura under its owner's ID. An owner
// without any effects (e.g. a keyword-only fragment) needs no aura.
func (in *interpreter) passive(d, effects *definition, name string) Aura {
	a := Aura{ID: AuraID(d.id), Name: name, MaxStacks: 1, hidden: d.kind != "adventurer"}
	in.readParts(effects, &a)
	if a.parts == nil {
		return a
	}
	if _, taken := in.auras[a.ID]; taken {
		d.fail("there's already an aura with this ID")
	}
	// Classes display their passive as full sentences in the class panel.
	if d.kind == "class" {
		a.Text = sentences(a.phrases(1, youHave)).text()
	} else {
		a.Text = a.words(1, youHave)
	}
	in.auras[a.ID] = a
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
		a.parts = append(a.parts, part{Effect{Name: a.Name, order: len(in.effects), hooks: own, own: d.signsIn("signs")}, 1})
	}
	switch {
	case own.any() && (d.has("text") || !a.onlyShuffles()):
		d.need("text")
		a.own = d.text("text")
	case d.text("text") != "":
		d.fail("doesn't need text, because it's written from the effects")
	}
}

// readStrengths reads which effects an aura has, and how strong each one is.
func (in *interpreter) readStrengths(d *definition) map[EffectID]int {
	strengths := map[EffectID]int{}
	d.each("effects", func(k, v lua.LValue) {
		id := EffectID(k.String())
		strength, ok := whole(v)
		if v == lua.LTrue {
			strength, ok = 1, true
		}
		switch {
		case !in.hasEffect(id):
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
	case a.usual.Outlasts():
		checkOutlasts(d, a)
	case a.shuffled() != nil && a.usual != (Term{}):
		d.fail("before_fight is over before this could end, so it has to last for the whole fight, or longer")
	}
}

// untilNames is everything that can end an aura, for whoever's writing one.
func untilNames() string {
	return strings.Join(project(every(untils), func(u Until) string { return string(u) }), ", ")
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

// readHooks installs every Lua reaction through the same path so that
// previews and actual play see the same deeds and validate the same names.
func (in *interpreter) readHooks(d *definition) hooks {
	h := hooks{on: map[When]hook{}, does: map[When][]deed{}, asks: map[When]question[int]{}}
	for _, k := range moments {
		in.readReaction(d, &h, k, anAura)
	}
	for _, w := range stoppable {
		in.readReaction(d, &h, momentKind{when: w}, aStop)
	}
	in.readReaction(d, &h, momentKind{when: beforeFight, nobody: true}, aStart)
	h.beforeApplied, h.onlyIf = in.yesOrNo(d, "before_applied"), in.yesOrNo(d, "only_if")
	for _, when := range asked {
		if ask := in.howMuch(d, string(when)); ask != nil {
			h.asks[when] = ask
		}
	}
	if h.onlyIf != nil && !h.reacts() {
		d.fail("only_if is for something it does at a moment")
	}
	return h
}

// Stops and pre-fight shuffles must be inspectable without executing a script.
func (in *interpreter) readReaction(d *definition, h *hooks, k momentKind, of owner) {
	do, deeds := in.readHook(d, k, of)
	if do == nil {
		return
	}
	h.on[k.when], h.does[k.when] = do, deeds
	switch {
	case of == aStop && !h.stops(k.when):
		d.fail("%s has to be a list with stop() in it", k.when)
	case of == aStart && deeds == nil:
		d.fail("%s has to be a list", k.when)
	}
}

// onlyShuffles is whether all it does is put cards in your deck, so its text can be written
// from them.
func (a Aura) onlyShuffles() bool {
	return len(a.parts) == 1 && len(a.parts[0].on) == 1 && a.parts[0].on[beforeFight] != nil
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
		n, ok := whole(ask(f, f.seen(who), m))
		if !ok || n < 0 {
			panic(name + ", " + field + ": it has to return a whole number, 0 or more")
		}
		return n
	}
}

// checkKept makes sure that whatever an aura keeps up is real, and only ends along with it.
func (in *interpreter) checkKept(a Aura) error {
	for _, p := range a.parts {
		if p.keepsUp == "" {
			continue
		}
		k, ok := in.auras[p.keepsUp]
		switch {
		case !ok:
			return fmt.Errorf("there's no aura called %q", p.keepsUp)
		case k.usual != (Term{}) || k.shuffled() != nil || k.keeps():
			return fmt.Errorf("%s ends by itself, or keeps up something else, so nothing can keep it up", p.keepsUp)
		}
	}
	return nil
}

// checkAura writes what an aura does, if that's only to put cards in your deck. They've all
// been read by now.
func (in *interpreter) checkAura(a Aura) error {
	if a.onlyShuffles() && a.own == "" {
		a.Text = "added to your deck for this fight: " + cardNames(a.shuffled(), in.cards)
		in.auras[a.ID] = a
	}
	return in.checkKept(a)
}
