package main

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/yuin/gopher-lua/ast"
)

// A card is a block of Lua in a file, such as card { id = "jab", cost = 2 }, and so is a class.
// This finds one, and changes some of its fields. Everything else in the file stays exactly as it was.

// token is a word, a string, or a single character that isn't in one.
type token struct{ from, to int }

type block struct {
	file     string
	from, to int // where it is in the file
	text     string
	fields   []field
}

type field struct {
	key                string
	from, to           int // all of it, with its comma. These count from the start of the block
	valueFrom, valueTo int
}

func (b block) field(key string) (field, bool) {
	i := slices.IndexFunc(b.fields, func(f field) bool { return f.key == key })
	if i < 0 {
		return field{}, false
	}
	return b.fields[i], true
}

// value is what a field is set to, as it's written.
func (b block) value(key string) string {
	f, ok := b.field(key)
	if !ok {
		return ""
	}
	return b.text[f.valueFrom:f.valueTo]
}

// tokens leaves out spaces and comments.
func tokens(text string) []token {
	var all []token
	for at := 0; at < len(text); {
		size, counts := next(text[at:])
		if counts {
			all = append(all, token{at, at + size})
		}
		at += size
	}
	return all
}

// next is how long whatever comes next is, and whether it's a token.
func next(text string) (size int, counts bool) {
	switch c := text[0]; {
	case strings.HasPrefix(text, "--[["):
		return through(text, "]]"), false
	case strings.HasPrefix(text, "--"):
		return through(text, "\n"), false
	case strings.HasPrefix(text, "[["):
		return through(text, "]]"), true
	case c == '"' || c == '\'':
		return quoted(text), true
	case strings.IndexByte(" \t\r\n", c) >= 0:
		return 1, false
	}
	size = strings.IndexFunc(text, func(r rune) bool { return !inWord(r) })
	if size < 0 {
		size = len(text)
	}
	return max(size, 1), true
}

func inWord(r rune) bool {
	return r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

// through is up to the end of something, or all of the text if it never ends.
func through(text, end string) int {
	if i := strings.Index(text, end); i >= 0 {
		return i + len(end)
	}
	return len(text)
}

func quoted(text string) int {
	for i := 1; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case text[0]:
			return i + 1
		}
	}
	return len(text)
}

// opens and closes are what can have commas inside that don't end a field.
var (
	opens  = []string{"{", "(", "[", "function", "if", "do", "repeat"}
	closes = []string{"}", ")", "]", "end", "until"}
)

// deeper is how much further in a token takes you.
func deeper(word string) int {
	switch {
	case slices.Contains(opens, word):
		return 1
	case slices.Contains(closes, word):
		return -1
	}
	return 0
}

// blocksIn finds every card in some Lua, or every class, or whatever kind you ask for.
func blocksIn(file, text, kind string) []block {
	var all []block
	words := tokens(text)
	depth := 0
	for i, w := range words {
		word := text[w.from:w.to]
		if depth == 0 && word == kind && i+1 < len(words) && text[words[i+1].from] == '{' {
			all = append(all, newBlock(file, text, w.from, words[i+1:]))
		}
		depth += deeper(word)
	}
	return all
}

// newBlock is given everything from its opening bracket.
func newBlock(file, text string, from int, words []token) block {
	depth, last := 0, 0
	for i, w := range words {
		if depth += deeper(text[w.from:w.to]); depth == 0 {
			last = i
			break
		}
	}
	b := block{file: file, from: from, to: words[last].to}
	b.text = text[b.from:b.to]
	inside := words[1:max(last, 1)]
	for len(inside) > 0 {
		size := fieldSize(text, inside)
		if f, ok := b.newField(text, inside[:size]); ok {
			b.fields = append(b.fields, f)
		}
		inside = inside[size:]
	}
	return b
}

// fieldSize is how many tokens there are up to the comma that ends a field.
func fieldSize(text string, words []token) int {
	depth := 0
	for i, w := range words {
		word := text[w.from:w.to]
		if depth += deeper(word); depth == 0 && (word == "," || word == ";") {
			return i + 1
		}
	}
	return len(words)
}

// Lua permits a literal string key where a bare name would be reserved,
// e.g. ["or"]. Keep the original key tokens when replacing its value.
func fieldName(text string, words []token) (string, int) {
	word := func(i int) string { return text[words[i].from:words[i].to] }
	switch {
	case len(words) >= 3 && word(1) == "=":
		return word(0), 2
	case len(words) >= 5 && word(0) == "[" && word(2) == "]" && word(3) == "=":
		return unquoted(word(1)), 4
	}
	return "", 0
}

