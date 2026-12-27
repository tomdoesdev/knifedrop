package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// RunVersion changes when a save or a recorded seed would produce a different
// run, including changes to command numbers and the order of dungeon deals.
const RunVersion = 21

var (
	ErrNothingToSave = errors.New("the run is over, so there's nothing to save")
	ErrSingleFight   = errors.New("a fight that was set up by hand can't be saved")
)

// Save stores the fight opening and its accepted commands. Replay restores
// private turn state and the exact RNG stream without serializing Lua hooks.
type Save struct {
	Version int    `json:"version"`
	Content string `json:"content"` // which cards and enemies it was made with

	Seed     uint64    `json:"seed"`
	Fight    int       `json:"fight"`    // the last one you finished
	Fighting bool      `json:"fighting"` // you'd started the next one
	Actions  []Command `json:"actions,omitempty"`
	You      Person    `json:"you"`

	Delve *Delve `json:"delve"`
}

// snapshot is the run between fights. It shares nothing with the real one.
func (r *Run) snapshot() *Save {
	return &Save{
		Version: RunVersion, Content: ContentVersion, Seed: r.seed, Fight: r.Number, You: *r.Person.clone(),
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
	s.Actions = copyCommands(r.actions)
	return s, nil
}

// copyCommands keeps saved choices independent of mutable client selections.
func copyCommands(actions []Command) []Command {
	out := slices.Clone(actions)
	for i, c := range out {
		out[i].Find = slices.Clone(c.Find)
		out[i].Discard = slices.Clone(c.Discard)
	}
	return out
}

// Continue rebuilds the current fight but never replays old events to the UI.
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
		r.meet(r.Delve.resumeClash())
		if len(s.Actions) > 0 {
			r.takeEvents()
			if err := r.replay(s.Actions); err != nil {
				return nil, nil, err
			}
		}
	}
	return r, r.takeEvents(), nil
}

// replay rejects commands that escape the saved fight.
func (r *Run) replay(actions []Command) error {
	for i, c := range actions {
		if c.Kind < PlayCard || c.Kind >= Equip {
			return errors.New("invalid combat command in save")
		}
		if _, err := r.Apply(c); err != nil || r.Fight.Outcome != Ongoing {
			return fmt.Errorf("cannot resume fight at action %d (%v)", i+1, err)
		}
	}
	return nil
}

// check looks for anything this version of the game doesn't have. Numbers that
// have changed since are fine, because a save holds how things stand, and not
// how they got there.
func (s Save) check() error {
	if s.Version != RunVersion {
		return fmt.Errorf("this save is version %d, but this game reads version %d", s.Version, RunVersion)
	}
	if len(s.Actions) > 0 && (!s.Fighting || s.Content != ContentVersion) {
		return errors.New("cannot replay saved combat with different content")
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
	if err := cmp.Or(needs("a card", cards), you.checkGrowth()); err != nil {
		return err
	}
	var auras []AuraID
	for _, l := range you.Lasting {
		auras = append(auras, l.Aura)
	}
	return cmp.Or(needs("an aura", auras), you.checkCopies())
}

// checkGrowth makes sure that everything you've done to a card is something you could have done.
func (p *Person) checkGrowth() error {
	if err := needs("a card", idsOf(p.Cards)); err != nil {
		return err
	}
	fragments := slices.Clone(p.Fragments)
	for _, c := range p.Cards {
		if c.Upgrades < 0 || c.Stars() > c.ID.Kind().MostStars() {
			return errors.New("invalid saved stars")
		}
		fragments = append(fragments, c.Fragment)
	}
	return cmp.Or(needs("a memory fragment", unlessNone(fragments)), needs("a class", unlessNone([]ClassID{p.Class, p.Second})))
}

// unlessNone leaves out the empty ones.
func unlessNone[ID ~string](ids []ID) []ID {
	return slices.DeleteFunc(ids, func(id ID) bool { return id == "" })
}

// checkCopies prevents duplicate identities and dangling loadout references.
func (p *Person) checkCopies() error {
	seen := map[int]bool{}
	for _, c := range slices.Concat(p.Cards, p.Added) {
		if c.Num < 1 || c.Num > p.Made || seen[c.Num] || c.Spent != 0 {
			return errors.New("invalid saved card copy")
		}
		seen[c.Num] = true
	}
	return p.checkWorn()
}

func (p *Person) checkWorn() error {
	gear := p.Loadout()
	if len(gear) != len(p.Worn) || len(slices.Compact(slices.Sorted(slices.Values(p.Worn)))) != len(gear) {
		return errors.New("invalid saved loadout")
	}
	if p.Slots < len(gear) || p.Slots > mostSlots {
		return errors.New("invalid saved equipment slots")
	}
	return CheckEquipment(idsOf(gear))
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
	return s.checkJourney(plan)
}

func (s Save) checkJourney(plan DelvePlan) error {
	d := s.Delve
	if d.Level < 1 || d.Level > len(plan.Levels) || d.At < -1 || d.At > len(d.Row) {
		return errors.New("this save has a broken board")
	}
	if err := cmp.Or(d.checkMap(), checkLayout(d.Row, d.Hand), d.checkStart(), d.checkContents()); err != nil {
		return err
	}
	if d.Stair != nil {
		return d.checkStairSave(s.Fighting)
	}
	if len(d.Row) != board.Places() {
		return errors.New("this save has a broken board")
	}
	if s.Fighting && !d.atAFight() {
		return errors.New("this save is in a fight, but nobody's there")
	}
	return nil
}

func (t Travel) checkMap() error {
	if s, lost := find(t.Stops[min(len(t.Stops), wayIn+1):], func(s Stop) bool { return !s.ID.Known() }); lost {
		return fmt.Errorf("this save needs a stop on the map called %q", s.ID)
	}
	if s, lost := find(t.Stops, func(s Stop) bool { return s.Guard != "" && !s.Guard.Known() }); lost {
		return fmt.Errorf("this save needs a card called %q", s.Guard)
	}
	broken := func(s Stop) bool { return slices.ContainsFunc(s.Paths, t.leadsNowhere) }
	if !t.has(t.From) || !t.has(t.To) || slices.ContainsFunc(t.Stops, broken) {
		return errors.New("this save has a broken map")
	}
	return t.Visit.check()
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
func checkLayout(row, hand []*DelveCard) error {
	placed := slices.DeleteFunc(slices.Clone(row), func(c *DelveCard) bool { return c == nil }) // these can have gaps
	return cmp.Or(checkCards("on the board", placed), checkCards("in your hand", hand))
}

// checkStart makes sure that resetting the board would give you one that works.
func (d *Delve) checkStart() error {
	s := d.Start
	switch {
	case s == nil:
		return nil
	case len(s.Row) != len(d.Row):
		return errors.New("this save can't put its board back")
	}
	return checkLayout(s.Row, s.Hand)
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
	if d.Resume != "" && (d.Phase != Choosing || !slices.Contains([]Phase{Walking, Routing}, d.Resume)) {
		return errors.New("invalid return from loot")
	}
	return checkOffers(d.Found, d.Phase == Choosing)
}

// checkOffers verifies every queued reward, including those after the current choice.
func checkOffers(offers []Found, choosing bool) error {
	if choosing && len(offers) == 0 {
		return errors.New("this save has nothing to choose from")
	}
	for _, found := range offers {
		if err := found.check(); err != nil {
			return err
		}
	}
	return nil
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
