package sim

import (
	"fmt"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

func (in *interpreter) readAdventurer(d *definition) Adventurer {
	a := Adventurer{ID: AdventurerID(d.id), Name: d.text("name"), Class: ClassID(d.text("class")), Recovery: d.number("recovery", 1), Passive: d.text("passive")}
	d.need("class", "recovery", "passive", "belt", "ability")
	for _, id := range d.list("belt") {
		a.Belt = append(a.Belt, CardID(id))
	}
	if ask := in.script(d, "attack_bonus", looks); ask != nil {
		a.attackBonus = func(f *Fight) int {
			answer := ask(f)
			number, given := answer.(lua.LNumber)
			n, ok := whole(number)
			if !given || !ok || n < 0 {
				panic(fmt.Sprintf("adventurer %s.attack_bonus: %v isn't a whole number, 0 or more", a.ID, answer))
			}
			return n
		}
	}
	for _, ability := range d.tables("ability", "ability") {
		ability.need("name")
		a.AbilityName = ability.text("name")
		var c CardKind // it works just like a card
		in.readUse(ability, &c)
		if c.Targeted {
			ability.fail("abilities can't be aimed")
		}
		if c.Text != "" {
			a.Ability = strings.ToUpper(c.Text[:1]) + c.Text[1:]
		}
		a.use = func(f *Fight) { c.Play(f, Square{}) }
		ability.finish()
	}
	return a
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
		case slices.ContainsFunc(k.plan, func(other Move) bool { return m.name != "" && other.name == m.name }):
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
	k.choose = func(f *Fight, e Enemy) int {
		answer := choose(f, e)
		i := slices.IndexFunc(k.plan, func(m Move) bool { return lua.LString(m.name) == answer })
		if i < 0 {
			panic(fmt.Sprintf("enemy %s.choose: %v isn't one of its steps", e.ID, answer))
		}
		return i
	}
	return k
}

// readMove reads one step of an enemy's plan.
func (in *interpreter) readMove(step *definition) Move {
	m := Move{name: step.text("name"), Damage: step.number("damage", 1), Prepares: step.text("prepare"), Front: step.flag("front"),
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
	return m
}
