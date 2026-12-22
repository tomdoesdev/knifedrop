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
	"maps"
	"slices"
	"strings"

	"knifedrop/sim"
)

// Line is one line of a file: a setup or run, a command, or a check on its own.
// Any of them can also carry an Expect, which is checked afterwards.
type Line struct {
	Note    string       `json:"note,omitempty"`
	Setup   *Setup       `json:"setup,omitempty"`  // one fight, set up exactly
	Run     *RunSetup    `json:"run,omitempty"`    // several fights in a row
	Load    *sim.Save    `json:"load,omitempty"`   // a run that was already going
	Reload  bool         `json:"reload,omitempty"` // save the run, stop, and carry on from the save
	Play    sim.CardID   `json:"play,omitempty"`
	At      *sim.Square  `json:"at,omitempty"` // can be left out if there's only one enemy
	Clear   sim.CardID   `json:"clear,omitempty"`
	Discard []sim.CardID `json:"discard,omitempty"` // the cards given up to clear one
	End     bool         `json:"end,omitempty"`
	Take    sim.CardID   `json:"take,omitempty"` // from the satchel, or the idol between fights
	Belt    sim.CardID   `json:"belt,omitempty"`
	Drop    sim.CardID   `json:"drop,omitempty"`
	Rummage bool         `json:"rummage,omitempty"`
	Ability bool         `json:"ability,omitempty"`
	Eat     string       `json:"eat,omitempty"`   // a ration, to "heal" or for "fatigue"
	Next    bool         `json:"next,omitempty"`  // go to the next fight
	On      sim.Slot     `json:"on,omitempty"`    // the gear to apply an item to, if there's a choice
	Fails   string       `json:"fails,omitempty"` // the command must be refused, for this reason
	Expect  *Expect      `json:"expect,omitempty"`
}

// Setup describes the fight. Anything left out uses the normal starting value.
type Setup struct {
	Seed       uint64           `json:"seed"`
	Adventurer sim.AdventurerID `json:"adventurer,omitempty"`
	Health     int              `json:"health,omitempty"`
	MaxHealth  int              `json:"max_health,omitempty"`
	Deck       []sim.CardID     `json:"deck,omitempty"` // shuffled using the seed
	Enemies    []EnemySetup     `json:"enemies"`

	Exertion     int                `json:"exertion,omitempty"` // starts at the blocked pips if left out
	Overexertion int                `json:"overexertion,omitempty"`
	Auras        map[sim.AuraID]int `json:"auras,omitempty"` // yours, with their stacks

	Satchel   []sim.CardID `json:"satchel,omitempty"` // every combat item in your pack
	Belt      []sim.CardID `json:"belt,omitempty"`
	Baggage   []sim.CardID `json:"baggage,omitempty"` // rations and treasure
	Attention int          `json:"attention,omitempty"`

	// Set a hand to choose exactly what you hold and draw, instead of a deck.
	// The satchel then keeps the order it's listed in, too.
	Hand []sim.CardID `json:"hand,omitempty"`
	Draw []sim.CardID `json:"draw,omitempty"` // the first one listed is drawn first
}

// RunSetup describes a whole run.
type RunSetup struct {
	Seed       uint64           `json:"seed"`
	Adventurer sim.AdventurerID `json:"adventurer,omitempty"`
	Gear       []GearSetup      `json:"gear,omitempty"`
	Deck       []sim.CardID     `json:"deck,omitempty"` // cards that aren't on any gear
	Satchel    []sim.CardID     `json:"satchel,omitempty"`
	Belt       []sim.CardID     `json:"belt,omitempty"`
	Baggage    []sim.CardID     `json:"baggage,omitempty"`
	Fights     [][]EnemySetup   `json:"fights"`
	IdolAfter  int              `json:"idol_after,omitempty"` // which fight you find the idol after

	Health    int `json:"health,omitempty"`
	Fatigue   int `json:"fatigue,omitempty"`
	Attention int `json:"attention,omitempty"`

	Content string `json:"content,omitempty"` // the sim.ContentVersion it was recorded with
}

