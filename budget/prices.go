// Package budget adds up what a card does, and compares it with what it costs.
// cmd/budget/prices.lua says what everything's worth.
package budget

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"

	"knifedrop/luafile"
	"knifedrop/sim"
)

// File is where the prices are, from the project's folder.
const File = "cmd/budget/prices.lua"

// Prices is everything in prices.lua, which explains each one.
type Prices struct {
	Catalog *sim.Catalog `json:"-"` // definitions these prices were checked against
	Allowance
	EachHit    float64
	each       map[Price]float64
	exceptions map[sim.CardID]string // why each one's meant to break the budget
}

// Price is the name of one, and which part of the file it's in.
type Price struct {
	Group string `json:"group"`
	Name  string `json:"name"`
}

// The parts of the file with a price for each thing.
const (
	Effects   = "effects"
	Auras     = "auras"
	Multiply  = "multiply"
	Keywords  = "keywords"
	Fragments = "fragments"
)

// Allowance is how much a card should be worth.
type Allowance struct {
	EachExertion float64 `json:"each_exertion"`
	FreeCard     float64 `json:"free_card"`
	WeakBelow    float64 `json:"weak_below"`
	StrongAbove  float64 `json:"strong_above"`
}

// Aura is what 1 stack is worth for 1 turn, if it has a price.
func (p *Prices) Aura(id sim.AuraID) (points float64, ok bool) {
	points, ok = p.each[Price{Auras, string(id)}]
	return points, ok
}

// Fragment is what a memory fragment adds each time you use the card it's in, if it has a price. These
// aren't worked out from what it does, because that depends too much on the card.
func (p *Prices) Fragment(id sim.FragmentID) (points float64, ok bool) {
	points, ok = p.each[Price{Fragments, string(id)}]
	return points, ok
}

const (
	discount = "discount" // the next card costs less
	loud     = "loud"     // playing it adds threat

	inFront  = "front"
	further  = "back"
	everyone = "everyone"
)

// Read binds scoring to the same definitions used to validate the prices.
func Read(cat *sim.Catalog, files fs.FS, name string) (*Prices, error) {
	p := &Prices{Catalog: cat, each: map[Price]float64{}, exceptions: map[sim.CardID]string{}}
	aura := func(id string) bool { return sim.AuraID(id).Known(cat) }
	keyword := func(name string) bool { return slices.Contains(sim.EveryKeyword(), sim.Keyword(name)) }
	err := luafile.Run(files, name, luafile.Words{
		"budget":    func(b []byte) error { return luafile.Strictly(b, &p.Allowance) },
		Effects:     p.group(Effects, oneOf(effectNames())),
		Auras:       p.group(Auras, aura),
		Multiply:    p.group(Multiply, oneOf(append(sim.Meanings(), inFront, further, everyone))),
		Keywords:    p.group(Keywords, keyword),
		Fragments:   p.group(Fragments, func(id string) bool { return sim.FragmentID(id).Known(cat) }),
		"gear":      p.readGear,
		"exception": p.readException,
	})
	if err != nil {
		return nil, err
	}
	return p, p.check(name)
}

// effectNames is everything that could have a price.
func effectNames() []string {
	names := []string{discount, loud}
	for _, do := range sim.ActionNames() {
		names = append(names, priceOf(do))
	}
	for _, sign := range sim.Meanings() {
		names = append(names, signPrice(sim.Sign{Means: sign}))
	}
	return names
}

// samePrice is for the deeds that are another one, done to someone else or from somewhere else. How many
// enemies it reaches is counted separately.
var samePrice = map[string]string{
	"damage_all": "damage", "damage_ranks": "damage",
	"counter": "damage", "damage_next": "damage", "damage_behind": "damage", "spill": "damage",
	"push_one": "push", "pull": "drag", "pull_one": "drag", "swap": "step_past",
	"add_to_hand": "draw_bonus",
	"mend":        "heal", "leech": "heal",
}

// priceOf is which price a deed uses.
func priceOf(do string) string { return cmp.Or(samePrice[do], do) }

// signNames is for a script, which can only say what it does in signs. The rest have the same name as
// the deed that does the same thing.
var signNames = map[string]string{
	sim.SignBreathing: "recover", sim.SignExerting: "tire", sim.SignSwapping: "step_past", sim.SignBonusCard: "draw_bonus",
}

func signPrice(s sim.Sign) string {
	if s.Means == sim.SignExerting && s.N < 0 {
		return discount
	}
	return cmp.Or(signNames[s.Means], s.Means)
}

func oneOf(names []string) func(string) bool {
	return func(name string) bool { return slices.Contains(names, name) }
}

// group reads a table of prices, and finds any that aren't the name of something.
func (p *Prices) group(group string, known func(string) bool) func([]byte) error {
	return func(b []byte) error {
		var all map[string]float64
		if err := json.Unmarshal(b, &all); err != nil {
			return err
		}
		for _, name := range slices.Sorted(maps.Keys(all)) {
			if !known(name) {
				return fmt.Errorf("there's nothing called %q", name)
			}
			p.each[Price{group, name}] = all[name]
		}
		return nil
	}
}

func (p *Prices) readGear(b []byte) error {
	var gear struct {
		EachHit float64 `json:"each_hit"`
	}
	err := luafile.Strictly(b, &gear)
	p.EachHit = gear.EachHit
	return err
}

func (p *Prices) readException(b []byte) error {
	var e struct {
		Card sim.CardID `json:"card"`
		Why  string     `json:"why"`
	}
	if err := luafile.Strictly(b, &e); err != nil {
		return err
	}
	if !e.Card.Known(p.Catalog) {
		return fmt.Errorf("there's no card called %q", e.Card)
	}
	if e.Why == "" {
		return fmt.Errorf("%s needs a why", e.Card)
	}
	p.exceptions[e.Card] = e.Why
	return nil
}

func (p *Prices) check(name string) error {
	if p.EachExertion <= 0 || p.FreeCard <= 0 {
		return errors.New(name + ": each_exertion and free_card have to be more than 0")
	}
	if p.WeakBelow > p.StrongAbove {
		return errors.New(name + ": weak_below can't be more than strong_above")
	}
	return nil
}
