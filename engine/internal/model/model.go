package model

import (
	"cmp"
	"slices"

	core "knifedrop/content"
)

type Start struct {
	Seed           uint64
	Class, Chapter string
}

// MaxFoes is how many enemies can stand in a line.
const MaxFoes = core.MaxFoes

// MaxDice is how many dice a fight can ever have room for.
const MaxDice = core.MaxDice

type ID int
type Decision string

const (
	Visit   Decision = "visit"
	Table   Decision = "table"
	Fight   Decision = "fight"
	Reward  Decision = "reward"
	Carve   Decision = "carve" // where to put what a reward has for a die
	Camp    Decision = "camp"
	Pick    Decision = "pick"
	Victory Decision = "victory"
	Defeat  Decision = "defeat"
)

// Command is also the recording format. Source names the copy, not a slot or
// a definition. A roll is a distinct payment even when the same die rolls twice.
type Command struct {
	Extra                [2]ID
	Modify               ID
	Redraw               [core.MaxHand]ID
	Number               int
	Place                Place `json:",omitzero"`
	Action               string
	Source, Roll, Target ID
	Branch               int
}

// Payment returns the three possible sockets. Zero is always empty.
func (c Command) Payment() [3]ID { return [3]ID{c.Roll, c.Extra[0], c.Extra[1]} }
func (c Command) Pays(id ID) bool {
	return id != 0 && (c.Roll == id || c.Extra[0] == id || c.Extra[1] == id)
}
func (c *Command) SetPayment(at int, id ID) {
	if at == 0 {
		c.Roll = id
		return
	}
	c.Extra[at-1] = id
}

// Place is where one owned item sits. Turn counts quarter turns.
type Place struct {
	Container  string
	X, Y, Turn int
}

type Copy struct {
	ID  ID
	Key string
}

// A Die owns its marks, its enchants and its binding, whatever its kind started it with.
// Nothing in it is shared, so two dice can be compared.
type Die struct {
	Copy
	Marks    [core.Faces]string
	Enchants [core.Faces]string
	Binding  string
}

// With is the die after you put something on it, in place of what was there. A
// face counts from 1, and a binding doesn't have one.
func (d Die) With(c core.Carving, face int) Die {
	if c.Mark != "" {
		d.Marks[face-1] = c.Mark
	}
	if c.Enchant != "" {
		d.Enchants[face-1] = c.Enchant
	}
	d.Binding = cmp.Or(c.Binding, d.Binding)
	return d
}

// Known says if the pack still has everything that the die names.
func (d Die) Known(p *core.Pack) bool {
	_, kind := p.Dice[d.Key]
	return kind && known(p.Bindings, d.Binding) && known(p.Marks, d.Marks[:]...) && known(p.Enchants, d.Enchants[:]...)
}

func known[T any](defs map[string]T, keys ...string) bool {
	return !slices.ContainsFunc(keys, func(key string) bool {
		_, ok := defs[key]
		return !ok && key != ""
	})
}

type Hero struct {
	Coins, MaxHP int
	Branches     map[ID]int // the single upgrade record for each permanent card
	HP           int
	Deck, Gear   []Copy
	Dice         []Die
	Upgrades     int
	Places       map[ID]Place // gear without one is in the backpack
}

// References in the hand and draw piles stay valid through an upgrade.
func (h Hero) Card(x Copy, p *core.Pack) core.Card {
	return p.With(p.Cards[x.Key], h.Branches[x.ID])
}

// Face is the key of the card that a copy is now, which an upgrade changes.
func (h Hero) Face(x Copy, p *core.Pack) string {
	if branch := h.Branches[x.ID]; branch > 0 {
		return p.Cards[x.Key].Branches[branch-1]
	}
	return x.Key
}
