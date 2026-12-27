package main

import "slices"

// momentKind is when an effect can do something. The rules have the real list, in
// sim/moments.go. An effect that uses any other can only be changed in its file.
type momentKind struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Says  string `json:"says"` // how an effect's wording usually starts
}

var momentKinds = []momentKind{
	{"on_fight_start", "When a fight starts", "at the start of each fight, "},
	{"on_turn", "When your turn starts", "at the start of each turn, "},
	{"on_attack", "When you attack someone", "when you attack, "},
	{"on_blow", "When a blow hits", "each time a blow hits, "},
	{"on_break", "When you break an attack", "when you break an attack, "},
	{"on_kill", "When you defeat an enemy", "when you defeat an enemy, "},
	{"on_push", "When you push an enemy", "when you push an enemy, "},
	{"on_collide", "When you push one enemy into another", "when you push one enemy into another, "},
	{"on_blind", "When you Blind an enemy", "when you Blind an enemy, "},
	{"on_dodge", "When an attack misses you", "when an attack misses you, "},
	{"on_hurt", "When an attack hurts you", "when an attack hurts you, "},
	{"on_unhurt", "When no attack hurts you for a turn", "if no attack hurts you in a turn, "},
	{"on_chain", "When you finish a chain", "when you finish a chain, "},
	{"on_finisher", "When you play a card that a chain earned", "when you play a card you earned with a chain, "},
	{"on_strike", "When something you called down lands", "when a strike lands, "},
	{"on_clear", "When you clear a negative card", "when you clear a negative card, "},
	{"on_overexert", "When you overexert yourself", "when you overexert, "},
	{"on_wait", "When your turn ends", "at the end of your turn, "},
}

func isMoment(key string) bool {
	return slices.ContainsFunc(momentKinds, func(k momentKind) bool { return k.Name == key })
}