func (b block) newField(text string, words []token) (field, bool) {
	key, start := fieldName(text, words)
	if key == "" {
		return field{}, false
	}
	ends := words[len(words)-1]
	value := ends
	if text[ends.from:ends.to] == "," || text[ends.from:ends.to] == ";" {
		value = words[len(words)-2]
	}
	return field{
		key: key, from: words[0].from - b.from, to: ends.to - b.from,
		valueFrom: words[start].from - b.from, valueTo: value.to - b.from,
	}, true
}

// Require one complete table. A Lua expression may start with a table
// but select a different one when the content is loaded.
func literalTable(b block, key string) bool {
	text := b.value(key)
	if !simpleFieldKey(b, key) || !strings.HasPrefix(text, "{") {
		return false
	}
	node, err := expression(text)
	_, ok := node.(*ast.TableExpr)
	return err == nil && ok && again(table+text).text == table+text
}

// A computed top-level key may also assign the field. Refuse to insert
// a duplicate even if the compiled value happens to be an empty table.
func simpleFieldKey(b block, key string) bool {
	words := tokens(b.text)
	if len(words) < 3 {
		return false
	}
	inside := words[2 : len(words)-1]
	count := 0
	for len(inside) > 0 {
		if b.text[inside[0].from] == '[' {
			return false
		}
		if b.text[inside[0].from:inside[0].to] == key {
			count++
		}
		inside = inside[fieldSize(b.text, inside):]
	}
	return count <= 1
}

// A form that edits several fields needs unambiguous keys throughout.
// Check for computed keys once, then use the field index for duplicates.
func (b block) plainKeys() bool {
	seen := map[string]bool{}
	for _, f := range b.fields {
		if seen[f.key] {
			return false
		}
		seen[f.key] = true
	}
	return simpleFieldKey(b, "")
}

// again reads some changed text, so that more can be changed.
func again(text string) block {
	size, _ := next(text)
	return blocksIn("", text, text[:size])[0]
}

// set changes a field, or adds it after another one.
func set(text, key, value, after, space string) string {
	b := again(text)
	if f, ok := b.field(key); ok {
		return text[:f.valueFrom] + value + text[f.valueTo:]
	}
	f, ok := b.field(after)
	if !ok && len(b.fields) == 0 {
		// An empty options table may still contain the author's comments.
		at := tokens(text)[1].to
		return text[:at] + space + key + " = " + value + "," + text[at:]
	}
	if !ok {
		f = b.fields[len(b.fields)-1]
	}
	comma := ""
	if f.valueTo == f.to {
		comma = ","
	}
	return text[:f.to] + comma + space + key + " = " + value + "," + text[f.to:]
}

// remove takes a field out, and its line too if that leaves nothing on it.
func remove(text, key string) string {
	f, ok := again(text).field(key)
	if !ok {
		return text
	}
	before, after := text[:f.from], text[f.to:]
	line := strings.LastIndex(before, "\n") + 1
	rest, more, ends := strings.Cut(after, "\n")
	if ends && strings.TrimSpace(before[line:]) == "" && strings.TrimSpace(rest) == "" {
		return before[:line] + more
	}
	if strings.TrimSpace(rest) == "" {
		return strings.TrimRight(before, " ") + after
	}
	return before + strings.TrimLeft(after, " ")
}

// A paired aura shares the enclosing effect's source and revision.
// Keep its offsets so an edit can replace just that declaration.
func sourceBlocks(file, text, kind string) []block {
	all := blocksIn(file, text, kind)
	if kind == "aura" {
		for _, e := range blocksIn(file, text, "effect") {
			if e.pairedAura() {
				all = append(all, e)
			}
		}
	}
	return all
}

// findBlocks is every card in a folder, or whatever kind you ask for, by its id.
func findBlocks(files fs.FS, kind string) (map[string]block, error) {
	all := map[string]block{}
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path.Ext(name) != ".lua" {
			return err
		}
		text, err := fs.ReadFile(files, name)
		indexBlocks(all, sourceBlocks(name, string(text), kind))
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("looking for every %s: %w", kind, err)
	}
	return all, nil
}

// Computed IDs have no stable edit location. Optional aura expressions
// can evaluate to nil, so prefer a separate declaration if one exists.
func indexBlocks(all map[string]block, blocks []block) {
	for _, b := range blocks {
		id := unquoted(b.value("id"))
		if id == "" || b.pairedAura() && all[id].text != "" {
			continue
		}
		all[id] = b
	}
}
