package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

func (in *interpreter) readAdventurer(d *definition) Adventurer {
	a := Adventurer{ID: AdventurerID(d.id), Name: d.text("name"), Class: ClassID(d.text("class")), Recovery: d.number("recovery", 1), Passive: d.text("passive"), Slots: d.number("slots", 0)}
	d.need("class", "recovery", "slots", "ability")
	in.readPassive(d, &a)
	for _, ability := range d.tables("ability", "ability") {
		in.readAbility(ability, &a)
	}
	return a
}

// readPassive makes an aura out of what they always do in a fight, with the same ID as them.
func (in *interpreter) readPassive(d *definition, a *Adventurer) {
	always := in.passive(d, d, a.Name+"'s passive")
	if a.helps = always.parts != nil; !a.helps {
		d.need("passive")
		return
	}
	if a.Passive != "" {
		d.fail("doesn't need passive, because it's written from the effects")
	}
	a.Passive = capital(always.Text)
}

func (in *interpreter) readAbility(d *definition, a *Adventurer) {
	d.need("name")
	a.AbilityName = d.text("name")
	var c CardKind // it works just like a card
	in.readQuickUse(d, &c)
	a.Charges = cmp.Or(d.number("charges", 1), 1)
	if a.Charges > 99 {
		d.fail("an ability can have at most 99 charges")
	}
	if c.Text != "" {
		a.Ability = capital(c.Text)
	}
	in.readDescription(d, &c)
	a.Description = c.Description
	if len(a.Description) > 0 {
		a.Ability = a.Description.String()
	}
	a.Signs = c.Signs
	a.Active = c
	d.finish()
}

func (in *interpreter) readEnemy(d *definition) enemyKind {
	k := enemyKind{name: d.text("name"), health: d.number("health", 1), fixedStart: d.flag("fixed_start"), auras: d.auras("auras"), debug: d.debug, worth: d.worth()}
	d.need("health", "plan")
	k.onDeath, k.leaves = in.readDeath(d)
	choose := in.script(d, "choose", looks)
	for _, step := range d.tables("plan", "step") {
		m := in.readMove(step)
		switch {
		case choose != nil && m.name == "":
			step.fail("needs a name, so choose can pick it")
		case m.name != "" && k.stepCalled(lua.LString(m.name)) >= 0:
			step.fail("there are two steps called %q", m.name)
		}
		step.finish()
		k.plan = append(k.plan, m)
	}
	if choose == nil {
		return k
	}
	if k.fixedStart {
		d.fail("has choose, so it doesn't need fixed_start")
	}
	k.choose = func(f *Fight, e Enemy) int { return k.chosen(e.ID, choose(f, e)) }
	return k
}

// worth is how much the others want to guard it, which is 1 if it doesn't say.
func (d *definition) worth() int {
	if !d.has("worth") {
		return 1
	}
	return d.number("worth", 0)
}

// readDeath is what comes of beating someone.
func (in *interpreter) readDeath(d *definition) (hook, []deed) {
	h, all := in.readHook(d, momentKind{when: onDeath}, aMove)
	d.refuse(onDeath, all, func(do deed) bool { return do.lands == nil })
	if h != nil && all == nil {
		d.fail("on_death has to be a list, so the player can be told what it does")
	}
	return h, all
}

// auras reads what someone always has. Each is only a name, or a name and how much of it.
func (d *definition) auras(field string) []AuraStack {
	var all []AuraStack
	d.each(field, func(k, v lua.LValue) {
		if id, ok := v.(lua.LString); ok {
			all = append(all, AuraStack{Aura: AuraID(id), Stacks: 1})
			return
		}
		stacks, ok := whole(v)
		if !ok || stacks < 1 {
			d.fail("%s should be names, or names and how much of each, such as { leech = 2 }", field)
		}
		all = append(all, AuraStack{Aura: AuraID(k.String()), Stacks: stacks})
	})
	slices.SortFunc(all, func(a, b AuraStack) int { return cmp.Compare(a.Aura, b.Aura) }) // because Lua has no order
	return all
}

// stepCalled finds a step of its plan by name, or gives -1.
func (k enemyKind) stepCalled(name lua.LValue) int {
	return slices.IndexFunc(k.plan, func(m Move) bool { return lua.LString(m.name) == name })
}

// chosen is the step that the script picked.
func (k enemyKind) chosen(id EnemyID, answer lua.LValue) int {
	i := k.stepCalled(answer)
	if i < 0 {
		panic(fmt.Sprintf("enemy %s.choose: %v isn't one of its steps", id, answer))
	}
	return i
}

