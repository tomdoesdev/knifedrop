package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"knifedrop/budget"
	"knifedrop/sim"
)

// Your own decks are kept apart from the game until you export one. The game doesn't keep a list
// of a class's cards. Its keystone swaps, loses and adds to what everyone starts with, so that's
// what has to change.

// exported is what would change in the game.
type exported struct {
	Name string `json:"name"` // of the talent
	Was  string `json:"was"`  // its Lua
	layers
}

// planExport works out everything, and makes sure the game takes it, but doesn't save it.
func (b *builder) planExport(d budget.Deck) (*exported, error) {
	if _, _, err := b.ready(d); err != nil {
		return nil, err
	}
	id, err := changes(d)
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(d.Cards, func(card sim.CardID) bool { return slices.Contains(earned(), card) }); i >= 0 {
		return nil, fmt.Errorf("you earn %s with a chain, so a deck can't start with it", d.Cards[i].Kind().Name)
	}
	t := id.Kind()
	plan := &exported{Name: t.Name, layers: b.unchanged()}
	plan.Was, err = plan.rewrite("talent", string(id), func(was block) (string, error) { return was.dealing(t, d.Cards) })
	if err != nil {
		return nil, err
	}
	if err := plan.offer(b.hidden(dropped(t, d.Cards))); err != nil {
		return nil, err
	}
	return plan, b.deals(plan.files, d)
}

// hidden leaves out any cards that an unknown memory offers already.
func (b *builder) hidden(ids []sim.CardID) []sim.CardID {
	cards, _ := findBlocks(b.files(), "card") // it's just been read, to find the talent
	return slices.DeleteFunc(ids, func(id sim.CardID) bool { return cards[string(id)].has("suits") != "" })
}

// dropped is every card that only this talent gave you, and won't any more.
func dropped(t sim.Talent, want []sim.CardID) []sim.CardID {
	others := slices.Concat(earned(), taughtBesides(t.ID))
	gone := slices.DeleteFunc(teaches(t), func(id sim.CardID) bool { return slices.Contains(want, id) || slices.Contains(others, id) })
	slices.Sort(gone)
	return slices.Compact(gone)
}

// taughtBesides is what every other talent can give you.
func taughtBesides(except sim.TalentID) []sim.CardID {
	ids := []sim.TalentID{sim.BareHands}
	for _, tree := range sim.Trees() {
		ids = append(ids, tree.Talents()...)
	}
	var all []sim.CardID
	for _, id := range slices.DeleteFunc(ids, func(id sim.TalentID) bool { return id == except }) {
		all = append(all, teaches(id.Kind())...)
	}
	return all
}

// teaches is every card that a talent can give you.
func teaches(t sim.Talent) []sim.CardID {
	all := append(slices.Clone(t.Cards), t.ReplaceWith)
	for _, swap := range t.Swaps {
		all = append(all, swap.To)
	}
	return slices.DeleteFunc(all, func(id sim.CardID) bool { return id == "" })
}

// earned is every card that you get from a chain.
func earned() []sim.CardID {
	var all []sim.CardID
	for _, chain := range sim.EveryChain() {
		all = append(all, chain.Earns)
	}
	return all
}

// export only changes a talent that's still the way you saw it.
func (b *builder) export(d budget.Deck, was string) (*page, error) {
	plan, err := b.planExport(d)
	if err != nil {
		return nil, err
	}
	if plan.Was != was {
		return nil, fmt.Errorf("%s has changed in its file since you looked. Try again to see what's there now", plan.Name)
	}
	return b.writeAll(plan.layers)
}

// changes is the talent that a deck comes from.
func changes(d budget.Deck) (sim.TalentID, error) {
	switch {
	case len(d.Talents) == 0:
		return sim.BareHands, nil
	case len(d.Talents) == 1 && d.Talents[0].Kind().Tier == sim.Keystone:
		return d.Talents[0], nil
	}
	return "", errors.New("only a deck with no talents, or just a keystone, can go in the game. Other talents change the cards again after that")
}

// deals makes sure that the game would really give you this deck.
func (b *builder) deals(files fs.FS, d budget.Deck) error {
	if _, err := b.load(files, b.prices()); err != nil {
		return err
	}
	if got := deal(d.Talents); !sameCards(got, d.Cards) {
		return fmt.Errorf("the game would deal %v, and that isn't your deck. This is a mistake in the builder", got)
	}
	return nil
}

func sameCards(a, b []sim.CardID) bool {
	return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
}