// GearSetup is something you're wearing.
type GearSetup struct {
	ID    string       `json:"id"`
	Cards []sim.CardID `json:"cards,omitempty"` // its usual ones, if left out
}

type EnemySetup struct {
	ID     sim.EnemyID        `json:"id"`
	At     sim.Square         `json:"at"`
	Health int                `json:"health,omitempty"`
	Step   int                `json:"step,omitempty"`  // which step of its plan is next, from 1
	Auras  map[sim.AuraID]int `json:"auras,omitempty"` // with their stacks
}

// Expect lists what should be true. Anything left out isn't checked.
// The order of cards in a pile doesn't matter.
type Expect struct {
	Outcome      sim.Outcome        `json:"outcome,omitempty"`
	Round        *int               `json:"round,omitempty"`
	Health       *int               `json:"health,omitempty"`
	Block        *int               `json:"block,omitempty"`
	Exertion     *int               `json:"exertion,omitempty"`
	Overexertion *int               `json:"overexertion,omitempty"`
	Winded       *bool              `json:"winded,omitempty"`
	Auras        map[sim.AuraID]int `json:"auras,omitempty"`   // all of yours, with their stacks
	Blocked      *int               `json:"blocked,omitempty"` // pips
	Attention    *int               `json:"attention,omitempty"`
	Quick        *bool              `json:"quick,omitempty"`   // whether you still have your quick action
	Satchel      []sim.CardID       `json:"satchel,omitempty"` // the items on show
	Belt         []sim.CardID       `json:"belt,omitempty"`
	Baggage      []sim.CardID       `json:"baggage,omitempty"`
	Dropped      []sim.CardID       `json:"dropped,omitempty"`
	Hand         []sim.CardID       `json:"hand,omitempty"`
	Draw         []sim.CardID       `json:"draw,omitempty"`
	Discard      []sim.CardID       `json:"discard,omitempty"`
	Graveyard    []sim.CardID       `json:"graveyard,omitempty"`
	Enemies      []ExpectEnemy      `json:"enemies,omitempty"` // every living enemy
	Run          *ExpectRun         `json:"run,omitempty"`
}

// ExpectRun checks what carries over from one fight to the next.
type ExpectRun struct {
	Outcome   sim.Outcome  `json:"outcome,omitempty"`
	Fight     *int         `json:"fight,omitempty"`
	Between   *bool        `json:"between,omitempty"` // whether you're between fights
	Health    *int         `json:"health,omitempty"`
	MaxHealth *int         `json:"max_health,omitempty"`
	Fatigue   *int         `json:"fatigue,omitempty"`
	Attention *int         `json:"attention,omitempty"`
	Ambush    *int         `json:"ambush,omitempty"` // extra enemies in the next fight
	Idol      *bool        `json:"idol,omitempty"`   // whether you can take it now
	Satchel   []sim.CardID `json:"satchel,omitempty"`
	Belt      []sim.CardID `json:"belt,omitempty"`
	Baggage   []sim.CardID `json:"baggage,omitempty"`

	Auras map[sim.AuraID]int `json:"auras,omitempty"` // all of yours, in a fight or not
}

type ExpectEnemy struct {
	At     sim.Square         `json:"at"`
	ID     sim.EnemyID        `json:"id,omitempty"`
	Health *int               `json:"health,omitempty"`
	Damage *int               `json:"damage,omitempty"` // what it plans to do next
	Plan   string             `json:"plan,omitempty"`   // part of how its plan is described
	Auras  map[sim.AuraID]int `json:"auras,omitempty"`  // all of them, with their stacks
}

