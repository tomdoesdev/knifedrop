package model

import (
	core "knifedrop/content"
)

type Start struct {
	Seed           uint64
	Class, Chapter string
}

type ID int
type Decision string

const (
	Table   Decision = "table"
	Fight   Decision = "fight"
	Reward  Decision = "reward"
	Camp    Decision = "camp"
	Pick    Decision = "pick"
	Victory Decision = "victory"
	Defeat  Decision = "defeat"
)

// Command is also the recording format. Source names the copy, not a slot or
// a definition. A roll is a distinct payment even when the same die rolls twice.
type Command struct {
	Redraw               [5]ID
	Number               int
	Action               string
	Source, Roll, Target ID
	Branch               int
}

type Copy struct {
	ID  ID
	Key string
}

type Hero struct {
	Branches         map[ID]int // the single upgrade record for each permanent card
	HP               int
	Deck, Dice, Gear []Copy
	Upgrades         int
}

// References in the hand and draw piles stay valid through an upgrade.
func (h Hero) Card(x Copy, p *core.Pack) core.Card {
	return p.Cards[x.Key].With(h.Branches[x.ID])
}
