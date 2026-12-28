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
	someDamage = []arg{{"Damage", aNumber, false}, {"Times", aNumber, true}, {"Damage type", "damage_type", true}}
	someAura   = []arg{{"Aura", anAura, false}, {"Stacks", aNumber, true}, {"Until", aTerm, true}}
	someRanks  = []arg{{"From rank", aRank, false}, {"To rank", aRank, false}}
)

var deedKinds = []deedKind{
	{"Deal damage", "Who to", []deedWay{
		{"damage", "The target", someDamage, "Deal {damage}."},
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
	// The movement editor shows one set of controls for these calls. Keep
	// the original spellings readable so untouched drafts round-trip.
	{"Move or swap enemies", "Movement", []deedWay{
		{"push", "Push back", []arg{{"Distance", aNumber, true}}, "Push it back {push}."},
		{"pull", "Pull forward", amount("Distance"), "Pull it forward {pull}."},
		{"swap", "Swap ranks", []arg{{"First rank", aNumber, false}, {"Second rank", aNumber, true}}, "Swap {pair}."},
		{"push_one", "Back 1 rank", noArgs, "Push it back 1 rank."},
		{"pull_one", "Forward 1 rank", noArgs, "Pull it forward 1 rank."},
		{"drag", "To rank 1", noArgs, "Pull it to rank 1."},
		{"step_past", "Swap with the front enemy", noArgs, "Swap the target with the front enemy."},
	}},
	{"Draw cards", "Which", []deedWay{
		{"draw", "Ordinary cards", amount("Cards"), "Draw {draw}."},
		{"draw_bonus", "Bonus cards", amount("Cards"), "Draw {bonus}."},
		{"set_up", "A bonus card, cheaper if it’s an attack", amount("Costs this much less"), "Draw {bonus}. If it’s an attack, it costs {discount} less."},
	}},
	only("add_to_hand", "Create cards", []arg{{"Card", "card", false}, {"Cards", aNumber, true}}, "Create a card."),
	only("delay", "Delay a move", noArgs, "Delay the target’s move."),
	only("tire", "Add exertion", amount("Exertion"), "Add exertion."),
	only("block", "Gain block", amount("Block"), "Gain {block}."),
	only("heal", "Heal", amount("Health"), "Heal {heal}."),
	only("recover", "Recover exertion", amount("Exertion"), "Recover {recover}."),
	only("end_turn", "End your turn", noArgs, "End your turn."),
}

// only is something that happens in one way.
func only(name, label string, args []arg, says string) deedKind {
	return deedKind{Label: label, Ways: []deedWay{{name, label, args, says}}}
}

// These actions need a status holder or the context of a particular hit.
var reactionKinds = []deedKind{
	only("hurt", "Damage the status holder", []arg{{"Damage", aNumber, false}, {"Damage type", "damage_type", true}}, "Damage the status holder."),
	only("mend", "Heal the status holder", amount("Health"), "Heal the status holder."),
	only("threat", "Add threat", amount("Threat"), "Add threat."),
	only("use_up", "Spend one stack", noArgs, "Spend one stack."),
	only("damage_behind", "Hit everyone behind", someDamage[:1], "Deal {damage} to everyone behind."),
	only("damage_beside", "Share hit with neighbours", amount("Percent"), "Share part of the hit with neighbours."),
	only("spill", "Carry over excess damage", amount("Limit"), "Carry excess damage to the next enemy."),
}

func wayCalled(name string) (deedWay, bool) {
	for _, k := range slices.Concat(deedKinds, reactionKinds) {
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
	case anAura, "card", "damage_type":
		return text
	}
	return number || text
}

// The movement exception goes after the arguments, including both
// variants of swap. Unrelated string arguments are ordinary values.
func (w deedWay) parameters(args []any) []any {
	switch w.Name {
	case "swap", "push", "pull", "step_past":
		if n := len(args); n > 0 && args[n-1] == "allow_immobilized" {
			return args[:n-1]
		}
	}
	return args
}

// fits is whether the form has somewhere to put everything a deed was given.
func (w deedWay) fits(args []any) bool {
	args = w.parameters(withoutOptions(args))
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
