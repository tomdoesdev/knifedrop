package main

import (
	"encoding/json"

	"github.com/yuin/gopher-lua/ast"
)

// cost is what a card costs, as it's written in Lua, such as "odd and 4+". It keeps the quotes. It's empty if
// you can't play the card.
type cost string

func costIn(text string) (cost, error) {
	e, err := expression(text)
	if err != nil {
		return "", err
	}
	if e, ok := e.(*ast.StringExpr); ok {
		return cost(quote(e.Value)), nil
	}
	return "", errCode
}

func (c cost) MarshalJSON() ([]byte, error) {
	if c == "" {
		return []byte("null"), nil
	}
	return json.Marshal(unquoted(string(c)))
}

func (c *cost) UnmarshalJSON(data []byte) error {
	var text string
	err := json.Unmarshal(data, &text)
	*c = cost(quote(text)) // null is no text too
	return err
}
