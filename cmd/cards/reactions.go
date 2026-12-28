package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"knifedrop/sim"
)

// Both fragments and effects use native aura hooks. This lets the game own
// ordering, duration, per-copy limits and which events have a target.
type reaction struct {
	When string `json:"when"`
	Does []deed `json:"does"`
}

// Native action lists can also run on a status holder. These extra
// moments are unavailable to player-only numeric modifiers.
var holderTriggers = []string{"on_applied", "before_removed", "on_time_up", "after_removed", "on_giver_died", "on_hurting", "on_miss", "on_death"}

func validReaction(when string) bool {
	return slices.Contains(holderTriggers, when) || strings.HasPrefix(when, "on_") && slices.ContainsFunc(sim.RuleTriggers(), func(t sim.Trigger) bool { return string(t.When) == when })
}

func readReactions(b block, valid func(string) bool) ([]reaction, error) {
	keys, _ := b.moments()
	var out []reaction
	for _, key := range keys {
		text := b.value(key)
		if !valid(key) || strings.Contains(text, "--") {
			return nil, errCode
		}
		actions, err := deedsIn(text)
		if err != nil || len(actions) == 0 {
			return nil, errCode
		}
		out = append(out, reaction{key, actions})
	}
	return out, nil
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
	if len(r.Does) == 0 {
		return "", errors.New("add an action to each trigger")
	}
	return listOf(r.Does)
}

func previousList(list []reaction, when string) string {
	for _, r := range list {
		if r.When == when {
			body, _ := listOf(r.Does)
			return body
		}
	}
	return ""
}

// A native effect must be completely understood before any edit. Metadata
// stays in place and scripts or computed fields remain read-only.
func (e *effectEntry) native(b block) bool {
	for _, field := range b.fields {
		if validReaction(field.key) {
			continue
		}
		if !slices.Contains([]string{"id", "name", "text", "once_a_turn", "after", "only", "bad", "adds"}, field.key) {
			return false
		}
	}
	groups, err := readReactions(b, validReaction)
	if err != nil {
		return false
	}
	e.Adds = unquoted(b.value("adds"))
	e.Groups = groups
	e.Only = unquoted(b.value("only"))
	e.Bad = b.value("bad") == "true"
	return len(groups) > 0 || e.Adds != ""
}

func (d effectDraft) nativeLua(text string, was effectEntry) (string, error) {
	if d.Only != "" && d.Only != "them" && d.Only != "you" {
		return "", errors.New("unknown effect holder")
	}
	if d.Adds == "" && len(d.Groups) == 0 {
		return "", errors.New("add a trigger or choose a stat")
	}
	if was.Rule.When != "" {
		text = remove(text, string(was.Rule.When))
		text = remove(text, "rule")
	}
	text = changed(text, "adds", quote(was.Adds), quote(d.Adds), "text", " ")
	text = changed(text, "only", quote(was.Only), quote(d.Only), "text", " ")
	if d.Bad != was.Bad {
		text = set(text, "bad", fmt.Sprint(d.Bad), "text", " ")
	}
	return writeReactions(text, was.Groups, d.Groups, validReaction)
}
