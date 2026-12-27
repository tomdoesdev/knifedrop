package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"knifedrop/budget"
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
func (b *builder) everyPrice() (map[string][]price, error) {
	text, err := fs.ReadFile(b.prices(), budget.File)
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
	prices, err := b.load(b.files(), file)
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
	if _, err := b.load(b.files(), file); err != nil {
		return nil, err
	}
	if err := replace(filepath.Join(b.home, filepath.FromSlash(file.name)), file.text); err != nil {
		return nil, err
	}
	return b.everything()
}

// changePrices works out the whole file, but only in memory.
func (b *builder) changePrices(all []newPrice) (edited, error) {
	whole, err := fs.ReadFile(b.prices(), budget.File)
	if err != nil {
		return edited{}, err
	}
	text := string(whole)
	for _, p := range all {
		if text, err = p.put(text); err != nil {
			return edited{}, err
		}
	}
	return edited{b.prices(), budget.File, text}, nil
}

var errPriceMoved = errors.New("has changed in its file since you opened it. Reload the page to get the new one")

// put writes a price in the file.
func (p newPrice) put(text string) (string, error) {
	if p.Value == nil {
		return "", fmt.Errorf("%s needs a number", p.Name)
	}
	part, ok := p.part(text)
	if !ok {
		return "", fmt.Errorf("can't find %s in %s", p.Group, budget.File)
	}
	if !p.fresh(part) {
		return "", fmt.Errorf("%s %w", p.Name, errPriceMoved)
	}
	value := plainNumber(*p.Value)
	changed := part.withNew(p.Name, value)
	if f, ok := part.field(p.Name); ok {
		changed = part.text[:f.valueFrom] + value + part.text[f.valueTo:]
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

// withNew adds a line at the end, so it can't come between another price and its comment.
func (b block) withNew(name, value string) string {
	text := b.text
	if n := len(b.fields); n > 0 {
		if last := b.fields[n-1]; !strings.HasSuffix(text[:last.to], ",") {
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
