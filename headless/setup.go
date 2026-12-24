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

	Belt     []sim.CardID       `json:"belt,omitempty"` // items. On a run, the belt is with the board
	Exertion int                `json:"exertion,omitempty"`
	Locked   int                `json:"locked,omitempty"` // pips you can't use, from overexerting
	Auras    map[sim.AuraID]int `json:"auras,omitempty"`  // yours, with their stacks

	// Set a hand to choose exactly what you hold and draw, instead of a deck.
	Hand []sim.CardID `json:"hand,omitempty"`
	Draw []sim.CardID `json:"draw,omitempty"` // the first one listed is drawn first
}

// RunSetup describes a whole run.
type RunSetup struct {
	Seed uint64 `json:"seed"`
	Bringing
	Added []sim.CardID       `json:"added,omitempty"` // cards that are still in your deck from before, such as Strain
	Auras map[sim.AuraID]int `json:"auras,omitempty"` // ones that outlast a fight, with their stacks
	Delve DelveSetup         `json:"delve"`

	Content string `json:"content,omitempty"` // the sim.ContentVersion it was recorded with
}

// Bringing is who you are, and what you bring to a fight or a run.
type Bringing struct {
	Adventurer sim.AdventurerID `json:"adventurer,omitempty"`
	Health     int              `json:"health,omitempty"`
	Threat     int              `json:"threat,omitempty"`
	Trees      []sim.TreeID     `json:"trees,omitempty"`   // the ones you've opened, apart from those your talents are from
	Talents    []sim.TalentID   `json:"talents,omitempty"` // with their cards. Leave out "bare_hands" if you want only what's in "deck"
	Memories   int              `json:"memories,omitempty"`
	Experience int              `json:"experience,omitempty"` // towards the next one
	Keepsakes  int              `json:"keepsakes,omitempty"`
	Deck       []sim.CardID     `json:"deck,omitempty"`    // any other cards, shuffled using the seed
	Baggage    []sim.CardID     `json:"baggage,omitempty"` // rations
}

// setup checks that everything exists, and passes it on to the rules.
func (b Bringing) setup() (sim.Setup, error) {
	if b.Adventurer != "" && !b.Adventurer.Known() {
		return sim.Setup{}, fmt.Errorf("there's no adventurer called %q", b.Adventurer)
	}
	return sim.Setup{
		Adventurer: b.Adventurer, Health: b.Health, Threat: b.Threat,
		Trees: b.Trees, Talents: b.talents(), Memories: b.Memories, Experience: b.Experience, Keepsakes: b.Keepsakes,
		Deck: b.Deck, Baggage: b.Baggage,
	}, cmp.Or(real("tree", b.Trees), real("talent", b.Talents), known(b.Baggage), noItems(b.Deck))
}

// talents adds what everyone starts with, unless you've chosen your own deck.
func (b Bringing) talents() []sim.TalentID {
	if b.Deck != nil || slices.Contains(b.Talents, sim.BareHands) {
		return b.Talents
	}
	return append([]sim.TalentID{sim.BareHands}, b.Talents...)
}

// real checks that content has all of these.
func real[ID interface {
	~string
	Known() bool
}](what string, ids []ID) error {
	for _, id := range ids {
		if !id.Known() {
			return fmt.Errorf("there's no %s called %q", what, id)
		}
	}
	return nil
}

// setHealth starts you at full health, unless you asked for less.
func setHealth(s *sim.Setup, most int) error {
	s.Health = cmp.Or(s.Health, most)
	if s.Health < 0 || s.Health > most {
		return fmt.Errorf("health has to be from 1 to %d, not %d", most, s.Health)
	}
	return nil
}

type EnemySetup struct {
	ID     sim.EnemyID        `json:"id"`
	At     sim.Rank           `json:"at"`
	Health int                `json:"health,omitempty"`
	Step   int                `json:"step,omitempty"`  // which step of its plan is next, from 1
	In     int                `json:"in,omitempty"`    // with step, how many turns until it lands. All of them, if it's left out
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
	setup, err := s.you()
	if err != nil {
		return nil, err
	}
	enemies, err := place(s.Enemies)
	if err != nil {
		return nil, err
	}
	f, _ := sim.NewFight(s.Seed, setup, enemies)
	if err := s.adjust(f); err != nil {
		return nil, err
	}
	f.Rethink() // because so much has changed since they chose
	return f, nil
}

// you is who's fighting, and their deck.
func (s Setup) you() (sim.Setup, error) {
	you, err := s.setup()
	if err := cmp.Or(err, known(s.Belt), noItems(s.Hand, s.Draw)); err != nil {
		return you, err
	}
	you.Belt = s.Belt
	you.MaxHealth = cmp.Or(s.MaxHealth, sim.StartingHealth)
	if err := setHealth(&you, you.MaxHealth); err != nil {
		return you, err
	}
	if s.Hand != nil {
		you.Deck, you.Talents = slices.Concat(s.Hand, s.Draw), s.Talents
	}
	return you, nil
}

