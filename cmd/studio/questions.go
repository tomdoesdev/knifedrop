package main

import (
	"errors"
	"fmt"

	"knifedrop/internal/budget"
)

// question is something the page asks.
type question struct {
	Word              wordChange
	Dice              diceChange
	Star              int
	Rank              int
	StartAura, Holder string
	Workshop          workshopRequest
	Lua               luaSource
	Look              lookChange  `json:"look"`
	Shown             string      `json:"shown"` // who shows you a movement
	Do                string      `json:"do"`
	Card              draft       `json:"card"`
	Was               string      `json:"was"`  // original Lua or export revision
	From              source      `json:"from"` // where a new card comes from
	Prices            []newPrice  `json:"prices"`
	Deck              budget.Deck `json:"deck"`
	Class             classDraft  `json:"class"`
	Other             budget.Deck `json:"other"` // to compare it with. When you try a deck, it can be left out
}

type answer struct {
	Error  string `json:"error,omitempty"`
	Moved  bool   `json:"moved,omitempty"`
	Lost   bool   `json:"lost,omitempty"` // it doesn't know where the project is
	Result any    `json:"result,omitempty"`
}

func (b *builder) answer(q question) answer {
	result, err := b.do(q)
	if err != nil {
		return answer{Error: err.Error(), Moved: errors.Is(err, errMoved)}
	}
	return answer{Result: result}
}

func (b *builder) do(q question) (any, error) {
	switch q.Do {
	case "open lua", "check lua", "save lua":
		return b.editLua(q.Do, q.Lua)
	case "effects", "try effect", "save effect":
		return b.workshop(q)
	case "sample", "sample new":
		return b.sample(q)
	case "cards":
		return b.everything()
	case "try":
		return b.try(q.Card, q.Was, q.Prices...)
	case "save":
		return b.save(q.Card, q.Was)
	case "try new":
		return b.tryNew(q.Card, q.From, q.Prices...)
	case "save new":
		return b.saveNew(q.Card, q.From)
	case "try prices":
		return b.tryPrices(q.Prices)
	case "save prices":
		return b.savePrices(q.Prices)
	case "try class":
		return b.tryClass(q.Class, q.Was)
	case "save class":
		return b.saveClass(q.Class, q.Was)
	}
	return b.doLook(q)
}

func (b *builder) doLook(q question) (any, error) {
	switch q.Do {
	case "try dice":
		return b.tryDice(q.Dice, q.Was)
	case "save dice":
		return b.saveDice(q.Dice, q.Was)
	case "save placeholder":
		return b.saveWord(q.Word, q.Was)
	case "looks":
		return b.looks()
	case "save look":
		return b.saveLook(q.Look)
	case "show move":
		return b.showMove(q.Shown, q.Look.Now.Moves)
	}
	return b.doDeck(q)
}

func (b *builder) doDeck(q question) (any, error) {
	switch q.Do {
	case "try deck":
		return b.tryDeck(q.Deck, q.Other)
	case "fight":
		return b.fightWith(q.Deck, q.Other)
	case "save deck":
		return b.saveDeck(q.Deck, q.Was)
	case "remove deck":
		return b.removeDeck(q.Was)
	case "plan export":
		return b.planExport(q.Deck)
	case "export":
		return b.export(q.Deck, q.Was)
	}
	return nil, fmt.Errorf("there's nothing called %q to do", q.Do)
}
