// Package headless runs fights from JSON Lines files, with no screen or typing.
// The format is described in docs/tech.md.
package headless

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"knifedrop/sim"
)

// Line is one line of a file: a setup, a command, or a check on its own.
// Any of them can also carry an Expect, which is checked afterwards.
type Line struct {
	Note    string       `json:"note,omitempty"`
	Setup   *Setup       `json:"setup,omitempty"`
	Play    sim.CardID   `json:"play,omitempty"`
	At      *sim.Square  `json:"at,omitempty"` // can be left out if there's only one enemy
	Clear   sim.CardID   `json:"clear,omitempty"`
	Discard []sim.CardID `json:"discard,omitempty"` // the cards given up to clear one
	End     bool         `json:"end,omitempty"`
	Take    sim.CardID   `json:"take,omitempty"` // from the satchel
	Belt    sim.CardID   `json:"belt,omitempty"`
	Drop    sim.CardID   `json:"drop,omitempty"`
	Rummage bool         `json:"rummage,omitempty"`
	On      sim.Slot     `json:"on,omitempty"`    // the gear to apply an item to, if there's a choice
	Fails   string       `json:"fails,omitempty"` // the command must be refused, for this reason
	Expect  *Expect      `json:"expect,omitempty"`
}

// Setup describes the fight. Anything left out uses the normal starting value.
type Setup struct {
	Seed      uint64       `json:"seed"`
	Health    int          `json:"health,omitempty"`
	MaxHealth int          `json:"max_health,omitempty"`
	Deck      []sim.CardID `json:"deck,omitempty"` // shuffled using the seed
	Enemies   []EnemySetup `json:"enemies"`

	Exertion     int `json:"exertion,omitempty"` // starts at the blocked pips if left out
	Overexertion int `json:"overexertion,omitempty"`

	Satchel   []sim.CardID `json:"satchel,omitempty"` // every combat item in your pack
	Belt      []sim.CardID `json:"belt,omitempty"`
	Baggage   []sim.CardID `json:"baggage,omitempty"` // rations and treasure
	Attention int          `json:"attention,omitempty"`

	// Set a hand to choose exactly what you hold and draw, instead of a deck.
	// The satchel then keeps the order it's listed in, too.
	Hand []sim.CardID `json:"hand,omitempty"`
	Draw []sim.CardID `json:"draw,omitempty"` // the first one listed is drawn first
}

type EnemySetup struct {
	ID     sim.EnemyID `json:"id"`
	At     sim.Square  `json:"at"`
	Health int         `json:"health,omitempty"`
	Step   int         `json:"step,omitempty"` // which step of its plan is next, from 1
}

// Expect lists what should be true. Anything left out isn't checked.
// The order of cards in a pile doesn't matter.
type Expect struct {
	Outcome      sim.Outcome   `json:"outcome,omitempty"`
	Round        *int          `json:"round,omitempty"`
	Health       *int          `json:"health,omitempty"`
	Block        *int          `json:"block,omitempty"`
	Exertion     *int          `json:"exertion,omitempty"`
	Overexertion *int          `json:"overexertion,omitempty"`
	Winded       *bool         `json:"winded,omitempty"`
	Blocked      *int          `json:"blocked,omitempty"` // pips
	Attention    *int          `json:"attention,omitempty"`
	Quick        *bool         `json:"quick,omitempty"`   // whether you still have your quick action
	Satchel      []sim.CardID  `json:"satchel,omitempty"` // the items on show
	Belt         []sim.CardID  `json:"belt,omitempty"`
	Baggage      []sim.CardID  `json:"baggage,omitempty"`
	Dropped      []sim.CardID  `json:"dropped,omitempty"`
	Hand         []sim.CardID  `json:"hand,omitempty"`
	Draw         []sim.CardID  `json:"draw,omitempty"`
	Discard      []sim.CardID  `json:"discard,omitempty"`
	Graveyard    []sim.CardID  `json:"graveyard,omitempty"`
	Enemies      []ExpectEnemy `json:"enemies,omitempty"` // every living enemy
}

type ExpectEnemy struct {
	At     sim.Square  `json:"at"`
	ID     sim.EnemyID `json:"id,omitempty"`
	Health *int        `json:"health,omitempty"`
	Damage *int        `json:"damage,omitempty"` // what it plans to do next
	Plan   string      `json:"plan,omitempty"`   // part of how its plan is described
}

