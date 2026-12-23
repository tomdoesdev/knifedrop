package headless

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"

	"knifedrop/sim"
)

// Setup describes one fight. Anything left out uses the normal starting value.
type Setup struct {
	Seed uint64 `json:"seed"`
	Bringing
	MaxHealth int          `json:"max_health,omitempty"`
	Enemies   []EnemySetup `json:"enemies"`

	Exertion int                `json:"exertion,omitempty"` // starts at the blocked pips if left out
	Auras    map[sim.AuraID]int `json:"auras,omitempty"`    // yours, with their stacks

	// Set a hand to choose exactly what you hold and draw, instead of a deck.
	// Your pack then keeps the order it's listed in, too, until you rummage in it.
	Hand []sim.CardID `json:"hand,omitempty"`
	Draw []sim.CardID `json:"draw,omitempty"` // the first one listed is drawn first
}

// RunSetup describes a whole run.
type RunSetup struct {
	Seed uint64 `json:"seed"`
	Bringing
	Added     []sim.CardID       `json:"added,omitempty"` // cards that are still in your deck from before, such as Strain
	Auras     map[sim.AuraID]int `json:"auras,omitempty"` // ones that outlast a fight, with their stacks
	Gear      []GearSetup        `json:"gear,omitempty"`
	Fights    [][]EnemySetup     `json:"fights,omitempty"`
	IdolAfter int                `json:"idol_after,omitempty"` // which fight you find the idol after
	Dungeon   *DungeonSetup      `json:"dungeon,omitempty"`    // instead of fights
	Delve     *DelveSetup        `json:"delve,omitempty"`      // or a dungeon made of cards

	Content string `json:"content,omitempty"` // the sim.ContentVersion it was recorded with
}

// Bringing is who you are, and what you bring to a fight or a run.
type Bringing struct {
	Adventurer sim.AdventurerID `json:"adventurer,omitempty"`
	Health     int              `json:"health,omitempty"`
	Attention  int              `json:"attention,omitempty"`
	Deck       []sim.CardID     `json:"deck,omitempty"` // cards that aren't on any gear, shuffled using the seed
	Pack       []sim.CardID     `json:"pack,omitempty"` // every combat item, apart from the belt
	Belt       []sim.CardID     `json:"belt,omitempty"`
	Baggage    []sim.CardID     `json:"baggage,omitempty"` // rations and treasure
}

// setup checks that everything exists, and passes it on to the rules.
func (b Bringing) setup() (sim.Setup, error) {
	if b.Adventurer != "" && !b.Adventurer.Known() {
		return sim.Setup{}, fmt.Errorf("there's no adventurer called %q", b.Adventurer)
	}
	return sim.Setup{
		Adventurer: b.Adventurer, Health: b.Health, Attention: b.Attention,
		Deck: b.Deck, Pack: b.Pack, Belt: b.Belt, Baggage: b.Baggage,
	}, known(b.Deck, b.Pack, b.Belt, b.Baggage)
}

// setHealth starts you at full health, unless you asked for less.
func setHealth(s *sim.Setup, most int) error {
	s.Health = cmp.Or(s.Health, most)
	if s.Health < 0 || s.Health > most {
		return fmt.Errorf("health has to be from 1 to %d, not %d", most, s.Health)
	}
	return nil
}

// GearSetup is something you're wearing.
type GearSetup struct {
	ID    string       `json:"id"`
	Cards []sim.CardID `json:"cards,omitempty"` // the usual ones for your class, if left out
}

// DungeonSetup is somewhere to explore, with each floor drawn as text.
type DungeonSetup struct {
	Floors []FloorSetup `json:"floors"`
}

type FloorSetup struct {
	Name   string                `json:"name,omitempty"`
	Map    []string              `json:"map"`
	Legend map[string]ThingSetup `json:"legend,omitempty"` // what each letter on the map stands for
}

