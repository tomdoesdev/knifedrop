package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"knifedrop/budget"
	"knifedrop/sim"
)

const contentFolder = "assets/content"

// builder reads the files again for every question, so it never misses a change you make in
// your own editor.
type builder struct {
	folder string   // where the cards are
	home   string   // the project's folder, which the prices are in
	played sync.Map // deck trial key to *trial.Result, shared by concurrent previews
}

// page is what the page needs to start.
type page struct {
	Negatives []pickerOption `json:"negatives"`
	Cards     []card         `json:"cards"`

	Deeds     []deedKind                `json:"deeds"`
	Auras     []aura                    `json:"auras"`
	From      []giver                   `json:"from"` // the classes that a new card could be for
	Prices    map[string][]price        `json:"prices"`
	Decks     decksPage                 `json:"decks"`
	Classes   []class                   `json:"classes"`
	Effects   []pickerOption            `json:"effects"` // that could always be true of a class
	Hooks     map[sim.When]sim.HookSpec `json:"hooks"`
	Modifiers []modifierForm            `json:"modifiers"`
	Options   sim.ActionOptions         `json:"options"`
	Keywords  []keyword                 `json:"keywords"`
	Added     string                    `json:"added,omitempty"`
	Needs     string                    `json:"needs,omitempty"` // the picture that a new card should have
	Old       bool                      `json:"old,omitempty"`   // the project's code is newer than this app
}

type card struct {
	Draft  draft    `json:"draft"`
	Locked string   `json:"locked,omitempty"` // why the form can't change it
	When   string   `json:"when"`
	File   string   `json:"file"`
	Lua    string   `json:"lua"`
	Others []string `json:"others"`
	Faces  []face   `json:"faces"` // with 1 star, and then each one after
}

// face is how a card looks and scores.
type face struct {
	Words    sim.Description `json:"words"`
	Critical sim.Description `json:"critical"`
	Aloud    string          `json:"aloud"` // its keywords and words, for a list
	Shape    sim.Shape       `json:"shape"`
	Points   float64         `json:"points"`
	Budget   float64         `json:"budget"`
	Percent  *float64        `json:"percent"` // nothing if it can't be scored
	Geared   *float64        `json:"geared"`  // the same, or if equipment wouldn't add to it
	Verdict  budget.Verdict  `json:"verdict"`
	Note     string          `json:"note"`
	Parts    []budget.Part   `json:"parts"`
	Missing  []budget.Price  `json:"missing,omitempty"` // what needs a price first. A card that's meant to break the budget doesn't
}

// keyword is a tag the card builder can offer.
type keyword struct {
	ID   sim.Keyword `json:"id"`
	Name string      `json:"name"`
	Says string      `json:"says"`
}

func keywords() []keyword {
	var all []keyword
	for _, w := range sim.EveryKeyword() {
		all = append(all, keyword{w, w.Name(), w.Explain()})
	}
	return all
}

type aura struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Says   string `json:"says"`
	Counts bool   `json:"counts"` // it has a number
}

// attempt is what a change would do.
type attempt struct {
	Lua     string `json:"lua"`
	File    string `json:"file"`
	Problem string `json:"problem,omitempty"` // why the game wouldn't take it
	Faces   []face `json:"faces,omitempty"`
}

// edited is a folder with one file changed, but only in memory.
type edited struct {
	fs.FS
	name, text string
}

func (e edited) ReadFile(name string) ([]byte, error) {
	if name == e.name {
		return []byte(e.text), nil
	}
	return fs.ReadFile(e.FS, name)
}

func (b *builder) files() fs.FS  { return os.DirFS(b.folder) }
func (b *builder) prices() fs.FS { return os.DirFS(b.home) }

// load gets the rules and the prices ready.
func (b *builder) load(files, prices fs.FS) (*budget.Prices, error) {
	cat, err := sim.Compile(files)
	if err != nil {
		return nil, err
	}
	return budget.Read(cat, prices, budget.File)
}

func (b *builder) everything() (*page, error) {
	prices, err := b.load(b.files(), b.prices())
	if err != nil {
		return nil, err
	}
	blocks, wrong := findBlocks(b.files(), "card")
	if wrong != nil {
		return nil, wrong
	}
	p := &page{Deeds: deedKinds, Auras: auras(prices.Catalog), From: givers(prices.Catalog), Decks: b.decks(prices), Hooks: hooks, Modifiers: modifiers, Options: sim.CombatOptions(), Keywords: keywords(), Old: isOld(b.prices())}
	p.Prices, err = b.everyPrice()
	p.Classes, wrong = b.classes(prices.Catalog)
	p.Effects = effects(b.files())
	p.Negatives = negativeOptions(prices.Catalog)
	if err := errors.Join(err, wrong); err != nil {
		return nil, err
	}
	for _, s := range prices.ScoreAll() {
		c, ok := blocks[string(s.ID)]
		if !ok {
			return nil, fmt.Errorf("can't find where %s is written", s.ID)
		}
		p.Cards = append(p.Cards, c.card(facesOf(prices, s.ID)))
	}
	return p, nil
}

