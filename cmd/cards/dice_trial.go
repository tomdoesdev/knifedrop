package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"knifedrop/sim"
)

// You can try a die on any card, with the side you choose up. It's a real fight, against enemies that are only for
// testing. The same thing happens with a plain die, so that you can see the difference.

type diceTrial struct {
	Card  sim.CardID
	Side  int
	Leave bool // you end your turn without using it
	Weak  bool // the enemy in front has 1 health left
}

type diceOutcome struct {
	Problem string // why you couldn't
	With    diceStory
	Plain   diceStory
}

// diceStory is what happened with one die.
type diceStory struct {
	Shows   int
	Problem string
	Lines   []string
}

// others are the rest of your dice. They're there for cards that need more than one.
var others = []int{6, 5, 4}

func (t diceTrial) side() int { return min(max(t.Side, 1), sidesOfADie) }

// rollDice never stops you from saving. If it goes wrong, it only says why.
func (b *builder) rollDice(files fs.FS, c diceChange) (out *diceOutcome) {
	if c.Trial.Card == "" && !c.Trial.Leave {
		return nil
	}
	defer func() {
		if p := recover(); p != nil {
			out = &diceOutcome{Problem: fmt.Sprintf("the test went wrong: %v", p)}
		}
	}()
	cat, err := sim.Compile(files, os.DirFS(filepath.Join(b.home, "scenarios/content")))
	if err != nil {
		return &diceOutcome{Problem: err.Error()}
	}
	if err = c.Trial.check(cat); err != nil {
		return &diceOutcome{Problem: err.Error()}
	}
	plain := sim.OwnDie{Kind: sim.PlainDie}
	return &diceOutcome{With: c.Trial.story(cat, c.Draft.own(cat, c.Trial.side())), Plain: c.Trial.story(cat, plain)}
}

func (t diceTrial) check(cat *sim.Catalog) error {
	switch {
	case !t.Leave && !t.Card.Known(cat):
		return errors.New("choose a card to try it on")
	case !sim.EnemyID("debug_target").Known(cat) || !sim.AdventurerID("debug_roller").Known(cat) || !sim.CardID("debug_any").Known(cat):
		return errors.New("this project has no enemies for testing")
	}
	return nil
}

func (t diceTrial) story(cat *sim.Catalog, own sim.OwnDie) diceStory {
	f, events, err := t.fight(cat, own)
	if err != nil {
		return diceStory{Problem: err.Error()}
	}
	mine := f.Dice[0]
	s := diceStory{Shows: mine.Shows}
	do, err := t.command(f, mine)
	if err != nil {
		s.Problem = err.Error()
		return s
	}
	before := f.Copy(0)
	after, err := f.Apply(do)
	if err != nil {
		s.Problem = err.Error()
		return s
	}
	s.Lines = actionDetails(before, f, thisTurn(append(events, after...)))
	if n := drawn(before, f); n > 0 && !t.Leave {
		s.Lines = append(s.Lines, fmt.Sprintf("New cards in your hand: %d.", n))
	}
	return s
}

// drawn counts what's new in your hand, because the game doesn't say when you draw. You can see it.
func drawn(before, after *sim.Fight) int {
	return len(slices.DeleteFunc(slices.Clone(after.Hand), func(c sim.Card) bool {
		return slices.ContainsFunc(before.Hand, func(was sim.Card) bool { return was.Num == c.Num })
	}))
}

// thisTurn leaves out your next turn. You'd only see its roll, which has nothing to do with this die.
func thisTurn(events []sim.Event) []sim.Event {
	if next := slices.IndexFunc(events, func(e sim.Event) bool { return e.Kind == sim.TurnStarted }); next >= 0 {
		return events[:next]
	}
	return events
}

// fight starts with your dice just rolled.
func (t diceTrial) fight(cat *sim.Catalog, own sim.OwnDie) (*sim.Fight, []sim.Event, error) {
	dice, up := []sim.OwnDie{own}, append([]int{t.side()}, others...)
	for range others {
		dice = append(dice, sim.OwnDie{Kind: sim.PlainDie})
	}
	deck := slices.Repeat([]sim.CardID{"debug_any"}, 10) // so that there's something to draw
	if !t.Leave {
		deck[0] = t.Card
	}
	var enemies []sim.Enemy
	for at := range sim.Rank(3) {
		enemies = append(enemies, cat.NewEnemy("debug_target", at))
	}
	if t.Weak {
		enemies[0].Health = 1
	}
	f := sim.Trial{}.Fight(cat, 42, sim.Setup{Deck: deck, Health: 40, MaxHealth: 50, Class: "debug_flipper", Adventurer: "debug_roller", Dice: dice}, enemies)
	events, err := f.RollThese(dice, up)
	return f, events, err
}

// command plays the card with this die, at the front enemy if you can. If the card needs charging, it charges it.
func (t diceTrial) command(f *sim.Fight, d sim.Die) (sim.Command, error) {
	if t.Leave {
		return sim.Command{Kind: sim.EndTurn}, nil
	}
	i, err := sampleIndex(f, t.Card)
	if err != nil {
		return sim.Command{}, err
	}
	ways := slices.DeleteFunc(f.Legal(), func(c sim.Command) bool { return c.Num != f.Hand[i].Num || !slices.Contains(c.Dice, d.Num) })
	for _, kind := range []sim.CommandKind{sim.PlayCard, sim.Charge} {
		if at := slices.IndexFunc(ways, func(c sim.Command) bool { return c.Kind == kind }); at >= 0 {
			return ways[at], nil
		}
	}
	return sim.Command{}, fmt.Errorf("a die that shows %d can't pay for this card. It costs %s", d.Shows, costWords(t.Card.Kind(f.Catalog)))
}
