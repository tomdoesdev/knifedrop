package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing/fstest"

	"knifedrop/sim"
)

// The workspace chooses a fixed root on the server. Debug trials can read
// game definitions but cannot edit or export them.
type workshopRequest struct {
	Workspace, Revision, Original string
	Draft                         effectDraft
	Attach                        attachment
	Trial                         trialSetup
	Status                        statusDraft
}

type attachment struct {
	Kind, ID string
	Strength int
}

type effectOwner struct {
	Kind    string
	CanLend bool
	pickerOption
}

type effectShelf struct {
	Revision   string
	Entries    []effectEntry
	Quick      []effectEntry
	Statuses   []effectEntry
	Owners     []effectOwner
	Triggers   []sim.Trigger
	Auras      []aura
	Negatives  []pickerOption
	TrialCards []pickerOption
	Opponents  []pickerOption
}

type effectWorkspace struct {
	catalog  *sim.Catalog // original definitions for decoding the editable snapshot
	root     *os.Root
	debug    bool
	files    fstest.MapFS
	base     fs.FS
	revision string
}

// Snapshot every Lua file so validation, the diff and the write all refer to
// the same bytes. An in-memory file system also supports brand new files.
func snapshotLua(root *os.Root) (fstest.MapFS, string, error) {
	files := fstest.MapFS{}
	hash := sha256.New()
	err := fs.WalkDir(root.FS(), ".", func(name string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || path.Ext(name) != ".lua" {
			return err
		}
		if e.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("cannot edit through the link %s", name)
		}
		b, err := root.ReadFile(name)
		if err != nil {
			return err
		}
		files[name] = &fstest.MapFile{Data: b}
		fmt.Fprintf(hash, "%s %d\n", name, len(b))
		hash.Write(b)
		return nil
	})
	return files, fmt.Sprintf("%x", hash.Sum(nil)), err
}

func (b *builder) workshop(q question) (result any, err error) {
	req := q.Workshop
	dir := b.folder
	switch req.Workspace {
	case "debug":
		dir = filepath.Join(b.home, "scenarios/content")
	case "game":
	default:
		return nil, errors.New("choose a workspace")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	w := effectWorkspace{root: root, debug: req.Workspace == "debug", base: b.files()}
	w.files, w.revision, err = snapshotLua(root)
	if err != nil {
		return nil, err
	}
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("could not run the effect: %v", p)
			result = nil
		}
	}()
	w.catalog, err = w.compile(w.files)
	if err != nil {
		return nil, err
	}
	if q.Do == "effects" {
		return w.shelf(b)
	}
	return w.edit(b, q.Do, req)
}

func (w effectWorkspace) compile(files fs.FS) (*sim.Catalog, error) {
	if w.debug {
		return sim.Compile(w.base, files)
	}
	return sim.Compile(files)
}

var effectSlots = map[string]string{"class": "always", "card": "while_used", "item": "while_worn", "adventurer": "", "aura": "", "fragment": ""}

func (w effectWorkspace) shelf(b *builder) (*effectShelf, error) {
	p := &effectShelf{Revision: w.revision, Triggers: sim.RuleTriggers(), Auras: auras(w.catalog)}
	p.Negatives = negativeOptions(w.catalog)
	uses := map[string][]string{}
	for _, kind := range slices.Sorted(maps.Keys(effectSlots)) {
		blocks, err := findBlocks(w.files, kind)
		if err != nil {
			return nil, err
		}
		p.collectOwners(w.catalog, kind, blocks, uses)
	}
	all, err := findBlocks(w.files, "effect")
	if err != nil {
		return nil, err
	}
	for _, id := range slices.Sorted(maps.Keys(all)) {
		entry := readEntry(w.catalog, id, all[id])
		entry.Uses = uses[id]
		p.Entries = append(p.Entries, entry)
	}
	// A missing test project must not prevent inspecting shipped effects.
	if w.debug {
		p.trialOptions(w.catalog)
	} else if fixtures, err := sim.Compile(w.files, os.DirFS(filepath.Join(b.home, "scenarios/content"))); err == nil {
		p.trialOptions(fixtures)
	}
	return p, nil
}

