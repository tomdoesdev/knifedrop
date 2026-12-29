package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// File layout and deterministic rules change independently. Only the latter
// is relevant to a recording that starts from a seed.
const (
	SaveVersion  = 27
	RulesVersion = 26
)

var (
	ErrNothingToSave = errors.New("the run is over, so there's nothing to save")
	ErrSingleFight   = errors.New("a fight that was set up by hand can't be saved")
)

// Save stores the fight opening and its accepted commands. Replay restores
// private turn state and the exact RNG stream without serializing Lua hooks.
type Save struct {
	Version int    `json:"version"`
	Rules   int    `json:"rules"`
	Content string `json:"content"` // which cards and enemies it was made with

	Seed     uint64    `json:"seed"`
	Fight    int       `json:"fight"`    // the last one you finished
	Fighting bool      `json:"fighting"` // you'd started the next one
	Actions  []Command `json:"actions,omitempty"`
	You      Person    `json:"you"`

	Delve *Delve `json:"delve"`
}

// A save retains only data, even before encoding. A builder can discard
// the entire Lua program and later resume with its next compilation.
func (r *Run) snapshot() *Save {
	s := &Save{
		Version: SaveVersion, Rules: RulesVersion, Content: r.Catalog.Version(), Seed: r.seed, Fight: r.Number, You: *r.Person.clone(),
		Delve: r.Delve.clone(),
	}
	s.You.Catalog, s.Delve.Catalog = nil, nil
	return s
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
	s.Actions = cloneCommands(r.actions)
	return s, nil
}

// Continue rebuilds the current fight but never replays old events to the UI.
func (s Save) Continue(cat *Catalog) (*Run, []Event, error) {
	if err := s.bind(cat); err != nil {
		return nil, nil, err
	}
	you := s.You.clone()
	r := &Run{
		Person: you, Number: s.Fight, Outcome: Ongoing, Fight: noFight(you), Delve: s.Delve,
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
		if c.Kind != Cheating && !c.Kind.combat() {
			return errors.New("invalid combat command in save")
		}
		if _, err := r.Apply(c); err != nil || r.Fight.Outcome != Ongoing {
			return fmt.Errorf("cannot resume fight at action %d (%v)", i+1, err)
		}
	}
	return nil
}

// CheckReplay checks the rules and Lua program before reusing a seed. Even
// an opening without actions can deal different cards after a rule change.
func (cat *Catalog) CheckReplay(rules int, content string) error {
	if err := checkRules(rules); err != nil {
		return err
	}
	if content == "" {
		return errors.New("this recording has no content revision")
	}
	return invalidIf(content != cat.Version(), "the cards or enemies have changed since recording %s (current %s)", content, cat.Version())
}

func checkRules(rules int) error {
	return invalidIf(rules != RulesVersion, "recording version %d is incompatible with game version %d", rules, RulesVersion)
}

// checkContent only needs the same content in a fight, because its moves are replayed.
// Between fights there's nothing to replay, so what's saved only has to still exist.
func (s *Save) checkContent(cat *Catalog) error {
	if s.Fighting {
		return cat.CheckReplay(s.Rules, s.Content)
	}
	return checkRules(s.Rules)
}

// bind validates IDs against the supplied program. Clone the board before
// binding so the same save can be resumed concurrently by different games.
func (s *Save) bind(cat *Catalog) error {
	if s.Version != SaveVersion {
		return fmt.Errorf("this save is version %d, but this game reads version %d", s.Version, SaveVersion)
	}
	if err := s.checkContent(cat); err != nil {
		return err
	}
	if !s.Fighting && len(s.Actions) > 0 {
		return errors.New("this save has combat actions outside a fight")
	}
	s.You.Catalog = cat
	if err := s.You.checkSaved(); err != nil {
		return err
	}
	if s.Delve == nil {
		return errors.New("this save isn't in a dungeon")
	}
	s.Delve = s.Delve.clone()
	s.Delve.Catalog = cat
	return s.checkDelve()
}

func (you *Person) checkSaved() error {
	cat := you.Catalog
	if you.Adventurer != "" && !you.Adventurer.Known(cat) {
		return fmt.Errorf("this save needs an adventurer called %q", you.Adventurer)
	}
	cards := idsOf(slices.Concat(you.Cards, you.Added))
	for _, p := range you.Carried {
		cards = append(cards, p.Card)
	}
	if err := cmp.Or(needs(cat, "a card", cards), you.checkGrowth()); err != nil {
		return err
	}
	auras := project(you.Lasting, func(l Lasting) AuraID { return l.Aura })
	return cmp.Or(needs(cat, "an aura", auras), you.checkCopies(), you.checkSpares())
}

