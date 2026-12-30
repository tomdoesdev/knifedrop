package main

import (
	"cmp"
	"fmt"
	"strconv"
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

func cardOption(cat *sim.Catalog, id sim.CardID) pickerOption {
	c := id.Kind(cat)
	return pickerOption{string(id), c.Name, fmt.Sprintf("Costs %s. %s", costWords(c), c.Plainly())}
}

// costWords is a card's cost for someone reading a list.
func costWords(c sim.CardKind) string {
	if dice := c.DiceCost(); dice.Charge > 0 || len(dice.Sockets) > 0 {
		return dice.String()
	}
	return strconv.Itoa(c.Cost)
}

// Deck pollution actions accept only negative cards. Include game cards
// in debug workspaces so a trial can use the same obstacles as a run.
func negativeOptions(cat *sim.Catalog) []pickerOption {
	options := []pickerOption{}
	for _, id := range cat.EveryCard() {
		if id.Kind(cat).Negative() {
			options = append(options, cardOption(cat, id))
		}
	}
	return options
}

// enchantmentOptions is what an effect can put on your dice.
func enchantmentOptions(cat *sim.Catalog) []pickerOption {
	options := []pickerOption{}
	for _, e := range cat.Enchantments(false) {
		options = append(options, pickerOption{string(e.ID), e.Name, e.Words(cat)})
	}
	return options
}

// auraOption also describes a hidden marker, which does nothing by itself, so
// the game has no words for it.
func auraOption(a sim.Aura) pickerOption {
	says := a.Text
	if says == "" && a.Hidden {
		says = "a marker for rules to count. Players never see it"
	}
	return pickerOption{string(a.ID), a.Name, says}
}

// Owners come from editable files, but their wording can depend on effects
// defined elsewhere in the active workspace.
func ownerOption(cat *sim.Catalog, kind, id string) pickerOption {
	switch kind {
	case "card", "item":
		return cardOption(cat, sim.CardID(id))
	case "class":
		return classOption(sim.ClassID(id).Kind(cat))
	case "adventurer":
		return adventurerOption(sim.AdventurerID(id).Kind(cat))
	case "fragment":
		f := sim.FragmentID(id).Kind(cat)
		return pickerOption{id, f.Name, f.Text}
	case "aura":
		return auraOption(sim.AuraID(id).Kind(cat))
	default:
		panic("unknown effect owner " + kind)
	}
}

// Use the same allowlists as trial validation. These choices are separate
// from the cards and statuses a designer can actually attach an effect to.
func (p *effectShelf) trialOptions(cat *sim.Catalog) {
	for _, id := range testHand {
		if id.Known(cat) {
			p.TrialCards = append(p.TrialCards, cardOption(cat, id))
		}
	}
	for _, id := range testOpponents {
		if id.Known(cat) {
			e := cat.NewEnemy(id, 0)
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
