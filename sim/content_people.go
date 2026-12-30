package sim

import (
	"cmp"
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

func (in *interpreter) readAdventurer(d *definition) Adventurer {
	a := Adventurer{ID: AdventurerID(d.id), Name: d.text("name"), Class: ClassID(d.text("class")), Recovery: d.number("recovery", 1), Passive: d.text("passive"), Slots: d.number("slots", 0), OwnDice: in.diceOf(d)}
	a.Dice = len(a.OwnDice)
	d.need("class", "slots")
	if a.Dice == 0 {
		d.need("recovery", "ability")
	}
	d.reject(a.Dice > mostDice, "dice can be at most %d", mostDice)
	d.reject(a.Dice > 0 && (d.has("recovery") || d.has("ability")), "rolls dice, so it doesn't need recovery, and its ability comes from its class")
	in.readPassive(d, &a)
	a.learn(in.abilityFor(d))
	d.reject(a.Active.bends != nil && a.Dice == 0, "needs dice, because its ability changes them")
	return a
}

// Inline and shared abilities resolve to the same combat data. Debug
// trials can borrow game abilities, but a game must stand on its own.
func (in *interpreter) abilityFor(d *definition) ability {
	if _, named := d.fields.RawGetString("ability").(lua.LString); named {
		id := d.text("ability")
		a, ok := find(in.abilities, func(a ability) bool { return a.ID == id && (d.debug || !a.debug) })
		d.reject(!ok, "there's no ability called %q", id)
		return a
	}
	var a ability
	if inner := d.record("ability"); inner != nil {
		a = in.readAbility(inner, "")
		inner.finish()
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
	d.reject(a.Passive != "", "doesn't need passive, because it's written from the effects")
	if always.Text != "" {
		a.Passive = capital(always.Text)
	}
}

func (in *interpreter) readAbility(d *definition, id string) ability {
	d.need("name")
	var c CardKind
	in.readQuickUse(d, &c)
	info := AbilityInfo{Where: d.where, ID: id, Name: d.text("name"), Charges: cmp.Or(d.number("charges", 1), 1), Targeted: c.Targeted}
	d.reject(info.Charges > 99, "an ability can have at most 99 charges")
	if c.Text != "" {
		info.Text = capital(c.Text)
	}
	in.readDescription(d, &c)
	if len(c.Description) > 0 {
		info.Text = c.Description.String()
	}
	return ability{AbilityInfo: info, active: c, debug: d.debug}
}

func (in *interpreter) readEnemy(d *definition) enemyKind {
	k := enemyKind{name: d.text("name"), health: d.number("health", 1), fixedStart: d.flag("fixed_start"), auras: d.auras("auras"), debug: d.debug, worth: d.worth()}
	d.need("health", "plan")
	k.onDeath, k.leaves = in.readDeath(d)
	choose := in.script(d, "choose", looks)
	for _, step := range d.records("plan", "step") {
		m := in.readMove(step)
		step.reject(choose != nil && m.name == "", "needs a name, so choose can pick it")
		step.reject(m.name != "" && k.stepCalled(lua.LString(m.name)) >= 0, "there are two steps called %q", m.name)
		step.finish()
		k.plan = append(k.plan, m)
	}
	if choose == nil {
		return k
	}
	d.reject(k.fixedStart, "has choose, so it doesn't need fixed_start")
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
func (in *interpreter) readDeath(d *definition) (hook, []Deed) {
	h, all := in.readHook(d, momentKind{when: onDeath}, aMove)
	d.refuse(onDeath, all, func(do Deed) wording { return do.kind().lands })
	d.reject(h != nil && all == nil, "on_death has to be a list, so the player can be told what it does")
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
		d.reject(!ok || stacks < 1, "%s should be names, or names and how much of each, such as { leech = 2 }", field)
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
	step.reject((m.Damage > 0) == (m.Prepares != ""), "needs either damage or prepare")
	step.reject(m.Damage == 0 && m.onHurting != nil, "on_hurting needs damage")
	step.reject(m.Front && m.Back, "can't need both front and back")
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
	step.refuse(onHurting, m.hits, func(do Deed) wording { return do.kind().hits })
	step.refuse(onLand, m.lands, func(do Deed) wording { return do.kind().lands })
	if m.scripted() {
		step.need("text")
	} else if m.text != "" {
		step.fail("doesn't need text, because it's written from the other fields")
	}
}

// refuse is for deeds that an enemy's plan has no way of saying.
func (d *definition) refuse(when When, all []Deed, say func(Deed) wording) {
	if do, found := find(all, func(do Deed) bool { return !do.planned(say(do)) }); found {
		d.fail("%s: %s can't be used here", when, do.Do)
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
	who, ok := c.class(a.Class)
	return invalidIf(!ok || len(who.Deck) == 0, "there's no class called %q with a deck to start with", a.Class)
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
func (in *interpreter) checkNamesOf(all []Deed) error {
	return checkEach(all, func(do Deed) error { return do.checkNames(&in.content) })
}

func (in *interpreter) checkAlways(k enemyKind) error {
	a, missing := find(k.auras, func(a AuraStack) bool { _, ok := in.auras[a.Aura]; return !ok })
	return invalidIf(missing, "there's no aura called %q", a.Aura)
}

// damageType is physical, if it's left out.
func (d *definition) damageType(field string) DamageType {
	if !d.has(field) {
		return Physical
	}
	t := DamageType(d.text(field))
	d.reject(!t.Known(), "%s: there's no damage called %q", field, t)
	return t
}

// checkMove makes sure everything a move names is real, and that you could break it in time.
func (in *interpreter) checkMove(m Move, health int) error {
	if err := in.checkNamesOf(slices.Concat(m.hits, m.lands)); err != nil {
		return err
	}
	return invalidIf(m.Breaks >= health, "it would be dead before you broke it")
}