// checkGrowth makes sure that everything you've done to a card is something you could have done.
func (p *Person) checkGrowth() error {
	if err := needs(p.Catalog, "a card", idsOf(p.Cards)); err != nil {
		return err
	}
	fragments := slices.Clone(p.Fragments)
	for _, c := range p.Cards {
		if c.Upgrades < 0 || c.Stars() > c.ID.kind(p.Catalog).MostStars() {
			return errors.New("invalid saved stars")
		}
		fragments = append(fragments, c.Fragment)
	}
	return cmp.Or(needs(p.Catalog, "a memory fragment", unlessNone(fragments)), needs(p.Catalog, "a class", unlessNone([]ClassID{p.Class})))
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
	return p.Catalog.CheckEquipment(idsOf(gear))
}

// needs says which of these this version of the game doesn't have, if any.
func needs[ID contentID](cat *Catalog, what string, ids []ID) error {
	id, missing := lacking(ids, func(id ID) bool { return id.Known(cat) })
	return invalidIf(missing, "this save needs %s called %q", what, id)
}

func (s Save) checkDelve() error {
	d := s.Delve
	plan, ok := d.Catalog.FindDelve(d.ID)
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
	if err := cmp.Or(d.checkMap(), checkCards(d.Catalog, "on the board", d.Row), checkCards(d.Catalog, "in your hand", d.Hand), d.checkContents()); err != nil {
		return err
	}
	if d.Stair == nil {
		return errors.New("this save has no stair")
	}
	return d.checkStairSave(s.Fighting)
}

func (d *Delve) checkMap() error {
	t, cat := d.Travel, d.Catalog
	if s, lost := find(t.Stops[min(len(t.Stops), wayIn+1):], func(s Stop) bool { return !s.ID.Known(cat) }); lost {
		return fmt.Errorf("this save needs a stop on the map called %q", s.ID)
	}
	if s, lost := find(t.Stops, func(s Stop) bool { return s.Guard != "" && !s.Guard.Known(cat) }); lost {
		return fmt.Errorf("this save needs a card called %q", s.Guard)
	}
	broken := func(s Stop) bool { return slices.ContainsFunc(s.Paths, t.leadsNowhere) }
	if !t.has(t.From) || !t.has(t.To) || slices.ContainsFunc(t.Stops, broken) {
		return errors.New("this save has a broken map")
	}
	return t.Visit.check(cat)
}

func (t Travel) leadsNowhere(to int) bool { return !t.has(to) }

func (t Travel) has(stop int) bool { return stop >= 0 && stop < len(t.Stops) }

// checkContents makes sure that everything on the board, and around it, exists.
func (d *Delve) checkContents() error {
	if err := checkCards(d.Catalog, "in your deck", d.Deck); err != nil {
		return err
	}
	if !d.Catalog.ValidStairDeck(d.Deck) {
		return errors.New("invalid stair deck")
	}
	return d.checkFound()
}

// checkFound makes sure there's something to choose from, if you're choosing.
func (d *Delve) checkFound() error {
	if d.Resume != "" && (d.Phase != Choosing || !slices.Contains([]Phase{Walking, Routing}, d.Resume)) {
		return errors.New("invalid return from loot")
	}
	return checkOffers(d.Catalog, d.Found, d.Phase == Choosing)
}

// checkOffers verifies every queued reward, including those after the current choice.
func checkOffers(cat *Catalog, offers []Found, choosing bool) error {
	if choosing && (len(offers) == 0 || offers[0].size() == 0) {
		return errors.New("this save has nothing to choose from")
	}
	return checkEach(offers, func(f Found) error { return f.check(cat) })
}

// checkCards is for cards from a save, and everything on top of them.
func checkCards(cat *Catalog, where string, cards []*DelveCard) error {
	return checkEach(cards, func(c *DelveCard) error { return c.check(cat, where) })
}

func (c *DelveCard) check(cat *Catalog, where string) error {
	if c == nil {
		return fmt.Errorf("this save has no card %s where there should be one", where)
	}
	if err := cmp.Or(needs(cat, "a card", []DelveCardID{c.ID}), needs(cat, "an enemy", c.Band)); err != nil {
		return err
	}
	return invalidIf(c.Level < 1 || c.Level > TopLevel || c.Free < 0 || c.Free >= c.Level, "this save has a broken %s", c.ID)
}
