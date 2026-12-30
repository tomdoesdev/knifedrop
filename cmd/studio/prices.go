package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"

	"knifedrop/internal/budget"
)

// The page can change what everything's worth too. Only the numbers change in the file, so your
// comments about them stay where they are.

// priced is every part of the file that has numbers in it.
var priced = []string{"budget", budget.Effects, budget.Auras, budget.Keywords, budget.Multiply, budget.Fragments, "gear"}

type price struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Note  string  `json:"note,omitempty"` // the comment after it
}

// newPrice is one you've changed, or one that wasn't there before.
type newPrice struct {
	budget.Price
	Value *float64 `json:"value"`
	Was   *float64 `json:"was"` // when the page read it, or nothing if it's new
}

// priceTrial is what some new prices would do to every card.
type priceTrial struct {
	Problem string            `json:"problem,omitempty"`
	Faces   map[string][]face `json:"faces,omitempty"`
}

// everyPrice is what's in the file, in the same order. It leaves out anything that isn't a plain
// number, because the page couldn't change it.
func everyPrice(files fs.FS) (map[string][]price, error) {
	text, err := fs.ReadFile(files, budget.File)
	if err != nil {
		return nil, err
	}
	all := map[string][]price{}
	for _, group := range priced {
		all[group] = []price{}
		for _, part := range blocksIn(budget.File, string(text), group) {
			all[group] = append(all[group], part.prices()...)
		}
	}
	return all, nil
}

func (b block) prices() []price {
	var all []price
	for _, f := range b.fields {
		if value, err := strconv.ParseFloat(b.value(f.key), 64); err == nil {
			all = append(all, price{f.key, value, b.noteAfter(f)})
		}
	}
	return all
}

// noteAfter is the comment on the same line as a field, if there is one.
func (b block) noteAfter(f field) string {
	line, _, _ := strings.Cut(b.text[f.to:], "\n")
	note, ok := strings.CutPrefix(strings.TrimSpace(line), "--")
	if !ok {
		return ""
	}
	return strings.TrimSpace(note)
}

func (b *builder) tryPrices(all []newPrice) (*priceTrial, error) {
	file, err := b.changePrices(all)
	if err != nil {
		return nil, err
	}
	prices, err := b.load(b.files(), file.files)
	if err != nil {
		return &priceTrial{Problem: err.Error()}, nil
	}
	t := &priceTrial{Faces: map[string][]face{}}
	for _, s := range prices.ScoreAll() {
		t.Faces[string(s.ID)] = facesOf(prices, s.ID)
	}
	return t, nil
}

// savePrices only saves prices that can be read back.
func (b *builder) savePrices(all []newPrice) (*page, error) {
	file, err := b.changePrices(all)
	if err != nil {
		return nil, err
	}
	return b.writeBudget(file)
}

// changePrices applies all the requested prices to the same snapshot.
func (b *builder) changePrices(all []newPrice) (luaEdit, error) {
	return b.editBudget(budget.File, func(text string) (string, error) {
		var err error
		for _, p := range all {
			if text, err = p.put(text); err != nil {
				return "", err
			}
		}
		return text, nil
	})
}

// Keep the budget directory separate from game content. Both Lua files
// affect scoring, so recheck them together even when editing just one.
func (b *builder) editBudget(name string, change func(string) (string, error)) (luaEdit, error) {
	edit, err := beginLua(b.home, path.Dir(name))
	if err != nil {
		return edit, err
	}
	whole, err := fs.ReadFile(edit.files, name)
	if err != nil {
		return edit, err
	}
	text, err := change(string(whole))
	if err == nil {
		edit.set(name, text)
	}
	return edit, err
}

// A broken private deck doesn't prevent editing prices, but an edit to
// the deck file itself must produce a readable deck list.
func (b *builder) writeBudget(edit luaEdit) (*page, error) {
	p, err := b.page(b.files(), edit.files)
	if err != nil {
		return nil, err
	}
	if p.Decks.Problem != "" && edit.files[budget.DecksFile] != edit.before[budget.DecksFile] {
		return nil, errors.New(p.Decks.Problem)
	}
	return p, b.commit(edit)
}

var errPriceMoved = errors.New("has changed in its file since you opened it. Reload the page to get the new one")

// put writes a price in the file.
func (p newPrice) put(text string) (string, error) {
	if p.Value == nil {
		return "", fmt.Errorf("%s needs a number", p.Name)
	}
	if !isWord(p.Name) {
		return "", fmt.Errorf("%q isn't a price name", p.Name)
	}
	part, ok := p.part(text)
	if !ok {
		return "", fmt.Errorf("can't find %s in %s", p.Group, budget.File)
	}
	if !p.fresh(part) {
		return "", fmt.Errorf("%s %w", p.Name, errPriceMoved)
	}
	value := plainNumber(*p.Value)
	var changed string
	if f, ok := part.field(p.Name); ok {
		changed = part.text[:f.valueFrom] + value + part.text[f.valueTo:]
	} else {
		changed = part.withNew(priceKey(p.Name), value)
	}
	return text[:part.from] + changed + text[part.to:], nil
}

// part is where a price is, or where it could go.
func (p newPrice) part(text string) (block, bool) {
	parts := blocksIn(budget.File, text, p.Group)
	if len(parts) == 0 || !slices.Contains(priced, p.Group) {
		return block{}, false
	}
	for _, part := range parts {
		if _, ok := part.field(p.Name); ok {
			return part, true
		}
	}
	return parts[0], true
}

// fresh is whether the file still says what the page read.
func (p newPrice) fresh(part block) bool {
	if p.Was == nil {
		return part.value(p.Name) == ""
	}
	is, err := strconv.ParseFloat(part.value(p.Name), 64)
	return err == nil && is == *p.Was
}

// A real scoring key can also be a Lua keyword (notably the "or"
// choice sign). Keep ordinary identifiers readable and quote the rest.
func priceKey(name string) string {
	switch name {
	case "and", "break", "do", "else", "elseif", "end", "false", "for", "function", "goto", "if", "in", "local", "nil", "not", "or", "repeat", "return", "then", "true", "until", "while":
		return "[" + quote(name) + "]"
	}
	if name[0] >= '0' && name[0] <= '9' {
		return "[" + quote(name) + "]"
	}
	return name
}

// withNew adds a line at the end, so it can't come between another price and its comment.
func (b block) withNew(name, value string) string {
	text := b.text
	if n := len(b.fields); n > 0 {
		if last := b.fields[n-1]; last.valueTo == last.to {
			text = text[:last.to] + "," + text[last.to:]
		}
	}
	return strings.TrimRight(strings.TrimSuffix(text, "}"), " \n") + "\n  " + name + " = " + value + ",\n}"
}

// plainNumber is written the way the file writes them, such as .9 and not 0.9.
func plainNumber(n float64) string {
	text := strconv.FormatFloat(n, 'f', -1, 64)
	if rest, ok := strings.CutPrefix(text, "0."); ok {
		return "." + rest
	}
	return strings.Replace(text, "-0.", "-.", 1)
}
