package headless

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"knifedrop/sim"
)

// Setup describes one fight. Anything left out uses the normal starting value.
type Setup struct {
	Seed uint64 `json:"seed"`
	Bringing
	MaxHealth int          `json:"max_health,omitempty"`
	Enemies   []EnemySetup `json:"enemies"`

	Exertion int          `json:"exertion,omitempty"`
	Locked   int          `json:"locked,omitempty"` // pips you can't use for the rest of the fight, from overexerting
	Dice     []sim.DieRef `json:"dice,omitempty"`   // what yours show, instead of rolling them. It can add an enchantment, such as 5:jagged
	Auras    Auras        `json:"auras,omitempty"`  // yours, with their stacks

	// Set a hand to choose exactly what you hold and draw, instead of a deck. You still get any
	// bonus cards that your equipment gives you as the fight starts.
	Hand []sim.CardID `json:"hand,omitempty"`
	Draw []sim.CardID `json:"draw,omitempty"` // the first one listed is drawn first
}

// RunSetup describes a whole run.
type RunSetup struct {
	Seed uint64 `json:"seed"`
	Bringing
	Added []sim.CardID `json:"added,omitempty"` // cards that are still in your deck from before
	Auras Auras        `json:"auras,omitempty"` // ones that outlast a fight, with their stacks
	Delve DelveSetup   `json:"delve"`

	Version int    `json:"version,omitempty"`
	Content string `json:"content,omitempty"` // which version of the Lua program was recorded
}

// Bringing is who you are, and what you bring to a fight or a run.
type Bringing struct {
	Classes
	Equipped   []sim.CardID     `json:"equipped,omitempty"` // explicit extra copies for scenarios
	Adventurer sim.AdventurerID `json:"adventurer,omitempty"`
	Health     int              `json:"health,omitempty"`
	Threat     int              `json:"threat,omitempty"`
	Memories   int              `json:"memories,omitempty"`
	YourDice   []string         `json:"your_dice,omitempty"` // instead of the ones you start with, such as plain_die:jagged:wolf@6
	Deck       []sim.CardID     `json:"deck,omitempty"`      // instead of the one your class starts with, shuffled using the seed
}

// setup checks that everything exists, and passes it on to the rules.
func (b Bringing) setup(cat *sim.Catalog) (sim.Setup, error) {
	if b.Adventurer != "" && !b.Adventurer.Known(cat) {
		return sim.Setup{}, fmt.Errorf("there's no adventurer called %q", b.Adventurer)
	}
	dice, err := b.dice(cat)
	return sim.Setup{
		Dice: dice, Adventurer: b.Adventurer, Health: b.Health, Threat: b.Threat,
		Memories: b.Memories, Deck: b.Deck, Equipped: b.Equipped, Lasting: b.lasting(),
		Class: b.Class, Fragments: b.Fragments, ImbueSlots: b.ImbueSlots, Grown: b.Grown,
	}, cmp.Or(err, b.check(cat), known(cat, b.Deck, b.Equipped), cat.CheckEquipment(b.Equipped))
}

// dice is nothing if you didn't ask for any.
func (b Bringing) dice(cat *sim.Catalog) ([]sim.OwnDie, error) {
	var all []sim.OwnDie
	for _, text := range b.YourDice {
		die, err := sim.ReadOwnDie(text)
		if err := cmp.Or(err, die.Check(cat)); err != nil {
			return nil, err
		}
		all = append(all, die)
	}
	return all, nil
}