// readMove reads one step of an enemy's plan.
func (in *interpreter) readMove(step *definition) Move {
	m := Move{name: step.text("name"), Damage: step.number("damage", 1), Type: step.damageType("type"), Prepares: step.text("prepare"), Front: step.flag("front"), Back: step.flag("back"),
		Turns: step.number("turns", 2), Breaks: step.number("breaks", 1), WindsUp: step.text("winds_up"), text: step.text("text")}
	in.readOutcome(step, &m)
	switch {
	case (m.Damage > 0) == (m.Prepares != ""):
		step.fail("needs either damage or prepare")
	case m.Damage == 0 && m.onHurting != nil:
		step.fail("on_hurting needs damage")
	case m.Front && m.Back:
		step.fail("can't need both front and back")
	}
	checkClock(step, m)
	return m
}

// readOutcome reads what else a move does. Its plan is written from the same deeds, but a
// script has to come with its own text.
func (in *interpreter) readOutcome(step *definition, m *Move) {
	through := "how much got through"
	m.onHurting, m.hits = in.readHook(step, momentKind{when: onHurting, size: through}, aMove)
	landing := momentKind{when: onLand, size: through}
	if m.Damage == 0 {
		landing.size = ""
	}
	m.onLand, m.lands = in.readHook(step, landing, aMove)
	step.refuse(onHurting, m.hits, func(do deed) bool { return do.hits == nil })
	step.refuse(onLand, m.lands, func(do deed) bool { return do.lands == nil })
	if m.scripted() {
		step.need("text")
	} else if m.text != "" {
		step.fail("doesn't need text, because it's written from the other fields")
	}
}

// refuse is for deeds that an enemy's plan has no way of saying.
func (d *definition) refuse(when When, all []deed, unsaid func(deed) bool) {
	if do, found := find(all, unsaid); found {
		d.fail("%s: %s can't be used here", when, do.name)
	}
}

// scripted is whether either thing it does is a script, and not a list.
func (m Move) scripted() bool {
	return m.onHurting != nil && m.hits == nil || m.onLand != nil && m.lands == nil
}

// checkClock makes sure you can see what a slow move is, and break it.
func checkClock(step *definition, m Move) {
	switch {
	case m.Turns > MostTurns:
		step.fail("turns can't be more than %d", MostTurns)
	case m.Turns > 0:
		step.need("breaks", "winds_up")
	case m.Breaks > 0 || m.WindsUp != "":
		step.fail("breaks and winds_up are for something slow, so they need turns")
	}
}

func (c content) checkAdventurer(a Adventurer) error {
	if who, ok := c.class(a.Class); !ok || len(who.Deck) == 0 {
		return fmt.Errorf("there's no class called %q with a deck to start with", a.Class)
	}
	return nil
}

// Keep the step number in errors for moves with several possible outcomes.
func (in *interpreter) checkEnemies() error {
	for _, id := range every(in.enemies) {
		if err := in.checkPlan(in.enemies[id]); err != nil {
			return in.wrong("enemy", string(id), ", %v", err)
		}
	}
	return nil
}

func (in *interpreter) checkPlan(k enemyKind) error {
	if err := in.checkNamesOf(k.leaves); err != nil {
		return fmt.Errorf("on_death: %w", err)
	}
	for i, m := range k.plan {
		if err := in.checkMove(m, k.health); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}
	}
	return nil
}

// Enemy plans can refer to definitions in later files.
func (in *interpreter) checkNamesOf(all []deed) error {
	for _, do := range all {
		if err := do.checkNames(&in.content); err != nil {
			return err
		}
	}
	return nil
}

func (in *interpreter) checkAlways(k enemyKind) error {
	for _, a := range k.auras {
		if _, ok := in.auras[a.Aura]; !ok {
			return fmt.Errorf("there's no aura called %q", a.Aura)
		}
	}
	return nil
}

// damageType is physical, if it's left out.
func (d *definition) damageType(field string) DamageType {
	if !d.has(field) {
		return Physical
	}
	t := DamageType(d.text(field))
	if !t.Known() {
		d.fail("%s: there's no damage called %q", field, t)
	}
	return t
}

// checkMove makes sure everything a move names is real, and that you could break it in time.
func (in *interpreter) checkMove(m Move, health int) error {
	if err := in.checkNamesOf(slices.Concat(m.hits, m.lands)); err != nil {
		return err
	}
	if m.Breaks >= health {
		return errors.New("it would be dead before you broke it")
	}
	return nil
}