// Run plays a file from start to finish, stopping at the first line that goes
// wrong. The fight is returned as it stood, if it got as far as starting.
func Run(name string, r io.Reader) (*sim.Fight, error) {
	var f *sim.Fight
	input := bufio.NewScanner(r)
	for n := 1; input.Scan(); n++ {
		if len(bytes.TrimSpace(input.Bytes())) == 0 {
			continue
		}
		line, err := parse(input.Bytes())
		if err == nil {
			f, err = step(f, line)
		}
		if err != nil {
			return f, fmt.Errorf("%s:%d: %w", name, n, err)
		}
	}
	if err := input.Err(); err != nil {
		return f, fmt.Errorf("%s: %w", name, err)
	}
	if f == nil {
		return nil, fmt.Errorf("%s: there's no setup", name)
	}
	return f, nil
}

func parse(b []byte) (Line, error) {
	var l Line
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields() // so a misspelled check can't pass quietly
	if err := d.Decode(&l); err != nil {
		return l, err
	}
	if _, err := d.Token(); err != io.EOF {
		return l, errors.New("there should be one JSON object on each line")
	}
	kinds := 0
	for _, set := range []bool{l.Setup != nil, l.Play != "", l.Clear != "", l.Take != "", l.Belt != "", l.Drop != "", l.Rummage, l.End} {
		if set {
			kinds++
		}
	}
	if kinds > 1 {
		return l, errors.New("a line can only have one setup or command")
	}
	if (l.At != nil || l.On != "") && l.Play == "" && l.Belt == "" {
		return l, errors.New(`"at" and "on" only go with "play" and "belt"`)
	}
	if l.Discard != nil && l.Clear == "" {
		return l, errors.New(`"discard" only goes with "clear"`)
	}
	if l.Fails != "" && !l.isCommand() {
		return l, errors.New(`"fails" only goes with a command`)
	}
	return l, nil
}

func (l Line) isCommand() bool {
	return l.Play != "" || l.Clear != "" || l.Take != "" || l.Belt != "" || l.Drop != "" || l.Rummage || l.End
}

func step(f *sim.Fight, l Line) (*sim.Fight, error) {
	switch {
	case l.Setup != nil && f != nil:
		return f, errors.New("there's already a setup")
	case l.Setup != nil:
		var err error
		if f, err = Start(*l.Setup); err != nil {
			return nil, err
		}
	case f == nil && !l.isCommand() && l.Expect == nil:
		return nil, nil // a note before the setup
	case f == nil:
		return nil, errors.New("the setup has to come first")
	case l.isCommand():
		if err := command(f, l); err != nil {
			return f, err
		}
	}
	if l.Expect != nil {
		return f, l.Expect.check(f)
	}
	return f, nil
}

func command(f *sim.Fight, l Line) error {
	c, err := l.Command(f)
	if err == nil {
		_, err = f.Apply(c)
	}
	switch {
	case l.Fails == "":
		return err
	case err == nil:
		return fmt.Errorf("this should have been refused (%q), but it worked", l.Fails)
	case !strings.Contains(err.Error(), l.Fails):
		return fmt.Errorf("this was refused because %q, not %q", err, l.Fails)
	}
	return nil
}

