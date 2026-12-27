package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"knifedrop/sim"
)

// A new card has to come from somewhere, or the game won't load it. Either an unknown memory
// offers it, or a talent gives you some. The talent's own file is where the card goes, so
// there's only ever one file to save.

// source is where a new card comes from.
type source struct {
	Talent string `json:"talent"` // nothing if it's from an unknown memory
	Copies int    `json:"copies"` // how many the talent gives you
	Suits  int    `json:"suits"`  // how likely an unknown memory is to offer it. 2 is usual
}

const (
	memories  = "cards/unknown_memories.lua"
	mostCards = 5 // that a talent can give you of a new card
	mostSuits = 10
)

// giver is a talent that could give you a new card.
type giver struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Tier string `json:"tier"`
	Tree string `json:"tree"`
}

// givers leaves out the talents that trade a card for another, since they can't do both.
func givers(talents map[string]block) []giver {
	all := []giver{{ID: string(sim.BareHands), Name: sim.BareHands.Kind().Name}}
	for _, tree := range sim.Trees() {
		for _, id := range tree.Talents() {
			t := id.Kind()
			if _, written := talents[string(id)]; written && t.ReplaceWith == "" {
				all = append(all, giver{string(id), t.Name, string(t.Tier), tree.Name})
			}
		}
	}
	return all
}

// add works out a new card's Lua, and its whole file.
func (b *builder) add(d draft, from source) (lua string, file edited, err error) {
	if d.ID = idFor(d.Name); d.ID == "" {
		return "", edited{}, errors.New("it needs a name with some letters in it")
	}
	taken, err := findBlocks(b.files(), "card")
	if err != nil {
		return "", edited{}, err
	}
	if _, ok := taken[d.ID]; ok {
		return "", edited{}, fmt.Errorf("there's already a card with the ID %s, so it needs another name", d.ID)
	}
	if lua, err = d.newLua(from); err != nil {
		return "", edited{}, err
	}
	if from.Talent == "" {
		file, err = b.edit(memories, func(text string) (string, error) { return addCard(text, lua), nil })
		return lua, file, err
	}
	file, err = b.give(from, d.ID, lua)
	return lua, file, err
}

// give puts a card in a talent's file, and in what the talent gives you.
func (b *builder) give(from source, id, lua string) (edited, error) {
	talents, err := findBlocks(b.files(), "talent")
	if err != nil {
		return edited{}, err
	}
	t, ok := talents[from.Talent]
	if !ok {
		return edited{}, fmt.Errorf("can't find where the talent %q is written", from.Talent)
	}
	gives := t.gives(id, from.Copies)
	return b.edit(t.file, func(text string) (string, error) {
		return addCard(text[:t.from]+gives+text[t.to:], lua), nil
	})
}

// gives adds some copies of a card to a talent.
func (b block) gives(id string, copies int) string {
	list := strings.Join(slices.Repeat([]string{quote(id)}, copies), ", ")
	was := b.value("cards")
	if was == "" {
		return set(b.text, "cards", "{ "+list+" }", "name", "\n  ")
	}
	inside := strings.TrimRight(strings.TrimSuffix(was, "}"), ", \n")
	if inside == "{" {
		return set(b.text, "cards", "{ "+list+" }", "name", " ")
	}
	return set(b.text, "cards", inside+", "+list+" }", "name", " ")
}

// edit changes one file, but only in memory.
func (b *builder) edit(name string, change func(string) (string, error)) (edited, error) {
	whole, err := fs.ReadFile(b.files(), name)
	if err != nil {
		return edited{}, err
	}
	text, err := change(string(whole))
	return edited{b.files(), name, text}, err
}

// addCard puts a card after the last one in a file, or at the end if there aren't any.
func addCard(text, lua string) string {
	all := blocksIn("", text, "card")
	if len(all) == 0 {
		return strings.TrimRight(text, "\n") + "\n\n" + lua + "\n"
	}
	last := all[len(all)-1].to
	return text[:last] + "\n\n" + lua + text[last:]
}

// newLua is written the same way as the rest of the cards.
func (d draft) newLua(from source) (string, error) {
	does, wrong := listOf(d.Does)
	inRange, worse := listOf(d.InRange)
	if err := errors.Join(wrong, worse, known(d.Keywords), d.lacks(from)); err != nil {
		return "", err
	}
	keywords := ""
	if len(d.Keywords) > 0 {
		keywords = " keywords = " + keywordList(d.Keywords) + ","
	}
	lua := fmt.Sprintf("card {\n  id = %s, name = %s, cost = %d,%s\n  description = %s,\n", quote(d.ID), quote(d.Name), d.Cost, keywords, quote(d.Description))
	if d.Critical != "" {
		lua += fmt.Sprintf("  critical = %s,\n", quote(d.Critical))
	}
	lua += fmt.Sprintf("  on_use = %s,\n", does)
	if len(d.Range) > 0 {
		lua += fmt.Sprintf("  range = %s, in_range = %s,\n", ranks(d.Range), inRange)
	}
	if from.Talent == "" {
		lua += fmt.Sprintf("  suits = function() return %d end,\n", from.Suits)
	}
	return lua + "}", nil
}

// lacks is anything it still needs.
func (d draft) lacks(from source) error {
	switch {
	case len(d.Does) == 0:
		return errors.New("it needs to do something")
	case strings.TrimSpace(d.Description) == "":
		return errors.New("it needs some wording")
	case from.Talent == "" && (from.Suits < 1 || from.Suits > mostSuits):
		return fmt.Errorf("how often it's offered has to be from 1 to %d", mostSuits)
	case from.Talent != "" && (from.Copies < 1 || from.Copies > mostCards):
		return fmt.Errorf("a talent can give you 1 to %d of them", mostCards)
	}
	return nil
}

// idFor turns a name such as "Flurry of Blows" into flurry_of_blows. It's also what the
// card's picture is called.
func idFor(name string) string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return r == ' ' || r == '-' || r == '_' })
	for i, word := range words {
		words[i] = strings.Map(func(r rune) rune {
			if inWord(r) {
				return r
			}
			return -1
		}, word)
	}
	id := strings.Join(slices.DeleteFunc(words, func(word string) bool { return word == "" }), "_")
	return strings.TrimLeft(id, "0123456789_")
}

// picture is where a card's picture goes.
func picture(id string) string { return path.Join("assets/look/cards", id+".png") }
