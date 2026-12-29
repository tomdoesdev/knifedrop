package main

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/gopher-lua/ast"

	"knifedrop/sim"
)

// Effect drafts contain data only. The client cannot supply Lua or file paths
// to write. A fresh parse of the original definition controls every edit.
type effectDraft struct {
	ID, Name, Text     string
	Tags               []string
	Rule               sim.Rule
	Quick              *quickAction
	Status             *statusDraft
	Groups             []reaction
	Adds, Only, PlayAs string
	Bad                bool
	Once               bool
}

type effectEntry struct {
	effectDraft
	File, Lua, Locked string
	TagsLocked        bool
	ConsumesOwnStacks bool
	Uses              []string
}

var effectID = regexp.MustCompile("^[a-z][a-z0-9_]*$")
var plainGain = regexp.MustCompile(`^\{\s*gain\(\s*"([a-z][a-z0-9_]*)"\s*,\s*n\s*,\s*([1-9][0-9]?)\s*\)\s*,?\s*\}$`)
var plainAmount = regexp.MustCompile(`^\{\s*(block|recover|heal|draw|tire)\(\s*n\s*\)\s*,?\s*\}$`)

// Simple hooks such as Hard to Hurt already have a compact, lossless Lua
// representation. Recognize their shape without depending on a specific ID.
func simpleRule(w sim.When, text string) (sim.Rule, bool) {
	r := sim.Rule{When: w, Value: "strength", Times: 1, Divide: 1, Cap: 10000}
	if m := plainGain.FindStringSubmatch(text); m != nil {
		r.Do = "gain"
		r.Aura = sim.AuraID(m[1])
		r.Turns, _ = strconv.Atoi(m[2])
	} else if m := plainAmount.FindStringSubmatch(text); m != nil {
		r.Do = m[1]
	} else {
		return sim.Rule{}, false
	}
	return r, r.Validate() == nil
}

func readEntry(cat *sim.Catalog, id string, b block) effectEntry {
	e := effectEntry{File: b.file, Lua: b.text, effectDraft: effectDraft{ID: id, Name: unquoted(b.value("name")), Text: unquoted(b.value("text")), Once: b.value("once_a_turn") == "true"}}
	e.Tags = sim.EffectID(id).Tags(cat)
	e.TagsLocked = !editableTags(b, e.Tags)
	for _, f := range b.fields {
		if slices.Contains([]string{"id", "name", "text", "once_a_turn", "after", "tags"}, f.key) {
			continue
		}
		r, ok := ruleFrom(cat, id, b, f.key)
		if !ok || e.Rule.When != "" || strings.Contains(b.value(f.key), "--") {
			return e.readNative(b)
		}
		e.Rule = r
	}
	if e.Rule.When == "" {
		e.Locked = "This effect has no editable reaction."
	}
	return e
}

func (e effectEntry) readNative(b block) effectEntry {
	e.Rule = sim.Rule{}
	if !e.native(b) {
		e.Locked = "Custom Lua is preserved. Edit this definition in its source file."
	}
	return e
}

func ruleFrom(cat *sim.Catalog, id string, b block, key string) (sim.Rule, bool) {
	if key == "rule" {
		node, err := expression(b.value(key))
		if err != nil || !dataOnly(node) {
			return sim.Rule{}, false
		}
		return cat.RuleFor(sim.EffectID(id))
	}
	return simpleRule(sim.When(key), b.value(key))
}

// The loader can evaluate computed Lua fields. Replacing such an expression
// with its last result would silently erase the author's logic.
func dataOnly(node ast.Expr) bool {
	switch v := node.(type) {
	case *ast.StringExpr, *ast.NumberExpr, *ast.TrueExpr, *ast.FalseExpr:
		return true
	case *ast.UnaryMinusOpExpr:
		_, ok := v.Expr.(*ast.NumberExpr)
		return ok
	case *ast.TableExpr:
		return plainFields(v)
	}
	return false
}

func plainFields(v *ast.TableExpr) bool {
	for _, f := range v.Fields {
		if !dataOnly(f.Value) || f.Key != nil && !dataOnly(f.Key) {
			return false
		}
	}
	return true
}

func (d effectDraft) validate(debug bool, cat *sim.Catalog) error {
	if !effectID.MatchString(d.ID) || strings.HasPrefix(d.ID, "debug_") != debug || len(d.ID) > 96 {
		return errors.New("use a lowercase effect ID with the debug_ prefix only in debug content")
	}
	if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Text) == "" && !d.silentGrant(cat) {
		return errors.New("give the effect a name and description")
	}
	return d.validateResult(debug)
}

// Hidden grants have no generated player sentence. Preserve that choice
// when expanding the rule to an action list or reopening its native form.
func (d effectDraft) silentGrant(cat *sim.Catalog) bool {
	if d.Rule.When != "" {
		return d.Rule.Aura.Known(cat) && d.Rule.Aura.Kind(cat).Hidden
	}
	if d.Adds != "" || d.PlayAs != "" || len(d.Groups) == 0 {
		return false
	}
	return !slices.ContainsFunc(d.Groups, func(group reaction) bool {
		return group.Answer != nil || slices.ContainsFunc(group.Does, func(a deed) bool { return !a.hiddenGrant(cat) })
	})
}

