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
		adds: Stat(d.text("adds")), losesTurn: d.flag("loses_turn"), hooks: in.readHooks(d)}
	if d.has("adds") && !slices.Contains([]Stat{DamageDealt, DamageTaken, MaxHealthLost}, e.adds) {
		d.fail("there's nothing called %q to add to", e.adds)
	}
	does := e.adds != "" || e.losesTurn || e.hooks.any()
	if marker := d.flag("marker"); marker && does {
		d.fail("does something, so it isn't only a marker")
	} else if !marker && !does {
		d.fail("does nothing. If other things look for it, make it a marker")
	}
	return e
}

func (in *interpreter) readAura(d *definition) Aura {
	a := Aura{ID: AuraID(d.id), Name: d.text("name"), MaxStacks: max(1, d.number("max_stacks", 1)), Lasts: d.number("lasts", 1),
		spentBy: d.text("spent_by"), held: d.flag("held"), card: CardID(d.text("card")), cards: ids[CardID](d.list("cards")), ends: d.text("ends")}
	text := in.readParts(d, &a)
	if a.parts == nil && a.card == "" && a.cards == nil {
		d.fail("does nothing")
	}
	if a.cards != nil && (a.parts != nil || a.card != "" || a.ends != "" || a.Lasts > 0) {
		d.fail("cards is all it can do, because that happens before the fight starts, and it's for the whole fight")
	}
	a.Text = strings.Join(append(text, checkEndings(d, a)...), ", ")
	return a
}

// readParts reads what an aura does, and describes it. That's its effects, and
// then anything it does itself.
func (in *interpreter) readParts(d *definition, a *Aura) (text []string) {
	strengths := in.readStrengths(d)
	for _, e := range in.effects {
		if n := strengths[e.ID]; n > 0 {
			a.parts = append(a.parts, part{e, n})
			text = append(text, strings.ReplaceAll(e.text, "{n}", fmt.Sprint(n)))
		}
	}
	own := in.readHooks(d)
	if own.any() {
		a.parts = append(a.parts, part{Effect{Name: a.Name, hooks: own}, 1})
	}
	switch {
	case own.any() || a.card != "":
		d.need("text")
		text = append(text, d.text("text"))
	case d.text("text") != "":
		d.fail("doesn't need text, because it's written from the effects")
	}
	return text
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

// checkEndings makes sure an aura can end the way it says, and describes it.
// How many turns it lasts is left out, because that counts down.
func checkEndings(d *definition, a Aura) (text []string) {
	switch a.spentBy {
	case "":
	case spentByHit:
		text = append(text, "for one hit")
	case spentByAttack:
		text = append(text, "for one attack")
	case spentByLosingTurn:
		if !a.losesTurn() {
			d.fail("never loses a turn, so that can't use it up")
		}
	default:
		d.fail("spent_by should be %q, %q, or %q", spentByHit, spentByAttack, spentByLosingTurn)
	}
	if a.held {
		text = append(text, "while whoever gave it lives")
	}
	if a.ends != "" {
		return append(text, checkOutlasts(d, a))
	}
	if a.card != "" {
		d.fail("card needs ends, because it only goes in your deck as the next fight starts")
	}
	return text
}

// checkOutlasts is for an aura that's still there after the fight.
func checkOutlasts(d *definition, a Aura) string {
	text, ok := map[string]string{atRest: "until you rest", atRunEnd: "for the rest of the run"}[a.ends]
	if !ok {
		d.fail("ends should be %q or %q", atRest, atRunEnd)
	}
	if a.Lasts > 0 || a.held {
		d.fail("ends means it outlasts the fight, so it can't also use lasts or held")
	}
	if slices.ContainsFunc(a.parts, func(p part) bool { return p.beforeRemoved != nil || p.afterRemoved != nil }) {
		d.fail("can end outside a fight, where nothing can react, so it can't use before_removed or after_removed")
	}
	return text
}

// readHooks reads what happens at each moment.
func (in *interpreter) readHooks(d *definition) hooks {
	h := hooks{onApplied: in.readHook(d, "on_applied"), onTurn: in.readHook(d, "on_turn"), onHurting: in.readHook(d, "on_hurting"),
		beforeRemoved: in.readHook(d, "before_removed"), afterRemoved: in.readHook(d, "after_removed")}
	if ask := in.script(d, "before_applied", looks); ask != nil {
		name := d.what
		h.beforeApplied = func(f *Fight, who Subject, m moment) bool {
			answer, ok := ask(f, who, m).(lua.LBool)
			if !ok {
				panic(name + ", before_applied: it has to return true or false")
			}
			return bool(answer)
		}
	}
	return h
}

// readHook reads one of them. It can be the name of a deed, for as much as the
// effect is strong, or a script.
func (in *interpreter) readHook(d *definition, field string) hook {
	if name, ok := d.fields.RawGetString(field).(lua.LString); ok {
		do, known := deeds[string(name)]
		if d.read[field] = true; !known {
			d.fail("%s: there's nothing called %q to do", field, name)
		}
		return func(f *Fight, who Subject, m moment) { do(f, who, m.amount) }
	}
	if script := in.script(d, field, acts); script != nil {
		return func(f *Fight, who Subject, m moment) { script(f, who, m) }
	}
	return nil
}

// auraNamed reads which aura something gives out. An enemy can lose a turn, but
// you can't.
func (in *interpreter) auraNamed(d *definition, field string, toYou bool) (Aura, bool) {
	id := AuraID(d.text(field))
	if id == "" {
		return Aura{}, false
	}
	a, ok := in.auras[id]
	if !ok {
		d.fail("there's no aura called %q", id)
	} else if toYou && a.losesTurn() {
		d.fail("%s only works on enemies", id)
	}
	return a, ok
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