// real checks that content has all of these.
func real[ID interface {
	~string
	Known(*sim.Catalog) bool
}](cat *sim.Catalog, what string, ids []ID) error {
	for _, id := range ids {
		if !id.Known(cat) {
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
	ID     sim.EnemyID `json:"id"`
	At     sim.Rank    `json:"at"`
	Health int         `json:"health,omitempty"`
	Step   int         `json:"step,omitempty"`  // which step of its plan is next, from 1
	In     int         `json:"in,omitempty"`    // with step, how many turns until it lands. All of them, if it's left out
	Auras  Auras       `json:"auras,omitempty"` // with their stacks
}

// StartFight sets up a fight.
func StartFight(cat *sim.Catalog, s Setup) (*sim.Fight, error) {
	if err := s.checkPiles(); err != nil {
		return nil, err
	}
	setup, err := s.you(cat)
	if err != nil {
		return nil, err
	}
	enemies, err := place(cat, s.Enemies)
	if err != nil {
		return nil, err
	}
	f, _ := cat.NewFight(s.Seed, setup, enemies)
	if f.Outcome != sim.Ongoing {
		return f, nil
	}
	if err := s.adjust(f); err != nil {
		return nil, err
	}
	f.Rethink() // because so much has changed since they chose
	return f, nil
}

func (s Setup) checkPiles() error {
	if s.Hand == nil && s.Draw != nil {
		return errors.New(`"draw" only works with "hand"; use "deck" for a shuffled deck`)
	}
	if s.Hand != nil && s.Deck != nil {
		return errors.New(`use either "deck" or "hand", not both`)
	}
	return nil
}

// you is who's fighting, and their deck.
func (s Setup) you(cat *sim.Catalog) (sim.Setup, error) {
	you, err := s.setup(cat)
	if err := cmp.Or(err, known(cat, s.Hand, s.Draw)); err != nil {
		return you, err
	}
	you.MaxHealth = cmp.Or(s.MaxHealth, sim.StartingHealth)
	if err := setHealth(&you, you.MaxHealth); err != nil {
		return you, err
	}
	if err := oneOfEach(cat, slices.Concat(s.Hand, s.Draw, s.Equipped)); err != nil {
		return you, err
	}
	if s.Hand != nil {
		you.Deck = append([]sim.CardID{}, slices.Concat(s.Hand, s.Draw)...)
	}
	return you, nil
}

// adjust changes a fight that's just started into exactly what was asked for.
func (s Setup) adjust(f *sim.Fight) error {
	if err := s.exert(f); err != nil {
		return err
	}
	if s.Dice != nil {
		if err := f.SetDice(s.Dice); err != nil {
			return err
		}
	}
	if err := give(f, sim.You, s.Auras); err != nil {
		return err
	}
	if err := s.adjustEnemies(f); err != nil {
		return err
	}
	if s.Hand != nil {
		deck := slices.Concat(f.Hand, f.Draw)
		given := slices.DeleteFunc(slices.Clone(f.Hand), func(c sim.Card) bool { return !c.Given })
		f.Hand, f.Draw = slices.Concat(pick(&deck, s.Hand), given), pick(&deck, s.Draw)
		slices.Reverse(f.Draw) // the simulation draws from the end
	}
	return nil
}

// Opening effects may have removed or moved enemies, or summoned a
// replacement. Only apply setup overrides to the original subjects.
func (s Setup) adjustEnemies(f *sim.Fight) error {
	for i, e := range s.Enemies {
		who := sim.Subject(i + 1)
		if !slices.ContainsFunc(f.Enemies, func(enemy sim.Enemy) bool { return enemy.Subject() == who }) {
			continue
		}
		if err := give(f, who, e.Auras); err != nil {
			return err
		}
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

// Handwritten scenarios can omit both stamps. Recordings must match the
// same rules and content as a saved fight before dealing any cards.
func (s RunSetup) compatible(cat *sim.Catalog) error {
	if s.Version == 0 && s.Content == "" {
		return nil
	}
	return cat.CheckReplay(s.Version, s.Content)
}

// StartRun starts a run, and says what happened as it began.
func StartRun(cat *sim.Catalog, s RunSetup) (*sim.Run, []sim.Event, error) {
	if err := s.compatible(cat); err != nil {
		return nil, nil, err
	}
	you, err := s.you(cat)
	if err != nil {
		return nil, nil, err
	}
	if s.Threat < 0 || s.Threat >= sim.FullThreat {
		return nil, nil, fmt.Errorf("threat has to be from 0 to %d, not %d", sim.FullThreat-1, s.Threat)
	}
	delve, err := s.Delve.build(cat)
	if err != nil {
		return nil, nil, err
	}
	r, events := cat.NewRun(s.Seed, sim.RunSetup{Setup: you, Delve: delve})
	return r, events, nil
}

// you is who's on the run, and what they start it with.
func (s RunSetup) you(cat *sim.Catalog) (sim.Setup, error) {
	you, err := s.setup(cat)
	if err != nil {
		return you, err
	}
	if err := checkAdded(cat, s.Added); err != nil {
		return you, err
	}
	you.Added = s.Added
	auras, err := lasting(cat, s.Auras)
	if err != nil {
		return you, err
	}
	you.Lasting = append(you.Lasting, auras...)
	you.MaxHealth = sim.StartingHealth
	err = setHealth(&you, you.FullHealth(cat))
	return you, err
}

func checkAdded(cat *sim.Catalog, cards []sim.CardID) error {
	for _, id := range cards {
		if !id.Known(cat) || !id.Kind(cat).Lasts {
			return fmt.Errorf("there's no card called %q that lasts from fight to fight", id)
		}
	}
	return nil
}

func known(cat *sim.Catalog, piles ...[]sim.CardID) error {
	return real(cat, "card", slices.Concat(piles...))
}

func place(cat *sim.Catalog, setup []EnemySetup) ([]sim.Enemy, error) {
	if len(setup) == 0 {
		return nil, errors.New("the setup needs at least one enemy")
	}
	var enemies []sim.Enemy
	for _, e := range setup {
		if err := e.check(cat, enemies); err != nil {
			return nil, err
		}
		enemy, err := e.enemy(cat)
		if err != nil {
			return nil, err
		}
		enemies = append(enemies, enemy)
	}
	return enemies, nil
}

// check makes sure an enemy can join the ones before it.
func (e EnemySetup) check(cat *sim.Catalog, others []sim.Enemy) error {
	switch {
	case !e.ID.Known(cat):
		return fmt.Errorf("there's no enemy called %q", e.ID)
	case slices.ContainsFunc(others, func(o sim.Enemy) bool { return o.At == e.At }):
		return fmt.Errorf("there are two enemies at %s", e.At)
	case e.Health < 0:
		return fmt.Errorf("the enemy at %s needs 1 health or more, not %d", e.At, e.Health)
	}
	return nil
}

func (e EnemySetup) enemy(cat *sim.Catalog) (sim.Enemy, error) {
	enemy := cat.NewEnemy(e.ID, e.At)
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
