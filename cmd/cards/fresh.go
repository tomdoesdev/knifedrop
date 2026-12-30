package main

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"knifedrop/sim"
)

// A new card has to come from somewhere, or the game won't load it. Either an unknown memory offers
// it, or it belongs to a class. Then you could be offered it after any fight, and the class can
// start with some too.

// source is where a new card comes from.
type source struct {
	Class  string `json:"class"`  // nothing if it's from an unknown memory
	Copies int    `json:"copies"` // how many the class starts with, which can be 0
	Suits  int    `json:"suits"`  // how likely an unknown memory is to offer it. 2 is usual
}

const (
	memories  = "cards/unknown_memories.lua"
	mostCards = 5 // that a class can start with of a new card
	mostSuits = 10
)

// giver is a class that a new card could be for.
type giver struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Says  string `json:"says"`
	Plays bool   `json:"plays"` // you can start as one, so it has a deck
}

func givers(cat *sim.Catalog) []giver {
	all := []giver{}
	for _, c := range cat.Classes() {
		all = append(all, giver{string(c.ID), c.Name, classOption(c).Says, len(c.Deck) > 0})
	}
	return all
}

// add works out a new card's Lua, and everything that would change.
func (b *builder) add(d draft, from source) (string, layers, error) {
	if d.ID = idFor(d.Name); d.ID == "" {
		return "", layers{}, errors.New("it needs a name with some letters in it")
	}
	plan, err := b.unchanged()
	if err != nil {
		return "", layers{}, err
	}
	taken, err := findBlocks(plan.files, "card")
	if err != nil {
		return "", layers{}, err
	}
	if _, ok := taken[d.ID]; ok {
		return "", layers{}, fmt.Errorf("there's already a card with the ID %s, so it needs another name", d.ID)
	}
	lua, err := d.newLua(from)
	if err != nil {
		return "", layers{}, err
	}
	if from.Class == "" {
		return lua, plan, plan.addCard(memories, lua)
	}
	return lua, plan, plan.give(from, d.ID, lua, taken)
}

// give puts a card with the class's others, and some copies of it in the deck you start with.
func (e *layers) give(from source, id, lua string, cards map[string]block) error {
	classes, err := findBlocks(e.files, "class")
	if err != nil {
		return err
	}
	c, ok := classes[from.Class]
	if !ok {
		return fmt.Errorf("can't find where the class %q is written", from.Class)
	}
	if err := e.addCard(e.cardFile(c, cards), lua); err != nil || from.Copies == 0 {
		return err
	}
	return e.rewrite("class", from.Class, func(was block) (string, error) {
		deck := slices.Repeat([]string{id}, from.Copies)
		for _, text := range tablesIn(was.value("deck")) {
			deck = append(deck, unquoted(text))
		}
		return was.dealing(append(deck[from.Copies:], deck[:from.Copies]...)), nil
	})
}

// Use the class's own cards.lua even before its first card. A standalone
// handwritten definition still receives its cards in the original file.
func (e layers) cardFile(b block, cards map[string]block) string {
	var files []string
	for _, card := range cards {
		if card.value("class") == b.value("id") {
			files = append(files, card.file)
		}
	}
	if len(files) == 0 {
		if file := path.Join(path.Dir(b.file), "cards.lua"); b.file == "classes/"+unquoted(b.value("id"))+"/class.lua" && e.files[file] != nil {
			return file
		}
		return b.file
	}
	return slices.Min(files) // so it's always the same one
}

// addAfter puts something new after the last one like it in a file, or at the end if there aren't any.
func addAfter(text, kind, lua string) string {
	all := blocksIn("", text, kind)
	if len(all) == 0 {
		return strings.TrimRight(text, "\n") + "\n\n" + lua + "\n"
	}
	last := all[len(all)-1].to
	return text[:last] + "\n\n" + lua + text[last:]
}

// newLua is written the same way as the rest of the cards.
func (d draft) newLua(from source) (string, error) {
	d.details = d.details.withTargets("selected")
	does, wrong := listOf(d.Does)
	inRange, worse := listOf(d.InRange)
	if err := errors.Join(wrong, worse, known(d.Keywords), d.lacks(from)); err != nil {
		return "", err
	}
	keywords, class := "", ""
	if from.Class != "" {
		class = " class = " + quote(from.Class) + ","
	}
	if len(d.Keywords) > 0 {
		keywords = " keywords = " + keywordList(d.Keywords) + ","
	}
	lua := fmt.Sprintf("card {\n  id = %s,%s name = %s, cost = %s,%s\n  description = %s,\n", quote(d.ID), class, quote(d.Name), cmp.Or(d.Cost, `"free"`), keywords, quote(d.Description))
	if d.Role != "" {
		lua += "  role = " + quote(d.Role) + ",\n"
	}
	if d.Critical != "" {
		lua += fmt.Sprintf("  critical = %s,\n", quote(d.Critical))
	}
	lua += fmt.Sprintf("  on_use = %s,\n", does)
	if len(d.Range) > 0 {
		lua += fmt.Sprintf("  range = %s, in_range = %s,\n", ranks(d.Range), inRange)
	}
	if from.Class == "" {
		lua += fmt.Sprintf("  suits = %d,\n", from.Suits)
	}
	lua += "}"
	plain := d
	plain.Stars = nil
	return again(lua).changeStars(lua, plain, d)
}

// lacks is anything it still needs.
func (d draft) lacks(from source) error {
	switch {
	case len(d.Does) == 0:
		return errors.New("it needs to do something")
	case strings.TrimSpace(d.Description) == "":
		return errors.New("it needs some wording")
	case from.Class == "" && (from.Suits < 1 || from.Suits > mostSuits):
		return fmt.Errorf("how often it's offered has to be from 1 to %d", mostSuits)
	case from.Class != "" && (from.Copies < 0 || from.Copies > mostCards):
		return fmt.Errorf("a class can start with 0 to %d of them", mostCards)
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
