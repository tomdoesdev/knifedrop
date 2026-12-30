package sim

import (
	"fmt"

	lua "github.com/yuin/gopher-lua"
)

// These are for scripts that aren't about a fight: a dungeon's hooks, what a prize pays,
// and which cards suit you.

// rowFields is everything a script can know about the board. Leave out anything that's
// hidden from the player, because a card's text can't warn them about it.
var rowFields = map[string]func(*delver) lua.LValue{
	"stacks":       func(v *delver) lua.LValue { return lua.LBool(v.Delve.Stacks != nil) },
	"level":        func(v *delver) lua.LValue { return lua.LNumber(v.Delve.Level) },
	"round":        func(v *delver) lua.LValue { return lua.LNumber(v.Delve.Round) },
	"threat":       func(v *delver) lua.LValue { return lua.LNumber(v.Threat) },
	"threat_level": func(v *delver) lua.LValue { return lua.LNumber(v.Delve.Seen) },
}

// rowActions is everything a script can do to it.
var rowActions = map[string]lua.LGFunction{
	"shuffle_in": shuffleIn,

	"gain_memories": numberAction("row", (*delver).recallSome),
	"add_threat":    numberAction("row", (*delver).addThreat),
	"heal":          numberAction("row", (*delver).recover),
	"find_items": numberAction("row", func(v *delver, n int) {
		// Record the payout for the prize preview as well as granting it.
		v.gives = append(v.gives, fmt.Sprintf("items to find: %d", n))
		v.findItems(n)
	}),
	"offer_memories": offerMemories,
	"offer_cards":    offerCards,
}

// youFields is what a card can go by, to know whether it suits you.
var youFields = map[string]func(*Person) lua.LValue{
	"cards":      func(p *Person) lua.LValue { return lua.LNumber(len(p.Cards)) },
	"attacks":    func(p *Person) lua.LValue { return lua.LNumber(p.attacks()) },
	"health":     func(p *Person) lua.LValue { return lua.LNumber(p.Health) },
	"max_health": func(p *Person) lua.LValue { return lua.LNumber(p.mostHealth()) },
}

var youQuestions = map[string]lua.LGFunction{
	"count": func(L *lua.LState) int {
		you := viewed[*Person](L, "you")
		return answer(L, lua.LNumber(countOf(known[CardID](you.Catalog, L, 2, "card"), you.Cards)))
	},
	"is": func(L *lua.LState) int {
		you := viewed[*Person](L, "you")
		return answer(L, lua.LBool(you.Has(known[ClassID](you.Catalog, L, 2, "class"))))
	},
}

// attacks is how many cards in your deck hit someone.
func (p *Person) attacks() int {
	return countWhere(p.Cards, func(c Card) bool { return c.kind(p.Catalog).attack() })
}

// victoryFields is how a fight went.
var victoryFields = map[string]func(Victory) lua.LValue{
	"danger": func(w Victory) lua.LValue { return lua.LNumber(w.Danger) },
}

func viewed[T any](L *lua.LState, name string) T {
	v, ok := L.CheckUserData(1).Value.(T)
	if !ok {
		L.ArgError(1, fmt.Sprintf("use %s:action(), not %s.action()", name, name))
	}
	return v
}

// offerMemories says how many cards there'll be, and never which.
func offerMemories(L *lua.LState) int {
	v, choices, picks := viewed[*delver](L, "row"), amount(L, 2), amount(L, 3)
	v.gives = append(v.gives, fmt.Sprintf("choose %d of %d cards", picks, choices))
	v.findMemories(choices, picks)
	return 0
}

// offerCards is some from your class, and how many memories you get for taking none.
func offerCards(L *lua.LState) int {
	v, choices := viewed[*delver](L, "row"), amount(L, 2)
	v.findClassCards(choices, optionalAmount(L, 3, 0))
	return 0
}

// shuffleIn puts some cards in the deck.
func shuffleIn(L *lua.LState) int {
	v := viewed[*delver](L, "row")
	id := known[DelveCardID](v.Catalog, L, 2, "delve card")
	if !id.kind(v.Catalog).dealable() {
		L.RaiseError("cannot shuffle %q into a stair deck", id)
	}
	for range amount(L, 3) {
		v.Delve.Deck = append(v.Delve.Deck, v.Delve.newCard(id, 1))
	}
	shuffled(v.luck(), v.Delve.Deck)
	return 0
}