// ThingSetup is either items or gear on one tile, or a pack with one letter for
// each enemy.
type ThingSetup struct {
	Items   []sim.CardID `json:"items,omitempty"`
	Gear    *GearSetup   `json:"gear,omitempty"`
	Enemies []EnemySetup `json:"enemies,omitempty"`
	Asleep  bool         `json:"asleep,omitempty"`
}

type EnemySetup struct {
	ID     sim.EnemyID        `json:"id"`
	At     sim.Square         `json:"at"`
	Health int                `json:"health,omitempty"`
	Step   int                `json:"step,omitempty"`  // which step of its plan is next, from 1
	Auras  map[sim.AuraID]int `json:"auras,omitempty"` // with their stacks
}

// StartFight sets up a fight.
func StartFight(s Setup) (*sim.Fight, error) {
	if s.Hand == nil && s.Draw != nil {
		return nil, errors.New(`"draw" only works with "hand"; use "deck" for a shuffled deck`)
	}
	if s.Hand != nil && s.Deck != nil {
		return nil, errors.New(`use either "deck" or "hand", not both`)
	}
	setup, err := s.setup()
	if err := cmp.Or(err, known(s.Hand, s.Draw)); err != nil {
		return nil, err
	}
	setup.MaxHealth = cmp.Or(s.MaxHealth, sim.StartingHealth)
	if err := setHealth(&setup, setup.MaxHealth); err != nil {
		return nil, err
	}
	if s.Hand != nil {
		setup.Deck = slices.Concat(s.Hand, s.Draw) // so everything in it gets weighed
	}
	if setup.Deck == nil {
		setup.Deck = sim.StartingDeck()
	}
	enemies, err := place(s.Enemies)
	if err != nil {
		return nil, err
	}
	f, _ := sim.NewFight(s.Seed, setup, enemies)
	if s.Exertion != 0 {
		if s.Exertion < f.Blocked || s.Exertion >= sim.BarSize {
			return nil, fmt.Errorf("exertion has to be from %d to %d, not %d", f.Blocked, sim.BarSize-1, s.Exertion)
		}
		f.Exertion = s.Exertion
	}
	if err := give(f, sim.You, s.Auras); err != nil {
		return nil, err
	}
	for i, e := range s.Enemies {
		if err := give(f, f.Enemies[i].Subject(), e.Auras); err != nil {
			return nil, err
		}
	}
	if s.Hand != nil {
		deck, items := slices.Concat(f.Hand, f.Draw), f.Bag
		f.Hand, f.Draw = pick(&deck, s.Hand), pick(&deck, s.Draw)
		slices.Reverse(f.Draw) // the simulation draws from the end
		f.Bag = pick(&items, s.Pack)
	}
	f.Rethink() // because so much has changed since they chose
	return f, nil
}

