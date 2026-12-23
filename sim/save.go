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
const saveVersion = 1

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
	Fighting bool   `json:"fighting"` // you'd started the next one, or one with a pack
	You      Person `json:"you"`

	IdolHere bool `json:"idol_here,omitempty"`
	Answered int  `json:"answered"`
	Won      int  `json:"won,omitempty"` // how many fights

	Offer []CardID `json:"offer,omitempty"`

	Fights    [][]savedEnemy `json:"fights"`
	IdolAfter int            `json:"idol_after,omitempty"`
	Dungeon   *Dungeon       `json:"dungeon,omitempty"`
	Delve     *Delve         `json:"delve,omitempty"`
}

type savedEnemy struct {
	ID     EnemyID `json:"id"`
	At     Square  `json:"at"`
	Health int     `json:"health"`
	Step   int     `json:"step,omitempty"` // from 1, or 0 to leave it to luck
}

// snapshot is the run between fights. It shares nothing with the real one.
func (r *Run) snapshot() *Save {
	s := &Save{
		Version: saveVersion, Content: ContentVersion, Seed: r.seed, Fight: r.Number, You: *r.Person.clone(),
		IdolHere: r.IdolHere, Answered: r.answered, Won: r.won, Offer: slices.Clone(r.Offer), IdolAfter: r.idolAfter, Dungeon: r.Dungeon.clone(), Delve: r.Delve.clone(),
	}
	for _, fight := range r.fights {
		var enemies []savedEnemy
		for _, e := range fight {
			saved := savedEnemy{ID: e.ID, At: e.At, Health: e.Health}
			if e.stepSet {
				saved.Step = e.step + 1
			}
			enemies = append(enemies, saved)
		}
		s.Fights = append(s.Fights, enemies)
	}
	return s
}

// Save is everything needed to carry on later.
func (r *Run) Save() (Save, error) {
	switch {
	case r.fights == nil && r.Dungeon == nil && r.Delve == nil:
		return Save{}, ErrSingleFight
	case r.Outcome != Ongoing:
		return Save{}, ErrNothingToSave
	case r.Between():
		return *r.snapshot(), nil
	}
	s := *r.before
	s.You, s.Dungeon, s.Delve = *s.You.clone(), s.Dungeon.clone(), s.Delve.clone()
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
		Person: you, Number: s.Fight, Outcome: Ongoing, IdolHere: s.IdolHere,
		seed: s.Seed, answered: s.Answered, won: s.Won, Offer: slices.Clone(s.Offer), idolAfter: s.IdolAfter,
		Fight: noFight(you), Dungeon: s.Dungeon.clone(), Delve: s.Delve.clone(),
	}
	for _, fight := range s.Fights {
		var enemies []Enemy
		for _, saved := range fight {
			e := NewEnemy(saved.ID, saved.At)
			e.Health = saved.Health
			if saved.Step != 0 {
				if err := e.SetStep(saved.Step); err != nil {
					return nil, nil, err
				}
			}
			enemies = append(enemies, e)
		}
		r.fights = append(r.fights, enemies)
	}
	switch {
	case s.Fighting && r.Dungeon != nil:
		r.beginFight(r.Dungeon.Facing)
	case s.Fighting && r.Delve != nil:
		r.meet()
	case s.Fighting:
		r.beginFight(r.Number + 1)
	}
	r.look()
	return r, r.takeEvents(), nil
}

// check looks for anything this version of the game doesn't have. Numbers that
// have changed since are fine, because a save holds how things stand, and not
// how they got there.
func (s Save) check() error {
	if s.Version != saveVersion {
		return fmt.Errorf("this save is version %d, but this game reads version %d", s.Version, saveVersion)
	}
	if s.Dungeon != nil {
		if err := s.checkDungeon(); err != nil {
			return err
		}
	} else if s.Delve != nil {
		if err := s.checkDelve(); err != nil {
			return err
		}
	} else if s.Fight < 0 || s.Fight >= len(s.Fights) || s.Fight == 0 && !s.Fighting {
		return fmt.Errorf("this save is after fight %d of %d, which can't be right", s.Fight, len(s.Fights))
	}
	if who := s.You.Adventurer; who != "" && !who.Known() {
		return fmt.Errorf("this save needs an adventurer called %q", who)
	}
	cards := slices.Concat(s.You.Added, s.You.Pack, s.You.Belt, s.You.Baggage)
	gear := slices.Clone(s.You.Worn)
	if s.Dungeon != nil {
		for _, f := range s.Dungeon.Floors {
			for _, l := range f.Items {
				if l.Gear != nil {
					gear = append(gear, *l.Gear)
				} else {
					cards = append(cards, l.Card)
				}
			}
		}
	}
	for _, g := range gear {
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
	for _, e := range slices.Concat(s.Fights...) {
		if !e.ID.Known() {
			return fmt.Errorf("this save needs an enemy called %q", e.ID)
		}
	}
	return nil
}

func (s Save) checkDelve() error {
	d := s.Delve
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

func (s Save) checkDungeon() error {
	d := s.Dungeon
	if d.Depth < 0 || d.Depth >= len(d.Floors) {
		return fmt.Errorf("this save is on floor %d of %d, which can't be right", d.Depth+1, len(d.Floors))
	}
	for _, f := range d.Floors {
		size := func(m Map) bool {
			return len(m) > 0 && !slices.ContainsFunc(m, func(row string) bool { return row == "" || len(row) != m.width() })
		}
		if !size(f.Map) || !size(f.Known) || len(f.Map) != len(f.Known) || f.Map.width() != f.Known.width() {
			return fmt.Errorf("this save has a broken map of the %s", f.Name)
		}
		for _, l := range f.Items {
			if !f.Map.contains(l.At) {
				return fmt.Errorf("this save has something lying outside the %s", f.Name)
			}
		}
		for _, p := range f.Packs {
			if p.Fight < 1 || p.Fight > len(s.Fights) || len(p.At) != len(s.Fights[p.Fight-1]) || slices.ContainsFunc(p.At, func(at Point) bool { return !f.Map.contains(at) }) {
				return fmt.Errorf("this save has a pack in the %s that doesn't match its fight", f.Name)
			}
		}
	}
	here := d.Floor()
	if !walkable(here.Map.At(d.At)) || d.Keeper != nil && !here.Map.contains(d.Keeper.At) {
		return fmt.Errorf("this save is inside a wall of the %s", here.Name)
	}
	if s.Fighting && !slices.ContainsFunc(here.Packs, func(p Pack) bool { return p.Fight == d.Facing }) {
		return fmt.Errorf("this save is in a fight, but nobody's there")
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
