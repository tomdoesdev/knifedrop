package main

import "slices"

// These are what the form can add to a card. The rules have the real list, in sim/deeds.go. If
// a card uses one that isn't here, or uses one in a way that isn't, the form shows it but
// can't change it.

//
// A kind is what happens, and its ways are who it happens to, or how. So "Give an aura" is one
// thing to choose, and then you say whether it's for you, your target, or some ranks.

type deedKind struct {
	Label string    `json:"label"`
	Asks  string    `json:"asks"` // what the choice of ways is called, if there's more than one
	Ways  []deedWay `json:"ways"`
}

// deedWay is one word in a card's Lua.
type deedWay struct {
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
	aRank   = "rank"
)

func amount(label string) []arg { return []arg{{Label: label, Kind: aNumber}} }

// noArgs is empty and not nil, which would be null as JSON.
var noArgs = []arg{}

var (
	someDamage = amount("Damage")
	someAura   = []arg{{"Aura", anAura, false}, {"Stacks", aNumber, true}, {"Until", aTerm, true}}
	someRanks  = []arg{{"From rank", aRank, false}, {"To rank", aRank, false}}
)

var deedKinds = []deedKind{
	{"Deal damage", "Who to", []deedWay{
		{"damage", "The target", []arg{{"Damage", aNumber, false}, {"Times", aNumber, true}}, "Deal {damage}."},
		{"sweep", "The target and both sides", someDamage, "Deal {damage} to the target and the enemies next to it."},
		{"damage_ranks", "Ranks you choose", slices.Concat(someRanks, someDamage), "Deal {damage} to {ranks}."},
		{"damage_all", "Every enemy", someDamage, "Deal {damage} to all enemies."},
	}},
	{"Give an aura", "Who to", []deedWay{
		{"apply", "The target", someAura, "Apply {aura}."},
		{"apply_ranks", "Ranks you choose", slices.Concat(someRanks, someAura), "Apply {aura} to {ranks}."},
		{"apply_all", "Every enemy", someAura, "Apply {aura} to all enemies."},
		{"gain", "You", someAura, "Gain {aura}."},
	}},
	{"Move the target", "Where to", []deedWay{
		{"push", "Back 2 ranks", noArgs, "Push it back {push}."},
		{"push_one", "Back 1 rank", noArgs, "Push it back 1 rank."},
		{"pull_one", "Forward 1 rank", noArgs, "Pull it forward 1 rank."},
		{"drag", "To rank 1", noArgs, "Pull it to rank 1."},
		{"step_past", "Swap it with the front enemy", noArgs, "Swap the target with the front enemy."},
	}},
	{"Draw cards", "Which", []deedWay{
		{"draw", "Ordinary cards", amount("Cards"), "Draw {draw}."},
		{"draw_bonus", "Bonus cards", amount("Cards"), "Draw {bonus}."},
		{"set_up", "A bonus card, cheaper if it’s an attack", amount("Costs this much less"), "Draw {bonus}. If it’s an attack, it costs {discount} less."},
	}},
	only("delay", "Delay the target’s attack", noArgs, "Delay the target's attack."),
	only("block", "Gain block", amount("Block"), "Gain {block}."),
	only("heal", "Heal", amount("Health"), "Heal {heal}."),
	only("recover", "Recover exertion", amount("Exertion"), "Recover {recover}."),
	only("end_turn", "End your turn", noArgs, "End your turn."),
}

// only is something that happens in one way.
func only(name, label string, args []arg, says string) deedKind {
	return deedKind{Label: label, Ways: []deedWay{{name, label, args, says}}}
}

func wayCalled(name string) (deedWay, bool) {
	for _, k := range deedKinds {
		if i := slices.IndexFunc(k.Ways, func(w deedWay) bool { return w.Name == name }); i >= 0 {
			return k.Ways[i], true
		}
	}
	return deedWay{}, false
}

// takes is whether an argument is the right sort of thing. The rules check everything else.
func (a arg) takes(value any) bool {
	_, number := value.(float64)
	_, text := value.(string)
	switch a.Kind {
	case aNumber, aRank:
		return number
	case anAura:
		return text
	}
	return number || text
}

// fits is whether the form has somewhere to put everything a deed was given.
func (w deedWay) fits(args []any) bool {
	if len(args) > len(w.Args) {
		return false
	}
	for i, a := range w.Args {
		if i >= len(args) {
			return a.Optional
		}
		if !a.takes(args[i]) {
			return false
		}
	}
	return true
}