// Find the aura argument by kind, including variants that start with ranks.
func (a deed) hiddenGrant(cat *sim.Catalog) bool {
	for i, arg := range waysByName[a.Name].Args {
		if arg.Kind == "aura" && i < len(a.Args) {
			id, _ := a.Args[i].(string)
			status := sim.AuraID(id)
			return status.Known(cat) && status.Kind(cat).Hidden
		}
	}
	return false
}

func (d effectDraft) validateResult(debug bool) error {
	if !debug && strings.HasPrefix(string(d.Rule.Aura), "debug_") {
		return errors.New("a game effect cannot grant a debug aura")
	}
	if d.Rule.When == "" {
		return nil
	}
	if d.Adds != "" || d.PlayAs != "" || len(d.Groups) > 0 {
		return errors.New("choose a rule or a list of reactions")
	}
	return d.Rule.Validate()
}

// Keep a simple reaction in its native notation whenever it is equivalent.
func simpleLua(r sim.Rule) string {
	call := r.Do + "(n)"
	if r.Do == "gain" {
		call = fmt.Sprintf("gain(%s, n, %d)", quote(string(r.Aura)), r.Turns)
	}
	text := "{ " + call + " }"
	back, ok := simpleRule(r.When, text)
	if ok && sameRule(r, back) {
		return text
	}
	return ""
}

func sameRule(a, b sim.Rule) bool {
	if !slices.Equal(a.Conditions, b.Conditions) {
		return false
	}
	return ruleLua(a) == ruleLua(b)
}

// ruleLua writes the canonical structured subset. Strings are always quoted,
// including condition operators and identifiers selected in the form.
func ruleLua(r sim.Rule) string {
	parts := []string{"when = " + quote(string(r.When)), "action = " + quote(r.Do), "value = " + quote(r.Value),
		fmt.Sprintf("times = %d, divide = %d, cap = %d", r.Times, r.Divide, r.Cap)}
	if r.Add != 0 || r.Minimum != 0 {
		parts = append(parts, fmt.Sprintf("add = %d, minimum = %d", r.Add, r.Minimum))
	}
	if r.RoundUp {
		parts = append(parts, "round_up = true")
	}
	if r.Aura != "" {
		parts = append(parts, fmt.Sprintf("aura = %s, turns = %d", quote(string(r.Aura)), r.Turns))
	}
	if r.Delay != "" {
		parts = append(parts, "delay = "+quote(r.Delay))
	}
	if r.Any {
		parts = append(parts, "any = true")
	}
	if len(r.Conditions) > 0 {
		parts = append(parts, "conditions = "+conditionsLua(r.Conditions))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func conditionsLua(conditions []sim.RuleCondition) string {
	var all []string
	for _, c := range conditions {
		all = append(all, fmt.Sprintf("{ value = %s, op = %s, number = %d }", quote(c.Value), quote(c.Op), c.Number))
	}
	return "{ " + strings.Join(all, ", ") + " }"
}

func (d effectDraft) rewrite(was effectEntry) (string, error) {
	if was.Locked != "" {
		return "", errors.New(was.Locked)
	}
	text, err := patchTags(d.metadata(was), was.Tags, d.Tags)
	if err != nil {
		return "", err
	}
	if d.Rule.When == "" {
		return d.nativeLua(text, was)
	}
	if was.Adds != "" || was.PlayAs != "" || len(was.Groups) > 0 {
		return "", errCode
	}
	if sameRule(was.Rule, d.Rule) {
		return text, nil
	}
	return changeRule(text, was.Rule, d.Rule), nil
}

func (d effectDraft) metadata(was effectEntry) string {
	text := was.Lua
	if text == "" {
		text = "effect {\n  id = " + quote(d.ID) + ",\n}"
	}
	if was.Name != d.Name {
		text = set(text, "name", quote(d.Name), "id", " ")
	}
	if was.Lua == "" || was.Text != d.Text {
		// Effects require the field even when a hidden grant says nothing.
		words := quote(d.Text)
		if words == "" {
			words = `""`
		}
		text = set(text, "text", words, "name", "\n  ")
	}
	if was.Once != d.Once {
		text = set(text, "once_a_turn", strconv.FormatBool(d.Once), "text", "\n  ")
	}
	return text
}

func changeRule(text string, old, r sim.Rule) string {
	key, body := "rule", ruleLua(r)
	if simple := simpleLua(r); simple != "" {
		key, body = string(r.When), simple
	}
	prior := "rule"
	if old.When != "" && again(text).value(prior) == "" {
		prior = string(old.When)
	}
	if prior != key {
		text = remove(text, prior)
	}
	return set(text, key, body, "text", "\n  ")
}
