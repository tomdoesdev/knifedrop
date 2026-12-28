package main

import "slices"

// momentKind is when a memory fragment can do something. The rules have the real list, in
// sim/growth.go. A fragment that uses any other can only be changed in its file.
type momentKind struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Says  string `json:"says"` // how a fragment's wording usually starts
}

var momentKinds = []momentKind{
	{"on_play", "When you play this card", "when you play this card, "},
	{"on_attack", "When this card attacks someone", "when this card attacks, "},
	{"on_hit", "When you hit an enemy", "when you hit an enemy, "},
	{"on_blow", "When this card hits", "each time this card hits, "},
	{"on_kill", "When this card defeats an enemy", "when this card defeats an enemy, "},
	{"on_break", "When this card breaks an attack", "when this card breaks an attack, "},
	{"on_push", "When this card pushes an enemy", "when this card pushes an enemy, "},
	{"on_collide", "When this card pushes one enemy into another", "when this card pushes one enemy into another, "},
	{"on_blind", "When this card Blinds an enemy", "when this card Blinds an enemy, "},
	{"on_strike", "When this card lands, if you called it down", "when this card lands, "},
	{"on_overexert", "When you overexert to play this card", "when you overexert to play this card, "},
}

func isMoment(key string) bool {
	return slices.ContainsFunc(momentKinds, func(k momentKind) bool { return k.Name == key })
}
