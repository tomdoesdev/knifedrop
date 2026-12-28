package main

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/gopher-lua/ast"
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

// Recognize native strength and event-size arguments without evaluating
// arbitrary identifiers. An untouched draft keeps the original spelling.
func (d *deed) readArguments(args []ast.Expr) bool {
	options := map[string]any{}
	if t := lastSettings(args); t != nil {
		if !readSettings(t, options) {
			return false
		}
		args = args[:len(args)-1]
	}
	for _, a := range args {
		d.Args = append(d.Args, argument(a, options))
	}
	d.expandHitCount()
	if len(options) > 0 {
		d.Args = append(d.Args, options)
	}
	return true
}

func argument(a ast.Expr, options map[string]any) any {
	if id, ok := a.(*ast.IdentExpr); ok && options["value"] == nil {
		basis := map[string]string{"n": "strength", "size": "size"}[id.Value]
		if basis != "" {
			options["value"] = basis
			return 1.0
		}
	}
	return literal(a)
}

// A damage type may follow the damage directly in older definitions.
func (d *deed) expandHitCount() {
	if !slices.Contains([]string{"damage", "damage_ranks", "damage_all", "sweep"}, d.Name) {
		return
	}
	n := len(d.Args)
	if n == 2 || d.Name == "damage_ranks" && n == 4 {
		if _, ok := d.Args[n-1].(string); ok {
			d.Args = slices.Insert(d.Args, n-1, any(1.0))
		}
	}
}

func lastSettings(args []ast.Expr) *ast.TableExpr {
	if len(args) == 0 {
		return nil
	}
	t, _ := args[len(args)-1].(*ast.TableExpr)
	return t
}

func readSettings(t *ast.TableExpr, out map[string]any) bool {
	for _, f := range t.Fields {
		key, ok := f.Key.(*ast.StringExpr)
		if !ok || out[key.Value] != nil {
			return false
		}
		v := settingValue(f.Value)
		if v == nil {
			return false
		}
		out[key.Value] = v
	}
	return true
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
