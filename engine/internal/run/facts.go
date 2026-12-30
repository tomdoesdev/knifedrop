package run

import (
	"errors"
	"reflect"
	"slices"

	combat "knifedrop/engine/internal/fight/state"
	"knifedrop/engine/internal/luck"
)

// A fact is private. Only a public cause crosses into playback, after the change has
// been applied to a private copy and projected through the player's view.
// Command identifies the decision. Parent links a reaction to its trigger.
type fact struct {
	Command                                      Command
	Cause                                        Event
	Public                                       bool
	Random                                       []luck.Draw
	Combat                                       combat.Changes
	Coins, MaxHP, Health, Upgrades, Number, Wins *combat.Change[int]
	Decision                                     *combat.Change[Decision]
	LastEnemy                                    *combat.Change[string]
	Next                                         *combat.Change[ID]
	Layout, Draws, Rolls, Offers                 *combat.Change[luck.Stream]
	Branches                                     *combat.Change[map[ID]int]
	Deck, Dice, Gear                             *combat.Change[[]copyID]
	Board                                        *combat.Change[board]
}

// record routes every published mutation through Apply. Rules work on an
// isolated draft. A forgotten field fails verification instead of silently
// changing what a save, forecast or subsequent decision means.
func (t *transaction) record(cause Event, public bool) int {
	if t.preview {
		if public {
			t.noteImpact(cause)
		}
		return 0
	}
	a, b := &t.accepted, t.clone()
	f := fact{Command: t.command, Cause: cause, Public: public, Random: t.random,
		Combat: combat.Between(a.Combat, b.Combat),
		Coins:  combat.Difference(a.Hero.Coins, b.Hero.Coins), MaxHP: combat.Difference(a.Hero.MaxHP, b.Hero.MaxHP),
		Health: combat.Difference(a.Hero.HP, b.Hero.HP), Upgrades: combat.Difference(a.Hero.Upgrades, b.Hero.Upgrades),
		Number: combat.Difference(a.Number, b.Number), Wins: combat.Difference(a.Wins, b.Wins),
		Decision: combat.Difference(a.Decision, b.Decision), LastEnemy: combat.Difference(a.LastEnemy, b.LastEnemy),
		Next: combat.Difference(a.Next, b.Next), Layout: combat.Difference(a.Layout, b.Layout), Draws: combat.Difference(a.Draws, b.Draws),
		Rolls: combat.Difference(a.Rolls, b.Rolls), Offers: combat.Difference(a.Offers, b.Offers),
		Branches: combat.Difference(a.Hero.Branches, b.Hero.Branches),
		Deck:     combat.Difference(a.Hero.Deck, b.Hero.Deck), Dice: combat.Difference(a.Hero.Dice, b.Hero.Dice),
		Gear: combat.Difference(a.Hero.Gear, b.Hero.Gear), Board: combat.Difference(a.Board, b.Board)}
	t.random = nil
	f.apply(a)
	t.facts = append(t.facts, f)
	if public {
		cause.Parts = slices.Clone(cause.Parts)
		t.steps = append(t.steps, Step{Event: cause, Then: a.view(t.pack, t.start)})
	}
	return len(t.steps)
}

func (f fact) apply(s *state) {
	f.Combat.Apply(&s.Combat)
	f.Coins.Apply(&s.Hero.Coins)
	f.MaxHP.Apply(&s.Hero.MaxHP)
	f.Health.Apply(&s.Hero.HP)
	f.Upgrades.Apply(&s.Hero.Upgrades)
	f.Number.Apply(&s.Number)
	f.Wins.Apply(&s.Wins)
	f.Decision.Apply(&s.Decision)
	f.LastEnemy.Apply(&s.LastEnemy)
	f.Next.Apply(&s.Next)
	f.Layout.Apply(&s.Layout)
	f.Draws.Apply(&s.Draws)
	f.Rolls.Apply(&s.Rolls)
	f.Offers.Apply(&s.Offers)
	f.Branches.Apply(&s.Hero.Branches)
	f.Deck.Apply(&s.Hero.Deck)
	f.Dice.Apply(&s.Hero.Dice)
	f.Gear.Apply(&s.Hero.Gear)
	f.Board.Apply(&s.Board)
}

// seal catches omissions at the decision boundary, including private work
// with no corresponding animation, such as a swap or a rerouted portal.
func (t *transaction) seal() error {
	t.Number++
	t.record(Event{Kind: t.command.Action, Source: t.command.Source, Target: t.command.Target}, false)
	if !reflect.DeepEqual(t.accepted, *t.state) {
		return errors.New("incomplete decision facts")
	}
	return nil
}

func (t *transaction) emit(e Event) int { return t.record(e, true) }
func (t *transaction) private(e Event)  { t.record(e, false) }
