package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// saveVersion goes up whenever an old save would be read wrongly.
const saveVersion = 14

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

	Delve *Delve `json:"delve"`
}

// snapshot is the run between fights. It shares nothing with the real one.
func (r *Run) snapshot() *Save {
	return &Save{
		Version: saveVersion, Content: ContentVersion, Seed: r.seed, Fight: r.Number, You: *r.Person.clone(),
		Delve: r.Delve.clone(),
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
		seed: s.Seed,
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
	cards := idsOf(slices.Concat(you.Cards, you.Added))
	for _, p := range you.Carried {
		cards = append(cards, p.Card)
	}
	if err := cmp.Or(needs("a tree", you.Trees), needs("a talent", you.Talents), needs("a card", cards)); err != nil {
		return err
	}
	var auras []AuraID
	for _, l := range you.Lasting {
		auras = append(auras, l.Aura)
	}
	return needs("an aura", auras)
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
	if d.Level < 1 || d.Level > len(plan.Levels) || len(d.Row) != board.Places() || len(d.Belt) != s.You.Adventurer.BeltSlots() || d.At < -1 || d.At > len(d.Row) {
		return errors.New("this save has a broken board")
	}
	if err := cmp.Or(d.checkMap(), checkLayout(d.Row, d.Hand, d.Belt), d.checkStart(), d.checkContents()); err != nil {
		return err
	}
	if s.Fighting && !d.atAFight() {
		return errors.New("this save is in a fight, but nobody's there")
	}
	return nil
}

func (t Travel) checkMap() error {
	broken := !t.has(t.From) || !t.has(t.To)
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

func (t Travel) leadsNowhere(to int) bool { return !t.has(to) }

func (t Travel) has(stop int) bool { return stop >= 0 && stop < len(t.Stops) }

func (d *Delve) atAFight() bool {
	return d.At >= 0 && d.At < len(d.Row) && d.Row[d.At] != nil && d.Row[d.At].Kind().fights()
}

// checkContents makes sure that everything on the board, and around it, exists.
func (d *Delve) checkContents() error {
	return cmp.Or(checkCards("in your deck", d.Deck), checkCards("that you gave away", d.Kept), d.checkFound(), d.checkAsks(), needs("an enemy", d.Following))
}

// checkLayout is for everything you can see and move.
func checkLayout(row, hand, belt []*DelveCard) error {
	placed := slices.DeleteFunc(slices.Concat(row, belt), func(c *DelveCard) bool { return c == nil }) // these can have gaps
	return cmp.Or(checkCards("on the board", placed), checkCards("in your hand", hand))
}

// checkStart makes sure that resetting the board would give you one that works.
func (d *Delve) checkStart() error {
	s := d.Start
	switch {
	case s == nil:
		return nil
	case len(s.Row) != len(d.Row) || len(s.Belt) != len(d.Belt):
		return errors.New("this save can't put its board back")
	}
	return checkLayout(s.Row, s.Hand, s.Belt)
}

// checkAsks makes sure that either every floor's asking for something, or none of them are.
func (d *Delve) checkAsks() error {
	if n := len(d.Asks); n != 0 && n != board.Floors {
		return errors.New("this save has a floor that isn't asking for anything")
	}
	var ids []AskID
	for _, a := range d.Asks {
		ids = append(ids, a.ID)
	}
	return needs("something to ask for", ids)
}

// checkFound makes sure there's something to choose from, if you're choosing.
func (d *Delve) checkFound() error {
	if d.Phase == Choosing && len(d.Found) == 0 {
		return errors.New("this save has nothing to choose from")
	}
	for _, found := range d.Found {
		if err := found.check(); err != nil {
			return err
		}
	}
	return nil
}

func (found Found) check() error {
	if found.Picks < 1 || found.Picks > len(found.Cards) {
		return errors.New("this save has a broken unknown memory")
	}
	return needs("a card", found.Cards)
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
	if err := cmp.Or(needs("a card", []DelveCardID{c.ID}), needs("an enemy", c.Band)); err != nil {
		return err
	}
	if c.Level < 1 || c.Level > TopLevel || len(c.Pile) > len(c.Kind().Merged) || c.Size < 0 || c.Size > TopSize || c.Free < 0 || c.Free >= c.Level || c.Floor < 0 || c.Floor > board.Floors {
		return fmt.Errorf("this save has a broken %s", c.ID)
	}
	return checkCards("on top of "+string(c.ID), c.stack()[1:])
}