func (b block) card(faces []face) card {
	c := card{File: b.file, Lua: b.text, When: b.mainField(), Others: b.others(), Faces: faces}
	var err error
	if c.Draft, err = b.draft(); err != nil {
		c.Locked = err.Error()
	}
	c.Draft = c.Draft.neverNull()
	return c
}

// facesOf is how a card looks and scores with each star it can have.
func facesOf(prices *budget.Prices, id sim.CardID) []face {
	var all []face
	for stars := 1; stars <= id.Kind(prices.Catalog).MostStars(); stars++ {
		all = append(all, faceOf(prices.ScoreAt(id, stars)))
	}
	return all
}

func faceOf(s budget.Score) face {
	f := face{
		Words: s.Card.Words(), Aloud: s.Card.Plainly(), Critical: s.Card.Critical, Shape: s.Card.Shape(),
		Points: s.Points, Budget: s.Budget, Verdict: s.Verdict, Note: s.Note(), Parts: s.Parts,
	}
	if s.Verdict == budget.Unknown {
		f.Missing = s.Missing
	}
	if len(s.Missing) > 0 {
		return f
	}
	f.Percent = new(s.Percent(s.Points))
	if s.Hits > 0 {
		f.Geared = new(s.Percent(s.Geared))
	}
	return f
}

func auras(cat *sim.Catalog) []aura {
	var all []aura
	for _, id := range cat.EveryAura() {
		k := id.Kind(cat)
		all = append(all, aura{string(id), k.Name, k.Text, k.Sign(1, sim.Term{}).N > 0})
	}
	return all
}

// errMoved stops the page writing over something it hasn't seen.
var errMoved = errors.New("this card has changed in its file since you opened it. Reload the page to get the new one")

// change works out a card's new Lua, and its whole file.
func (b *builder) change(d draft, was string) (lua string, file edited, err error) {
	blocks, err := findBlocks(b.files(), "card")
	if err != nil {
		return "", edited{}, err
	}
	c, ok := blocks[d.ID]
	if !ok || c.text != was {
		return "", edited{}, errMoved
	}
	if lua, err = c.change(d); err != nil {
		return "", edited{}, err
	}
	file, err = b.edit(c.file, func(text string) (string, error) { return text[:c.from] + lua + text[c.to:], nil })
	return lua, file, err
}

// try does everything but save it. You can try new prices at the same time.
func (b *builder) try(d draft, was string, prices ...newPrice) (*attempt, error) {
	lua, file, err := b.change(d, was)
	if err != nil {
		return nil, err
	}
	return b.judge(d.ID, lua, file.name, file, prices)
}

func (b *builder) tryNew(d draft, from source, prices ...newPrice) (*attempt, error) {
	lua, files, err := b.add(d, from)
	if err != nil {
		return nil, err
	}
	return b.judge(idFor(d.Name), lua, files.Changes[0].File, files.files, prices)
}

// judge is what the game makes of a change.
func (b *builder) judge(id, lua, file string, files fs.FS, changes []newPrice) (*attempt, error) {
	priceFile, err := b.changePrices(changes)
	if err != nil {
		return nil, err
	}
	prices, err := b.load(files, priceFile)
	if err != nil {
		return &attempt{Lua: lua, File: file, Problem: err.Error()}, nil
	}
	return &attempt{Lua: lua, File: file, Faces: facesOf(prices, sim.CardID(id))}, nil
}

func (b *builder) save(d draft, was string) (*page, error) {
	_, file, err := b.change(d, was)
	if err != nil {
		return nil, err
	}
	return b.write(file)
}

func (b *builder) saveNew(d draft, from source) (*page, error) {
	_, files, err := b.add(d, from)
	if err != nil {
		return nil, err
	}
	if _, err := b.load(files.files, b.prices()); err != nil {
		return nil, err
	}
	p, err := b.writeAll(files)
	if err != nil {
		return nil, err
	}
	p.Added = idFor(d.Name)
	p.Needs = picture(p.Added)
	return p, nil
}

// write only saves something the game can load. Then it reads everything again.
func (b *builder) write(file edited) (*page, error) {
	if _, err := b.load(file, b.prices()); err != nil {
		return nil, err
	}
	if err := replace(filepath.Join(b.folder, filepath.FromSlash(file.name)), file.text); err != nil {
		return nil, err
	}
	return b.everything()
}

// replace writes a new file next to the old one and then swaps them, so stopping halfway can't
// leave you with half a file.
func replace(name, text string) error {
	if err := os.WriteFile(name+".new", []byte(text), 0o644); err != nil {
		return fmt.Errorf("saving: %w", err)
	}
	if err := os.Rename(name+".new", name); err != nil {
		return fmt.Errorf("saving: %w", err)
	}
	return nil
}
