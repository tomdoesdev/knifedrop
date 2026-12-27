package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/gopher-lua/ast"
	"github.com/yuin/gopher-lua/parse"

	"knifedrop/sim"
)

// draft is the part of a card that the form can change.
type draft struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Cost        int           `json:"cost"`
	Description string        `json:"description"`
	Critical    string        `json:"critical"`
	Keywords    []sim.Keyword `json:"keywords"` // nil if the page didn't say, so they stay as they are
	Range       []int         `json:"range"`    // the first and last rank of its bonus, or nothing
	Does        []deed        `json:"does"`     // nothing if the form can't change it
	InRange     []deed        `json:"in_range"` // the bonus
}

type deed struct {
	Name string `json:"name"`
	Args []any  `json:"args"`
}

// These are where a card can say what it does. It only has one of them.
var mainFields = []string{"on_use", "on_strike", "on_turn"}

// formFields is everything the form can change.
var formFields = append([]string{"id", "name", "cost", "keywords", "description", "critical", "range", "in_range"}, mainFields...)

// mainField is which of them a card has, or nothing if it's some other kind of card.
func (b block) mainField() string {
	i := slices.IndexFunc(mainFields, func(key string) bool { _, ok := b.field(key); return ok })
	if i < 0 {
		return ""
	}
	return mainFields[i]
}

// draft reads a card. It says no if any of it is more than the form could show.
func (b block) draft() (draft, error) {
	d := draft{
		ID: unquoted(b.value("id")), Name: unquoted(b.value("name")),
		Description: unquoted(b.value("description")), Critical: unquoted(b.value("critical")),
	}
	var wrong, bad, worse, worst, oops error
	d.Cost, wrong = strconv.Atoi(b.value("cost"))
	d.Keywords, oops = keywordsIn(b.value("keywords"))
	d.Range, bad = numbersIn(b.value("range"))
	d.InRange, worse = deedsIn(b.value("in_range"))
	d.Does, worst = deedsIn(b.value(b.mainField()))
	if err := errors.Join(wrong, bad, worse, worst, oops); err != nil {
		return d, errors.New("some of this card is written as code, so you can only change it in its file")
	}
	if d.Does == nil {
		return d, errors.New("this card gives you a choice, so you can only change it in its file")
	}
	return d, nil
}

// others is what the form leaves alone, as it's written.
func (b block) others() []string {
	all := []string{}
	for _, f := range b.fields {
		if !slices.Contains(formFields, f.key) {
			all = append(all, f.key+" = "+b.text[f.valueFrom:f.valueTo])
		}
	}
	return all
}

// change writes whatever's different, and nothing else.
func (b block) change(d draft) (string, error) {
	was, err := b.draft()
	if err != nil {
		return "", err
	}
	if d.Keywords == nil {
		d.Keywords = was.Keywords
	}
	does, wrong := listOf(d.Does)
	inRange, worse := listOf(d.InRange)
	if err := errors.Join(wrong, worse, known(d.Keywords)); err != nil {
		return "", err
	}
	wasDoes, _ := listOf(was.Does) // they came from the file, so they're fine
	wasInRange, _ := listOf(was.InRange)
	text := b.text
	for _, c := range []struct{ key, was, is, after, space string }{
		{"name", quote(was.Name), quote(d.Name), "id", " "},
		{"cost", strconv.Itoa(was.Cost), strconv.Itoa(d.Cost), "name", " "},
		{"keywords", keywordList(was.Keywords), keywordList(d.Keywords), "cost", " "},
		{"description", quote(was.Description), quote(d.Description), "cost", "\n  "},
		{"critical", quote(was.Critical), quote(d.Critical), "description", "\n  "},
		{b.mainField(), wasDoes, does, "", "\n  "},
		{"range", ranks(was.Range), ranks(d.Range), "", "\n  "},
		{"in_range", wasInRange, inRange, "range", " "},
	} {
		text = changed(text, c.key, c.was, c.is, c.after, c.space)
	}
	return text, nil
}

func changed(text, key, was, is, after, space string) string {
	switch is {
	case was:
		return text
	case "":
		return remove(text, key)
	}
	return set(text, key, is, after, space)
}

