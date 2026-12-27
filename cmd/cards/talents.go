package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/yuin/gopher-lua/ast"

	"knifedrop/sim"
)

var talentFields = []string{"id", "name", "cards", "loses", "swaps", "replace_with", "effects", "majors", "paths"}

// talent reads one. The game's worked out what's in each list already, so it doesn't matter if
// one's written as code.
func (b block) talent(t sim.Talent) (talentDraft, error) {
	d := talentDraft{
		ID: string(t.ID), Name: t.Name, Cards: plain(t.Cards), Loses: plain(t.Loses), Swaps: []pair{}, Replace: string(t.ReplaceWith),
		Majors: plain(t.Majors), Paths: map[string][]string{},
	}
	for _, s := range t.Swaps {
		d.Swaps = append(d.Swaps, pair{string(s.From), string(s.To)})
	}
	for from, to := range t.Paths {
		d.Paths[string(from)] = plain(to)
	}
	for _, f := range b.fields {
		if !slices.Contains(talentFields, f.key) {
			d.elsewhere = append(d.elsewhere, b.text[f.from:f.to])
		}
	}
	var err error
	d.Effects, err = strengthsIn(b.value("effects"))
	return d, err
}

func joined(lines []string) string { return strings.Join(lines, "\n") }

// strengthsIn reads effects = { relentless = 2, fleet_footwork = true }.
func strengthsIn(text string) ([]strength, error) {
	all := []strength{}
	if text == "" {
		return all, nil
	}
	e, err := expression(text)
	if err != nil {
		return nil, err
	}
	table, ok := e.(*ast.TableExpr)
	if !ok {
		return nil, errCode
	}
	for _, f := range table.Fields {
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

// entry is one line of a table, as it's written.
type entry struct{ key, value string }

func swapEntries(all []pair) []entry {
	var list []entry
	for _, s := range all {
		list = append(list, entry{s.From, quote(s.To)})
	}
	return list
}

func effectEntries(all []strength) []entry {
	var list []entry
	for _, s := range all {
		value := "true"
		if s.N > 0 {
			value = fmt.Sprint(s.N)
		}
		list = append(list, entry{s.ID, value})
	}
	return list
}

func pathEntries(all map[string][]string) []entry {
	var list []entry
	for _, from := range slices.Sorted(maps.Keys(all)) {
		list = append(list, entry{from, quoteAll(all[from])})
	}
	return list
}

// retable changes a table field, and leaves every entry that's still the same as it's written.
func retable(text, key string, was, is []entry, after string) string {
	if slices.Equal(was, is) {
		return text
	}
	if len(is) == 0 {
		return remove(text, key)
	}
	old := again(text).value(key)
	if !strings.Contains(old, "\n") {
		return set(text, key, onOneLine(old, was, is), after, "\n  ")
	}
	return set(text, key, onManyLines(old, was, is), after, "\n  ")
}

const table = "table "

func onOneLine(old string, was, is []entry) string {
	written := again(table + cmp.Or(old, "{}"))
	var all []string
	for _, e := range is {
		value := e.value
		if slices.Contains(was, e) {
			value = written.value(e.key)
		}
		all = append(all, e.key+" = "+value)
	}
	if line := "{ " + strings.Join(all, ", ") + " }"; len(line) < 90 {
		return line
	}
	return "{\n    " + strings.Join(all, ",\n    ") + ",\n  }"
}

func onManyLines(old string, was, is []entry) string {
	text := table + old
	kept := func(e entry) bool { return slices.ContainsFunc(is, func(now entry) bool { return now.key == e.key }) }
	if !slices.ContainsFunc(was, kept) {
		return onOneLine("", nil, is)
	}
	for _, e := range was {
		if !kept(e) {
			text = remove(text, e.key)
		}
	}
	for _, e := range is {
		if !slices.Contains(was, e) {
			text = set(text, e.key, e.value, "", "\n    ")
		}
	}
	return strings.TrimPrefix(text, table)
}

// changeTalent writes whatever's different, and nothing else.
func (b block) changeTalent(was, is talentDraft) string {
	text := changed(b.text, "name", quote(was.Name), quote(is.Name), "id", " ")
	text = retable(text, "swaps", swapEntries(was.Swaps), swapEntries(is.Swaps), "name")
	space := "\n  "
	if !strings.Contains(text, "\n") {
		space = " "
	}
	text = changed(text, "loses", listed(was.Loses), listed(is.Loses), cmp.Or(again(text).has("swaps"), "name"), space)
	text = changed(text, "cards", listed(was.Cards), listed(is.Cards), cmp.Or(again(text).has("loses"), again(text).has("swaps"), "name"), space)
	text = changed(text, "replace_with", quote(was.Replace), quote(is.Replace), "name", space)
	text = retable(text, "effects", effectEntries(was.Effects), effectEntries(is.Effects), cmp.Or(again(text).has("cards"), "name"))
	text = changed(text, "majors", listed(was.Majors), listed(is.Majors), "", space)
	return retable(text, "paths", pathEntries(was.Paths), pathEntries(is.Paths), "majors")
}

// newLua is written the same way as the rest of the talents.
func (d talentDraft) newLua() string {
	start := fmt.Sprintf("talent { id = %s, name = %s }", quote(d.ID), quote(d.Name))
	b := again(start)
	text := b.changeTalent(talentDraft{Name: d.Name}, d)
	if len(text) < 100 && !strings.Contains(text, "\n") {
		return strings.Replace(text, ", }", " }", 1)
	}
	inside := strings.TrimSuffix(strings.TrimPrefix(text, "talent { "), "}")
	return "talent {\n  " + strings.TrimRight(spread(inside), " \n") + "\n}"
}

// spread puts everything after the name on its own line.
func spread(fields string) string {
	b := again("talent { " + fields + "}")
	var lines []string
	for _, f := range b.fields[2:] {
		lines = append(lines, strings.TrimSuffix(b.text[f.from:f.to], ",")+",")
	}
	first := b.text[b.fields[0].from:b.fields[1].to]
	return strings.TrimSuffix(first, ",") + ",\n  " + strings.Join(lines, "\n  ")
}

// writeTalents changes them, adds new ones, and takes out any that you've deleted.
func (t *layers) writeTalents(before tree, d treeDraft) error {
	left := map[string]talentDraft{}
	for _, one := range before.Draft.Talents {
		left[one.ID] = one
	}
	for _, one := range d.Talents {
		was, ok := left[one.ID]
		delete(left, one.ID)
		if err := t.writeTalent(before, d, was, one, ok); err != nil {
			return err
		}
	}
	for _, id := range slices.Sorted(maps.Keys(left)) {
		if _, err := t.rewrite("talent", id, func(block) (string, error) { return "", nil }); err != nil {
			return err
		}
	}
	return nil
}

func (t *layers) writeTalent(before tree, d treeDraft, was, is talentDraft, existed bool) error {
	if strings.TrimSpace(is.Name) == "" {
		return errors.New("every talent needs a name")
	}
	if !existed {
		return t.add(before.fileFor(d, is), is.newLua())
	}
	was, err := t.shared(before.Files[is.ID], was, is)
	if err != nil {
		return err
	}
	_, err = t.rewrite("talent", is.ID, func(b block) (string, error) { return b.changeTalent(was, is), nil })
	return err
}

// shared is for paths that use a list with a name, such as "local third = { ... }". If everything
// that uses it changes in the same way, then it's only the list that has to change. It returns
// how the talent is after that.
func (t *layers) shared(file string, was, is talentDraft) (talentDraft, error) {
	all, err := findBlocks(t.files, "talent")
	if err != nil {
		return was, err
	}
	was.Paths = maps.Clone(was.Paths)
	users := namedLists(all[is.ID].value("paths"))
	for _, name := range slices.Sorted(maps.Keys(users)) {
		keys := users[name]
		now, ok := sameList(is.Paths, keys)
		if !ok || slices.Equal(now, was.Paths[keys[0]]) {
			continue
		}
		if err := t.relist(file, name, now, keys, was.Paths); err != nil {
			return was, err
		}
	}
	return was, nil
}

// namedLists is every list with a name that some paths use, and which majors use it.
func namedLists(value string) map[string][]string {
	paths := again(table + cmp.Or(value, "{}"))
	users := map[string][]string{}
	for _, f := range paths.fields {
		if name := paths.value(f.key); isWord(name) {
			users[name] = append(users[name], f.key)
		}
	}
	return users
}

func isWord(text string) bool {
	return text != "" && !strings.ContainsFunc(text, func(r rune) bool { return !inWord(r) })
}

// sameList is what all of these majors lead to, if it's the same.
func sameList(paths map[string][]string, keys []string) ([]string, bool) {
	now := paths[keys[0]]
	different := slices.ContainsFunc(keys, func(key string) bool { return !slices.Equal(paths[key], now) })
	return now, len(now) > 0 && !different
}

// relist changes a list with a name, and paths to match. It does nothing if anything else in
// the file uses the list too.
func (t *layers) relist(file, name string, now, keys []string, paths map[string][]string) error {
	whole, err := fs.ReadFile(t.files, file)
	if err != nil {
		return err
	}
	text := string(whole)
	at, uses := localList(text, name)
	if at.to == 0 || uses != len(keys) {
		return nil
	}
	for _, key := range keys {
		paths[key] = now
	}
	return t.swap(file, at.from, at.to, "local "+name+" = "+quoteAll(now))
}

// localList finds "local third = { ... }", and how many times the rest of the file uses it.
func localList(text, name string) (at token, uses int) {
	words := tokens(text)
	for i, w := range words {
		switch {
		case text[w.from:w.to] != name:
		case i > 0 && text[words[i-1].from:words[i-1].to] == "local":
			from := words[i-1].from
			at = token{from, from + through(text[from:], "}")}
		default:
			uses++
		}
	}
	return at, uses
}

// fileFor is where a talent is, or where a new one should go. That's with a major that comes at
// the same point, or with the last one of its kind.
func (t tree) fileFor(d treeDraft, one talentDraft) string {
	if file, ok := t.Files[one.ID]; ok {
		return file
	}
	home := t.Files[""]
	if slices.Contains(d.Keystones, one.ID) {
		return home
	}
	for _, id := range slices.Concat(d.beside(one.ID), d.minorsWith(one.ID)) {
		if file, ok := t.Files[id]; ok {
			home = file
		}
	}
	return home
}

// beside is every major that you're offered at the same time as this one.
func (d treeDraft) beside(id string) []string {
	var all []string
	for _, k := range d.Talents {
		lists := slices.Collect(maps.Values(k.Paths))
		for _, list := range append(lists, k.Majors) {
			if slices.Contains(list, id) {
				all = append(all, list...)
			}
		}
	}
	slices.Sort(all)
	return all
}

func (d treeDraft) minorsWith(id string) []string {
	if slices.Contains(d.Minors, id) {
		return d.Minors
	}
	return nil
}

// names is what each new talent and effect is really called, by what the page calls it.
type names struct{ talents, effects map[string]string }

// nameNew gives them IDs, and makes sure that nothing else has them.
func (b *builder) nameNew(d treeDraft) (names, error) {
	talents, effects := map[string]string{}, map[string]string{} // their names, by what the page calls them
	for _, t := range d.Talents {
		if t.New {
			talents[t.ID] = t.Name
		}
	}
	for _, e := range d.Effects {
		if e.Was == "" {
			effects[e.ID] = e.Name
		}
	}
	return names{talents, effects}, errors.Join(b.toIDs("talent", talents), b.toIDs("effect", effects))
}

// toIDs swaps each name for an ID.
func (b *builder) toIDs(kind string, all map[string]string) error {
	there, err := findBlocks(b.files(), kind)
	if err != nil {
		return err
	}
	taken := slices.Collect(maps.Keys(there))
	for _, key := range slices.Sorted(maps.Keys(all)) {
		id := idFor(all[key])
		if id == "" {
			return fmt.Errorf("every new %s needs a name", kind)
		}
		if slices.Contains(taken, id) {
			return fmt.Errorf("another %s has the ID %s, so %s needs another name", kind, id, all[key])
		}
		all[key], taken = id, append(taken, id)
	}
	return nil
}

// apply uses the real IDs everywhere. It changes a copy.
func (n names) apply(d treeDraft) treeDraft {
	real := func(id string) string { return cmp.Or(n.talents[id], id) }
	d.Keystones, d.Minors = each(d.Keystones, real), each(d.Minors, real)
	d.Talents = each(d.Talents, func(t talentDraft) talentDraft {
		t.ID, t.Majors = real(t.ID), each(t.Majors, real)
		paths := map[string][]string{}
		for from, to := range t.Paths {
			paths[real(from)] = each(to, real)
		}
		t.Paths = paths
		t.Effects = each(t.Effects, func(s strength) strength { return strength{cmp.Or(n.effects[s.ID], s.ID), s.N} })
		return t
	})
	d.Effects = each(d.Effects, func(e effectDraft) effectDraft { e.ID = cmp.Or(n.effects[e.ID], e.ID); return e })
	return d
}

func each[T any](all []T, change func(T) T) []T {
	list := make([]T, 0, len(all))
	for _, one := range all {
		list = append(list, change(one))
	}
	return list
}
