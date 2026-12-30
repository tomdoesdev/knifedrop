package main

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/gopher-lua/ast"

	"knifedrop/sim"
)

// Keep optional settings separate from positional defaults. In particular,
// adding a target must never fill in a status duration or a hit count.
func withoutOptions(args []any) []any {
	if n := len(args); n > 0 {
		if _, ok := args[n-1].(map[string]any); ok {
			return args[:n-1]
		}
	}
	return args
}

// A legacy sweep shares its original aim with unqualified statuses.
// Record that meaning when reading. A newly authored application instead
// starts with the selected enemy. Never mutate another star's arguments.
func (d details) withTargets(target string) details {
	sweep := func(a deed) bool { return a.Name == "sweep" }
	if slices.ContainsFunc(d.Does, sweep) || slices.ContainsFunc(d.InRange, sweep) {
		d.Does = targetApplications(d.Does, target)
		d.InRange = targetApplications(d.InRange, target)
	}
	return d
}

func targetApplications(list []deed, target string) []deed {
	out := slices.Clone(list)
	for i, a := range out {
		if a.Name != "apply" {
			continue
		}
		args := withoutOptions(a.Args)
		options := map[string]any{}
		if len(args) < len(a.Args) {
			maps.Copy(options, a.Args[len(args)].(map[string]any))
		}
		if options["target"] == nil {
			options["target"] = target
			out[i].Args = append(slices.Clone(args), options)
		}
	}
	return out
}

// The server emits literal data only. Never accept client-supplied Lua
// expressions, even in fields only shown by the advanced controls.
func argumentLua(v any) (string, error) {
	switch a := v.(type) {
	case string:
		if a != "" {
			return quote(a), nil
		}
	case float64:
		return strconv.FormatFloat(a, 'g', -1, 64), nil
	case bool:
		return strconv.FormatBool(a), nil
	case map[string]any:
		return optionLua(a)
	}
	return "", errors.New("fill in the action settings")
}

func optionLua(options map[string]any) (string, error) {
	var fields []string
	if _, ok := options["check"]; ok {
		c, ok := optionCheck(options)
		if !ok {
			return "", errCode
		}
		fields = append(fields, "check = "+comparisonLua(c))
		options = maps.Clone(options)
		delete(options, "check")
		delete(options, "op")
		delete(options, "threshold")
	}
	return literalOptions(fields, options)
}

// Only the check written above has nested fields. Every remaining value
// must be a literal, even if the browser supplied a hand-crafted draft.
func literalOptions(fields []string, options map[string]any) (string, error) {
	for _, k := range slices.Sorted(maps.Keys(options)) {
		if _, nested := options[k].(map[string]any); nested || !effectID.MatchString(k) {
			return "", errCode
		}
		value, err := argumentLua(options[k])
		if err != nil {
			return "", err
		}
		fields = append(fields, k+" = "+value)
	}
	return "{ " + strings.Join(fields, ", ") + " }", nil
}

// The browser edits three flat controls for both old and new checks.
// Reject a fractional threshold before converting it to an integer.
func optionCheck(options map[string]any) (sim.RuleCondition, bool) {
	value, _ := options["check"].(string)
	op, _ := options["op"].(string)
	n, ok := options["threshold"].(float64)
	return sim.RuleCondition{Value: value, Op: op, Number: int(n)}, ok && float64(int(n)) == n && value != "" && op != ""
}

// Recognize native strength and event-size arguments without evaluating
// arbitrary identifiers. An untouched draft keeps the original spelling.
func (d *deed) readArguments(w deedWay, args []ast.Expr) bool {
	options := map[string]any{}
	args, ok := readSettings(args, options)
	if !ok {
		return false
	}
	for i, a := range args {
		arg := w.param(i)
		value := argument(a, options, arg.Scale)
		// Lua accepts a damage type directly after damage. Keep the type
		// in its own field even when the hit count was left out.
		if _, text := value.(string); text && arg.Key == "times" {
			d.Args = append(d.Args, 1.0)
		}
		d.Args = append(d.Args, value)
	}
	if len(options) > 0 {
		d.Args = append(d.Args, options)
	}
	return true
}

func argument(a ast.Expr, options map[string]any, scalable bool) any {
	if id, ok := a.(*ast.IdentExpr); ok && scalable && options["value"] == nil {
		basis := map[string]string{"n": "strength", "size": "size"}[id.Value]
		if basis != "" {
			options["value"] = basis
			return 1.0
		}
	}
	return literal(a)
}

// Only a final literal table contains options. Leave all other expressions
// for positional validation, which rejects values the form cannot represent.
func readSettings(args []ast.Expr, out map[string]any) ([]ast.Expr, bool) {
	if len(args) == 0 {
		return args, true
	}
	t, ok := args[len(args)-1].(*ast.TableExpr)
	if !ok {
		return args, true
	}
	for _, f := range t.Fields {
		key, ok := f.Key.(*ast.StringExpr)
		if !ok || out[key.Value] != nil || !readSetting(out, key.Value, f.Value) {
			return nil, false
		}
	}
	return args[:len(args)-1], true
}

// Only check admits a nested record. Reject additional or duplicate keys
// instead of losing an expression when the form writes this action.
func readSetting(out map[string]any, key string, e ast.Expr) bool {
	t, nested := e.(*ast.TableExpr)
	if !nested || key != "check" {
		out[key] = settingValue(e)
		return out[key] != nil
	}
	keys := map[string]string{"value": "check", "op": "op", "number": "threshold"}
	for _, f := range t.Fields {
		name, ok := f.Key.(*ast.StringExpr)
		if !ok || keys[name.Value] == "" || out[keys[name.Value]] != nil {
			return false
		}
		out[keys[name.Value]] = settingValue(f.Value)
	}
	_, ok := optionCheck(out)
	return len(t.Fields) == 3 && ok
}

func settingValue(e ast.Expr) any {
	switch a := e.(type) {
	case *ast.TrueExpr:
		return true
	case *ast.FalseExpr:
		return false
	case *ast.UnaryMinusOpExpr:
		if n, ok := literal(a.Expr).(float64); ok {
			return -n
		}
	}
	return literal(e)
}
