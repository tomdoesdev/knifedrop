package sim

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"slices"
)

// saveVersion goes up whenever an old save would be read wrongly.
const saveVersion = 2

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
		r.meet()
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
	if err := s.checkDelve(); err != nil {
		return err
	}
	if who := s.You.Adventurer; who != "" && !who.Known() {
		return fmt.Errorf("this save needs an adventurer called %q", who)
	}
	cards := slices.Concat(s.You.Added, s.You.Pack, s.You.Belt, s.You.Baggage)
	for _, g := range s.You.Worn {
		if _, ok := FindGear(g.ID); !ok && g.ID != "" { // a deck that isn't on any gear has no name
			return fmt.Errorf("this save needs gear called %q", g.ID)
		}
		cards = append(cards, g.Cards...)
	}
	for _, c := range cards {
		if !c.ID.Known() {
			return fmt.Errorf("this save needs a card called %q", c.ID)
		}
	}
	for _, id := range s.Offer {
		if !id.Known() {
			return fmt.Errorf("this save needs a card called %q", id)
		}
	}
	for _, l := range s.You.Lasting {
		if !l.Aura.Known() {
			return fmt.Errorf("this save needs an aura called %q", l.Aura)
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
	if d.Level < 1 || d.Level > len(plan.Levels) || len(d.Row) != Places || len(d.Grounds) != Places || len(d.Belt) != BeltSlots || d.At < -1 || d.At > Places {
		return errors.New("this save has a broken row of cards")
	}
	all := slices.Concat(d.Row, d.Hand, d.Belt, d.Deck, d.Packed, d.Offer)
	for i := 0; i < len(all); i++ {
		c := all[i]
		if c == nil {
			continue
		}
		if !c.ID.Known() {
			return fmt.Errorf("this save needs a card called %q", c.ID)
		}
		if c.Level < 1 || c.Level > TopLevel || len(c.Pile) > len(c.Kind().Merged) {
			return fmt.Errorf("this save has a broken %s", c.ID)
		}
		all = append(append(all, c.Tools...), c.Pile...)
	}
	for _, g := range d.Grounds {
		if g != "" && !g.Known() {
			return fmt.Errorf("this save needs a place called %q", g)
		}
	}
	for _, a := range d.Pending {
		if !a.Known() {
			return fmt.Errorf("this save needs an aura called %q", a)
		}
	}
	if s.Fighting && (d.At < 0 || d.At >= Places || d.Row[d.At] == nil || !d.Row[d.At].Kind().fights()) {
		return errors.New("this save is in a fight, but nobody's there")
	}
	return nil
}

// ContentVersion changes whenever the Lua files do. A recording repeats commands,
// so it might go differently with another one.
var ContentVersion = contentVersion()

func contentVersion() string {
	h := sha256.New()
	err := fs.WalkDir(contentFiles, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text, err := contentFiles.ReadFile(path)
		fmt.Fprintf(h, "%s %d\n%s", path, len(text), text)
		return err
	})
	if err != nil {
		panic(err) // they're built in
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}