func (p *effectShelf) collectOwners(cat *sim.Catalog, kind string, blocks map[string]block, uses map[string][]string) {
	for _, id := range slices.Sorted(maps.Keys(blocks)) {
		b := blocks[id]
		switch kind {
		case "aura":
			p.Statuses = append(p.Statuses, auraEntry(cat, id, b))
		case "item", "adventurer":
			p.Quick = append(p.Quick, quickEntry(cat, kind, id, b))
		}
		canLend := kind == "card" && sim.CardID(id).Kind(cat).CanLendAction()
		p.Owners = append(p.Owners, effectOwner{kind, canLend, ownerOption(cat, kind, id)})
		list, _ := attached(b, kind)
		for _, s := range list {
			uses[s.ID] = append(uses[s.ID], kind+" · "+id)
		}
	}
}

func attached(b block, kind string) ([]strength, error) {
	if slot := effectSlots[kind]; slot != "" {
		if b.value(slot) == "" {
			return nil, nil
		}
		if !strings.HasPrefix(b.value(slot), "{") {
			return nil, errCode
		}
		b = again(table + b.value(slot))
	}
	if b.value("effects") == "" {
		return nil, nil
	}
	return strengthsIn(b.value("effects"))
}

// Preserve other fields, comments and handwritten hooks on the same owner.
func attachTo(b block, a attachment, id string) (string, error) {
	list, err := attached(b, a.Kind)
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(list, func(s strength) bool { return s.ID == id }) {
		return "", errors.New("this effect is already attached to that owner")
	}
	text := b.text
	if a.Kind == "adventurer" && b.value("passive") != "" {
		text = remove(text, "passive")
	}
	slot := effectSlots[a.Kind]
	if slot == "" {
		return addStrength(text, id, a.Strength), nil
	}
	body := b.value(slot)
	if body == "" {
		body = "{ effects = {} }"
	}
	return set(text, slot, strings.TrimPrefix(addStrength(table+body, id, a.Strength), table), "name", "\n  "), nil
}

func addStrength(text, id string, n int) string {
	value := again(text).value("effects")
	if value == "" {
		value = "{}"
	}
	return set(text, "effects", "{ "+id+" = "+fmt.Sprint(n)+", "+value[1:], "name", "\n  ")
}

func (w effectWorkspace) attach(files fstest.MapFS, a attachment, id string) error {
	if a.Kind == "" {
		return nil
	}
	if _, ok := effectSlots[a.Kind]; !ok || a.Strength < 1 || a.Strength > 99 {
		return errors.New("choose an owner and strength from 1 to 99")
	}
	blocks, err := findBlocks(files, a.Kind)
	if err != nil {
		return err
	}
	b, ok := blocks[a.ID]
	if !ok {
		return errors.New("unknown owner in this workspace")
	}
	text, err := attachTo(b, a, id)
	if err != nil {
		return err
	}
	substitute(files, b, text)
	return nil
}

func substitute(files fstest.MapFS, b block, text string) {
	data := files[b.file].Data
	files[b.file] = &fstest.MapFile{Data: []byte(string(data[:b.from]) + text + string(data[b.to:]))}
}

// New effects live in a dedicated file. Edits to existing definitions
// replace only the affected block in its original file.
func (w effectWorkspace) plan(req workshopRequest) (fstest.MapFS, string, error) {
	if req.Draft.Status != nil {
		return w.planAuraRole(req)
	}
	if req.Draft.Quick != nil {
		return w.planQuick(req)
	}
	return w.planEffect(req)
}

func (w effectWorkspace) planEffect(req workshopRequest) (fstest.MapFS, string, error) {
	d := req.Draft
	if err := d.validate(w.debug); err != nil {
		return nil, "", err
	}
	all, err := findBlocks(w.files, "effect")
	if err != nil {
		return nil, "", err
	}
	old, exists := all[d.ID]
	var entry effectEntry
	if exists {
		entry = readEntry(w.catalog, d.ID, old)
	}
	if entry.Lua != req.Original {
		return nil, "", errMoved
	}
	text, err := d.rewrite(entry)
	if err != nil {
		return nil, "", err
	}
	files := maps.Clone(w.files)
	if exists {
		substitute(files, old, text)
	} else {
		appendDefinition(files, "editor_effects.lua", text)
	}
	return files, text, w.linkEffect(files, req)
}

