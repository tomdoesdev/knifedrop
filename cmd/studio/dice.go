package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/gopher-lua/ast"

	"knifedrop/sim"
)

// A kind of die and an enchantment each have a form. Both are in the same file, and you try them in the same way.

const (
	diceFile        = "dice.lua" // for new ones
	aDie            = "die"
	anEnchantment   = "enchantment"
	wholeDie        = "die"
	sidesOfADie     = 6
	mostEnchantment = 99
)

// diceDraft is the part of one that its form can change.
type diceDraft struct {
	Kind string // aDie or anEnchantment
	ID   string
	Name string

	// For a kind of die.
	Numbers []int
	Always  []string // enchantments on every one of them
	Holds   int      // how many more you can add, or 0 for as many as a plain one

	// For an enchantment.
	Text   string
	Symbol string
	GoesOn string
	Bad    bool
	Shows  int
	Sides  []string // others that it puts on each side, or nothing
	Signs  []string // how it looks in short, for whatever the game can't work out
	Groups []reaction
}

type diceEntry struct {
	diceDraft
	Was    string // its Lua
	File   string
	Locked string     // why the form can't change it
	Others []string   // the parts that the form leaves alone
	Net    sim.DieNet // how it looks. An enchantment is on a plain die
	Says   string
	Uses   []string // files that mention it
}

// diceLibrary is every one in the game.
type diceLibrary struct {
	Entries []diceEntry
	Symbols []string // that can mark an enchantment
	Coins   []string // IDs with a picture, which marks one that has no symbol
	Holds   int      // how many you can add to a plain die
}

var diceFields = map[string][]string{
	aDie:          {"id", "name", "numbers", "enchantments", "holds"},
	anEnchantment: {"id", "name", "text", "symbol", "goes_on", "bad", "shows", "sides", "signs"},
}

func diceIn(files fs.FS, cat *sim.Catalog) (diceLibrary, error) {
	lib := diceLibrary{Entries: []diceEntry{}, Symbols: sim.Meanings()}
	for _, kind := range []string{aDie, anEnchantment} {
		if err := lib.read(files, cat, kind); err != nil {
			return lib, err
		}
	}
	plain := diceEntry{diceDraft: diceDraft{Kind: aDie, ID: string(sim.PlainDie)}}
	plain.look(cat, 1)
	lib.Holds = plain.Net.Room
	return lib, nil
}

func (lib *diceLibrary) read(files fs.FS, cat *sim.Catalog, kind string) error {
	blocks, err := findBlocks(files, kind)
	if err != nil {
		return err
	}
	for _, id := range slices.Sorted(maps.Keys(blocks)) {
		e := blocks[id].diceEntry(kind)
		e.look(cat, 1)
		if e.Uses, err = mentions(files, blocks[id], id); err != nil {
			return err
		}
		lib.Entries = append(lib.Entries, e)
	}
	return nil
}

// look finds out from the game how one looks, with its enchantment on a certain side if it can't go on the whole die.
func (e *diceEntry) look(cat *sim.Catalog, side int) {
	e.Net = e.own(cat, side).Net(cat)
	if e.Kind == anEnchantment && sim.EnchantmentID(e.ID).Known(cat) {
		e.Says = cat.Enchantment(sim.EnchantmentID(e.ID)).Words(cat)
	}
}

// own is a die to show it on.
func (d diceDraft) own(cat *sim.Catalog, side int) sim.OwnDie {
	if d.Kind == aDie {
		return sim.OwnDie{Kind: sim.DieKindID(d.ID)}
	}
	on := sim.Enchanted{ID: sim.EnchantmentID(d.ID)}
	if on.Check(cat) != nil {
		on.Side = side
	}
	return sim.OwnDie{Kind: sim.PlainDie, Enchantments: []sim.Enchanted{on}}
}

// mentions is where else something is named. A die that nothing mentions can't turn up in the game.
func mentions(files fs.FS, own block, id string) ([]string, error) {
	uses := []string{}
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".lua") {
			return err
		}
		data, err := fs.ReadFile(files, name)
		text := string(data)
		if name == own.file {
			text = text[:own.from] + text[own.to:]
		}
		if strings.Contains(text, quote(id)) {
			uses = append(uses, name)
		}
		return err
	})
	return uses, err
}

func (b block) diceEntry(kind string) diceEntry {
	e := diceEntry{Was: b.text, File: b.file, Others: []string{}}
	e.Kind, e.ID, e.Name = kind, unquoted(b.value("id")), unquoted(b.value("name"))
	e.Numbers, e.Always, e.Sides, e.Signs, e.Groups = []int{}, []string{}, []string{}, []string{}, []reaction{}
	fields := diceFields[kind]
	ok := b.plainKeys() && literalFields(b, fields...) && !slices.ContainsFunc(fields, func(key string) bool { return strings.Contains(b.value(key), "--") })
	var err error
	if kind == aDie {
		err = e.readKind(b)
	} else {
		err = e.readEnchantment(b)
	}
	if !ok || err != nil {
		e.Locked = "This one uses custom Lua, so you can only change it in its file."
	}
	return e
}

