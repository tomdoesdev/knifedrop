package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/yuin/gopher-lua/ast"

	"knifedrop/sim"
)

// A class and its fragments must pass validation together. Only creation
// sets a deck here. Later changes go through the Decks editor's export checks.

// class is one of them as it's saved.
type class struct {
	Draft     classDraft   `json:"draft"`
	Fragments []fragment   `json:"fragments"`
	File      string       `json:"file"`
	Lua       string       `json:"lua"`              // just the class block, without its fragments
	Always    string       `json:"always"`           // what's always true of you, in the game's words
	Locked    string       `json:"locked,omitempty"` // why the form can't change that
	Cards     []sim.CardID `json:"cards"`            // the ones it could offer you
	Elites    []string     `json:"elites"`           // who could teach you its fragments
	Was       string       `json:"was"`              // all of its Lua, to see if it's changed since
}

type classDraft struct {
	New       bool            `json:"new,omitempty"`
	Deck      []sim.CardID    `json:"deck,omitempty"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Text      string          `json:"text"`
	Always    []strength      `json:"always"`
	Fragments []fragmentDraft `json:"fragments"` // only ones that are new, or that you've changed
	Gone      []string        `json:"gone"`      // the fragments you've deleted
}

// strength is an effect, and how strong it is.
type strength struct {
	ID string `json:"id"`
	N  int    `json:"n"` // 0 if it doesn't have one
}

type effectChoice struct {
	pickerOption
	ConsumesOwnStacks bool `json:"consumesOwnStacks,omitempty"`
}

func effects(cat *sim.Catalog) []effectChoice {
	all := []effectChoice{}
	for _, e := range cat.DefinedEffects(false) {
		all = append(all, effectChoice{pickerOption{string(e.ID), e.Name, e.Text}, e.ConsumesOwnStacks})
	}
	slices.SortFunc(all, func(a, b effectChoice) int { return strings.Compare(a.Name+a.ID, b.Name+b.ID) })
	return all
}

func classes(files fs.FS, cat *sim.Catalog) ([]class, error) {
	written, wrong := findBlocks(files, "class")
	fragments, worse := findBlocks(files, "fragment")
	if err := errors.Join(wrong, worse); err != nil {
		return nil, err
	}
	var all []class
	for _, c := range cat.Classes() {
		one := written[string(c.ID)].class(cat, c)
		for _, id := range c.ID.Fragments(cat) {
			f := fragments[string(id)].fragment()
			f.Says = id.Kind(cat).Text
			one.Fragments = append(one.Fragments, f)
			one.Was += "\n" + f.Lua
		}
		all = append(all, one)
	}
	return all, nil
}

func (b block) class(cat *sim.Catalog, c sim.Class) class {
	one := class{
		Draft:     classDraft{ID: string(c.ID), Name: c.Name, Text: c.Text, Always: []strength{}, Fragments: []fragmentDraft{}, Gone: []string{}},
		Fragments: []fragment{}, File: b.file, Lua: b.text, Always: c.Always, Cards: append([]sim.CardID{}, c.ID.Cards(cat)...), Elites: elitesOf(cat, c.ID), Was: b.text,
	}
	always, err := b.always()
	if err != nil {
		one.Locked = "some of what's always true is written as code, so you can only change it in its file"
		return one
	}
	one.Draft.Always = always
	return one
}

func elitesOf(cat *sim.Catalog, id sim.ClassID) []string {
	all := []string{}
	for _, card := range cat.EveryDelveCard() {
		if k := card.Kind(cat); slices.Contains(k.Classes, id) {
			all = append(all, k.Name)
		}
	}
	return all
}

const table = "table "

func (b block) always() ([]strength, error) {
	text := b.value("always")
	if text == "" {
		return []strength{}, nil
	}
	inside := again(table + text)
	if len(inside.fields) != 1 || inside.has("effects") == "" {
		return nil, errCode
	}
	return strengthsIn(inside.value("effects"))
}

func strengthsIn(text string) ([]strength, error) {
	e, err := expression(text)
	if err != nil {
		return nil, err
	}
	list, ok := e.(*ast.TableExpr)
	if !ok {
		return nil, errCode
	}
	all := []strength{}
	for _, f := range list.Fields {
		s, ok := strengthOf(f)
		if !ok {
			return nil, errCode
		}
		all = append(all, s)
	}
	return all, nil
}

func strengthOf(f *ast.Field) (strength, bool) {
	key, ok := f.Key.(*ast.StringExpr)
	if !ok {
		return strength{}, false
	}
	if _, yes := f.Value.(*ast.TrueExpr); yes {
		return strength{key.Value, 0}, true
	}
	n, ok := literal(f.Value).(float64)
	return strength{key.Value, int(n)}, ok
}

func alwaysLua(all []strength) string {
	if len(all) == 0 {
		return ""
	}
	var list []string
	for _, s := range all {
		value := "true"
		if s.N > 0 {
			value = fmt.Sprint(s.N)
		}
		list = append(list, s.ID+" = "+value)
	}
	return "{ effects = { " + strings.Join(list, ", ") + " } }"
}

// classTrial is what the game makes of a class you've changed.
type classTrial struct {
	layers
	Revision string            `json:"revision,omitempty"`
	Problem  string            `json:"problem,omitempty"`
	Always   string            `json:"always"`
	Says     map[string]string `json:"says"` // what each fragment does, by what the page calls it
	real     map[string]string // the ID that each new fragment gets
}

func (b *builder) tryClass(d classDraft, was string) (*classTrial, error) {
	t, err := b.changeClass(d, was)
	if err != nil {
		return nil, err
	}
	prices, err := b.load(t.files, b.prices())
	if err != nil {
		t.Problem = err.Error()
		return t, nil
	}
	t.Always = sim.ClassID(d.ID).Kind(prices.Catalog).Always
	for _, f := range d.Fragments {
		t.Says[f.ID] = sim.FragmentID(t.real[f.ID]).Kind(prices.Catalog).Text
	}
	return t, nil
}

// saveClass only saves something that the game can load.
func (b *builder) saveClass(d classDraft, was string) (*page, error) {
	t, err := b.changeClass(d, was)
	if err != nil {
		return nil, err
	}
	// A new class has no original Lua. Its preview depends on the cards
	// and passives in other files, so check that snapshot at save time.
	if d.New && was != t.Revision {
		return nil, errors.New("game content changed since the preview. Reopen this tab to check the draft again")
	}
	return b.writeAll(t.layers)
}

var errClassMoved = errors.New("this class has changed in its files since you opened it. Reload the page to get the new one")

// changeClass works out every line that would change.
func (b *builder) changeClass(d classDraft, was string) (*classTrial, error) {
	plan, err := b.unchanged()
	if err != nil {
		return nil, err
	}
	prices, err := b.load(plan.files, b.prices())
	if err != nil {
		return nil, err
	}
	t := &classTrial{layers: plan, Says: map[string]string{}, real: map[string]string{}}
	if d.New {
		return t, t.createClass(d, prices.Catalog)
	}
	return t, t.editClass(d, was, prices.Catalog)
}

func (t *classTrial) editClass(d classDraft, was string, cat *sim.Catalog) error {
	all, err := classes(t.files, cat)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(c class) bool { return c.Draft.ID == d.ID })
	if i < 0 || all[i].Was != was {
		return errClassMoved
	}
	if err := d.checkDetails(cat); err != nil {
		return err
	}
	return errors.Join(t.writeClass(all[i], d), t.writeFragments(all[i], d))
}

func (t *classTrial) writeClass(was class, d classDraft) error {
	return t.rewrite("class", d.ID, func(b block) (string, error) {
		text := changed(b.text, "name", quote(was.Draft.Name), quote(d.Name), "id", " ")
		text = changed(text, "text", quote(was.Draft.Text), quote(d.Text), "name", " ")
		if was.Locked != "" {
			return text, nil
		}
		return changed(text, "always", alwaysLua(was.Draft.Always), alwaysLua(d.Always), "", "\n  "), nil
	})
}

func isWord(text string) bool {
	return text != "" && !strings.ContainsFunc(text, func(r rune) bool { return !inWord(r) })
}

func (t *classTrial) writeFragments(was class, d classDraft) error {
	if err := was.checkFragments(d); err != nil {
		return err
	}
	taken, err := findBlocks(t.files, "fragment")
	if err != nil {
		return err
	}
	ids := slices.Collect(maps.Keys(taken))
	for _, f := range d.Fragments {
		if err := t.putFragment(was, f, &ids); err != nil {
			return err
		}
	}
	return t.removeFragments(d.Gone)
}

func (t *classTrial) removeFragments(gone []string) error {
	for _, id := range gone {
		if err := t.rewrite("fragment", id, func(block) (string, error) { return "", nil }); err != nil {
			return err
		}
	}
	return nil
}

// Fragment IDs are global. A draft can only edit or remove fragments
// in this class's original snapshot, which is empty for a new class.
func (was class) checkFragments(d classDraft) error {
	editable := map[string]bool{}
	for _, f := range was.Fragments {
		editable[f.ID] = f.Locked == ""
	}
	removed := slices.ContainsFunc(d.Gone, func(id string) bool { return !editable[id] })
	edited := slices.ContainsFunc(d.Fragments, func(f fragmentDraft) bool { return f.Was != "" && !editable[f.ID] })
	if removed || edited {
		return errClassMoved
	}
	return nil
}

func (t *classTrial) putFragment(was class, f fragmentDraft, taken *[]string) error {
	if f.Was == "" {
		return t.addFragment(was, f, taken)
	}
	return t.writeFragment(f)
}

func (t *classTrial) writeFragment(f fragmentDraft) error {
	t.real[f.ID] = f.ID
	return t.rewrite("fragment", f.ID, func(b block) (string, error) {
		if b.text != f.Was {
			return "", errClassMoved
		}
		return b.changeFragment(f)
	})
}

// New classes have an empty fragments file until the first addition.
// Keep using the original location for handwritten classes.
func (t *classTrial) addFragment(was class, f fragmentDraft, taken *[]string) error {
	id := idFor(f.Name)
	if id == "" {
		return errors.New("every new fragment needs a name")
	}
	if slices.Contains(*taken, id) {
		return fmt.Errorf("there's already a fragment with the ID %s, so it needs another name", id)
	}
	*taken, t.real[f.ID] = append(*taken, id), id
	f.ID = id
	lua, err := f.newLua(was.Draft.ID)
	if err != nil {
		return err
	}
	file := path.Join(path.Dir(was.File), "fragments.lua")
	if len(was.Fragments) > 0 {
		file = was.Fragments[0].File
	}
	return t.add(file, lua)
}
