package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Each fragment can have multiple reactions while its card is in use.

type fragment struct {
	fragmentDraft
	Says   string   `json:"says"` // what it does, in the game's words
	File   string   `json:"file"`
	Lua    string   `json:"lua"`
	Locked string   `json:"locked,omitempty"` // why the form can't change it
	Others []string `json:"others"`           // the parts it leaves alone
}

// fragmentDraft is the part of a fragment that the form can change.
type fragmentDraft struct {
	ID     string         `json:"id"` // for a new one, whatever the page calls it until it's saved
	Name   string         `json:"name"`
	Fits   string         `json:"fits"` // which sort of card it can go in, or nothing for any
	Text   string         `json:"text"`
	Answer *modifierValue `json:"answer,omitempty"`
	When   string         `json:"when"`
	Does   []deed         `json:"does"`
	Extra  []reaction     `json:"extra,omitempty"`
	Was    string         `json:"was"` // its Lua when the page read it, or nothing if it's new
}

var fragmentFields = []string{"id", "class", "name", "text", "fits"}

func (b block) fragment() fragment {
	f := fragment{File: b.file, Lua: b.text, Others: []string{}}
	f.ID, f.Name, f.Text, f.Fits, f.Does = unquoted(b.value("id")), unquoted(b.value("name")), unquoted(b.value("text")), unquoted(b.value("fits")), []deed{}
	_, others := b.moments()
	f.Others = append(f.Others, others...)
	groups, err := readReactions(b, isMoment)
	if f.Fits == "" && b.has("fits") != "" || err != nil || len(groups) == 0 {
		f.Locked = "This fragment uses custom Lua."
		return f
	}
	f.When, f.Answer, f.Does, f.Extra = groups[0].When, groups[0].Answer, groups[0].Does, groups[1:]
	return f
}

// moments is every field that says when it does something, and then any others that the form leaves alone.
func (b block) moments() (does, others []string) {
	for _, one := range b.fields {
		switch {
		case slices.Contains(fragmentFields, one.key):
		case strings.HasPrefix(one.key, "on_"), strings.HasPrefix(one.key, "before_"), one.key == "after_removed":
			does = append(does, one.key)
		default:
			others = append(others, one.key+" = "+b.text[one.valueFrom:one.valueTo])
		}
	}
	return does, others
}

// lua is what it does, once it's been checked.
func (d fragmentDraft) lua() (string, error) {
	switch {
	case len(d.Does) == 0 && d.Answer == nil:
		return "", errors.New("a fragment needs to do something")
	case strings.TrimSpace(d.Name) == "":
		return "", errors.New("every fragment needs a name")
	case strings.TrimSpace(d.Text) == "":
		return "", fmt.Errorf("%s needs some wording", d.Name)
	case !isMoment(d.When):
		return "", fmt.Errorf("the form doesn't know when %q is", d.When)
	}
	return d.groups()[0].body()
}

// newLua is written the same way as the rest of the fragments.
func (d fragmentDraft) newLua(class string) (string, error) {
	does, err := d.lua()
	if err != nil {
		return "", err
	}
	fits := ""
	if d.Fits != "" {
		fits = " fits = " + quote(d.Fits) + ","
	}
	text := fmt.Sprintf("fragment {\n  id = %s, class = %s, name = %s,%s\n  text = %s,\n  %s = %s,\n}", quote(d.ID), quote(class), quote(d.Name), fits, quote(d.Text), d.When, does)
	return writeReactions(text, d.groups()[:1], d.groups(), isMoment)
}

// changeFragment writes whatever's different, and nothing else.
func (b block) changeFragment(d fragmentDraft) (string, error) {
	was := b.fragment()
	if was.Locked != "" {
		return "", errors.New(was.Locked)
	}
	if _, err := d.lua(); err != nil {
		return "", err
	}
	text := changed(b.text, "name", quote(was.Name), quote(d.Name), "id", " ")
	text = changed(text, "fits", quote(was.Fits), quote(d.Fits), "name", " ")
	text = changed(text, "text", quote(was.Text), quote(d.Text), "name", "\n  ")
	return writeReactions(text, was.groups(), d.groups(), isMoment)
}

// Keep the first reaction in the original draft fields for recovery of older local drafts.
func (d fragmentDraft) groups() []reaction {
	return append([]reaction{{d.When, d.Answer, d.Does}}, d.Extra...)
}
