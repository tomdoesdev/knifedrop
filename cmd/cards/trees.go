package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"knifedrop/budget"
	"knifedrop/sim"
)

// The page changes a whole tree at once. The game won't load a talent that nothing leads to, or
// a path that doesn't go anywhere, so one talent often can't change by itself.

// tree is one of them as it's saved.
type tree struct {
	Draft   treeDraft         `json:"draft"`
	Files   map[string]string `json:"files"`   // where each talent is
	Others  map[string]string `json:"others"`  // the parts of a talent that the form leaves alone
	Decks   map[string]rated  `json:"decks"`   // what each keystone starts you with
	Prices  map[string]int    `json:"prices"`  // in memories, for each tier
	Was     string            `json:"was"`     // all of its Lua, to see if it's changed since
	Says    map[string]string `json:"says"`    // what each talent does, in the game's words
	Starter []sim.CardID      `json:"starter"` // the cards a keystone can swap or take out
}

type rated struct {
	Cards   int            `json:"cards"`
	Percent *float64       `json:"percent"`
	Verdict budget.Verdict `json:"verdict"`
}

type treeDraft struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Text      string        `json:"text"`
	Keystones []string      `json:"keystones"`
	Minors    []string      `json:"minors"`
	Talents   []talentDraft `json:"talents"`
	Effects   []effectDraft `json:"effects"` // only ones that are new, or that you've changed
}

// talentDraft is the part of a talent that the form can change.
type talentDraft struct {
	ID        string              `json:"id"` // for a new one, whatever the page calls it until it's saved
	Name      string              `json:"name"`
	New       bool                `json:"new,omitempty"`
	Cards     []string            `json:"cards"`
	Loses     []string            `json:"loses"`
	Swaps     []pair              `json:"swaps"`
	Replace   string              `json:"replace"`
	Effects   []strength          `json:"effects"`
	Majors    []string            `json:"majors"`
	Paths     map[string][]string `json:"paths"`
	elsewhere []string
}

type pair struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type strength struct {
	ID string `json:"id"`
	N  int    `json:"n"` // 0 if it doesn't have one
}

func (b *builder) trees(prices *budget.Prices) ([]tree, error) {
	talents, wrong := findBlocks(b.files(), "talent")
	trees, worse := findBlocks(b.files(), "tree")
	if err := errors.Join(wrong, worse); err != nil {
		return nil, err
	}
	rules := budget.Rules{}
	if file, err := b.decksFile(); err == nil {
		rules = file.Rules
	}
	var all []tree
	for _, t := range sim.Trees() {
		one, err := readTree(t, trees[string(t.ID)], talents)
		if err != nil {
			return nil, err
		}
		one.Decks = rate(t.ID, t.Keystones, prices, rules)
		all = append(all, one)
	}
	return all, nil
}

func readTree(t sim.Tree, written block, talents map[string]block) (tree, error) {
	one := tree{
		Draft:   treeDraft{ID: string(t.ID), Name: t.Name, Text: t.Text, Keystones: plain(t.Keystones), Minors: plain(t.Minors), Effects: []effectDraft{}},
		Files:   map[string]string{"": written.file}, // a new talent goes there if there is nowhere better
		Others:  map[string]string{},
		Says:    map[string]string{},
		Prices:  map[string]int{},
		Was:     written.text,
		Starter: sim.StartingDeck(),
	}
	for _, tier := range sim.Tiers {
		one.Prices[string(tier)] = tier.Price()
	}
	for _, id := range t.Talents() {
		b := talents[string(id)]
		d, err := b.talent(id.Kind())
		if err != nil {
			return tree{}, err
		}
		one.Draft.Talents = append(one.Draft.Talents, d)
		one.Files[d.ID], one.Says[d.ID] = b.file, id.Kind().Text
		if len(d.elsewhere) > 0 {
			one.Others[d.ID] = joined(d.elsewhere)
		}
		one.Was += "\n" + b.text
	}
	return one, nil
}

