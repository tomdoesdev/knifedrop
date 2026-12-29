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

// Parse the same action syntax as the list editor. Only a single strength
// argument, with an optional aura and numeric duration, fits this rule.
// Other settings stay in their native editor, including timed applications.
func simpleRule(w sim.When, text string) (sim.Rule, bool) {
	list, err := deedsIn(text)
	if err != nil || len(list) != 1 {
		return sim.Rule{}, false
	}
	a := list[0]
	args := withoutOptions(a.Args)
	if len(args) == len(a.Args) || a.Name == "apply" {
		return sim.Rule{}, false
	}
	options := a.Args[len(args)].(map[string]any)
	if len(options) != 1 || options["value"] != "strength" {
		return sim.Rule{}, false
	}
	r := sim.Rule{When: w, Do: a.Name, Formula: sim.Formula{Value: "strength", Times: 1, Divide: 1, Cap: 10000}}
	ok := ruleArguments(&r, args) && r.Validate() == nil
	return r, ok
}

// Use the simulator's parameter schema to distinguish an amount from a
// duration. A named ending (such as "hit") must remain a native action.
func ruleArguments(r *sim.Rule, args []any) bool {
	way := waysByName[r.Do]
	for i, v := range args {
		switch arg := way.param(i); {
		case arg.Scale && v == 1.0:
		case arg.Kind == "aura":
			r.Aura = sim.AuraID(v.(string))
		case arg.Kind == "term":
			n, ok := v.(float64)
			r.Turns = int(n)
			return ok && n >= 1 && float64(r.Turns) == n
		default:
			return false
		}
	}
	return true
}

func readEntry(cat *sim.Catalog, id string, b block) effectEntry {
	e := effectEntry{File: b.file, Lua: b.text, effectDraft: effectDraft{ID: id, Name: unquoted(b.value("name")), Text: unquoted(b.value("text")), Once: b.value("once_a_turn") == "true"}}
	e.Tags = sim.EffectID(id).Tags(cat)
	e.TagsLocked = !editableTags(b, e.Tags)
	if !b.plainKeys() || !literalFields(b, "name", "text", "once_a_turn", "bad", "adds", "only") {
		e.Locked = "Computed or duplicate fields must be edited in Lua."
		return e
	}
	return e.readBehavior(cat, b)
}

// Metadata and nested aura options survive either representation. A
// second reaction always belongs in the ordered action editor.
func (e effectEntry) readBehavior(cat *sim.Catalog, b block) effectEntry {
	for _, f := range b.fields {
		if slices.Contains([]string{"id", "name", "text", "once_a_turn", "after", "tags", "aura"}, f.key) {
			continue
		}
		r, ok := ruleFrom(cat, e.ID, b, f.key)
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

// A compiled value alone cannot distinguish a constant from an expression.
func literalFields(b block, keys ...string) bool {
	return !slices.ContainsFunc(keys, func(key string) bool { return !editableLiteral(b.value(key)) })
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

// Only implicit list indices and unique literal keys can be rewritten
// without hiding an earlier field or changing table construction order.
func plainFields(v *ast.TableExpr) bool {
	seen := map[string]bool{}
	for _, f := range v.Fields {
		if !dataOnly(f.Value) || !uniqueKey(seen, f.Key) {
			return false
		}
	}
	return true
}

func uniqueKey(seen map[string]bool, key ast.Expr) bool {
	if key == nil {
		return true
	}
	name, ok := key.(*ast.StringExpr)
	if !ok || seen[name.Value] {
		return false
	}
	seen[name.Value] = true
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
	args := []string{"n"}
	if r.Aura != "" {
		args = []string{quote(string(r.Aura)), "n"}
		if r.Turns > 0 {
			args = append(args, strconv.Itoa(r.Turns))
		}
	}
	text := "{ " + actionCall(r.Do, args) + " }"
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
	switch len(r.Conditions) {
	case 0:
	case 1:
		parts = append(parts, "check = "+comparisonLua(r.Conditions[0]))
	default:
		parts = append(parts, "conditions = "+conditionsLua(r.Conditions))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

// Action options and rule tables share one comparison spelling.
func comparisonLua(c sim.RuleCondition) string {
	return fmt.Sprintf("{ value = %s, op = %s, number = %d }", quote(c.Value), quote(c.Op), c.Number)
}

func conditionsLua(conditions []sim.RuleCondition) string {
	var all []string
	for _, c := range conditions {
		all = append(all, comparisonLua(c))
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
	// A structured rule gates the player before spending its turn limit.
	// Keep that gate when a later edit simplifies the calculation.
	if simple := simpleLua(r); simple != "" && again(text).value("rule") == "" {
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