// dealing is a talent's Lua, changed so that it gives you these cards.
func (b block) dealing(t sim.Talent, want []sim.CardID) (string, error) {
	if t.ID == sim.BareHands {
		return set(b.text, "cards", quoteAll(want), "name", " "), nil
	}
	r := recipeFor(t, want)
	if err := r.suits(t); err != nil {
		return "", err
	}
	text := b.text
	if swaps := b.value("swaps"); swaps != "" {
		text = changed(text, "swaps", swaps, without(swaps, r.unswapped, len(r.swapsTo) == 0), "name", "\n  ")
	}
	text = changed(text, "loses", listed(t.Loses), listed(r.loses), cmp.Or(b.has("swaps"), "name"), "\n  ")
	return changed(text, "cards", listed(t.Cards), listed(r.cards), cmp.Or(again(text).has("loses"), b.has("swaps"), "name"), "\n  "), nil
}

// has is the field's own name if it's there, or nothing.
func (b block) has(key string) string {
	if _, ok := b.field(key); ok {
		return key
	}
	return ""
}

// listed is nothing if there aren't any, so that the field can go.
func listed[ID ~string](ids []ID) string {
	if len(ids) == 0 {
		return ""
	}
	return quoteAll(ids)
}

// without takes some swaps out of a table of them, and leaves the rest as they're written.
func without(swaps string, gone []sim.CardID, all bool) string {
	if all {
		return ""
	}
	const kind = "swaps "
	text := kind + swaps
	for _, id := range gone {
		text = remove(text, string(id))
	}
	return strings.TrimPrefix(text, kind)
}

// recipe is how a keystone turns what everyone starts with into its own deck.
type recipe struct {
	swapsTo   []sim.CardID // what it still swaps cards for
	unswapped []sim.CardID // what it used to swap
	loses     []sim.CardID
	cards     []sim.CardID
}

// recipeFor keeps as much of the talent as it can. A talent does the same to every copy of a
// card. So if you don't want as many as that, it loses them all, and gives you some back.
func recipeFor(t sim.Talent, want []sim.CardID) recipe {
	r, left := recipe{}, slices.Clone(want)
	kinds := slices.Clone(sim.StartingDeck())
	slices.Sort(kinds)
	for _, id := range slices.Compact(kinds) {
		r.change(t, id, &left)
	}
	slices.SortStableFunc(r.loses, func(a, b sim.CardID) int { return cmp.Compare(place(t.Loses, a), place(t.Loses, b)) })
	for _, id := range t.Cards { // in the order they were
		if take(&left, id, 1) {
			r.cards = append(r.cards, id)
		}
	}
	r.cards = append(r.cards, left...)
	return r
}

// change decides what happens to one kind of card that everyone starts with.
func (r *recipe) change(t sim.Talent, id sim.CardID, left *[]sim.CardID) {
	copies := count(sim.StartingDeck(), id)
	at := slices.IndexFunc(t.Swaps, func(s sim.Swap) bool { return s.From == id })
	if at >= 0 {
		if take(left, t.Swaps[at].To, copies) {
			r.swapsTo = append(r.swapsTo, t.Swaps[at].To)
			return
		}
		r.unswapped = append(r.unswapped, id)
	}
	if !take(left, id, copies) {
		r.loses = append(r.loses, id)
	}
}

// place is where a card is in a list, or after everything if it isn't there.
func place(list []sim.CardID, id sim.CardID) int {
	if i := slices.Index(list, id); i >= 0 {
		return i
	}
	return len(list)
}

func count(cards []sim.CardID, id sim.CardID) int {
	n := 0
	for _, card := range cards {
		if card == id {
			n++
		}
	}
	return n
}

// take takes some copies of a card, or none if there aren't enough.
func take(from *[]sim.CardID, id sim.CardID, copies int) bool {
	if count(*from, id) < copies {
		return false
	}
	for range copies {
		i := slices.Index(*from, id)
		*from = slices.Delete(*from, i, i+1)
	}
	return true
}

// suits makes sure that the talents you choose next still have the cards they change.
func (r recipe) suits(t sim.Talent) error {
	for _, id := range slices.Concat(t.Steps()...) {
		next := id.Kind()
		needs := slices.Clone(next.Loses)
		for _, swap := range next.Swaps {
			needs = append(needs, swap.From)
		}
		if i := slices.IndexFunc(needs, func(card sim.CardID) bool { return !r.gives(card) }); i >= 0 {
			return fmt.Errorf("the talent %s takes out or swaps %s, so %s has to give you at least 1", next.Name, needs[i].Kind().Name, t.Name)
		}
	}
	return nil
}

func (r recipe) gives(id sim.CardID) bool {
	return slices.Contains(r.cards, id) || slices.Contains(r.swapsTo, id)
}
