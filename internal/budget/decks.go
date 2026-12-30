package budget

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"knifedrop/internal/luafile"
	"knifedrop/sim"
)

// DecksFile is where your own decks are, and the fights that test them.
const DecksFile = "internal/budget/decks.lua"

// Decks is everything in decks.lua.
type Decks struct {
	Rules  Rules
	Fights []Fight
	Decks  []Deck
}

// Rules is what counts as a problem in a deck.
type Rules struct {
	Lopsided float64 `json:"lopsided"`
	DudAbove float64 `json:"dud_above"`
	WeakLink float64 `json:"weak_link"`
}

// Fight is one that tests a deck.
type Fight struct {
	Name    string `json:"name"`
	Enemies []Foe  `json:"enemies"`
}

type Foe struct {
	ID   sim.EnemyID `json:"id"`
	Rank int         `json:"rank"` // from 1
}

// ReadDecks validates the decks and their opponents against this draft.
func ReadDecks(cat *sim.Catalog, files fs.FS, name string) (*Decks, error) {
	d := &Decks{}
	err := luafile.Run(files, name, luafile.Words{
		"rules": func(b []byte) error { return luafile.Strictly(b, &d.Rules) },
		"fight": func(b []byte) error { return addTo(b, &d.Fights, func(f Fight) error { return f.check(cat) }) },
		"deck": func(b []byte) error {
			return addTo(b, &d.Decks, func(deck Deck) error { return errors.Join(deck.Check(cat), d.taken(deck.Name)) })
		},
	})
	if err == nil && len(d.Fights) == 0 {
		err = errors.New(name + ": it needs a fight to test decks with")
	}
	return d, err
}

// addTo adds one thing to a list, if there's nothing wrong with it.
func addTo[T any](b []byte, into *[]T, check func(T) error) error {
	var one T
	if err := luafile.Strictly(b, &one); err != nil {
		return err
	}
	*into = append(*into, one)
	return check(one)
}

func (d *Decks) taken(name string) error {
	same := func(other Deck) bool { return other.Name == name }
	if i := slices.IndexFunc(d.Decks, same); i >= 0 && slices.ContainsFunc(d.Decks[i+1:], same) {
		return fmt.Errorf("there are 2 decks called %q", name)
	}
	return nil
}

func (f Fight) check(cat *sim.Catalog) error {
	if len(f.Enemies) == 0 {
		return fmt.Errorf("%q needs some enemies", f.Name)
	}
	taken := map[int]bool{}
	for _, foe := range f.Enemies {
		switch {
		case !foe.ID.Known(cat):
			return fmt.Errorf("there's no enemy called %q", foe.ID)
		case foe.Rank < 1 || foe.Rank > sim.Ranks || taken[foe.Rank]:
			return fmt.Errorf("%q needs every enemy in its own rank, from 1 to %d", f.Name, sim.Ranks)
		}
		taken[foe.Rank] = true
	}
	return nil
}

// Check makes sure everything in a deck exists, and that you could play it.
func (d Deck) Check(cat *sim.Catalog) error {
	for _, id := range d.Cards {
		if !id.Known(cat) {
			return fmt.Errorf("there's no card called %q", id)
		}
	}
	switch {
	case d.Class != "" && !d.Class.Known(cat):
		return fmt.Errorf("there's no class called %q", d.Class)
	case d.Name == "":
		return errors.New("a deck needs a name")
	case !d.Adventurer.Known(cat):
		return fmt.Errorf("there's no adventurer called %q", d.Adventurer)
	case len(d.Cards) == 0:
		return errors.New("a deck needs some cards")
	}
	return nil
}
