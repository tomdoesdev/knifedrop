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
		v := settingValue(f.Value)
		if !ok || out[key.Value] != nil || v == nil {
			return nil, false
		}
		out[key.Value] = v
	}
	return args[:len(args)-1], true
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
