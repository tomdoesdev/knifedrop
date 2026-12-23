package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// saveVersion goes up whenever an old save would be read wrongly.
const saveVersion = 4

var (
	ErrNothingToSave = errors.New("the run is over, so there's nothing to save")
	ErrSingleFight   = errors.New("a fight that was set up by hand can't be saved")
)

// Save is a run, as plain data. It's never in the middle of a fight: saving in the
// middle of one gives you how things stood just before it, and since a fight is
// the same every time, starting it again picks up from there.
type Save struct {
	Version int    `json:"version"`
	Content string `json:"content"` // which cards and enemies it was made with

	Seed     uint64 `json:"seed"`
	Fight    int    `json:"fight"`    // the last one you finished
	Fighting bool   `json:"fighting"` // you'd started the next one
	You      Person `json:"you"`

	Won   int      `json:"won,omitempty"` // how many fights
	Offer []CardID `json:"offer,omitempty"`
	Delve *Delve   `json:"delve"`
}

// snapshot is the run between fights. It shares nothing with the real one.
func (r *Run) snapshot() *Save {
	return &Save{
		Version: saveVersion, Content: ContentVersion, Seed: r.seed, Fight: r.Number, You: *r.Person.clone(),
		Won: r.won, Offer: slices.Clone(r.Offer), Delve: r.Delve.clone(),
	}
}

// Save is everything needed to carry on later.
func (r *Run) Save() (Save, error) {
	switch {
	case r.Delve == nil:
		return Save{}, ErrSingleFight
	case r.Outcome != Ongoing:
		return Save{}, ErrNothingToSave
	case r.Between():
		return *r.snapshot(), nil
	}
	s := *r.before
	s.You, s.Delve = *s.You.clone(), s.Delve.clone()
	s.Fighting = true
	return s, nil
}

// Continue carries on from a save. If you were in a fight, it starts again, and
// the events say how it began.
func (s Save) Continue() (*Run, []Event, error) {
	if err := s.check(); err != nil {
		return nil, nil, err
	}
	you := s.You.clone()
	r := &Run{
		Person: you, Number: s.Fight, Outcome: Ongoing, Fight: noFight(you), Delve: s.Delve.clone(),
		seed: s.Seed, won: s.Won, Offer: slices.Clone(s.Offer),
	}
	if s.Fighting {
		r.meet(r.Delve.clashAt(r.Delve.At))
	}
	return r, r.takeEvents(), nil
}

// check looks for anything this version of the game doesn't have. Numbers that
// have changed since are fine, because a save holds how things stand, and not
// how they got there.
func (s Save) check() error {
	if s.Version != saveVersion {
		return fmt.Errorf("this save is version %d, but this game reads version %d", s.Version, saveVersion)
	}
	if err := s.checkYou(); err != nil {
		return err
	}
	return s.checkDelve()
}

func (s Save) checkYou() error {
	you := s.You
	if you.Adventurer != "" && !you.Adventurer.Known() {
		return fmt.Errorf("this save needs an adventurer called %q", you.Adventurer)
	}
	if err := checkWorn(you.Worn); err != nil {
		return err
	}
	cards := slices.Concat(you.Added, you.Baggage)
	for _, g := range you.Worn {
		cards = append(cards, g.Cards...)
	}
	if err := needs("a card", append(idsOf(cards), s.Offer...)); err != nil {
		return err
	}
	var auras []AuraID
	for _, l := range you.Lasting {
		auras = append(auras, l.Aura)
	}
	return needs("an aura", auras)
}

func checkWorn(gear []Gear) error {
	for _, g := range gear {
		if _, ok := FindGear(g.ID); !ok && g.ID != "" { // a deck that isn't on any gear has no name
			return fmt.Errorf("this save needs gear called %q", g.ID)
		}
	}
	return nil
}

// needs says which of these this version of the game doesn't have, if any.
func needs[ID contentID](what string, ids []ID) error {
	for _, id := range ids {
		if !id.Known() {
			return fmt.Errorf("this save needs %s called %q", what, id)
		}
	}
	return nil
}

func (s Save) checkDelve() error {
	d := s.Delve
	if d == nil {
		return errors.New("this save isn't in a dungeon")
	}
	plan, ok := FindDelve(d.ID)
	if !ok {
		return fmt.Errorf("this save needs a dungeon called %q", d.ID)
	}
	if d.Level < 1 || d.Level > len(plan.Levels) || len(d.Row) != Places || len(d.Grounds) != Places || len(d.Belt) != s.You.Adventurer.BeltSlots() || d.At < -1 || d.At > Places {
		return errors.New("this save has a broken row of cards")
	}
	if err := cmp.Or(d.checkMap(), d.checkContents()); err != nil {
		return err
	}
	if s.Fighting && !d.atAFight() {
		return errors.New("this save is in a fight, but nobody's there")
	}
	return nil
}

func (t Travel) checkMap() error {
	broken := !t.has(t.From) || !t.has(t.To) || t.Left < 0
	for i, s := range t.Stops {
		if i > wayIn && !s.ID.Known() {
			return fmt.Errorf("this save needs a stop on the map called %q", s.ID)
		}
		broken = broken || slices.ContainsFunc(s.Paths, t.leadsNowhere)
	}
	if broken {
		return errors.New("this save has a broken map")
	}
	return nil
}

func (t Travel) leadsNowhere(p Path) bool { return !t.has(p.To) || p.Rounds < 1 }

func (t Travel) has(stop int) bool { return stop >= 0 && stop < len(t.Stops) }

func (d *Delve) atAFight() bool {
	return d.At >= 0 && d.At < Places && d.Row[d.At] != nil && d.Row[d.At].Kind().fights()
}

// checkContents makes sure that everything in the row, and around it, exists.
func (d *Delve) checkContents() error {
	placed := slices.DeleteFunc(slices.Concat(d.Row, d.Belt), func(c *DelveCard) bool { return c == nil }) // these can have gaps
	for _, pile := range []struct {
		where string
		cards []*DelveCard
	}{{"in the row", placed}, {"in your hand", d.Hand}, {"in your deck", d.Deck}, {"in your pack", d.Packed}, {"in what you're offered", d.Offer}} {
		if err := checkCards(pile.where, pile.cards); err != nil {
			return err
		}
	}
	grounds := slices.DeleteFunc(slices.Clone(d.Grounds), func(g GroundID) bool { return g == "" })
	if err := needs("a place", grounds); err != nil {
		return err
	}
	return needs("an aura", d.Pending)
}

// checkCards is for cards from a save, and everything on top of them.
func checkCards(where string, cards []*DelveCard) error {
	for _, c := range cards {
		if err := c.check(where); err != nil {
			return err
		}
	}
	return nil
}

func (c *DelveCard) check(where string) error {
	if c == nil {
		return fmt.Errorf("this save has no card %s where there should be one", where)
	}
	if err := needs("a card", []DelveCardID{c.ID}); err != nil {
		return err
	}
	if c.Level < 1 || c.Level > TopLevel || len(c.Pile) > len(c.Kind().Merged) {
		return fmt.Errorf("this save has a broken %s", c.ID)
	}
	return checkCards("on top of "+string(c.ID), slices.Concat(c.Tools, c.Pile))
}
