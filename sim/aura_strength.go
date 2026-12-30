package sim

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Something that gives out an aura often has to say how strong it is. Words can read that from the aura, so that
// each number is only written in one place: {gripped.gripped_home} is how strong the effect "gripped_home" is in the aura
// "gripped", for one stack. {weaken.lasts} is how many turns "weaken" lasts.
//
// It's the number in the Lua file, so it never changes in a fight. A Placeholder is for something that does.

// Match {{ first and leave it alone, because a card's description uses that for a brace.
var strengthWord = regexp.MustCompile(`\{\{|\{([a-z][a-z0-9_]*)\.([a-z][a-z0-9_]*)\}`)

// withStrengths fills in every number that some words read from an aura.
func (in *interpreter) withStrengths(text string) (string, error) {
	var wrong error
	filled := strengthWord.ReplaceAllStringFunc(text, func(word string) string {
		if word == "{{" {
			return word
		}
		id, key, _ := strings.Cut(strings.Trim(word, "{}"), ".")
		n, err := in.auraNumber(AuraID(id), key)
		wrong = errors.Join(wrong, err)
		return strconv.Itoa(n)
	})
	return filled, wrong
}

func (in *interpreter) auraNumber(id AuraID, key string) (int, error) {
	a, ok := in.auras[id]
	if !ok {
		return 0, fmt.Errorf("there's no aura called %q", id)
	}
	if key == "lasts" {
		return a.usual.Turns, invalidIf(a.usual.Turns == 0, "%s doesn't last for a number of turns", id)
	}
	p, ok := find(a.parts, func(p part) bool { return p.ID == EffectID(key) })
	if !ok {
		return 0, fmt.Errorf("%s doesn't have %q", id, key)
	}
	return p.strength, nil
}

// fillEffects does it for the effects, once every aura has been read. Each aura already has a copy of its own.
func (in *interpreter) fillEffects() error {
	for i := range in.effects {
		if err := in.fillEffect(&in.effects[i]); err != nil {
			return in.wrong("effect", string(in.effects[i].ID), ": %v", err)
		}
	}
	for id, a := range in.auras {
		in.reword(&a)
		in.auras[id] = a
	}
	return nil
}

// reword gives an aura the finished words of its effects. A part with no ID is what the aura does itself.
func (in *interpreter) reword(a *Aura) {
	for i, p := range a.parts {
		if e, ok := find(in.effects, func(e Effect) bool { return e.ID == p.ID }); ok {
			a.parts[i].Effect.text, a.parts[i].own = e.text, e.own
		}
	}
	a.Text = a.words(1, "")
}

func (in *interpreter) fillEffect(e *Effect) error {
	text, wrong := in.withStrengths(e.text)
	e.text = text
	for i, line := range e.own {
		filled, err := in.withStrengths(line)
		e.own[i], wrong = filled, errors.Join(wrong, err)
	}
	return wrong
}