func (e *diceEntry) readKind(b block) error {
	numbers, err := numbersIn(b.value("numbers"))
	always, wrong := namesIn(b.value("enchantments"))
	holds, worse := numberIn(b.value("holds"))
	e.Numbers, e.Always, e.Holds = append(e.Numbers, numbers...), append(e.Always, always...), holds
	e.leave(b)
	return errors.Join(err, wrong, worse)
}

func (e *diceEntry) readEnchantment(b block) error {
	e.Text, e.Symbol, e.GoesOn = unquoted(b.value("text")), unquoted(b.value("symbol")), cmp.Or(unquoted(b.value("goes_on")), wholeDie)
	e.Bad = b.value("bad") == "true"
	shows, err := numberIn(b.value("shows"))
	sides, wrong := namesIn(b.value("sides"))
	signs, worse := namesIn(b.value("signs"))
	groups, worst := readReactions(b, onDice)
	e.Shows, e.Sides, e.Signs, e.Groups = shows, append(e.Sides, sides...), append(e.Signs, signs...), append(e.Groups, groups...)
	e.leave(b)
	return errors.Join(err, wrong, worse, worst)
}

func (e *diceEntry) leave(b block) {
	for _, f := range b.fields {
		inForm := slices.Contains(diceFields[e.Kind], f.key) || e.Kind == anEnchantment && onDice(f.key)
		if !inForm {
			e.Others = append(e.Others, f.key+" = "+b.value(f.key))
		}
	}
}

// onDice is whether an enchantment can use a trigger.
func onDice(key string) bool { return hooks[sim.When(key)].Die }

// namesIn is some text in a list, where false is a place with nothing in it.
func namesIn(text string) ([]string, error) {
	items, err := itemsIn(text)
	var all []string
	for _, item := range items {
		switch v := item.(type) {
		case *ast.StringExpr:
			all = append(all, v.Value)
		case *ast.FalseExpr:
			all = append(all, "")
		default:
			return nil, errCode
		}
	}
	return all, err
}

func numberIn(text string) (int, error) {
	if text == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(text)
	return n, err
}

// check is for what would be hard to understand if the game said it, because it's about the file.
func (d diceDraft) check() error {
	switch {
	case d.Kind != aDie && d.Kind != anEnchantment:
		return errors.New("choose a die or an enchantment")
	case strings.TrimSpace(d.Name) == "":
		return errors.New("it needs a name")
	case !effectID.MatchString(d.ID):
		return errors.New("its ID needs to start with a small letter, and only have small letters, numbers and _")
	case d.Holds < 0 || d.Holds > mostEnchantment:
		return fmt.Errorf("a die can hold up to %d enchantments", mostEnchantment)
	case d.Kind == aDie && len(d.Numbers) != sidesOfADie:
		return fmt.Errorf("a die needs %d numbers", sidesOfADie)
	case len(d.Groups) > 0 && strings.TrimSpace(d.Text) == "":
		return errors.New("say what it does, in its wording")
	}
	return nil
}

// tidy leaves out whatever its other choices have made useless.
func (d diceDraft) tidy() diceDraft {
	if len(d.Groups) == 0 {
		d.Text, d.Signs = "", nil // the game writes the rest itself
	}
	d.GoesOn = cmp.Or(d.GoesOn, wholeDie)
	if d.GoesOn != "side" {
		d.Shows = 0
	}
	if d.GoesOn != wholeDie || !slices.ContainsFunc(d.Sides, func(id string) bool { return id != "" }) {
		d.Sides = nil
	}
	return d
}

// rewrite only changes the fields that are different. Something new starts with nothing but its ID.
func (d diceDraft) rewrite(was diceEntry) (string, error) {
	if was.Locked != "" {
		return "", errors.New(was.Locked)
	}
	if err := d.check(); err != nil {
		return "", err
	}
	if d.Kind == aDie {
		return d.kindLua(was), nil
	}
	return d.tidy().enchantmentLua(was)
}

func (d diceDraft) kindLua(was diceEntry) string {
	text := cmp.Or(was.Was, "die { id = "+quote(d.ID)+" }")
	text = changed(text, "name", quote(was.Name), quote(d.Name), "id", " ")
	text = changed(text, "numbers", numberList(was.Numbers), numberList(d.Numbers), "name", " ")
	text = changed(text, "holds", someNumber(was.Holds), someNumber(d.Holds), "numbers", " ")
	text = changed(text, "enchantments", nameList(was.Always), nameList(d.Always), "numbers", " ")
	if was.Was == "" {
		text = strings.TrimSuffix(text, ", }") + " }" // it's all on one line
	}
	return text
}