// rate scores the deck you start with, for each keystone.
func rate(tree sim.TreeID, keystones []sim.TalentID, prices *budget.Prices, rules budget.Rules) map[string]rated {
	all := map[string]rated{}
	who := max(0, slices.IndexFunc(sim.Adventurers(), func(a sim.Adventurer) bool { return a.Tree == tree }))
	for _, id := range keystones {
		d := budget.Deck{Name: "A deck", Adventurer: sim.Adventurers()[who].ID, Talents: []sim.TalentID{id}, Cards: deal([]sim.TalentID{id})}
		s := prices.ScoreDeck(d, rules)
		all[string(id)] = rated{len(d.Cards), s.Percent, s.Verdict}
	}
	return all
}

// treeTrial is what the game makes of a tree you've changed.
type treeTrial struct {
	layers
	Problem string            `json:"problem,omitempty"`
	Says    map[string]string `json:"says"` // by what the page calls each talent
	Decks   map[string]rated  `json:"decks"`
	named   names
}

func (b *builder) tryTree(d treeDraft, was string) (*treeTrial, error) {
	t, err := b.changeTree(d, was)
	if err != nil {
		return nil, err
	}
	prices, err := b.load(t.files, b.prices())
	if err != nil {
		t.Problem = err.Error()
		return t, nil
	}
	rules := budget.Rules{}
	if file, err := b.decksFile(); err == nil {
		rules = file.Rules
	}
	saved := t.named.apply(d)
	decks := rate(sim.TreeID(d.ID), ids[sim.TalentID](saved.Keystones), prices, rules)
	for i, k := range d.Keystones {
		t.Decks[k] = decks[saved.Keystones[i]]
	}
	for i, one := range d.Talents {
		t.Says[one.ID] = sim.TalentID(saved.Talents[i].ID).Kind().Text
	}
	return t, nil
}

// saveTree only saves something that the game can load.
func (b *builder) saveTree(d treeDraft, was string) (*page, error) {
	t, err := b.tryTree(d, was)
	if err != nil {
		return nil, err
	}
	if t.Problem != "" {
		return nil, errors.New(t.Problem)
	}
	return b.writeAll(t.layers)
}

var errTreeMoved = errors.New("this tree has changed in its files since you opened it. Reload the page to get the new one")

// changeTree works out every line that would change.
func (b *builder) changeTree(d treeDraft, was string) (*treeTrial, error) {
	prices, err := b.load(b.files(), b.prices())
	if err != nil {
		return nil, err
	}
	all, err := b.trees(prices)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(all, func(t tree) bool { return t.Draft.ID == d.ID })
	if i < 0 || all[i].Was != was {
		return nil, errTreeMoved
	}
	named, err := b.nameNew(d)
	if err != nil {
		return nil, err
	}
	d = named.apply(d).tidy()
	if err := d.check(); err != nil {
		return nil, err
	}
	t := &treeTrial{layers: b.unchanged(), Says: map[string]string{}, Decks: map[string]rated{}, named: named}
	before := all[i]
	gone := untaught(before.Draft, d)
	if err := errors.Join(t.writeTalents(before, d), t.writeEffects(before, d), t.writeTree(before.Draft, d)); err != nil {
		return nil, err
	}
	return t, t.offer(b.hidden(gone))
}

// untaught is every card that only this tree gave you, and won't any more.
func untaught(was, is treeDraft) []sim.CardID {
	taken := earned()
	for _, t := range sim.Trees() {
		if string(t.ID) != is.ID {
			for _, id := range t.Talents() {
				taken = append(taken, teaches(id.Kind())...)
			}
		}
	}
	taken = append(append(taken, teaches(sim.BareHands.Kind())...), is.teaches()...)
	gone := slices.DeleteFunc(was.teaches(), func(id sim.CardID) bool { return slices.Contains(taken, id) })
	slices.Sort(gone)
	return slices.Compact(gone)
}

