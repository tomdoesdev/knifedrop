package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"knifedrop/sim"
)

// Prefer source order for editing. If evaluating the table required Lua,
// still show the actual effects from the catalog, but protect the expression.
func auraEffects(a sim.Aura, b block) (list []strength, inline, locked bool) {
	actual, inline := a.EffectStrengths()
	fields, ok := effectFields(b.value("effects"))
	list = make([]strength, 0, len(actual))
	for _, f := range fields {
		if actual[sim.EffectID(f.ID)] != f.N {
			ok = false
		}
		list = append(list, f.strength)
	}
	if ok && len(list) == len(actual) && simpleFieldKey(b, "effects") {
		return list, inline, false
	}
	list = list[:0]
	for _, id := range slices.Sorted(maps.Keys(actual)) {
		list = append(list, strength{string(id), actual[id]})
	}
	return list, inline, true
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

type effectField struct {
	strength
	words []token // key, equals, strength and optional separator
}

// Only patch the tokens of a plain mapping. Unlike regenerating a table,
// this preserves true, formatting, separators and even comments between
// the key and value. Ambiguous duplicate keys stay read-only.
func effectFields(source string) ([]effectField, bool) {
	if source == "" {
		return nil, true
	}
	words := tokens(source)
	if len(words) < 2 || source[words[0].from] != '{' || source[words[len(words)-1].from] != '}' {
		return nil, false
	}
	inside := words[1 : len(words)-1]
	var fields []effectField
	seen := map[string]bool{}
	for len(inside) > 0 {
		size := fieldSize(source, inside)
		f, ok := readEffectField(source, inside[:size])
		if !ok || seen[f.ID] {
			return nil, false
		}
		seen[f.ID] = true
		fields = append(fields, f)
		inside = inside[size:]
	}
	return fields, true
}

// An unscaled Lua flag and a strength of one are equivalent in combat.
// Keep the original token available so changing a neighbor preserves true.
func readEffectField(source string, words []token) (effectField, bool) {
	value := func(i int) string { return source[words[i].from:words[i].to] }
	size := len(words)
	if size == 4 && strings.ContainsAny(value(3), ",;") {
		size--
	}
	if size != 3 || !effectID.MatchString(value(0)) || value(1) != "=" {
		return effectField{}, false
	}
	n, err := strconv.Atoi(value(2))
	if value(2) == "true" {
		n, err = 1, nil
	}
	return effectField{strength{value(0), n}, words}, err == nil && n > 0
}

// Existing handwritten values above the authoring limit may be kept.
func validStrength(s strength, previous []strength) bool {
	return effectID.MatchString(s.ID) && s.N >= 1 && (s.N <= 99 || slices.Contains(previous, s))
}

func validateAuraEffects(next []strength, was statusDraft) error {
	if slices.Equal(next, was.Effects) {
		return nil
	}
	if was.EffectsLocked {
		return errors.New("this aura’s effects are defined in Lua")
	}
	seen := map[string]bool{}
	for _, s := range next {
		if !validStrength(s, was.Effects) {
			return errors.New("choose an effect and a whole strength from 1 to 99")
		}
		if seen[s.ID] {
			return fmt.Errorf("only add %s once per aura", s.ID)
		}
		seen[s.ID] = true
	}
	return nil
}

func effectTable(all []strength) string {
	return "{ " + effectBody(all) + " }"
}

func effectBody(all []strength) string {
	parts := make([]string, len(all))
	for i, s := range all {
		parts[i] = s.ID + " = " + strconv.Itoa(s.N)
	}
	return strings.Join(parts, ", ")
}

// Match existing rows by ID, not by position. Deleting an earlier row
// mustn't move a surviving effect away from an author's comment about it.
func patchAuraEffects(text string, before, next []strength) (string, error) {
	if slices.Equal(before, next) {
		return text, nil
	}
	source := again(text).value("effects")
	if source == "" {
		return set(text, "effects", effectTable(next), "name", " "), nil
	}
	fields, ok := effectFields(source)
	if !ok {
		return "", errCode
	}
	source, remaining := editStrengths(source, fields, next)
	source = finishEffects(source, fields, remaining)
	return set(text, "effects", source, "name", " "), nil
}

// Splice backwards so an edit cannot invalidate the offsets still to use.
func editStrengths(source string, fields []effectField, next []strength) (string, []strength) {
	remaining := slices.Clone(next)
	for _, f := range slices.Backward(fields) {
		at := slices.IndexFunc(remaining, func(s strength) bool { return s.ID == f.ID })
		if at < 0 {
			source = removeEffectField(source, f)
			continue
		}
		if n := remaining[at].N; n != f.N {
			w := f.words[2]
			source = source[:w.from] + strconv.Itoa(n) + source[w.to:]
		}
		remaining = slices.Delete(remaining, at, at+1)
	}
	return source, remaining
}

// Match the source's trailing separator style. Insert additions after
// existing comments so a note on the last effect stays with it.
func finishEffects(source string, fields []effectField, additions []strength) string {
	words := tokens(source)
	last, end := words[len(words)-2], words[len(words)-1].from
	trailing := len(fields) > 0 && len(fields[len(fields)-1].words) == 4
	final := source[last.from:last.to]
	if len(additions) == 0 && !trailing && strings.ContainsAny(final, ",;") {
		return source[:last.from] + source[last.to:]
	}
	if len(additions) == 0 {
		return source
	}
	comma := ""
	if !strings.ContainsAny(final, "{,;") {
		comma = ","
	}
	body := effectBody(additions)
	if trailing {
		body += ","
	}
	tail := source[last.to:end]
	if strings.Contains(tail, "--") {
		return source[:last.to] + comma + tail + "  " + body + "\n" + source[end:]
	}
	return source[:last.to] + comma + " " + body + source[last.to:]
}

// Whitespace belongs to a plain entry, but comments inside it belong to
// the file. In that case strip only the individual code tokens.
func removeEffectField(source string, f effectField) string {
	from, to := f.words[0].from, f.words[len(f.words)-1].to
	if !strings.Contains(source[from:to], "--") {
		return strings.TrimRight(source[:from], " ") + source[to:]
	}
	for _, w := range slices.Backward(f.words) {
		source = source[:w.from] + source[w.to:]
	}
	return source
}
