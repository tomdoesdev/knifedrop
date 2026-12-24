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
		adds: Stat(d.text("adds")), losesTurn: d.flag("loses_turn"), onceATurn: d.flag("once_a_turn"), order: len(in.effects), hooks: in.readHooks(d)}
	if d.has("adds") && !slices.Contains(stats, e.adds) {
		d.fail("there's nothing called %q to add to", e.adds)
	}
	e.checkDoes(d)
	return e
}

// checkDoes makes sure an effect does something, or says that it's only a marker.
func (e Effect) checkDoes(d *definition) {
	does := e.adds != "" || e.losesTurn || e.hooks.any()
	switch marker := d.flag("marker"); {
	case marker && does:
		d.fail("does something, so it isn't only a marker")
	case !marker && !does:
		d.fail("does nothing. If other things look for it, make it a marker")
	case e.onceATurn && len(e.on) == 0:
		d.fail("once_a_turn is for something it does at a moment")
	}
}

func (in *interpreter) readAura(d *definition) Aura {
	a := Aura{ID: AuraID(d.id), Name: d.text("name"), MaxStacks: max(1, d.number("max_stacks", 1)), Lasts: d.number("lasts", 1), pauses: d.flag("pauses_while_winded"),
		spentBy: d.text("spent_by"), held: d.flag("held"), card: CardID(d.text("card")), cards: ids[CardID](d.list("cards")), ends: d.text("ends")}
	text := in.readParts(d, &a)
	if a.parts == nil && a.card == "" && a.cards == nil {
		d.fail("does nothing")
	}
	if a.cards != nil && (a.parts != nil || a.card != "" || a.ends != "" || a.Lasts > 0) {
		d.fail("cards is all it can do, because that happens before the fight starts, and it's for the whole fight")
	}
	a.Text = strings.Join(slices.Concat(text, checkPauses(d, a), checkEndings(d, a)), ", ")
	return a
}

// readParts reads what an aura does, and describes it. That's its effects, and
// then anything it does itself.
func (in *interpreter) readParts(d *definition, a *Aura) (text []string) {
	strengths := in.readStrengths(d)
	for _, e := range in.effects {
		if n := strengths[e.ID]; n > 0 {
			p := part{e, n}
			a.parts = append(a.parts, p)
			text = append(text, p.text())
		}
	}
	own := in.readHooks(d)
	if own.any() {
		a.parts = append(a.parts, part{Effect{Name: a.Name, order: len(in.effects), hooks: own}, 1})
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

// checkPauses makes sure there's some time to pause, and says when it does.
func checkPauses(d *definition, a Aura) []string {
	if !a.pauses {
		return nil
	}
	if a.Lasts == 0 {
		d.fail("has no time to pause, so pauses_while_winded needs lasts")
	}
	return []string{"not counting a turn you spend catching your breath"}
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
	for _, when := range []When{beforeRemoved, onTimeUp, afterRemoved, onGiverDied} {
		if len(a.reactions(when)) > 0 {
			d.fail("can end outside a fight, where nothing can react, so it can't use %s", when)
		}
	}
	return text
}

// readHooks reads what happens at each moment.
func (in *interpreter) readHooks(d *definition) hooks {
	h := hooks{on: map[When]hook{}}
	for _, k := range moments {
		do, deeds := in.readHook(d, k, anAura)
		if do != nil {
			h.on[k.when] = do
		}
		in.promise(d, deeds)
	}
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
