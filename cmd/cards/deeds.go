package main

import "slices"

// These are what the form can add to a card. The rules have the real list, in sim/deeds.go. If
// a card uses one that isn't here, or uses one in a way that isn't, the form shows it but
// can't change it.

type deedKind struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Args  []arg  `json:"args"`
	Says  string `json:"says"` // how a card usually says it
}

type arg struct {
	Label    string `json:"label"`
	Kind     string `json:"kind"`
	Optional bool   `json:"optional,omitempty"`
}

const (
	aNumber = "number"
	anAura  = "aura"
	aTerm   = "term" // a number of turns, or what ends it
)

func amount(label string) []arg { return []arg{{Label: label, Kind: aNumber}} }

var someAura = []arg{{"Aura", anAura, false}, {"Stacks", aNumber, true}, {"Until", aTerm, true}}

var deedKinds = []deedKind{
	{"damage", "Deal damage", []arg{{"Damage", aNumber, false}, {"Times", aNumber, true}}, "Deal {damage}."},
	{"sweep", "Hit the target and those next to it", amount("Damage"), "Deal {damage} to the target and the enemies next to it."},
	{"wide_swing", "Hit ranks 1 and 2", amount("Damage"), "Deal {damage} to ranks 1 and 2."},
	{"apply", "Give the target an aura", someAura, "Apply {aura}."},
	{"apply_all", "Give every enemy an aura", someAura, "Apply {aura} to all enemies."},
	{"burn_front", "Give ranks 1 to 3 an aura", someAura, "Apply {aura} to ranks 1 to 3."},
	{"push", "Push the target back", nil, "Push it back {push}."},
	{"drag", "Pull the target to rank 1", nil, "Pull it to rank 1."},
	{"delay", "Delay the target's attack", nil, "Delay the target's attack."},
	{"step_past", "Swap the target with the front enemy", nil, "Swap the target with the front enemy."},
	{"block", "Gain block", amount("Block"), "Gain {block}."},
	{"heal", "Heal", amount("Health"), "Heal {heal}."},
	{"recover", "Recover exertion", amount("Exertion"), "Recover {recover}."},
	{"draw", "Draw cards", amount("Cards"), "Draw {draw}."},
	{"draw_bonus", "Draw bonus cards", amount("Cards"), "Draw {bonus}."},
	{"set_up", "Draw a bonus card, cheaper if it's an attack", amount("Exertion"), "Draw {bonus}. If it’s an attack, it costs {discount} less."},
	{"gain", "Give yourself an aura", someAura, "Gain {aura}."},
	{"end_turn", "End your turn", nil, "End your turn."},
}

func kindOf(name string) (deedKind, bool) {
	i := slices.IndexFunc(deedKinds, func(k deedKind) bool { return k.Name == name })
	if i < 0 {
		return deedKind{}, false
	}
	return deedKinds[i], true
}

// takes is whether an argument is the right sort of thing. The rules check everything else.
func (a arg) takes(value any) bool {
	_, number := value.(float64)
	_, text := value.(string)
	switch a.Kind {
	case aNumber:
		return number
	case anAura:
		return text
	}
	return number || text
}

// fits is whether the form has somewhere to put everything a deed was given.
func (k deedKind) fits(args []any) bool {
	if len(args) > len(k.Args) {
		return false
	}
	for i, a := range k.Args {
		if i >= len(args) {
			return a.Optional
		}
		if !a.takes(args[i]) {
			return false
		}
	}
	return true
}