// A reusable buff is a regular aura. Its stack policy belongs to that aura
// wherever a card, passive or item grants it later.
type statusDraft struct {
	Max, Turns int
	More, Role string
}

func (w effectWorkspace) linkEffect(files fstest.MapFS, req workshopRequest) error {
	d, a, s := req.Draft, req.Attach, req.Status
	if a.Kind != "new_status" {
		return w.attach(files, a, d.ID)
	}
	if s.Max < 1 || s.Max > 99 || s.Turns < 0 || s.Turns > 99 || a.Strength < 1 || a.Strength > 99 {
		return errors.New("use 1 to 99 stacks and strength, and 0 to 99 turns")
	}
	text := fmt.Sprintf("aura { id = %s, name = %s, max_stacks = %d, effects = { %s = %d }", quote(d.ID), quote(d.Name), s.Max, d.ID, a.Strength)
	if s.Turns > 0 {
		text += fmt.Sprintf(", lasts = %d", s.Turns)
	}
	if s.Role != "" {
		text += ", role = " + quote(s.Role)
	}
	if s.More != "" {
		text += ", more = " + quote(s.More)
	}
	appendDefinition(files, "editor_effects.lua", text+" }")
	return nil
}

func appendDefinition(files fstest.MapFS, name, text string) {
	if before := files[name]; before != nil {
		text = string(before.Data) + "\n" + text
	}
	files[name] = &fstest.MapFile{Data: []byte(text + "\n")}
}

type workshopResult struct {
	Lua     string
	Changes []rewritten
	Trial   *trialView
}

func (w effectWorkspace) edit(b *builder, op string, req workshopRequest) (*workshopResult, error) {
	if req.Revision != w.revision {
		return nil, errMoved
	}
	files, lua, err := w.plan(req)
	if err != nil {
		return nil, err
	}
	if _, err := w.compile(files); err != nil {
		return nil, err
	}
	result := &workshopResult{Lua: lua, Changes: w.diff(files)}
	if op == "try effect" {
		result.Trial, err = w.try(b, files, req)
		return result, err
	}
	if err = w.commit(result.Changes); err != nil {
		return nil, err
	}
	b.played.Clear()
	return result, nil
}

func (w effectWorkspace) diff(files fstest.MapFS) []rewritten {
	var changes []rewritten
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if files[name] == w.files[name] {
			continue
		}
		var before string
		if w.files[name] != nil {
			before = string(w.files[name].Data)
		}
		if after := string(files[name].Data); after != before {
			changes = append(changes, rewritten{name, before, after})
		}
	}
	return changes
}

// Recheck the whole snapshot just before publication. Roll back earlier
// renames in reverse order if a later file cannot be replaced.
func (w effectWorkspace) commit(changes []rewritten) error {
	_, now, err := snapshotLua(w.root)
	if err != nil {
		return err
	}
	if now != w.revision {
		return errMoved
	}
	for i, c := range changes {
		if err := writeEffect(w.root, c.File, c.Lua); err != nil {
			return errors.Join(err, w.rollback(changes[:i]))
		}
	}
	return nil
}

func (w effectWorkspace) rollback(changes []rewritten) error {
	var err error
	for _, c := range slices.Backward(changes) {
		err = errors.Join(err, w.restore(c))
	}
	return err
}

func (w effectWorkspace) restore(c rewritten) error {
	if w.files[c.File] == nil {
		return w.root.Remove(c.File)
	}
	return writeEffect(w.root, c.File, c.Was)
}

func writeEffect(root *os.Root, name, text string) error {
	tmp := name + ".new"
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	if err = errors.Join(err, f.Close()); err == nil {
		err = root.Rename(tmp, name)
	}
	if err != nil {
		return errors.Join(err, root.Remove(tmp))
	}
	return nil
}