// Command finds what a line means in this fight. It doesn't check if it's allowed.
func (l Line) Command(f *sim.Fight) (sim.Command, error) {
	if l.End {
		return sim.Command{Kind: sim.EndTurn}, nil
	}
	if l.Clear != "" {
		found, err := find("hand", f.Hand, append([]sim.CardID{l.Clear}, l.Discard...))
		if err != nil {
			return sim.Command{}, err
		}
		return sim.Command{Kind: sim.ClearCard, Index: found[0], Discard: found[1:]}, nil
	}
	if l.Rummage {
		return sim.Command{Kind: sim.Rummage}, nil
	}
	if l.Drop != "" {
		if !l.Drop.Known() {
			return sim.Command{}, fmt.Errorf("there's nothing called %q", l.Drop)
		}
		return sim.Command{Kind: sim.DropItem, Item: l.Drop}, nil
	}
	if l.Take != "" {
		found, err := find("satchel", f.Satchel, []sim.CardID{l.Take})
		if err != nil {
			return sim.Command{}, err
		}
		return sim.Command{Kind: sim.TakeItem, Index: found[0]}, nil
	}

	id, c := l.Play, sim.Command{Kind: sim.PlayCard, On: l.On}
	where, pile := "hand", f.Hand
	if l.Belt != "" {
		id, c.Kind = l.Belt, sim.UseBelt
		where, pile = "belt", f.Belt
	}
	found, err := find(where, pile, []sim.CardID{id})
	if err != nil {
		return sim.Command{}, err
	}
	c.Index = found[0]
	if slots := f.ApplyTo(id); c.On == "" && len(slots) == 1 {
		c.On = slots[0]
	}
	switch {
	case l.At != nil:
		c.Target = *l.At
	case id.Card().Targeted && len(f.Enemies) > 1:
		return c, fmt.Errorf(`%s needs a target, such as "at":"a1"`, id)
	case len(f.Enemies) == 1:
		c.Target = f.Enemies[0].At
	}
	return c, nil
}

// find says where each card is in a pile, using a different copy each time.
func find(where string, pile, cards []sim.CardID) ([]int, error) {
	var found []int
	for _, id := range cards {
		if !id.Known() {
			return nil, fmt.Errorf("there's no card called %q", id)
		}
		at := -1
		for i, held := range pile {
			if held == id && !slices.Contains(found, i) {
				at = i
				break
			}
		}
		if at < 0 {
			return nil, fmt.Errorf("%s isn't in your %s: %v", id, where, pile)
		}
		found = append(found, at)
	}
	return found, nil
}

// Record turns a command into a line. Call it before applying the command,
// while the card is still in your hand.
func Record(f *sim.Fight, c sim.Command) Line {
	switch c.Kind {
	case sim.EndTurn:
		return Line{End: true}
	case sim.ClearCard:
		l := Line{Clear: f.Hand[c.Index]}
		for _, i := range c.Discard {
			l.Discard = append(l.Discard, f.Hand[i])
		}
		return l
	case sim.TakeItem:
		return Line{Take: f.Satchel[c.Index]}
	case sim.Rummage:
		return Line{Rummage: true}
	case sim.DropItem:
		return Line{Drop: c.Item}
	}
	l, id := Line{On: c.On}, sim.CardID("")
	if c.Kind == sim.UseBelt {
		id = f.Belt[c.Index]
		l.Belt = id
	} else {
		id = f.Hand[c.Index]
		l.Play = id
	}
	if id.Card().Targeted {
		l.At = &c.Target
	}
	return l
}

// Start sets up a fight.
func Start(s Setup) (*sim.Fight, error) {
	if len(s.Enemies) == 0 {
		return nil, errors.New("the setup needs at least one enemy")
	}
	if s.Hand == nil && s.Draw != nil {
		return nil, errors.New(`"draw" only works with "hand"; use "deck" for a shuffled deck`)
	}
	if s.Hand != nil && s.Deck != nil {
		return nil, errors.New(`use either "deck" or "hand", not both`)
	}
	for _, id := range slices.Concat(s.Deck, s.Hand, s.Draw, s.Satchel, s.Belt, s.Baggage) {
		if !id.Known() {
			return nil, fmt.Errorf("there's no card called %q", id)
		}
	}
	if s.MaxHealth == 0 {
		s.MaxHealth = sim.StartingHealth
	}
	if s.Health == 0 {
		s.Health = s.MaxHealth
	}
	if s.Health < 0 || s.Health > s.MaxHealth {
		return nil, fmt.Errorf("health has to be from 1 to %d, not %d", s.MaxHealth, s.Health)
	}
	if s.Hand != nil {
		s.Deck = slices.Concat(s.Hand, s.Draw) // so everything in it gets weighed
	}
	if s.Deck == nil {
		s.Deck = sim.StartingDeck
	}

	var enemies []sim.Enemy
	for _, e := range s.Enemies {
		if !e.ID.Known() {
			return nil, fmt.Errorf("there's no enemy called %q", e.ID)
		}
		if slices.ContainsFunc(enemies, func(o sim.Enemy) bool { return o.At == e.At }) {
			return nil, fmt.Errorf("there are two enemies at %s", e.At)
		}
		enemy := sim.NewEnemy(e.ID, e.At)
		if e.Health != 0 {
			enemy.Health = e.Health
		}
		enemies = append(enemies, enemy)
	}

	f, _ := sim.NewFight(s.Seed, sim.Setup{
		Health: s.Health, MaxHealth: s.MaxHealth, Attention: s.Attention, Deck: s.Deck,
		Satchel: s.Satchel, Belt: s.Belt, Baggage: s.Baggage, Enemies: enemies,
	})
	if s.Exertion != 0 {
		if s.Exertion < f.Blocked || s.Exertion >= sim.BarSize {
			return nil, fmt.Errorf("exertion has to be from %d to %d, not %d", f.Blocked, sim.BarSize-1, s.Exertion)
		}
		f.Exertion = s.Exertion
	}
	f.Overexertion += s.Overexertion
	for i, e := range s.Enemies {
		if e.Step != 0 {
			if err := f.Enemies[i].SetStep(e.Step); err != nil {
				return nil, err
			}
		}
	}
	if s.Hand != nil {
		f.Hand, f.Draw = slices.Clone(s.Hand), slices.Clone(s.Draw)
		slices.Reverse(f.Draw) // the simulation draws from the end
		shown := len(f.Satchel)
		f.Satchel, f.Bag = slices.Clone(s.Satchel[:shown]), slices.Clone(s.Satchel[shown:])
	}
	return f, nil
}