// quote is nothing if there's nothing to say, so the field can go.
func quote(s string) string {
	if s == "" {
		return ""
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", "").Replace(s) + `"`
}

// keywordList is keywords as Lua, or nothing if there aren't any.
func keywordList(words []sim.Keyword) string {
	var all []string
	for _, w := range words {
		all = append(all, quote(string(w)))
	}
	if len(all) == 0 {
		return ""
	}
	return "{ " + strings.Join(all, ", ") + " }"
}

func known(words []sim.Keyword) error {
	for _, w := range words {
		if !slices.Contains(sim.EveryKeyword(), w) {
			return fmt.Errorf("there's no keyword called %q", w)
		}
	}
	return nil
}

func ranks(r []int) string {
	if len(r) != 2 {
		return ""
	}
	return fmt.Sprintf("{ %d, %d }", r[0], r[1])
}

// listOf is a list of deeds as Lua. Only ones the form knows can be in it, because whatever's
// in there is run as code.
func listOf(all []deed) (string, error) {
	var calls []string
	for _, d := range all {
		call, err := d.lua()
		if err != nil {
			return "", err
		}
		calls = append(calls, call)
	}
	if len(calls) == 0 {
		return "", nil
	}
	return "{ " + strings.Join(calls, ", ") + " }", nil
}

func (d deed) lua() (string, error) {
	w, ok := wayCalled(d.Name)
	if !ok {
		return "", fmt.Errorf("the form doesn't know %q", d.Name)
	}
	args := d.filledIn()
	if !w.fits(args) {
		return "", fmt.Errorf("%q needs its boxes filled in", w.Label)
	}
	var all []string
	for _, a := range args {
		if s, ok := a.(string); ok {
			all = append(all, quote(s))
		} else {
			all = append(all, fmt.Sprint(a))
		}
	}
	return d.Name + "(" + strings.Join(all, ", ") + ")", nil
}

// filledIn leaves out empty boxes at the end. One before that is 1, which is what it means in
// Lua to leave out how many.
func (d deed) filledIn() []any {
	args := slices.Clone(d.Args)
	for len(args) > 0 && args[len(args)-1] == nil {
		args = args[:len(args)-1]
	}
	for i, a := range args {
		if a == nil && i > 0 {
			args[i] = 1.0
		}
	}
	return args
}

// The rest read a value as Lua.

func expression(text string) (ast.Expr, error) {
	chunk, err := parse.Parse(strings.NewReader("return "+text), "")
	if err != nil {
		return nil, err
	}
	return chunk[0].(*ast.ReturnStmt).Exprs[0], nil
}

func unquoted(text string) string {
	if text == "" {
		return ""
	}
	e, _ := expression(text)
	s, ok := e.(*ast.StringExpr)
	if !ok {
		return ""
	}
	return s.Value
}

var errCode = errors.New("it's written as code")

// itemsIn is everything in a list, or nothing if there's no list.
func itemsIn(text string) ([]ast.Expr, error) {
	if text == "" {
		return nil, nil
	}
	e, err := expression(text)
	if err != nil {
		return nil, err
	}
	t, ok := e.(*ast.TableExpr)
	if !ok {
		return nil, errCode
	}
	var all []ast.Expr
	for _, f := range t.Fields {
		if f.Key != nil {
			return nil, errCode
		}
		all = append(all, f.Value)
	}
	return all, nil
}

func numbersIn(text string) ([]int, error) {
	items, err := itemsIn(text)
	var all []int
	for _, item := range items {
		n, ok := literal(item).(float64)
		if !ok {
			return nil, errCode
		}
		all = append(all, int(n))
	}
	return all, err
}

func keywordsIn(text string) ([]sim.Keyword, error) {
	items, err := itemsIn(text)
	all := []sim.Keyword{}
	for _, item := range items {
		word, ok := literal(item).(string)
		if !ok {
			return nil, errCode
		}
		all = append(all, sim.Keyword(word))
	}
	return all, err
}

func deedsIn(text string) ([]deed, error) {
	items, err := itemsIn(text)
	var all []deed
	for _, item := range items {
		d, ok := deedFrom(item)
		if !ok {
			return nil, errCode
		}
		all = append(all, d)
	}
	return all, err
}

func deedFrom(e ast.Expr) (deed, bool) {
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
		d.Args = append(d.Args, literal(a)) // nil doesn't fit anything
	}
	w, ok := wayCalled(d.Name)
	return d, ok && w.fits(d.Args)
}

// literal is a number or a string, or nil if it's anything that has to be worked out.
func literal(e ast.Expr) any {
	switch e := e.(type) {
	case *ast.NumberExpr:
		if n, err := strconv.ParseFloat(e.Value, 64); err == nil {
			return n
		}
	case *ast.StringExpr:
		return e.Value
	}
	return nil
}
