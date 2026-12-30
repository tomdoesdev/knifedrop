package main

import (
	"encoding/json"
	"strconv"

	"github.com/yuin/gopher-lua/ast"
)

// cost is what a card costs, as it's written. Dice are text, such as "odd and 4+", and exertion is a
// number. It keeps the quotes, because "6" is a die that shows 6 and 6 is 6 exertion. It's empty if you
// can't play the card.
type cost string

func costIn(text string) (cost, error) {
	e, err := expression(text)
	if err != nil {
		return "", err
	}
	switch e := e.(type) {
	case *ast.StringExpr:
		return cost(quote(e.Value)), nil
	case *ast.NumberExpr:
		_, err := strconv.Atoi(e.Value)
		return cost(e.Value), err
	}
	return "", errCode
}

func (c cost) MarshalJSON() ([]byte, error) {
	if c == "" {
		return []byte("null"), nil
	}
	if n, err := strconv.Atoi(string(c)); err == nil {
		return json.Marshal(n)
	}
	return json.Marshal(unquoted(string(c)))
}

func (c *cost) UnmarshalJSON(data []byte) error {
	var text string
	if json.Unmarshal(data, &text) == nil {
		*c = cost(quote(text)) // null is no text too
		return nil
	}
	var n int
	err := json.Unmarshal(data, &n)
	*c = cost(strconv.Itoa(n))
	return err
}
