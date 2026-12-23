package sim

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

func (in *interpreter) readAdventurer(d *definition) Adventurer {
	a := Adventurer{ID: AdventurerID(d.id), Name: d.text("name"), Class: ClassID(d.text("class")), Recovery: d.number("recovery", 1), Passive: d.text("passive")}
	d.need("class", "recovery", "passive", "belt", "ability")
	a.Belt = ids[DelveCardID](d.list("belt"))
	if ask := in.script(d, "attack_bonus", looks); ask != nil {
		a.attackBonus = func(f *Fight) int { return a.ID.bonusFrom(ask(f)) }
	}
	for _, ability := range d.tables("ability", "ability") {
		in.readAbility(ability, &a)
	}
	return a
}

// bonusFrom makes sure that what the script returned is a bonus.
func (id AdventurerID) bonusFrom(answer lua.LValue) int {
	number, given := answer.(lua.LNumber)
	n, ok := whole(number)
	if !given || !ok || n < 0 {
		panic(fmt.Sprintf("adventurer %s.attack_bonus: %v isn't a whole number, 0 or more", id, answer))
	}
	return n
}

func (in *interpreter) readAbility(d *definition, a *Adventurer) {
	d.need("name")
	a.AbilityName = d.text("name")
	var c CardKind // it works just like a card
	in.readUse(d, &c)
	if c.Targeted {
		d.fail("abilities can't be aimed")
	}
	if c.Text != "" {
		a.Ability = strings.ToUpper(c.Text[:1]) + c.Text[1:]
	}
	a.use = func(f *Fight) { c.Play(f, 0) }
	d.finish()
}

func (in *interpreter) readEnemy(d *definition) enemyKind {
	k := enemyKind{name: d.text("name"), health: d.number("health", 1), fixedStart: d.flag("fixed_start")}
	d.need("health", "plan")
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
	m := Move{name: step.text("name"), Damage: step.number("damage", 1), Prepares: step.text("prepare"), Front: step.flag("front"),
		Turns: step.number("turns", 2), Breaks: step.number("breaks", 1), WindsUp: step.text("winds_up"),
		Card: CardID(step.text("card")), Retreat: step.flag("retreat"), stacks: max(1, step.number("stacks", 1)), text: step.text("text")}
	if a, ok := in.auraNamed(step, "aura", m.Damage > 0); ok {
		m.aura = a.ID
	} else if step.has("stacks") {
		step.fail("stacks needs an aura")
	}
	if script := in.script(step, "act", acts); script != nil {
		step.need("text")
		m.act = func(f *Fight, me Enemy, through int) { script(f, me, through) }
	} else if m.text != "" {
		step.fail("doesn't need text, because it's written from the other fields")
	}
	switch {
	case (m.Damage > 0) == (m.Prepares != ""):
		step.fail("needs either damage or prepare")
	case m.Damage == 0 && (m.Card != "" || m.Retreat):
		step.fail("card and retreat need damage")
	}
	checkClock(step, m)
	return m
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

func (in *interpreter) checkAdventurers() error {
	for _, a := range in.adventurers {
		if err := in.checkAdventurer(a); err != nil {
			return in.wrong("adventurer", string(a.ID), ": %v", err)
		}
	}
	return nil
}

func (c content) checkAdventurer(a Adventurer) error {
	if !slices.ContainsFunc(c.classes, func(c Class) bool { return c.ID == a.Class }) {
		return fmt.Errorf("there's no class called %q", a.Class)
	}
	for _, id := range a.Belt {
		if c.delveCards[id].Kind != Tool {
			return fmt.Errorf("%q can't go on a belt, because it isn't a tool", id)
		}
	}
	return nil
}

func (in *interpreter) checkEnemies() error {
	for _, id := range slices.Sorted(maps.Keys(in.enemies)) {
		for i, m := range in.enemies[id].plan {
			if err := in.checkMove(m, in.enemies[id].health); err != nil {
				return in.wrong("enemy", string(id), ", step %d: %v", i+1, err)
			}
		}
	}
	return nil
}

// checkMove makes sure a move adds a real card, and could be broken in time.
func (in *interpreter) checkMove(m Move, health int) error {
	if m.Card != "" && !in.cards[m.Card].Negative() {
		return fmt.Errorf("there's no negative card called %q", m.Card)
	}
	if m.Breaks >= health {
		return errors.New("it would be dead before you broke it")
	}
	return nil
}
