package main

import (
	"errors"
	"strconv"
	"strings"
)

// The editor handles these exact, reversible forms. The client can select a
// form and a whole number, never an expression to evaluate as Lua.
type modifierForm struct {
	Key, Label, Prompt string
	Size               bool
	template           string
}

type modifierValue struct {
	Key    string
	Number int
}

var modifiers = []modifierForm{
	{"fixed", "Fixed amount", "Amount", false, "#"},
	{"strength", "Effect strength × stacks", "", false, "n"},
	{"size", "Event amount", "", true, "size"},
	{"fraction", "Portion of the event amount", "Divide by", true, "size / #"},
	{"scale", "Event amount × strength", "Divide by", true, "n * size / #"},
	{"dice_used", "Dice you’ve used this turn", "For every", false, "dice_used / #"},
	{"die_shows", "What this card’s dice show", "For every", false, "die_shows / #"},
	{"exertion", "Exertion on the bar", "For every", false, "exertion / #"},
	{"groups", "Strength per group of exertion", "For every", false, "n * (exertion / #)"},
	{"attacks", "Strength per attack played", "", false, "n * attacks"},
}

// Match data written by the form. Computed expressions and comments remain
// read-only so opening and saving a draft cannot discard authored logic.
func readAnswer(text string) *modifierValue {
	for _, form := range modifiers {
		prefix, suffix, variable := strings.Cut(form.template, "#")
		if !variable && text == prefix {
			return &modifierValue{form.Key, 1}
		}
		raw := strings.TrimSuffix(strings.TrimPrefix(text, prefix), suffix)
		value, err := strconv.Atoi(raw)
		m := &modifierValue{form.Key, value}
		if generated, invalid := m.lua(); variable && err == nil && invalid == nil && generated == text {
			return m
		}
	}
	return nil
}

func (m modifierValue) lua() (string, error) {
	for _, form := range modifiers {
		if m.Key != form.Key {
			continue
		}
		if m.Number < 0 || m.Number > 10000 || m.Number == 0 && m.Key != "fixed" {
			return "", errors.New("choose a whole amount up to 10000 and a positive divisor")
		}
		return strings.Replace(form.template, "#", strconv.Itoa(m.Number), 1), nil
	}
	return "", errCode
}
