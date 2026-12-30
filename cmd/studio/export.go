package main

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"knifedrop/internal/budget"
	"knifedrop/sim"
)

// Your own decks are kept apart from the game until you export one. Then it's what everyone who
// starts as that class has.

// exported is what would change in the game.
type exported struct {
	Name string `json:"name"` // of the class
	Was  string `json:"was"`  // revision of every file included in the preview
	layers
}

// planExport works out everything, and makes sure the game takes it, but doesn't save it.
func (b *builder) planExport(d budget.Deck) (*exported, error) {
	edit, err := b.unchanged()
	if err != nil {
		return nil, err
	}
	prices, _, err := b.ready(edit.files, d)
	if err != nil {
		return nil, err
	}
	cat := prices.Catalog
	if !d.Class.Known(cat) {
		return nil, errors.New("choose which class starts with it first")
	}
	rewards := earned(cat)
	if i := slices.IndexFunc(d.Cards, func(card sim.CardID) bool { return slices.Contains(rewards, card) }); i >= 0 {
		return nil, fmt.Errorf("you earn %s with a chain, so a deck can't start with it", d.Cards[i].Kind(cat).Name)
	}
	c := d.Class.Kind(cat)
	plan := &exported{Name: c.Name, Was: edit.revision, layers: edit}
	err = plan.rewrite("class", string(c.ID), func(was block) (string, error) {
		return was.dealing(plain(inOrderOf(c.Deck, d.Cards))), nil
	})
	if err != nil {
		return nil, err
	}
	if err := plan.offer(cat, plan.hidden(dropped(cat, c, d.Cards))); err != nil {
		return nil, err
	}
	return plan, b.deals(plan.files, d)
}

// hidden leaves out any cards that an unknown memory offers already.
func (b layers) hidden(ids []sim.CardID) []sim.CardID {
	cards, _ := findBlocks(b.files, "card") // it's just been read, to find the class
	return slices.DeleteFunc(ids, func(id sim.CardID) bool { return cards[string(id)].has("suits") != "" })
}

// dropped is every card that only this deck gave you, and won't any more. A card with a class is
// always one you could be offered.
func dropped(cat *sim.Catalog, c sim.Class, want []sim.CardID) []sim.CardID {
	others := earned(cat)
	for _, each := range cat.Classes() {
		if each.ID != c.ID {
			others = append(others, each.Deck...)
		}
	}
	gone := slices.DeleteFunc(slices.Clone(c.Deck), func(id sim.CardID) bool {
		return id.Kind(cat).Class != "" || slices.Contains(want, id) || slices.Contains(others, id)
	})
	slices.Sort(gone)
	return slices.Compact(gone)
}

// earned is every card that you get from a chain.
func earned(cat *sim.Catalog) []sim.CardID {
	var all []sim.CardID
	for _, chain := range cat.EveryChain() {
		all = append(all, chain.Earns)
	}
	return all
}

// Export can move cards between files. Reject a stale preview even when
// an outside editor only changed a card, leaving the class untouched.
func (b *builder) export(d budget.Deck, was string) (*page, error) {
	plan, err := b.planExport(d)
	if err != nil {
		return nil, err
	}
	if plan.Was != was {
		return nil, errMoved
	}
	return b.writeAll(plan.layers)
}

// deals makes sure that the game would really give you this deck.
func (b *builder) deals(files fs.FS, d budget.Deck) error {
	prices, err := b.load(files, b.prices())
	if err != nil {
		return err
	}
	if got := d.Class.Kind(prices.Catalog).Deck; !sameCards(got, d.Cards) {
		return fmt.Errorf("the game would deal %v, and that isn't your deck. This is a mistake in the builder", got)
	}
	return nil
}

func sameCards(a, b []sim.CardID) bool {
	return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
}

// inOrderOf keeps whatever was there already where it was, and puts anything new next to another of
// the same, or at the end.
func inOrderOf(was, want []sim.CardID) []sim.CardID {
	left := slices.Clone(want)
	var all []sim.CardID
	for _, id := range was {
		if i := slices.Index(left, id); i >= 0 {
			all, left = append(all, id), slices.Delete(left, i, i+1)
		}
	}
	for _, id := range left {
		all = slices.Insert(all, afterLast(all, id), id)
	}
	return all
}

// afterLast is just after the last of these cards, or the end if there aren't any.
func afterLast(all []sim.CardID, id sim.CardID) int {
	for i, card := range slices.Backward(all) {
		if card == id {
			return i + 1
		}
	}
	return len(all)
}

// dealing is a class's Lua, with another deck. It goes on more than one line if it's long.
func (b block) dealing(deck []string) string {
	var was []string
	for _, text := range tablesIn(b.value("deck")) {
		was = append(was, unquoted(text))
	}
	if slices.Equal(was, deck) {
		return b.text
	}
	return set(b.text, "deck", folded(deck), "text", "\n  ")
}

func folded(deck []string) string {
	if line := quoteAll(deck); len(line) < 100 {
		return line
	}
	const room = 116
	text, line := "{\n", "   "
	for _, id := range deck {
		if len(line)+len(id)+4 > room {
			text, line = text+line+"\n", "   "
		}
		line += " " + quote(id) + ","
	}
	return text + line + "\n  }"
}

// has is the field's own name if it's there, or nothing.
func (b block) has(key string) string {
	if _, ok := b.field(key); ok {
		return key
	}
	return ""
}

// plain is a list of IDs as text, and never null as JSON.
func plain[ID ~string](all []ID) []string {
	list := make([]string, 0, len(all))
	for _, id := range all {
		list = append(list, strings.TrimSpace(string(id)))
	}
	return list
}
