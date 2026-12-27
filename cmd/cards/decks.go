package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"knifedrop/budget"
	"knifedrop/sim"
	"knifedrop/trial"
)

// The page can put decks together, score them, and play test fights with them. Your own are
// saved in cmd/budget/decks.lua, and aren't in the game. The only one that you can change in the
// game is bare hands, because talents make all the others out of it.

// decksPage is what the Decks tab needs to start.
type decksPage struct {
	Problem string                `json:"problem,omitempty"` // why decks.lua can't be read
	Rules   budget.Rules          `json:"rules"`
	Fights  []string              `json:"fights"`
	Game    []scored              `json:"game"`
	Mine    []scored              `json:"mine"`
	Who     []named               `json:"who"`
	Talents []talent              `json:"talents"`
	Names   map[sim.CardID]string `json:"names"` // of every card, even ones that you can only earn
}

// scored is a deck, and only enough about it for a list.
type scored struct {
	budget.Deck
	Percent *float64       `json:"percent"`
	Verdict budget.Verdict `json:"verdict"`
}

type named struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type talent struct {
	giver
	Says string `json:"says"`
}

// deckTrial is what a deck scores, and what 1 more of any card would do.
type deckTrial struct {
	budget.DeckScore
	More   map[sim.CardID]*budget.Shift `json:"more"`
	Before *budget.DeckScore            `json:"before"` // what it was before you changed it, or nothing if it's new
	Since  *budget.Shift                `json:"since"`  // and what your changes did
}

// deckFights is how a deck did in the test fights, next to another one.
type deckFights struct {
	Result  *trial.Result    `json:"result"`
	Against *trial.Result    `json:"against"`
	Saves   trial.Difference `json:"saves"`
}

func (b *builder) decksFile() (*budget.Decks, error) {
	return budget.ReadDecks(b.prices(), budget.DecksFile)
}

// decks still has the game's own if there's something wrong with yours.
func (b *builder) decks(prices *budget.Prices) decksPage {
	p := decksPage{Mine: []scored{}, Talents: everyTalent(), Names: map[sim.CardID]string{}}
	for _, id := range sim.EveryCard() {
		p.Names[id] = id.Kind().Name
	}
	for _, who := range sim.Adventurers() {
		p.Who = append(p.Who, named{string(who.ID), who.Name})
	}
	file, err := b.decksFile()
	if err != nil {
		p.Problem, file = err.Error(), &budget.Decks{}
	}
	p.Rules = file.Rules
	score := func(d budget.Deck) scored {
		d.Talents = append([]sim.TalentID{}, d.Talents...) // never null as JSON
		s := prices.ScoreDeck(d, file.Rules)
		return scored{d, s.Percent, s.Verdict}
	}
	for _, d := range gameDecks() {
		p.Game = append(p.Game, score(d))
	}
	for _, d := range file.Decks {
		p.Mine = append(p.Mine, score(d))
	}
	for _, f := range file.Fights {
		p.Fights = append(p.Fights, f.Name)
	}
	return p
}

// gameDecks is what you fight with before you choose a keystone, and with each one.
func gameDecks() []budget.Deck {
	first := sim.Adventurers()[0].ID
	all := []budget.Deck{{Name: sim.BareHands.Kind().Name, Adventurer: first, Cards: sim.StartingDeck()}}
	for _, who := range sim.Adventurers() {
		for _, id := range who.Tree.Kind().Keystones {
			talents := []sim.TalentID{id}
			all = append(all, budget.Deck{Name: id.Kind().Name, Adventurer: who.ID, Talents: talents, Cards: deal(talents)})
		}
	}
	return all
}

// deal is the deck that some talents give you, starting from bare hands. A keystone has to come
// before the majors that change its cards.
func deal(talents []sim.TalentID) []sim.CardID {
	order := slices.Clone(talents)
	slices.SortStableFunc(order, func(a, b sim.TalentID) int {
		return cmp.Compare(slices.Index(sim.Tiers, a.Kind().Tier), slices.Index(sim.Tiers, b.Kind().Tier))
	})
	return sim.Setup{Talents: append([]sim.TalentID{sim.BareHands}, order...)}.Dealt()
}

func everyTalent() []talent {
	var all []talent
	for _, tree := range sim.Trees() {
		for _, id := range tree.Talents() {
			t := id.Kind()
			all = append(all, talent{giver{string(id), t.Name, string(t.Tier), tree.Name}, t.Text})
		}
	}
	return all
}

// dealt is for when you choose other talents.
func (b *builder) dealt(d budget.Deck) ([]sim.CardID, error) {
	if _, err := b.load(b.files(), b.prices()); err != nil {
		return nil, err
	}
	for _, id := range d.Talents {
		if !id.Known() {
			return nil, fmt.Errorf("there's no talent called %q", id)
		}
	}
	return deal(d.Talents), nil
}