// enchantmentLua puts new fields after the name, so it starts from the last of them.
func (d diceDraft) enchantmentLua(was diceEntry) (string, error) {
	text := cmp.Or(was.Was, "enchantment {\n  id = "+quote(d.ID)+",\n}")
	text = changed(text, "name", quote(was.Name), quote(d.Name), "id", " ")
	text = changed(text, "text", quote(was.Text), quote(d.Text), "name", "\n  ")
	text = changed(text, "sides", sideList(was.Sides), sideList(d.Sides), "name", "\n  ")
	text = changed(text, "shows", someNumber(was.Shows), someNumber(d.Shows), "name", " ")
	text = changed(text, "goes_on", quote(cmp.Or(was.GoesOn, wholeDie)), quote(d.GoesOn), "name", " ")
	text = changed(text, "bad", trueOrNothing(was.Bad), trueOrNothing(d.Bad), "name", " ")
	text = changed(text, "symbol", quote(was.Symbol), quote(d.Symbol), "name", " ")
	text, err := writeReactions(text, was.Groups, d.Groups, onDice)
	return changed(text, "signs", nameList(was.Signs), nameList(d.Signs), "text", " "), err
}

func trueOrNothing(on bool) string {
	if on {
		return "true"
	}
	return ""
}

func someNumber(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

func listed(all []string) string {
	if len(all) == 0 {
		return ""
	}
	return "{ " + strings.Join(all, ", ") + " }"
}

func numberList(all []int) string {
	var text []string
	for _, n := range all {
		text = append(text, strconv.Itoa(n))
	}
	return listed(text)
}

func nameList(all []string) string {
	var text []string
	for _, name := range all {
		if name = strings.TrimSpace(name); name != "" {
			text = append(text, quote(name))
		}
	}
	return listed(text)
}

func sideList(all []string) string {
	var text []string
	for _, name := range all {
		text = append(text, cmp.Or(quote(name), "false"))
	}
	return listed(text)
}

// diceChange is what the page asks for.
type diceChange struct {
	Draft  diceDraft
	Remove bool
	Trial  diceTrial
}

type diceAttempt struct {
	Lua     string
	Changes []rewritten
	Problem string // why the game wouldn't take it
	Net     *sim.DieNet
	Says    string
	Trial   *diceOutcome
}

func (c diceChange) stage(e *layers, was string) (string, error) {
	d := c.Draft
	if err := d.check(); err != nil && !c.Remove {
		return "", err
	}
	all, err := findBlocks(e.files, d.Kind)
	if err != nil {
		return "", err
	}
	old, exists := all[d.ID]
	switch {
	case exists && was == "":
		return "", fmt.Errorf("there's already one with the ID %s, so it needs another", d.ID)
	case old.text != was:
		return "", errMoved
	case c.Remove:
		e.swap(old, "")
		return "", nil
	case !exists:
		return c.create(e)
	}
	lua, err := d.rewrite(old.diceEntry(d.Kind))
	if err == nil && lua != old.text {
		e.swap(old, lua)
	}
	return lua, err
}

func (c diceChange) create(e *layers) (string, error) {
	lua, err := c.Draft.rewrite(diceEntry{})
	if err != nil {
		return "", err
	}
	if e.files[diceFile] == nil {
		e.set(diceFile, "-- Dice, and what can be on them.\n")
	}
	return lua, e.addAfter(diceFile, c.Draft.Kind, lua)
}

// tryDice does everything but save it.
func (b *builder) tryDice(c diceChange, was string) (*diceAttempt, error) {
	e, err := b.unchanged()
	if err != nil {
		return nil, err
	}
	a := &diceAttempt{}
	if a.Lua, err = c.stage(&e, was); err != nil {
		return nil, err
	}
	a.Changes = e.Changes
	cat, err := sim.Compile(e.files)
	if err != nil {
		a.Problem = err.Error()
		return a, nil
	}
	shown := diceEntry{diceDraft: c.Draft}
	shown.look(cat, c.Trial.side())
	a.Net, a.Says = &shown.Net, shown.Says
	a.Trial = b.rollDice(e.files, c)
	return a, nil
}

func (b *builder) saveDice(c diceChange, was string) (*page, error) {
	e, err := b.unchanged()
	if err != nil {
		return nil, err
	}
	if _, err = c.stage(&e, was); err != nil {
		return nil, err
	}
	if err = b.checkRemoval(e, c.Remove); err != nil {
		return nil, err
	}
	return b.writeAll(e)
}
