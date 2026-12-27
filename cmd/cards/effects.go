package main

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/yuin/gopher-lua/ast"
)

// What a talent does in a fight is a list of effects, each with a strength. The form can change
// an effect that does a list of things at one moment. Any other is code, so it can only be given
// to a talent as it is.

type effect struct {
	effectDraft
	File   string   `json:"file"`
	Lua    string   `json:"lua"`
	Locked string   `json:"locked,omitempty"` // why the form can't change it
	Others []string `json:"others"`           // the parts it leaves alone
}

// effectDraft is the part of an effect that the form can change.
type effectDraft struct {
	ID   string `json:"id"` // for a new one, whatever the page calls it until it's saved
	Name string `json:"name"`
	Text string `json:"text"`
	When string `json:"when"`
	Does []deed `json:"does"`
	Once bool   `json:"once"`          // only the first time each turn
	Was  string `json:"was,omitempty"` // its Lua when the page read it, or nothing if it's new
}

// itsStrength is a number that's as big as the effect is strong.
const itsStrength = "n"

var effectFields = []string{"id", "name", "text", "once_a_turn"}

func effectsIn(files fs.FS) ([]effect, error) {
	blocks, err := findBlocks(files, "effect")
	var all []effect
	for _, b := range blocks {
		all = append(all, b.effect())
	}
	slices.SortFunc(all, func(a, b effect) int { return strings.Compare(a.Name+a.ID, b.Name+b.ID) })
	return all, err
}

func (b block) effect() effect {
	e := effect{File: b.file, Lua: b.text, Others: []string{}}
	e.ID, e.Name, e.Text = unquoted(b.value("id")), unquoted(b.value("name")), unquoted(b.value("text"))
	e.Once, e.Does = b.value("once_a_turn") == "true", []deed{}
	var does []string // everything it does, and when
	for _, f := range b.fields {
		switch {
		case slices.Contains(effectFields, f.key):
		case isMoment(f.key), strings.HasPrefix(f.key, "on_"), strings.HasPrefix(f.key, "before_"):
			does = append(does, f.key)
		default:
			e.Others = append(e.Others, f.key+" = "+b.text[f.valueFrom:f.valueTo])
		}
	}
	if len(does) != 1 || !isMoment(does[0]) {
		e.Locked = "it does more than one thing, or answers a question, so you can only change it in its file"
		return e
	}
	e.When = does[0]
	list, err := effectDeeds(b.value(e.When))
	if err != nil || len(list) == 0 {
		e.Locked = "some of it is written as code, so you can only change it in its file"
		return e
	}
	e.Does = list
	return e
}

// effectDeeds is like deedsIn, but a number can be n, which is how strong the effect is.
func effectDeeds(text string) ([]deed, error) {
	items, err := itemsIn(text)
	var all []deed
	for _, item := range items {
		d, ok := deedCalled(item)
		if !ok || !d.fitsEffect() {
			return nil, errCode
		}
		all = append(all, d)
	}
	return all, err
}

func deedCalled(e ast.Expr) (deed, bool) {
	call, ok := e.(*ast.FuncCallExpr)
	if !ok {
		return deed{}, false
	}
	name, ok := call.Func.(*ast.IdentExpr)
	if !ok {
		return deed{}, false
	}
	d := deed{Name: name.Value, Args: []any{}}
	for _, a := range call.Args {
		if v, ok := a.(*ast.IdentExpr); ok && v.Value == itsStrength {
			d.Args = append(d.Args, itsStrength)
		} else {
			d.Args = append(d.Args, literal(a)) // nil doesn't fit anything
		}
	}
	return d, true
}

func (d deed) fitsEffect() bool {
	w, ok := wayCalled(d.Name)
	return ok && w.fits(d.fixed().Args)
}

// isStrength is whether an argument is n, and not some text that says "n".
func (d deed) isStrength(i int) bool {
	w, _ := wayCalled(d.Name)
	return i < len(w.Args) && w.Args[i].Kind == aNumber && d.Args[i] == itsStrength
}

// fixed has a number in place of every n.
func (d deed) fixed() deed {
	args := slices.Clone(d.Args)
	for i := range args {
		if d.isStrength(i) {
			args[i] = 1.0
		}
	}
	return deed{d.Name, args}
}

func effectList(all []deed) (string, error) {
	var calls []string
	for _, d := range all {
		call, err := d.effectLua()
		if err != nil {
			return "", err
		}
		calls = append(calls, call)
	}
	if len(calls) == 0 {
		return "", errors.New("an effect needs to do something")
	}
	return "{ " + strings.Join(calls, ", ") + " }", nil
}

// effectLua is like lua, but a number can be n.
func (d deed) effectLua() (string, error) {
	if _, err := d.fixed().lua(); err != nil {
		return "", err
	}
	var args []string
	for i, a := range d.filledIn() {
		if s, ok := a.(string); ok && !d.isStrength(i) {
			a = quote(s)
		}
		args = append(args, fmt.Sprint(a))
	}
	return d.Name + "(" + strings.Join(args, ", ") + ")", nil
}

func (d effectDraft) check() error {
	switch {
	case strings.TrimSpace(d.Name) == "":
		return errors.New("every effect needs a name")
	case strings.TrimSpace(d.Text) == "":
		return fmt.Errorf("%s needs some wording", d.Name)
	case !isMoment(d.When):
		return fmt.Errorf("the form doesn't know when %q is", d.When)
	}
	return nil
}

// newLua is written the same way as the rest of the effects.
func (d effectDraft) newLua() (string, error) {
	does, err := effectList(d.Does)
	if err := errors.Join(d.check(), err); err != nil {
		return "", err
	}
	once := ""
	if d.Once {
		once = " once_a_turn = true,"
	}
	return fmt.Sprintf("effect {\n  id = %s, name = %s,%s\n  text = %s,\n  %s = %s,\n}", quote(d.ID), quote(d.Name), once, quote(d.Text), d.When, does), nil
}

// changeEffect writes whatever's different, and nothing else.
func (b block) changeEffect(d effectDraft) (string, error) {
	was := b.effect()
	if was.Locked != "" {
		return "", errors.New(was.Locked)
	}
	does, wrong := effectList(d.Does)
	if err := errors.Join(d.check(), wrong); err != nil {
		return "", err
	}
	wasDoes, _ := effectList(was.Does) // it came from the file, so it's fine
	text := changed(b.text, "name", quote(was.Name), quote(d.Name), "id", " ")
	text = changed(text, "once_a_turn", onlyTrue(was.Once), onlyTrue(d.Once), "name", " ")
	text = changed(text, "text", quote(was.Text), quote(d.Text), "name", "\n  ")
	if was.When != d.When {
		text = set(text, d.When, does, was.When, "\n  ")
		return remove(text, was.When), nil
	}
	return changed(text, d.When, wasDoes, does, "text", "\n  "), nil
}

func onlyTrue(is bool) string {
	if is {
		return "true"
	}
	return ""
}