// adjust changes a fight that's just started into exactly what was asked for.
func (s Setup) adjust(f *sim.Fight) error {
	if err := s.exert(f); err != nil {
		return err
	}
	if err := give(f, sim.You, s.Auras); err != nil {
		return err
	}
	for i, e := range s.Enemies {
		if err := give(f, f.Enemies[i].Subject(), e.Auras); err != nil {
			return err
		}
	}
	if s.Hand != nil {
		deck := slices.Concat(f.Hand, f.Draw)
		f.Hand, f.Draw = pick(&deck, s.Hand), pick(&deck, s.Draw)
		slices.Reverse(f.Draw) // the simulation draws from the end
	}
	return nil
}

// exert locks and fills some of the bar, if you asked for that.
func (s Setup) exert(f *sim.Fight) error {
	if s.Locked < 0 || s.Locked >= sim.BarSize {
		return fmt.Errorf("locked pips have to be from 0 to %d, not %d", sim.BarSize-1, s.Locked)
	}
	f.Locked = s.Locked
	if s.Exertion == 0 {
		return nil
	}
	if s.Exertion < 0 || s.Exertion >= f.Limit() {
		return fmt.Errorf("exertion has to be from 0 to %d, not %d", f.Limit()-1, s.Exertion)
	}
	f.Exertion = s.Exertion
	return nil
}

// StartRun starts a run, and says what happened as it began.
func StartRun(s RunSetup) (*sim.Run, []sim.Event, error) {
	you, err := s.you()
	if err != nil {
		return nil, nil, err
	}
	if s.Threat < 0 || s.Threat >= sim.FullThreat {
		return nil, nil, fmt.Errorf("threat has to be from 0 to %d, not %d", sim.FullThreat-1, s.Threat)
	}
	delve, err := s.Delve.build(s.Adventurer.BeltSlots())
	if err != nil {
		return nil, nil, err
	}
	r, events := sim.NewRun(s.Seed, sim.RunSetup{Setup: you, Delve: delve})
	return r, events, nil
}

// you is who's on the run, and what they start it with.
func (s RunSetup) you() (sim.Setup, error) {
	you, err := s.setup()
	if err != nil {
		return you, err
	}
	if err := checkAdded(s.Added); err != nil {
		return you, err
	}
	you.Added = s.Added
	if you.Lasting, err = lasting(s.Auras); err != nil {
		return you, err
	}
	you.MaxHealth = sim.StartingHealth
	err = setHealth(&you, you.FullHealth())
	return you, err
}

func checkAdded(cards []sim.CardID) error {
	for _, id := range cards {
		if !id.Known() || !id.Kind().Lasts {
			return fmt.Errorf("there's no card called %q that lasts from fight to fight", id)
		}
	}
	return nil
}

// lasting is auras you already have as a run starts.
func lasting(auras map[sim.AuraID]int) ([]sim.Lasting, error) {
	var all []sim.Lasting
	for _, id := range slices.Sorted(maps.Keys(auras)) {
		if !id.Known() || !id.Kind().Outlasts() {
			return nil, fmt.Errorf("there's no aura called %q that outlasts a fight", id)
		}
		if most := id.Kind().MaxStacks; auras[id] < 1 || auras[id] > most {
			return nil, fmt.Errorf("%s has to be from 1 to %d, not %d", id, most, auras[id])
		}
		all = append(all, sim.Lasting{Aura: id, Stacks: auras[id]})
	}
	return all, nil
}

func known(piles ...[]sim.CardID) error {
	return real("card", slices.Concat(piles...))
}

// noItems checks that there are only cards, because items only work from your belt.
func noItems(piles ...[]sim.CardID) error {
	if err := known(piles...); err != nil {
		return err
	}
	for _, id := range slices.Concat(piles...) {
		if id.Kind().Item() {
			return fmt.Errorf("%s is an item, so it goes on your belt", id)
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
		if err := e.check(enemies); err != nil {
			return nil, err
		}
		enemy, err := e.enemy()
		if err != nil {
			return nil, err
		}
		enemies = append(enemies, enemy)
	}
	return enemies, nil
}

// check makes sure an enemy can join the ones before it.
func (e EnemySetup) check(others []sim.Enemy) error {
	switch {
	case !e.ID.Known():
		return fmt.Errorf("there's no enemy called %q", e.ID)
	case slices.ContainsFunc(others, func(o sim.Enemy) bool { return o.At == e.At }):
		return fmt.Errorf("there are two enemies at %s", e.At)
	case e.Health < 0:
		return fmt.Errorf("the enemy at %s needs 1 health or more, not %d", e.At, e.Health)
	}
	return nil
}

func (e EnemySetup) enemy() (sim.Enemy, error) {
	enemy := sim.NewEnemy(e.ID, e.At)
	if e.Health != 0 {
		enemy.Health = e.Health // which can be more than usual
	}
	if e.Step == 0 && e.In != 0 {
		return enemy, errors.New(`"in" needs a "step"`)
	}
	if e.Step == 0 {
		return enemy, nil
	}
	if err := enemy.SetStep(e.Step); err != nil || e.In == 0 {
		return enemy, err
	}
	err := enemy.SetClock(e.In)
	return enemy, err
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