// ready loads everything a deck needs, and checks it.
func (b *builder) ready(d budget.Deck) (*budget.Prices, *budget.Decks, error) {
	prices, err := b.load(b.files(), b.prices())
	if err != nil {
		return nil, nil, err
	}
	file, err := b.decksFile()
	return prices, file, errors.Join(err, d.Check())
}

// tryDeck scores a deck. If you've changed it, was is what it started as.
func (b *builder) tryDeck(d, was budget.Deck) (*deckTrial, error) {
	prices, file, err := b.ready(d)
	if err != nil {
		return nil, err
	}
	t := &deckTrial{DeckScore: prices.ScoreDeck(d, file.Rules), More: map[sim.CardID]*budget.Shift{}}
	if len(was.Cards) > 0 {
		t.Before, t.Since = new(prices.ScoreDeck(was, file.Rules)), prices.Since(was, d)
	}
	for _, id := range sim.EveryCard() {
		if budget.Counts(id.Kind()) {
			t.More[id] = prices.More(d, id)
		}
	}
	return t, nil
}

// fightWith plays the same fights with 2 decks.
func (b *builder) fightWith(d, other budget.Deck) (*deckFights, error) {
	prices, file, err := b.ready(d)
	if err != nil {
		return nil, err
	}
	mine, err := b.play(d, file, prices)
	if err != nil {
		return nil, err
	}
	theirs, err := b.play(other, file, prices)
	if err != nil {
		return nil, err
	}
	return &deckFights{mine, theirs, mine.Against(theirs)}, nil
}

// play remembers what it's played, until something that could change it does.
func (b *builder) play(d budget.Deck, file *budget.Decks, prices *budget.Prices) (*trial.Result, error) {
	d.Name = "a deck" // calling it something else doesn't change how it does
	text, err := fs.ReadFile(b.prices(), budget.File)
	if err != nil {
		return nil, err
	}
	key, err := json.Marshal([]any{sim.ContentVersion, string(text), file.Fights, d})
	if err != nil {
		return nil, err
	}
	if r, ok := b.played[string(key)]; ok {
		return r, nil
	}
	r, err := trial.Play(d, file.Fights, prices)
	if err != nil {
		return nil, err
	}
	if b.played == nil {
		b.played = map[string]*trial.Result{}
	}
	b.played[string(key)] = r
	return r, nil
}

// saveDeck writes one of yours. Was is what it used to be called, or nothing if it's new.
func (b *builder) saveDeck(d budget.Deck, was string) (*page, error) {
	if err := d.Check(); err != nil {
		return nil, err
	}
	return b.changeDecks(func(text string) (string, error) {
		if was == "" {
			return strings.TrimRight(text, "\n") + "\n\n" + deckLua(d) + "\n", nil
		}
		old, err := deckCalled(text, was)
		return text[:old.from] + deckLua(d) + text[old.to:], err
	})
}

func (b *builder) removeDeck(name string) (*page, error) {
	return b.changeDecks(func(text string) (string, error) {
		old, err := deckCalled(text, name)
		return strings.TrimRight(text[:old.from], "\n") + "\n" + strings.TrimPrefix(text[old.to:], "\n"), err
	})
}

func deckCalled(text, name string) (block, error) {
	for _, d := range blocksIn(budget.DecksFile, text, "deck") {
		if unquoted(d.value("name")) == name {
			return d, nil
		}
	}
	return block{}, fmt.Errorf("can't find a deck called %q in %s. Reload the page to see what's there", name, budget.DecksFile)
}

// changeDecks only saves a file that can be read back.
func (b *builder) changeDecks(change func(string) (string, error)) (*page, error) {
	whole, err := fs.ReadFile(b.prices(), budget.DecksFile)
	if err != nil {
		return nil, err
	}
	text, err := change(string(whole))
	if err != nil {
		return nil, err
	}
	if _, err := b.load(b.files(), b.prices()); err != nil {
		return nil, err
	}
	if _, err := budget.ReadDecks(edited{b.prices(), budget.DecksFile, text}, budget.DecksFile); err != nil {
		return nil, err
	}
	if err := replace(filepath.Join(b.home, filepath.FromSlash(budget.DecksFile)), text); err != nil {
		return nil, err
	}
	return b.everything()
}

func deckLua(d budget.Deck) string {
	return fmt.Sprintf("deck {\n  name = %s, adventurer = %s, talents = %s,\n  cards = %s,\n}",
		quote(d.Name), quote(string(d.Adventurer)), quoteAll(d.Talents), quoteAll(d.Cards))
}

func quoteAll[ID ~string](ids []ID) string {
	if len(ids) == 0 {
		return "{}"
	}
	var all []string
	for _, id := range ids {
		all = append(all, quote(string(id)))
	}
	return "{ " + strings.Join(all, ", ") + " }"
}
