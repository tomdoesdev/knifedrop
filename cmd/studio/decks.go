package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing/fstest"

	"knifedrop/internal/budget"
	"knifedrop/internal/trial"
	"knifedrop/sim"
)

// The page can put decks together, score them, and play test fights with them. Your own are
// saved in internal/budget/decks.lua, and aren't in the game until you export them. That makes one
// the deck that its class starts with.

// decksPage is what the Decks tab needs to start.
type decksPage struct {
	Problem  string                           `json:"problem,omitempty"` // why decks.lua can't be read
	Rules    budget.Rules                     `json:"rules"`
	Fights   []string                         `json:"fights"`
	Game     []scored                         `json:"game"`
	Mine     []scored                         `json:"mine"`
	Defaults map[sim.AdventurerID]sim.ClassID `json:"defaults"`
	Who      []pickerOption                   `json:"who"`
	Classes  []pickerOption                   `json:"classes"`
	Starters []sim.CardID                     `json:"starters"` // cards a new class may start with
	Names    map[sim.CardID]string            `json:"names"`    // of every card, even ones that you can only earn
}

// scored is a deck, and only enough about it for a list.
type scored struct {
	budget.Deck
	Percent *float64       `json:"percent"`
	Verdict budget.Verdict `json:"verdict"`
	Was     string         `json:"was,omitempty"` // original Lua of an editable private deck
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

// decks still has the game's own if there's something wrong with yours.
func decks(prices *budget.Prices, files fs.FS) decksPage {
	p := decksPage{Mine: []scored{}, Names: map[sim.CardID]string{}, Starters: prices.Catalog.StartingCards()}
	for _, id := range prices.Catalog.EveryCard() {
		p.Names[id] = id.Kind(prices.Catalog).Name
	}
	for _, c := range prices.Catalog.Classes() {
		p.Classes = append(p.Classes, classOption(c))
	}
	p.Defaults = map[sim.AdventurerID]sim.ClassID{}
	for _, who := range prices.Catalog.Adventurers() {
		p.Defaults[who.ID] = who.Class
		p.Who = append(p.Who, adventurerOption(who))
	}
	file, originals, err := privateDecks(prices.Catalog, files)
	if err != nil {
		p.Problem, file = err.Error(), &budget.Decks{}
	}
	p.Rules = file.Rules
	score := func(d budget.Deck) scored {
		s := prices.ScoreDeck(d, file.Rules)
		return scored{Deck: d, Percent: s.Percent, Verdict: s.Verdict}
	}
	for _, d := range gameDecks(prices.Catalog) {
		p.Game = append(p.Game, score(d))
	}
	for _, d := range file.Decks {
		mine := score(d)
		mine.Was = originals[d.Name]
		p.Mine = append(p.Mine, mine)
	}
	for _, f := range file.Fights {
		p.Fights = append(p.Fights, f.Name)
	}
	return p
}

// Read the deck list and its editable blocks from the same bytes. A deck
// with the same name may have changed since it was opened in the builder.
func privateDecks(cat *sim.Catalog, files fs.FS) (*budget.Decks, map[string]string, error) {
	data, err := fs.ReadFile(files, budget.DecksFile)
	if err != nil {
		return nil, nil, err
	}
	file, err := budget.ReadDecks(cat, fstest.MapFS{budget.DecksFile: {Data: data}}, budget.DecksFile)
	originals := map[string]string{}
	for _, d := range blocksIn(budget.DecksFile, string(data), "deck") {
		originals[unquoted(d.value("name"))] = d.text
	}
	return file, originals, err
}

// gameDecks is what each class starts with, for whoever starts as one.
func gameDecks(cat *sim.Catalog) []budget.Deck {
	var all []budget.Deck
	for _, c := range cat.Classes() {
		if len(c.Deck) > 0 {
			all = append(all, budget.Deck{Name: c.Name, Adventurer: whoIs(cat, c.ID), Class: c.ID, Cards: c.Deck})
		}
	}
	return all
}

// whoIs is who starts as a class, or the first adventurer if nobody does.
func whoIs(cat *sim.Catalog, id sim.ClassID) sim.AdventurerID {
	all := cat.Adventurers()
	return all[max(0, slices.IndexFunc(all, func(a sim.Adventurer) bool { return a.Class == id }))].ID
}

// ready loads everything a deck needs, and checks it.
func (b *builder) ready(files fs.FS, d budget.Deck) (*budget.Prices, *budget.Decks, error) {
	prices, err := b.load(files, b.prices())
	if err != nil {
		return nil, nil, err
	}
	file, err := budget.ReadDecks(prices.Catalog, b.prices(), budget.DecksFile)
	return prices, file, errors.Join(err, d.Check(prices.Catalog))
}

// tryDeck scores a deck. If you've changed it, was is what it started as.
func (b *builder) tryDeck(d, was budget.Deck) (*deckTrial, error) {
	prices, file, err := b.ready(b.files(), d)
	if err != nil {
		return nil, err
	}
	t := &deckTrial{DeckScore: prices.ScoreDeck(d, file.Rules), More: map[sim.CardID]*budget.Shift{}}
	if len(was.Cards) > 0 {
		t.Before, t.Since = new(prices.ScoreDeck(was, file.Rules)), prices.Since(was, d)
	}
	for _, id := range prices.Catalog.EveryCard() {
		if budget.Counts(id.Kind(prices.Catalog)) {
			t.More[id] = prices.More(d, id)
		}
	}
	return t, nil
}

// fightWith plays the same fights with 2 decks.
func (b *builder) fightWith(d, other budget.Deck) (*deckFights, error) {
	prices, file, err := b.ready(b.files(), d)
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
	d.Class = d.EffectiveClass(prices.Catalog)
	text, err := fs.ReadFile(b.prices(), budget.File)
	if err != nil {
		return nil, err
	}
	key, err := json.Marshal([]any{prices.Catalog.Version(), string(text), file.Fights, d})
	if err != nil {
		return nil, err
	}
	if r, ok := b.played.Load(string(key)); ok {
		return r.(*trial.Result), nil
	}
	r, err := trial.Play(d, file.Fights, prices)
	if err != nil {
		return nil, err
	}
	// The simulation can run concurrently with other previews. Publish
	// only completed results and share one result for identical requests.
	result, _ := b.played.LoadOrStore(string(key), r)
	return result.(*trial.Result), nil
}

// saveDeck writes one of yours. A new deck has no previous Lua.
func (b *builder) saveDeck(d budget.Deck, was string) (*page, error) {
	return b.changeDecks(func(text string) (string, error) {
		if was == "" {
			return strings.TrimRight(text, "\n") + "\n\n" + deckLua(d) + "\n", nil
		}
		old, err := priorDeck(text, was)
		return text[:old.from] + deckLua(d) + text[old.to:], err
	})
}

func (b *builder) removeDeck(was string) (*page, error) {
	return b.changeDecks(func(text string) (string, error) {
		old, err := priorDeck(text, was)
		return strings.TrimRight(text[:old.from], "\n") + "\n" + strings.TrimPrefix(text[old.to:], "\n"), err
	})
}

func priorDeck(text, was string) (block, error) {
	for _, d := range blocksIn(budget.DecksFile, text, "deck") {
		if d.text == was {
			return d, nil
		}
	}
	return block{}, errMoved
}

// changeDecks only saves a file that can be read back.
func (b *builder) changeDecks(change func(string) (string, error)) (*page, error) {
	edit, err := b.editBudget(budget.DecksFile, change)
	if err != nil {
		return nil, err
	}
	return b.writeBudget(edit)
}

func deckLua(d budget.Deck) string {
	class := ""
	if d.Class != "" {
		class = " class = " + quote(string(d.Class)) + ","
	}
	return fmt.Sprintf("deck {\n  name = %s, adventurer = %s,%s\n  cards = %s,\n}",
		quote(d.Name), quote(string(d.Adventurer)), class, quoteAll(d.Cards))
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
