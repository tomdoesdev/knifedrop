package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// A memory fragment does something extra while you use the card it's in. The form can change one that
// does a list of things at one moment. Any other is code, so you can only change it in its file.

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
	ID   string `json:"id"` // for a new one, whatever the page calls it until it's saved
	Name string `json:"name"`
	Fits string `json:"fits"` // which sort of card it can go in, or nothing for any
	Text string `json:"text"`
	When string `json:"when"`
	Does []deed `json:"does"`
	Was  string `json:"was"` // its Lua when the page read it, or nothing if it's new
}

var fragmentFields = []string{"id", "class", "name", "text", "fits"}

func (b block) fragment() fragment {
	f := fragment{File: b.file, Lua: b.text, Others: []string{}}
	f.ID, f.Name, f.Text, f.Fits, f.Does = unquoted(b.value("id")), unquoted(b.value("name")), unquoted(b.value("text")), unquoted(b.value("fits")), []deed{}
	does, others := b.moments()
	f.Others = append(f.Others, others...)
	if f.Fits == "" && b.has("fits") != "" || len(does) != 1 || !isMoment(does[0]) {
		f.Locked = "it does something that the form doesn't know, so you can only change it in its file"
		return f
	}
	list, err := deedsIn(b.value(does[0]))
	if err != nil || len(list) == 0 {
		f.Locked = "some of it is written as code, so you can only change it in its file"
		return f
	}
	f.When, f.Does = does[0], list
	return f
}

// moments is every field that says when it does something, and then any others that the form leaves alone.
func (b block) moments() (does, others []string) {
	for _, one := range b.fields {
		switch {
		case slices.Contains(fragmentFields, one.key):
		case strings.HasPrefix(one.key, "on_"), strings.HasPrefix(one.key, "before_"):
			does = append(does, one.key)
		default:
			others = append(others, one.key+" = "+b.text[one.valueFrom:one.valueTo])
		}
	}
	return does, others
}

// lua is what it does, once it's been checked.
func (d fragmentDraft) lua() (string, error) {
	does, err := listOf(d.Does)
	switch {
	case err != nil:
		return "", err
	case does == "":
		return "", errors.New("a fragment needs to do something")
	case strings.TrimSpace(d.Name) == "":
		return "", errors.New("every fragment needs a name")
	case strings.TrimSpace(d.Text) == "":
		return "", fmt.Errorf("%s needs some wording", d.Name)
	case !isMoment(d.When):
		return "", fmt.Errorf("the form doesn't know when %q is", d.When)
	}
	return does, nil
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
	return fmt.Sprintf("fragment {\n  id = %s, class = %s, name = %s,%s\n  text = %s,\n  %s = %s,\n}", quote(d.ID), quote(class), quote(d.Name), fits, quote(d.Text), d.When, does), nil
}

// changeFragment writes whatever's different, and nothing else.
func (b block) changeFragment(d fragmentDraft) (string, error) {
	was := b.fragment()
	if was.Locked != "" {
		return "", errors.New(was.Locked)
	}
	does, err := d.lua()
	if err != nil {
		return "", err
	}
	wasDoes, _ := was.lua() // it came from the file, so it's fine
	text := changed(b.text, "name", quote(was.Name), quote(d.Name), "id", " ")
	text = changed(text, "fits", quote(was.Fits), quote(d.Fits), "name", " ")
	text = changed(text, "text", quote(was.Text), quote(d.Text), "name", "\n  ")
	if was.When != d.When {
		text = set(text, d.When, does, was.When, "\n  ")
		return remove(text, was.When), nil
	}
	return changed(text, d.When, wasDoes, does, "text", "\n  "), nil
}
