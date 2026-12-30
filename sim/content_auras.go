package sim

import (
	"fmt"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// matchingAura expands just the association. The normal aura pass still
// handles ordering, hidden grants, references and collisions. Copy options
// because Lua may reuse the same settings table for several effects.
func (d *definition) matchingAura() *definition {
	fields := d.L.NewTable()
	d.each("aura", func(k, v lua.LValue) {
		switch k.String() {
		case "max_stacks", "lasts", "ends", "more", "hidden", "bad", "role", "tags":
			fields.RawSet(k, v)
		default:
			d.fail("aura cannot set %q here, use a separate aura for custom effects", k)
		}
	})
	id := d.fields.RawGetString("id")
	effects := d.L.NewTable()
	effects.RawSetString(id.String(), lua.LNumber(1))
	fields.RawSetString("effects", effects)
	fields.RawSetString("id", id)
	fields.RawSetString("name", d.fields.RawGetString("name"))
	return &definition{L: d.L, fields: fields, read: map[string]lua.LValueType{}, kind: "aura", where: d.where, debug: d.debug}
}

// readEffect reads one thing an aura can do. Its numbers come from the aura.
func (in *interpreter) readEffect(d *definition) Effect {
	d.need("text")
	e := Effect{where: d.where, debug: d.debug, consumesOwnStacks: d.flag("consumes_own_stacks"), definitionTags: d.readTags(), ID: EffectID(d.id), Name: d.text("name"), text: d.text("text"),
		adds: Stat(d.text("adds")), onceATurn: d.flag("once_a_turn"), lightsUp: in.yesOrNo(d, "lights_up"), harms: d.flag("bad"), only: holder(d.text("only")), own: d.signsIn("signs"), after: ids[EffectID](d.list("after")), hooks: in.readHooks(d),
		keepsUp: AuraID(d.text("keeps_up")), howMuch: in.howMuch(d, "how_much"), rewords: readRewordings(d)}
	d.reject(d.has("adds") && !slices.Contains(stats, e.adds), "there's nothing called %q to add to", e.adds)
	d.reject(!slices.Contains([]holder{"", youHave, theyHave}, e.only), "only should be %q or %q", youHave, theyHave)
	d.reject((e.keepsUp == "") != (e.howMuch == nil), "keeps_up and how_much go together")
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
	marker := d.flag("marker")
	d.reject(marker && does, "does something, so it isn't only a marker")
	d.reject(!marker && !does, "does nothing. If other things look for it, make it a marker")
	d.reject(e.onceATurn && !e.canBeOnce(), "once_a_turn is for something it does at a moment, or before_blow")
}

// canBeOnce is whether everything it does can be counted. Most questions can't, because
// they're asked again and again.
func (h hooks) canBeOnce() bool {
	return h.reacts() && len(h.asks) == oneIf(h.asks[beforeBlow] != nil)
}

// An effect's saved wording can predate a visibility change. Omit it
// when all the effect does is grant hidden auras. Read the flags before
// assembling any owners so the order of aura declarations doesn't matter.
// The builder still reads the original wording from the source.
func (in *interpreter) hideGrantDescriptions(auras []*definition) {
	hidden := map[AuraID]bool{}
	for _, d := range auras {
		if d.fields.RawGetString("hidden") == lua.LTrue {
			hidden[AuraID(d.fields.RawGetString("id").String())] = true
		}
	}
	if len(hidden) == 0 {
		return
	}
	for i, e := range in.effects {
		if e.onlyHiddenGrants(hidden) {
			in.effects[i].text, in.effects[i].own = "", nil
		}
	}
}

// The builder can store a grant as a rule or as native actions. Keep
// mixed actions and opaque Lua hooks intact for the author's own wording.
func (e Effect) onlyHiddenGrants(hidden map[AuraID]bool) bool {
	if e.rule != nil {
		return hidden[e.rule.Aura]
	}
	if e.adds != "" || e.keepsUp != "" || e.rewords != nil || e.beforeApplied != nil || len(e.asks) > 0 {
		return false
	}
	for when := range e.on {
		deeds := e.does[when]
		if len(deeds) == 0 || slices.ContainsFunc(deeds, func(d Deed) bool { return !hidden[d.Aura] }) {
			return false
		}
	}
	return len(e.on) > 0
}

func (in *interpreter) readAura(d *definition) Aura {
	a := Aura{definitionTags: d.readTags(), ID: AuraID(d.id), Role: readRole(d), Name: d.text("name"), MaxStacks: max(1, d.number("max_stacks", 1)), usual: Term{d.number("lasts", 1), Until(d.text("ends"))},
		more: stacking(d.text("more")), harms: d.flag("bad"), Hidden: d.flag("hidden")}
	in.readParts(d, &a)
	// Hidden is an explicit opt-in to state-only markers. Keep catching
	// accidentally empty visible auras, which would have no tooltip.
	d.reject(a.Marker() && !a.Hidden, "does nothing")
	checkEndings(d, a)
	a.Text = a.words(1, "")
	return a
}

// passive registers an optional aura under its owner's ID. An owner
// without any effects (e.g. a keyword-only fragment) needs no aura.
func (in *interpreter) passive(d, effects *definition, name string) Aura {
	a := Aura{ID: AuraID(d.id), Name: name, MaxStacks: 1, Passive: true, private: d.kind != "adventurer"}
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
	a.parts = collect(in.effects, func(e Effect) (part, bool) {
		n := strengths[e.ID]
		// A script that spends stacks by source ID cannot safely be scaled
		// or share a lifetime with another effect.
		d.reject(e.consumesOwnStacks && n > 0 && (a.Passive || string(a.ID) != string(e.ID) || n != 1 || len(strengths) != 1), "%s spends its own stacks and must be the only effect on its matching aura at strength 1", e.ID)
		return part{e, n}, n > 0
	})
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
		d.reject(!in.hasEffect(id), "there's no effect called %q", id)
		d.reject(!ok || strength < 1, "%s should be a whole number, 1 or more, or true", id)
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
	d.reject(a.usual.Turns > 0, "%q means it outlasts the fight, so it can't also use lasts", a.usual.Until)
	for _, when := range []When{beforeRemoved, onTimeUp, afterRemoved, onGiverDied, onCalledBack} {
		d.reject(a.listens(when), "can end outside a fight, where nothing can react, so it can't use %s", when)
	}
}

// readHooks installs every Lua reaction through the same path so that
// previews and actual play see the same deeds and validate the same names.
func (in *interpreter) readHooks(d *definition) hooks {
	h := hooks{on: map[When]hook{}, does: map[When][]Deed{}, asks: map[When]question[int]{}}
	for _, k := range moments {
		in.readReaction(d, &h, k, anAura)
	}
	for _, w := range stoppable {
		in.readReaction(d, &h, interception(w), aStop)
	}
	in.readReaction(d, &h, momentKind{when: beforeFight, nobody: true}, aStart)
	h.beforeApplied, h.onlyIf = in.yesOrNo(d, "before_applied"), in.yesOrNo(d, "only_if")
	for _, when := range asked {
		if ask := in.howMuch(d, string(when)); ask != nil {
			h.asks[when] = ask
		}
	}
	h.cheaper = alwaysCheaper(d, h)
	d.reject(h.onlyIf != nil && !h.reacts(), "only_if is for something it does at a moment")
	return h
}

// alwaysCheaper is how much less a card costs whatever's happening, so it's true before a fight too.
func alwaysCheaper(d *definition, h hooks) int {
	n, fixed := whole(d.fields.RawGetString(string(beforeCost)))
	return countIf(fixed && h.onlyIf == nil, n)
}

// Stops and pre-fight shuffles must be inspectable without executing a script.
func (in *interpreter) readReaction(d *definition, h *hooks, k momentKind, of owner) {
	do, deeds := in.readHook(d, k, of)
	if do == nil {
		return
	}
	h.on[k.when], h.does[k.when] = do, deeds
	d.reject(of == aStop && !slices.ContainsFunc(deeds, func(d Deed) bool { return d.kind().stops }), "%s has to be a list with stop() in it", k.when)
	d.reject(of == aStart && deeds == nil, "%s has to be a list", k.when)
}

// onlyShuffles is whether all it does is put cards in your deck, so its text can be written
// from them.
func (a Aura) onlyShuffles() bool {
	return len(a.parts) == 1 && len(a.parts[0].on) == 1 && a.parts[0].on[beforeFight] != nil
}

// Read-only hooks see the same holder and moment. Validate their
// answer before it can affect stacking, costs, or eligibility.
func readQuestion[T any](in *interpreter, d *definition, field, want string, decode func(lua.LValue) (T, bool)) question[T] {
	ask, name := in.script(d, field, looks), d.what
	if ask == nil {
		return nil
	}
	return func(f *Fight, who Subject, m moment) T {
		v, ok := decode(ask(f, f.seen(who), m))
		if !ok {
			panic(name + ", " + field + ": it has to return " + want)
		}
		return v
	}
}

func (in *interpreter) yesOrNo(d *definition, field string) question[bool] {
	return readQuestion(in, d, field, "true or false", func(v lua.LValue) (bool, bool) { b, ok := v.(lua.LBool); return bool(b), ok })
}

// Compile ordinary modifiers into integer arithmetic. Only custom questions
// enter the Lua interpreter during a forecast or combat.
func (in *interpreter) howMuch(d *definition, field string) question[int] {
	v := d.fields.RawGetString(field)
	switch v.(type) {
	case *lua.LNilType:
		return nil
	case *lua.LFunction:
		if field == string(beforeCost) { // less than 0 makes the card cost more
			return readQuestion(in, d, field, "a whole number", whole)
		}
		return readQuestion(in, d, field, "a whole number, 0 or more", func(v lua.LValue) (int, bool) { n, ok := whole(v); return n, ok && n >= 0 })
	}
	d.read[field] = v.Type()
	mod := modifierIn(v)
	d.reject(mod.read == nil, "%s needs a nonnegative whole number, modifier or function", field)
	mod.check(d, When(field))
	return func(f *Fight, _ Subject, m moment) int { return mod.read(f, m) }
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