// Run plays a file from start to finish, stopping at the first line that goes
// wrong. The run is returned as it stood, if it got as far as starting.
func Run(name string, file io.Reader) (*sim.Run, error) {
	var r *sim.Run
	content := "" // what it was recorded with
	input := bufio.NewScanner(file)
	input.Buffer(nil, 1<<20) // a save is all on one line
	for n := 1; input.Scan(); n++ {
		if len(bytes.TrimSpace(input.Bytes())) == 0 {
			continue
		}
		line, err := parse(input.Bytes())
		if err == nil {
			if line.Run != nil {
				content = line.Run.Content
			} else if line.Load != nil {
				content = line.Load.Content
			}
			r, err = step(r, line)
		}
		if err != nil && content != "" && content != sim.ContentVersion {
			err = fmt.Errorf("%w\n(the cards or enemies have changed since this was recorded, which could be why)", err)
		}
		if err != nil {
			return r, fmt.Errorf("%s:%d: %w", name, n, err)
		}
	}
	if err := input.Err(); err != nil {
		return r, fmt.Errorf("%s: %w", name, err)
	}
	if r == nil {
		return nil, fmt.Errorf("%s: there's no setup", name)
	}
	return r, nil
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
	if l.starts()+l.commands() > 1 {
		return l, errors.New("a line can only have one setup or command")
	}
	if l.Eat != "" && l.Eat != "heal" && l.Eat != "fatigue" {
		return l, fmt.Errorf(`you can eat to "heal" or for "fatigue", not %q`, l.Eat)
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

func (l Line) starts() int { return count(l.Setup != nil, l.Run != nil, l.Load != nil) }

func (l Line) isCommand() bool { return l.commands() > 0 }

func (l Line) commands() int {
	return count(l.Play != "", l.Clear != "", l.Take != "", l.Belt != "", l.Drop != "",
		l.Rummage, l.Ability, l.End, l.Eat != "", l.Next, l.Reload)
}

func count(set ...bool) int {
	n := 0
	for _, s := range set {
		if s {
			n++
		}
	}
	return n
}

func step(r *sim.Run, l Line) (*sim.Run, error) {
	switch {
	case l.starts() > 0 && r != nil:
		return r, errors.New("there's already a setup")
	case l.Setup != nil:
		f, err := StartFight(*l.Setup)
		if err != nil {
			return nil, err
		}
		r = sim.SingleFight(f)
	case l.Run != nil:
		var err error
		if r, _, err = StartRun(*l.Run); err != nil {
			return nil, err
		}
	case l.Load != nil:
		var err error
		if r, _, err = l.Load.Continue(); err != nil {
			return nil, err
		}
	case r == nil && !l.isCommand() && l.Expect == nil:
		return nil, nil // a note before the setup
	case r == nil:
		return nil, errors.New("the setup has to come first")
	case l.Reload:
		again, err := reload(r)
		if err := l.refused(err); err != nil {
			return r, err
		}
		if again != nil {
			r = again
		}
	case l.isCommand():
		if err := command(r, l); err != nil {
			return r, err
		}
	}
	if l.Expect != nil {
		return r, l.Expect.check(r)
	}
	return r, nil
}

// reload does what quitting and coming back would.
func reload(r *sim.Run) (*sim.Run, error) {
	s, err := r.Save()
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var again sim.Save
	if err := json.Unmarshal(b, &again); err != nil {
		return nil, err
	}
	r, _, err = again.Continue()
	return r, err
}

func command(r *sim.Run, l Line) error {
	c, err := l.Command(r)
	if err == nil {
		_, err = r.Apply(c)
	}
	return l.refused(err)
}

// refused checks that what went wrong is what was supposed to.
func (l Line) refused(err error) error {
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

// Command finds what a line means right now. It doesn't check if it's allowed.
func (l Line) Command(r *sim.Run) (sim.Command, error) {
	f := r.Fight
	switch {
	case l.Next:
		return sim.Command{Kind: sim.NextFight}, nil
	case l.Eat == "heal":
		return sim.Command{Kind: sim.EatToHeal}, nil
	case l.Eat == "fatigue":
		return sim.Command{Kind: sim.EatForFatigue}, nil
	case l.Take == sim.Idol:
		return sim.Command{Kind: sim.TakeIdol}, nil
	case l.Ability:
		return sim.Command{Kind: sim.UseAbility}, nil
	}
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
	if slots := f.ApplyTo(pile[c.Index]); c.On == "" && len(slots) == 1 {
		c.On = slots[0]
	}
	switch {
	case l.At != nil:
		c.Target = *l.At
	case id.Kind().Targeted && len(f.Enemies) > 1:
		return c, fmt.Errorf(`%s needs a target, such as "at":"a1"`, id)
	case len(f.Enemies) == 1:
		c.Target = f.Enemies[0].At
	}
	return c, nil
}

// find says where each card is in a pile, using a different copy each time.
func find(where string, pile []sim.Card, cards []sim.CardID) ([]int, error) {
	var found []int
	for _, id := range cards {
		if !id.Known() {
			return nil, fmt.Errorf("there's no card called %q", id)
		}
		at := -1
		for i, held := range pile {
			if held.ID == id && !slices.Contains(found, i) {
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
	case sim.NextFight:
		return Line{Next: true}
	case sim.EatToHeal:
		return Line{Eat: "heal"}
	case sim.EatForFatigue:
		return Line{Eat: "fatigue"}
	case sim.TakeIdol:
		return Line{Take: sim.Idol}
	case sim.UseAbility:
		return Line{Ability: true}
	case sim.EndTurn:
		return Line{End: true}
	case sim.ClearCard:
		l := Line{Clear: f.Hand[c.Index].ID}
		for _, i := range c.Discard {
			l.Discard = append(l.Discard, f.Hand[i].ID)
		}
		return l
	case sim.TakeItem:
		return Line{Take: f.Satchel[c.Index].ID}
	case sim.Rummage:
		return Line{Rummage: true}
	case sim.DropItem:
		return Line{Drop: c.Item}
	}
	l, id := Line{On: c.On}, sim.CardID("")
	if c.Kind == sim.UseBelt {
		id = f.Belt[c.Index].ID
		l.Belt = id
	} else {
		id = f.Hand[c.Index].ID
		l.Play = id
	}
	if id.Kind().Targeted {
		l.At = &c.Target
	}
	return l
}

// StartFight sets up a fight.
func StartFight(s Setup) (*sim.Fight, error) {
	if s.Hand == nil && s.Draw != nil {
		return nil, errors.New(`"draw" only works with "hand"; use "deck" for a shuffled deck`)
	}
	if s.Hand != nil && s.Deck != nil {
		return nil, errors.New(`use either "deck" or "hand", not both`)
	}
	if err := known(s.Adventurer, s.Deck, s.Hand, s.Draw, s.Satchel, s.Belt, s.Baggage); err != nil {
		return nil, err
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

	enemies, err := place(s.Enemies)
	if err != nil {
		return nil, err
	}
	f, _ := sim.NewFight(s.Seed, sim.Setup{
		Adventurer: s.Adventurer,
		Health:     s.Health, MaxHealth: s.MaxHealth, Attention: s.Attention, Deck: s.Deck,
		Satchel: s.Satchel, Belt: s.Belt, Baggage: s.Baggage, Enemies: enemies,
	})
	if s.Exertion != 0 {
		if s.Exertion < f.Blocked || s.Exertion >= sim.BarSize {
			return nil, fmt.Errorf("exertion has to be from %d to %d, not %d", f.Blocked, sim.BarSize-1, s.Exertion)
		}
		f.Exertion = s.Exertion
	}
	f.SetAura(sim.You, sim.Overexertion, s.Overexertion)
	if err := give(f, sim.You, s.Auras); err != nil {
		return nil, err
	}
	for i, e := range s.Enemies {
		if err := give(f, f.Enemies[i].Subject(), e.Auras); err != nil {
			return nil, err
		}
	}
	if s.Hand != nil {
		deck, items := slices.Concat(f.Hand, f.Draw), slices.Concat(f.Satchel, f.Bag)
		shown := len(f.Satchel)
		f.Hand, f.Draw = pick(&deck, s.Hand), pick(&deck, s.Draw)
		slices.Reverse(f.Draw) // the simulation draws from the end
		f.Satchel, f.Bag = pick(&items, s.Satchel[:shown]), pick(&items, s.Satchel[shown:])
	}
	f.Rethink() // because so much has changed since they chose
	return f, nil
}

// pick takes cards out of a pile, in the order they're named.
func pick(pile *[]sim.Card, ids []sim.CardID) []sim.Card {
	var picked []sim.Card
	for _, id := range ids {
		i := slices.IndexFunc(*pile, func(c sim.Card) bool { return c.ID == id })
		picked = append(picked, (*pile)[i])
		*pile = slices.Delete(*pile, i, i+1)
	}
	return picked
}

func give(f *sim.Fight, who sim.Subject, auras map[sim.AuraID]int) error {
	for _, id := range slices.Sorted(maps.Keys(auras)) {
		if !id.Known() {
			return fmt.Errorf("there's no aura called %q", id)
		}
		f.SetAura(who, id, auras[id])
	}
	return nil
}

// StartRun starts a run, and says what happened as the first fight began.
func StartRun(s RunSetup) (*sim.Run, []sim.Event, error) {
	if len(s.Fights) == 0 {
		return nil, nil, errors.New("the run needs at least one fight")
	}
	if err := known(s.Adventurer, s.Deck, s.Satchel, s.Belt, s.Baggage); err != nil {
		return nil, nil, err
	}
	setup := sim.RunSetup{
		Adventurer: s.Adventurer, Deck: s.Deck, Satchel: s.Satchel, Belt: s.Belt, Baggage: s.Baggage,
		IdolAfter: s.IdolAfter, Health: s.Health, Fatigue: s.Fatigue, Attention: s.Attention,
	}
	for _, g := range s.Gear {
		kind, ok := sim.FindGear(g.ID)
		if !ok {
			return nil, nil, fmt.Errorf("there's no gear called %q", g.ID)
		}
		if g.Cards != nil {
			if err := known("", g.Cards); err != nil {
				return nil, nil, err
			}
			kind.Cards = g.Cards
		}
		setup.Gear = append(setup.Gear, kind)
	}
	if setup.Gear == nil && setup.Deck == nil {
		setup.Deck = sim.StartingDeck
	}
	if s.Fatigue < 0 || s.Fatigue > 9 {
		return nil, nil, fmt.Errorf("fatigue has to be from 0 to 9, not %d", s.Fatigue)
	}
	most := (&sim.Person{Toughness: sim.StartingHealth, Fatigue: s.Fatigue}).MaxHealth()
	if setup.Health == 0 {
		setup.Health = most
	}
	if setup.Health < 0 || setup.Health > most {
		return nil, nil, fmt.Errorf("health has to be from 1 to %d, not %d", most, s.Health)
	}
	if s.Attention < 0 || s.Attention >= sim.HuntAt {
		return nil, nil, fmt.Errorf("attention has to be from 0 to %d, not %d", sim.HuntAt-1, s.Attention)
	}
	for n, fight := range s.Fights {
		if slices.ContainsFunc(fight, func(e EnemySetup) bool { return e.Auras != nil }) {
			return nil, nil, errors.New("auras only work in a setup, not a run")
		}
		enemies, err := place(fight)
		if err != nil {
			return nil, nil, fmt.Errorf("fight %d: %w", n+1, err)
		}
		setup.Fights = append(setup.Fights, enemies)
	}
	r, events := sim.NewRun(s.Seed, setup)
	return r, events, nil
}

func known(who sim.AdventurerID, piles ...[]sim.CardID) error {
	if who != "" && !who.Known() {
		return fmt.Errorf("there's no adventurer called %q", who)
	}
	for _, id := range slices.Concat(piles...) {
		if !id.Known() {
			return fmt.Errorf("there's no card called %q", id)
		}
	}
	return nil
}

func place(setup []EnemySetup) ([]sim.Enemy, error) {
	if len(setup) == 0 {
		return nil, errors.New("the setup needs at least one enemy")
	}
	var enemies []sim.Enemy
	for _, e := range setup {
		if !e.ID.Known() {
			return nil, fmt.Errorf("there's no enemy called %q", e.ID)
		}
		if slices.ContainsFunc(enemies, func(o sim.Enemy) bool { return o.At == e.At }) {
			return nil, fmt.Errorf("there are two enemies at %s", e.At)
		}
		enemy := sim.NewEnemy(e.ID, e.At)
		if e.Health < 0 {
			return nil, fmt.Errorf("the enemy at %s needs 1 health or more, not %d", e.At, e.Health)
		}
		if e.Health != 0 {
			enemy.Health = e.Health // which can be more than usual
		}
		if e.Step != 0 {
			if err := enemy.SetStep(e.Step); err != nil {
				return nil, err
			}
		}
		enemies = append(enemies, enemy)
	}
	return enemies, nil
}

// check reports everything that's wrong at once, not just the first thing.
func (want Expect) check(r *sim.Run) error {
	f := r.Fight
	var errs []error
	wrong := func(what string, got, want any) {
		errs = append(errs, fmt.Errorf("%s: got %v, want %v", what, got, want))
	}
	number := func(what string, got int, want *int) {
		if want != nil && got != *want {
			wrong(what, got, *want)
		}
	}
	pile := func(what string, cards []sim.Card, want []sim.CardID) {
		if want == nil {
			return
		}
		var got []sim.CardID
		for _, c := range cards {
			got = append(got, c.ID)
		}
		slices.Sort(got)
		want = slices.Sorted(slices.Values(want))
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
	number("overexertion", f.Overexertion(), want.Overexertion)
	number("blocked", f.Blocked, want.Blocked)
	number("attention", f.Attention, want.Attention)
	if want.Winded != nil && f.Winded != *want.Winded {
		wrong("winded", f.Winded, *want.Winded)
	}
	if want.Quick != nil && f.QuickUsed == *want.Quick {
		wrong("quick action", !f.QuickUsed, *want.Quick)
	}
	auras := func(what string, on []sim.AuraOn, want map[sim.AuraID]int) {
		got := map[sim.AuraID]int{}
		for _, a := range on {
			got[a.ID] = a.Stacks
		}
		if want != nil && !maps.Equal(got, want) {
			wrong(what, got, want)
		}
	}
	auras("your auras", f.Auras(sim.You), want.Auras)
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
		auras(fmt.Sprintf("auras of the enemy at %s", w.At), f.Auras(e.Subject()), w.Auras)
		if !strings.Contains(f.Plan(e), w.Plan) {
			wrong(fmt.Sprintf("plan of the enemy at %s", w.At), f.Plan(e), w.Plan)
		}
	}
	if w := want.Run; w != nil {
		truth := func(what string, got bool, want *bool) {
			if want != nil && got != *want {
				wrong(what, got, *want)
			}
		}
		if w.Outcome != "" && r.Outcome != w.Outcome {
			wrong("run outcome", r.Outcome, w.Outcome)
		}
		number("fight", r.Number, w.Fight)
		truth("between fights", r.Between(), w.Between)
		number("run health", r.Health, w.Health)
		number("run maximum health", r.MaxHealth(), w.MaxHealth)
		number("fatigue", r.Fatigue, w.Fatigue)
		number("run attention", r.Attention, w.Attention)
		number("next ambush", r.NextAmbush(), w.Ambush)
		truth("idol to take", r.IdolHere, w.Idol)
		pile("packed satchel", r.Pack, w.Satchel)
		pile("packed belt", r.Belt, w.Belt)
		pile("packed baggage", r.Baggage, w.Baggage)
		auras("your auras in the run", r.Auras(), w.Auras)
	}
	return errors.Join(errs...)
}
