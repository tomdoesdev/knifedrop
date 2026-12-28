package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"knifedrop/look"
	"knifedrop/sim"
)

// How things look is kept away from the rules, in assets/look/moves. So it has its own questions, and a
// mistake there never stops the cards from loading.

// lookFiles is where a new look goes, for each kind of thing that can have one.
var lookFiles = map[string]string{look.Cards: "moves/cards.lua", worn: "moves/auras.lua"}

const worn = "aura" // or a memory fragment

// looksPage is everything there is to choose from, and what's been chosen.
type looksPage struct {
	Movements []moveOption                 `json:"movements"`
	Effects   []effectOption               `json:"effects"`
	Usual     look.Usual                   `json:"usual"`
	People    []grouped                    `json:"people"` // who can show you a movement
	Styles    map[string]map[string]styled `json:"styles"` // by kind, and then ID. Anything that isn't here is as usual
}

// grouped is under a heading in a list.
type grouped struct {
	pickerOption
	Group string `json:"group"`
}

type moveOption struct {
	grouped
	look.Shows
}

type effectOption struct {
	pickerOption
	Reach look.Reach `json:"reach"`
}

// styled is how one thing looks. A card has the first four, and an aura has the rest.
type styled struct {
	Moves   []string `json:"moves,omitempty"`
	Target  string   `json:"target,omitempty"`
	Self    string   `json:"self,omitempty"`
	Between string   `json:"between,omitempty"`
	Lasts   string   `json:"lasts,omitempty"`
	Gained  string   `json:"gained,omitempty"`
	Hurts   string   `json:"hurts,omitempty"`
}

// words is every setting as it's written in Lua, in order. It's empty if it isn't set.
func (s styled) words() [][2]string {
	moves := ""
	if len(s.Moves) > 0 {
		moves = quoteAll(s.Moves)
	}
	return [][2]string{
		{"moves", moves}, {"target", quote(s.Target)}, {"self", quote(s.Self)}, {"between", quote(s.Between)},
		{"lasts", quote(s.Lasts)}, {"gained", quote(s.Gained)}, {"hurts", quote(s.Hurts)},
	}
}

func (s styled) same(other styled) bool { return slices.Equal(s.words(), other.words()) }

// lookChange is one thing that should look different.
type lookChange struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Was  styled `json:"was"` // when the page read it
	Now  styled `json:"now"`
}

func (b *builder) lookFiles() fs.FS { return os.DirFS(filepath.Join(b.home, pictures)) }

func (b *builder) looks() (*looksPage, error) {
	cat, err := sim.Compile(b.files())
	if err != nil {
		return nil, err
	}
	l, err := look.Load(b.lookFiles())
	if err != nil {
		return nil, err
	}
	return showLooks(cat, l), nil
}

// showLooks builds the page from the same definitions that passed validation.
func showLooks(cat *sim.Catalog, l *look.Look) *looksPage {
	return &looksPage{Movements: moveOptions(l), Effects: effectOptions(l), Usual: l.Usual(), People: people(cat, l), Styles: styles(l)}
}

func moveOptions(l *look.Look) []moveOption {
	var all []moveOption
	for _, m := range l.Movements() {
		all = append(all, moveOption{grouped{pickerOption{m.ID, m.Name, m.Says}, m.Group}, m.Shows})
	}
	slices.SortFunc(all, func(a, b moveOption) int {
		return strings.Compare(a.Group+" "+a.Name, b.Group+" "+b.Name)
	})
	return all
}

func effectOptions(l *look.Look) []effectOption {
	var all []effectOption
	for _, e := range l.Effects() {
		all = append(all, effectOption{pickerOption{e.ID, e.Name, e.Says}, e.Reach()})
	}
	return all
}

func people(cat *sim.Catalog, l *look.Look) []grouped {
	var all []grouped
	add := func(id, name, group string) {
		if _, err := l.Puppet(id); err == nil {
			all = append(all, grouped{pickerOption{ID: id, Name: name}, group})
		}
	}
	for _, a := range cat.Adventurers() {
		add(string(a.ID), a.Name, "Adventurers")
	}
	for _, id := range cat.EveryEnemy() {
		add(string(id), id.Name(cat), "Enemies")
	}
	return all
}

func styles(l *look.Look) map[string]map[string]styled {
	cards, auras := map[string]styled{}, map[string]styled{}
	for id, a := range l.Acts(look.Cards) {
		cards[id] = styled{Moves: a.Moves, Target: a.Target, Self: a.Self, Between: a.Between}
	}
	for id, w := range l.Worn() {
		auras[id] = styled{Lasts: w.Lasts, Gained: w.Gained, Hurts: w.Hurts}
	}
	return map[string]map[string]styled{look.Cards: cards, worn: auras}
}

var errLookMoved = errors.New("how this looks has changed in its file since you opened it. Reload the page to get the new one")