func (d treeDraft) teaches() []sim.CardID {
	var all []sim.CardID
	for _, t := range d.Talents {
		all = append(all, ids[sim.CardID](t.Cards)...)
		for _, s := range t.Swaps {
			all = append(all, sim.CardID(s.To))
		}
		if t.Replace != "" {
			all = append(all, sim.CardID(t.Replace))
		}
	}
	return all
}

// tidy takes out what a major led to, if a keystone doesn't lead to that major any more.
func (d treeDraft) tidy() treeDraft {
	d.Talents = each(d.Talents, func(t talentDraft) talentDraft {
		reached := slices.Clone(t.Majors)
		for _, id := range t.Majors {
			reached = append(reached, t.Paths[id]...)
		}
		maps.DeleteFunc(t.Paths, func(from string, to []string) bool { return len(to) == 0 || !slices.Contains(reached, from) })
		return t
	})
	return d
}

// check makes sure every ID is only a word, because they're written into code.
func (d treeDraft) check() error {
	all := slices.Concat(d.Keystones, d.Minors)
	for _, t := range d.Talents {
		all = append(append(all, t.ID), slices.Collect(maps.Keys(t.Paths))...)
		for _, s := range t.Swaps {
			all = append(all, s.From)
		}
		for _, e := range t.Effects {
			all = append(all, e.ID)
		}
	}
	if i := slices.IndexFunc(all, func(id string) bool { return !isWord(id) }); i >= 0 {
		return fmt.Errorf("%q can't be an ID", all[i])
	}
	return d.checkSwaps()
}

func (d treeDraft) checkSwaps() error {
	for _, t := range d.Talents {
		for _, s := range t.Swaps {
			if s.To == "" {
				return fmt.Errorf("choose what %s should become", sim.CardID(s.From).Kind().Name)
			}
		}
	}
	return nil
}

func (t *layers) writeTree(was, is treeDraft) error {
	_, err := t.rewrite("tree", is.ID, func(b block) (string, error) {
		text := changed(b.text, "name", quote(was.Name), quote(is.Name), "id", " ")
		text = changed(text, "text", quote(was.Text), quote(is.Text), "name", " ")
		text = changed(text, "keystones", listed(was.Keystones), listed(is.Keystones), "text", "\n  ")
		return changed(text, "minors", listed(was.Minors), listed(is.Minors), "keystones", "\n  "), nil
	})
	return err
}

func (t *layers) writeEffects(before tree, d treeDraft) error {
	for _, e := range d.Effects {
		write := t.writeEffect
		if e.Was == "" {
			write = func(e effectDraft) error { return t.addEffect(before, d, e) }
		}
		if err := write(e); err != nil {
			return err
		}
	}
	return nil
}

// addEffect puts a new one in the same file as the first talent that has it.
func (t *layers) addEffect(before tree, d treeDraft, e effectDraft) error {
	i := slices.IndexFunc(d.Talents, func(one talentDraft) bool {
		return slices.ContainsFunc(one.Effects, func(s strength) bool { return s.ID == e.ID })
	})
	if i < 0 {
		return nil // you took it out again
	}
	lua, err := e.newLua()
	if err != nil {
		return err
	}
	return t.add(before.fileFor(d, d.Talents[i]), lua)
}

func (t *layers) writeEffect(e effectDraft) error {
	_, err := t.rewrite("effect", e.ID, func(b block) (string, error) {
		if b.text != e.Was {
			return "", errTreeMoved
		}
		return b.changeEffect(e)
	})
	return err
}

// plain is a list of IDs as text, and never null as JSON.
func plain[ID ~string](all []ID) []string {
	list := make([]string, 0, len(all))
	for _, id := range all {
		list = append(list, string(id))
	}
	return list
}

func ids[ID ~string](all []string) []ID {
	var list []ID
	for _, id := range all {
		list = append(list, ID(id))
	}
	return list
}
