package main

import (
	"cmp"
	"fmt"
	"strings"

	"knifedrop/sim"
)

// pickerOption keeps search text alongside the stable ID. Use the game's
// rendered wording so numbers, keywords and shared passives stay up to date.
type pickerOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Says string `json:"says"`
}

func classOption(c sim.Class) pickerOption {
	return pickerOption{string(c.ID), c.Name, cmp.Or(c.Always, c.Text)}
}

func adventurerOption(a sim.Adventurer) pickerOption {
	text := strings.TrimSuffix(a.Passive, ".") + ". " + a.AbilityName + " — " + a.Ability
	return pickerOption{string(a.ID), a.Name, text}
}

func cardOption(id sim.CardID) pickerOption {
	c := id.Kind()
	return pickerOption{string(id), c.Name, fmt.Sprintf("Costs %d. %s", c.Cost, c.Plainly())}
}

// Owners come from editable files, but their wording can depend on effects
// defined elsewhere in the active workspace.
func ownerOption(kind, id string) pickerOption {
	switch kind {
	case "card", "item":
		return cardOption(sim.CardID(id))
	case "class":
		return classOption(sim.ClassID(id).Kind())
	case "adventurer":
		return adventurerOption(sim.AdventurerID(id).Kind())
	case "fragment":
		f := sim.FragmentID(id).Kind()
		return pickerOption{id, f.Name, f.Text}
	case "aura":
		a := sim.AuraID(id).Kind()
		return pickerOption{id, a.Name, a.Text}
	default:
		panic("unknown effect owner " + kind)
	}
}

// Use the same allowlists as trial validation. These choices are separate
// from the cards and statuses a designer can actually attach an effect to.
func (p *effectShelf) trialOptions() {
	for _, id := range testHand {
		if id.Known() {
			p.TrialCards = append(p.TrialCards, cardOption(id))
		}
	}
	for _, id := range testOpponents {
		if id.Known() {
			e := sim.NewEnemy(id, 0)
			p.Opponents = append(p.Opponents, pickerOption{string(id), e.Name(), fmt.Sprintf("%d health. %s", e.Health, opponentStyle(id))})
		}
	}
}

func opponentStyle(id sim.EnemyID) string {
	switch id {
	case "debug_target":
		return "Repeats the same attack each turn."
	case "debug_skeleton":
		return "Mixes quick hits with a slow attack and can add Daze."
	case "debug_ogre":
		return "Winds up a heavy attack you can break."
	}
	return ""
}