// saveLook only writes something that the game can load.
func (b *builder) saveLook(c lookChange) (*looksPage, error) {
	cat, err := sim.Compile(b.files())
	if err != nil {
		return nil, err
	}
	if !canLook(cat, c) {
		return nil, fmt.Errorf("there's no %s called %q", c.Kind, c.ID)
	}
	edit, err := b.motionDraft()
	if err != nil {
		return nil, err
	}
	if err := edit.restyle(c); err != nil {
		return nil, err
	}
	next, err := look.Load(edit)
	if err != nil {
		return nil, err
	}
	if err := b.commit(edit); err != nil {
		return nil, err
	}
	return showLooks(cat, next), nil
}

func canLook(cat *sim.Catalog, c lookChange) bool {
	return c.Kind == look.Cards && sim.CardID(c.ID).Known(cat) || c.Kind == worn && sim.AuraID(c.ID).Known(cat)
}

func (b *builder) motionDraft() (luaEdit, error) {
	return beginLua(filepath.Join(b.home, pictures), "moves")
}

// restyle edits the same Lua that supplied the original animation settings.
func (e luaEdit) restyle(c lookChange) error {
	now, err := look.Load(e)
	if err != nil {
		return err
	}
	if !styles(now)[c.Kind][c.ID].same(c.Was) {
		return errLookMoved
	}
	blocks, err := findBlocks(e.files, c.Kind)
	if err != nil {
		return err
	}
	was, ok := blocks[c.ID]
	if !ok {
		was.file = lookFiles[c.Kind]
	}
	whole, err := fs.ReadFile(e.files, was.file)
	if err != nil {
		return err
	}
	text := string(whole)
	if !ok {
		text = strings.TrimRight(text, "\n") + "\n"
		was.from, was.to = len(text), len(text)
		was.text = fmt.Sprintf("%s { id = %s }", c.Kind, quote(c.ID))
	}
	e.set(was.file, spliced(text, was, c.Now.lua(was.text)))
	return nil
}

// spliced puts a block's new Lua where the old one was. If there's nothing left of it, its line goes too.
func spliced(text string, was block, lua string) string {
	before, after := text[:was.from], text[was.to:]
	if lua == "" {
		return before + strings.TrimPrefix(after, "\n")
	}
	if after == "" {
		after = "\n"
	}
	return before + lua + after
}

// lua changes a block so that it looks like this. Anything else that's in it stays. It's empty if there's
// nothing left to say.
func (s styled) lua(text string) string {
	last := "id"
	for _, word := range s.words() {
		key, value := word[0], word[1]
		if value == "" {
			text = remove(text, key)
			continue
		}
		text = set(text, key, value, last, " ")
		last = key
	}
	if len(again(text).fields) == 1 {
		return ""
	}
	if whole, ok := strings.CutSuffix(text, ", }"); ok {
		return whole + " }" // it's all on one line, so the last comma isn't needed
	}
	return text
}

// moving is a movement as pictures that turn, so that the page can show it without knowing how anyone moves.
type moving struct {
	Parts  []movingPart   `json:"parts"` // from the back
	Frames [][][6]float64 `json:"frames"`
	Every  float64        `json:"every"` // milliseconds between frames
	Scale  float64        `json:"scale"` // how many dots of a picture are one step
	Lands  []float64      `json:"lands"` // when each blow does
	Tall   float64        `json:"tall"`
	Feet   look.Point     `json:"feet"`
	Shows  []look.Shows   `json:"shows"` // for each blow
}

type movingPart struct {
	File string  `json:"file"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

// showMove is someone doing one movement after another.
func (b *builder) showMove(who string, moves []string) (*moving, error) {
	l, err := look.Load(b.lookFiles())
	if err != nil {
		return nil, err
	}
	p, err := l.Puppet(who)
	if err != nil {
		return nil, err
	}
	m := &moving{Every: 1000.0 / 30, Scale: p.Scale, Tall: p.High(), Feet: look.Feet}
	var whole look.Clip
	for _, id := range moves {
		clip := p.Moves.Clips[l.Clip(p, id)]
		if clip.Lands() == 0 {
			return nil, fmt.Errorf("there's no movement called %q", id)
		}
		m.Lands = append(m.Lands, whole.Takes()+clip.Lands())
		m.Shows = append(m.Shows, l.Movement(id).Shows)
		whole = append(whole, clip...)
	}
	for _, part := range p.Parts {
		m.Parts = append(m.Parts, movingPart{part.File, part.X, part.Y})
	}
	for at := 0.0; at <= whole.Takes()+m.Every; at += m.Every {
		m.Frames = append(m.Frames, frame(p, p.At(whole, p.Pose("idle"), at)))
	}
	return m, nil
}

func frame(p *look.Puppet, turns look.Turns) [][6]float64 {
	at := p.Stand(turns)
	var all [][6]float64
	for _, part := range p.Parts {
		m := at[part.Bone]
		all = append(all, [6]float64{m.A, m.B, m.C, m.D, m.X, m.Y})
	}
	return all
}