// check reports everything that's wrong at once, not just the first thing.
func (want Expect) check(f *sim.Fight) error {
	var errs []error
	wrong := func(what string, got, want any) {
		errs = append(errs, fmt.Errorf("%s: got %v, want %v", what, got, want))
	}
	number := func(what string, got int, want *int) {
		if want != nil && got != *want {
			wrong(what, got, *want)
		}
	}
	pile := func(what string, got, want []sim.CardID) {
		if want == nil {
			return
		}
		got, want = slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))
		if !slices.Equal(got, want) {
			wrong(what, got, want)
		}
	}
	if want.Outcome != "" && f.Outcome != want.Outcome {
		wrong("outcome", f.Outcome, want.Outcome)
	}
	number("round", f.Round, want.Round)
	number("health", f.Health, want.Health)
	number("block", f.Block, want.Block)
	number("exertion", f.Exertion, want.Exertion)
	number("overexertion", f.Overexertion, want.Overexertion)
	number("blocked", f.Blocked, want.Blocked)
	number("attention", f.Attention, want.Attention)
	if want.Winded != nil && f.Winded != *want.Winded {
		wrong("winded", f.Winded, *want.Winded)
	}
	if want.Quick != nil && f.QuickUsed == *want.Quick {
		wrong("quick action", !f.QuickUsed, *want.Quick)
	}
	pile("satchel", f.Satchel, want.Satchel)
	pile("belt", f.Belt, want.Belt)
	pile("baggage", f.Baggage, want.Baggage)
	pile("dropped", f.Dropped, want.Dropped)
	pile("hand", f.Hand, want.Hand)
	pile("draw", f.Draw, want.Draw)
	pile("discard", f.Discard, want.Discard)
	pile("graveyard", f.Graveyard, want.Graveyard)

	if want.Enemies != nil && len(f.Enemies) != len(want.Enemies) {
		wrong("living enemies", len(f.Enemies), len(want.Enemies))
	}
	for _, w := range want.Enemies {
		i := slices.IndexFunc(f.Enemies, func(e sim.Enemy) bool { return e.At == w.At })
		if i < 0 {
			errs = append(errs, fmt.Errorf("there's no enemy at %s", w.At))
			continue
		}
		e := f.Enemies[i]
		if w.ID != "" && e.ID != w.ID {
			wrong(fmt.Sprintf("enemy at %s", w.At), e.ID, w.ID)
		}
		number(fmt.Sprintf("health of the enemy at %s", w.At), e.Health, w.Health)
		number(fmt.Sprintf("planned damage of the enemy at %s", w.At), f.PlannedDamage(e), w.Damage)
		if !strings.Contains(f.Plan(e), w.Plan) {
			wrong(fmt.Sprintf("plan of the enemy at %s", w.At), f.Plan(e), w.Plan)
		}
	}
	return errors.Join(errs...)
}
