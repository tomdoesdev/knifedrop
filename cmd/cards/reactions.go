package main

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"knifedrop/sim"
)

// Both fragments and effects use native aura hooks. This lets the game own
// ordering, duration, per-copy limits and which events have a target.
type reaction struct {
	When   string         `json:"when"`
	Answer *modifierValue `json:"answer,omitempty"`
	Does   []deed         `json:"does"`
}

var hooks = sim.AuraHooks()

// A fragment lives only for the active card. The loader owns that list.
func isMoment(key string) bool { return hooks[sim.When(key)].Card }

func validReaction(when string) bool {
	_, ok := hooks[sim.When(when)]
	return ok
}

func readReactions(b block, valid func(string) bool) ([]reaction, error) {
	keys, _ := b.moments()
	var out []reaction
	for _, key := range keys {
		r := reaction{When: key, Does: []deed{}}
		if !valid(key) || !r.read(b.value(key)) {
			return nil, errCode
		}
		out = append(out, r)
	}
	return out, nil
}

// Keep handwritten functions and commented action lists read-only.
func (r *reaction) read(text string) bool {
	if strings.Contains(text, "--") {
		return false
	}
	if hooks[sim.When(r.When)].Modifier {
		r.Answer = readAnswer(text)
		return r.Answer != nil
	}
	actions, err := deedsIn(text)
	r.Does = actions
	return err == nil && len(actions) > 0
}

// Check names before interpolating field keys. No two sections may silently
// overwrite each other, even if their first actions happen to match.
func writeReactions(text string, old, next []reaction, valid func(string) bool) (string, error) {
	seen := map[string]bool{}
	// Each new field is inserted immediately after text. Insert backwards to preserve display order.
	for _, r := range slices.Backward(next) {
		if seen[r.When] || !valid(r.When) {
			return "", fmt.Errorf("choose a distinct trigger for %q", r.When)
		}
		seen[r.When] = true
		body, err := r.body()
		if err != nil {
			return "", err
		}

		text = changed(text, r.When, previousList(old, r.When), body, "text", "\n  ")
	}
	return removeUnused(text, old, seen), nil
}

func removeUnused(text string, old []reaction, seen map[string]bool) string {
	for _, r := range old {
		if !seen[r.When] {
			text = remove(text, r.When)
		}
	}
	return text
}

func (r reaction) body() (string, error) {
	if hooks[sim.When(r.When)].Modifier {
		if len(r.Does) > 0 || r.Answer == nil {
			return "", errors.New("a modifier needs one amount")
		}
		return r.Answer.lua()
	}
	if r.Answer != nil || len(r.Does) == 0 {
		return "", errors.New("add an action to each trigger")
	}
	return listOf(r.Does)
}

func previousList(list []reaction, when string) string {
	for _, r := range list {
		if r.When == when {
			body, _ := r.body()
			return body
		}
	}
	return ""
}

// The editor can change the common grant to all negative cards. Keep more
// specific filters in Lua to preserve their exact card selection.
var negativeCards = regexp.MustCompile(`^\{\s*([a-z][a-z0-9_]*)\s*=\s*"junk"\s*,?\s*\}$`)

func playAs(id string) string {
	if id == "" {
		return ""
	}
	return "{ " + id + " = \"junk\" }"
}

func editableField(key string) bool {
	return validReaction(key) || slices.Contains([]string{"id", "name", "text", "once_a_turn", "after", "tags", "only", "bad", "adds", "signs", "play_as", "aura"}, key)
}

// A native effect must be completely understood before any edit. Metadata
// stays in place and scripts or computed fields remain read-only.
func (e *effectEntry) native(b block) bool {
	for _, field := range b.fields {
		if !editableField(field.key) {
			return false
		}
	}
	if text := b.value("play_as"); text != "" {
		found := negativeCards.FindStringSubmatch(text)
		if found == nil {
			return false
		}
		e.PlayAs = found[1]
	}
	groups, err := readReactions(b, validReaction)
	if err != nil {
		return false
	}
	e.Adds = unquoted(b.value("adds"))
	e.Groups = groups
	e.Only = unquoted(b.value("only"))
	e.Bad = b.value("bad") == "true"
	return e.checkNative() == nil
}

func (d effectDraft) checkNative() error {
	if d.Only != "" && d.Only != "them" && d.Only != "you" {
		return errors.New("unknown effect holder")
	}
	if d.PlayAs != "" && !effectID.MatchString(d.PlayAs) {
		return errors.New("choose a card to play as")
	}
	if d.Adds == "" && d.PlayAs == "" && len(d.Groups) == 0 {
		return errors.New("add a trigger or choose a stat or action")
	}
	return nil
}

func (d effectDraft) nativeLua(text string, was effectEntry) (string, error) {
	if err := d.checkNative(); err != nil {
		return "", err
	}
	if was.Rule.When != "" {
		text = remove(text, string(was.Rule.When))
		text = remove(text, "rule")
	}
	text = changed(text, "play_as", playAs(was.PlayAs), playAs(d.PlayAs), "text", " ")
	text = changed(text, "adds", quote(was.Adds), quote(d.Adds), "text", " ")
	text = changed(text, "only", quote(was.Only), quote(d.Only), "text", " ")
	if d.Bad != was.Bad {
		text = set(text, "bad", fmt.Sprint(d.Bad), "text", " ")
	}
	return writeReactions(text, was.Groups, d.Groups, validReaction)
}