// StartRun starts a run, and says what happened as the first fight began.
func StartRun(s RunSetup) (*sim.Run, []sim.Event, error) {
	switch {
	case s.Delve != nil && (s.Dungeon != nil || s.Fights != nil || s.IdolAfter != 0):
		return nil, nil, errors.New("a delve has its own fights, so it can't have a dungeon, fights, or idol_after")
	case s.Dungeon != nil && (s.Fights != nil || s.IdolAfter != 0):
		return nil, nil, errors.New("a run in a dungeon can't have fights or idol_after, because they're on the map")
	case s.Dungeon == nil && s.Delve == nil && len(s.Fights) == 0:
		return nil, nil, errors.New("the run needs at least one fight, a dungeon, or a delve")
	}
	you, err := s.setup()
	if err != nil {
		return nil, nil, err
	}
	if you.Gear, err = wear(s.Gear, s.Adventurer.Kind().Class); err != nil {
		return nil, nil, err
	}
	if you.Gear == nil && you.Deck == nil {
		you.Deck = sim.StartingDeck()
	}
	for _, id := range s.Added {
		if !id.Known() || !id.Kind().Lasts {
			return nil, nil, fmt.Errorf("there's no card called %q that lasts from fight to fight", id)
		}
	}
	you.Added = s.Added
	for _, id := range slices.Sorted(maps.Keys(s.Auras)) {
		if !id.Known() || !id.Kind().Outlasts() {
			return nil, nil, fmt.Errorf("there's no aura called %q that outlasts a fight", id)
		}
		if most := id.Kind().MaxStacks; s.Auras[id] < 1 || s.Auras[id] > most {
			return nil, nil, fmt.Errorf("%s has to be from 1 to %d, not %d", id, most, s.Auras[id])
		}
		you.Lasting = append(you.Lasting, sim.Lasting{Aura: id, Stacks: s.Auras[id]})
	}
	you.MaxHealth = sim.StartingHealth
	if err := setHealth(&you, you.FullHealth()); err != nil {
		return nil, nil, err
	}
	if s.Attention < 0 || s.Attention >= sim.HuntAt {
		return nil, nil, fmt.Errorf("attention has to be from 0 to %d, not %d", sim.HuntAt-1, s.Attention)
	}
	setup := sim.RunSetup{Setup: you, IdolAfter: s.IdolAfter}
	for n, fight := range s.Fights {
		enemies, err := placeInRun(fight)
		if err != nil {
			return nil, nil, fmt.Errorf("fight %d: %w", n+1, err)
		}
		setup.Fights = append(setup.Fights, enemies)
	}
	if s.Dungeon != nil {
		if setup.Dungeon, err = s.Dungeon.build(s.Adventurer.Kind().Class); err != nil {
			return nil, nil, err
		}
	}
	if s.Delve != nil {
		if setup.Delve, err = s.Delve.build(); err != nil {
			return nil, nil, err
		}
	}
	r, events := sim.NewRun(s.Seed, setup)
	return r, events, nil
}

func known(piles ...[]sim.CardID) error {
	for _, id := range slices.Concat(piles...) {
		if !id.Known() {
			return fmt.Errorf("there's no card called %q", id)
		}
	}
	return nil
}

func wear(gear []GearSetup, class sim.ClassID) ([]sim.GearKind, error) {
	var worn []sim.GearKind
	for _, g := range gear {
		kind, ok := sim.FindGear(g.ID)
		if !ok {
			return nil, fmt.Errorf("there's no gear called %q", g.ID)
		}
		kind.Cards = kind.CardsFor(class)
		if g.Cards != nil {
			if err := known(g.Cards); err != nil {
				return nil, err
			}
			kind.Cards = g.Cards
		}
		worn = append(worn, kind)
	}
	return worn, nil
}

// build checks that a dungeon makes sense, and passes it on to the rules.
func (s DungeonSetup) build(class sim.ClassID) (*sim.DungeonKind, error) {
	k := &sim.DungeonKind{}
	for i, floor := range s.Floors {
		f := sim.FloorKind{Name: cmp.Or(floor.Name, "Cellar"), Map: floor.Map, Legend: map[string]sim.Thing{}}
		for letter, setup := range floor.Legend {
			thing, err := setup.build(class)
			if err != nil {
				return nil, fmt.Errorf("floor %d, %q: %w", i+1, letter, err)
			}
			f.Legend[letter] = thing
		}
		k.Floors = append(k.Floors, f)
	}
	return k, k.Check()
}

func (s ThingSetup) build(class sim.ClassID) (sim.Thing, error) {
	t := sim.Thing{Items: s.Items, Asleep: s.Asleep}
	if err := known(s.Items); err != nil {
		return t, err
	}
	for _, id := range s.Items {
		if !id.Kind().Item() {
			return t, fmt.Errorf("%q is a card, not an item", id)
		}
	}
	if s.Gear != nil {
		gear, err := wear([]GearSetup{*s.Gear}, class)
		if err != nil {
			return t, err
		}
		t.Gear = &gear[0]
	}
	if s.Enemies == nil {
		return t, nil
	}
	var err error
	t.Enemies, err = placeInRun(s.Enemies)
	return t, err
}

func placeInRun(setup []EnemySetup) ([]sim.Enemy, error) {
	if slices.ContainsFunc(setup, func(e EnemySetup) bool { return e.Auras != nil }) {
		return nil, errors.New("auras only work in a setup, not a run")
	}
	return place(setup)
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
