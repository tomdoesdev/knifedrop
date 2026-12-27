package sim

import (
	"fmt"

	lua "github.com/yuin/gopher-lua"
)

// These are for scripts that aren't about a fight: a dungeon's hooks, what a prize pays,
// what a challenge asks for, and which cards suit you.

// rowFields is everything a script can know about the board. Leave out anything that's
// hidden from the player, because a card's text can't warn them about it.
var rowFields = map[string]func(*delver) lua.LValue{
	"level":        func(v *delver) lua.LValue { return lua.LNumber(v.Delve.Level) },
	"round":        func(v *delver) lua.LValue { return lua.LNumber(v.Delve.Round) },
	"threat":       func(v *delver) lua.LValue { return lua.LNumber(v.Threat) },
	"threat_level": func(v *delver) lua.LValue { return lua.LNumber(v.Delve.Seen) },
	"guards":       func(v *delver) lua.LValue { return lua.LNumber(v.Delve.guards()) },
}

// rowActions is everything a script can do to it.
var rowActions = map[string]lua.LGFunction{
	"bring":      bringOne,
	"shuffle_in": shuffleIn,

	"gain_memories":  onBoard((*delver).recallSome),
	"add_threat":     onBoard((*delver).addThreat),
	"heal":           onBoard((*delver).recover),
	"find_items":     giving("items to find: %d", (*delver).findItems),
	"offer_memories": offerMemories,
	"offer_cards":    offerCards,
}

// youFields is what a card can go by, to know whether it suits you.
var youFields = map[string]func(*Person) lua.LValue{
	"cards":      func(p *Person) lua.LValue { return lua.LNumber(len(p.Cards)) },
	"attacks":    func(p *Person) lua.LValue { return lua.LNumber(p.attacks()) },
	"strains":    func(p *Person) lua.LValue { return lua.LNumber(p.strains()) },
	"health":     func(p *Person) lua.LValue { return lua.LNumber(p.Health) },
	"max_health": func(p *Person) lua.LValue { return lua.LNumber(p.mostHealth()) },
}

var youQuestions = map[string]lua.LGFunction{
	"count": func(L *lua.LState) int {
		L.Push(lua.LNumber(countOf(known[CardID](L, 2, "card"), viewed[*Person](L, "you").Cards)))
		return 1
	},
	"is": func(L *lua.LState) int {
		L.Push(lua.LBool(viewed[*Person](L, "you").Has(known[ClassID](L, 2, "class"))))
		return 1
	},
}

// attacks is how many cards in your deck hit someone.
func (p *Person) attacks() int {
	return countWhere(p.Cards, func(c Card) bool { return c.Kind().attack() })
}

// victoryFields is how a fight went.
var victoryFields = map[string]func(Victory) lua.LValue{
	"danger":           func(w Victory) lua.LValue { return lua.LNumber(w.Danger) },
	"rounds":           func(w Victory) lua.LValue { return lua.LNumber(w.Fought.Rounds) },
	"overexerted":      func(w Victory) lua.LValue { return lua.LNumber(w.Fought.Overexerted) },
	"felled_in_a_turn": func(w Victory) lua.LValue { return lua.LNumber(w.Fought.Felled) },
	"last_card_held":   func(w Victory) lua.LValue { return lua.LNumber(w.Fought.LastHeld) },
}

// floorFields is what a floor can go by, to know whether it has what it asks for.
var floorFields = map[string]func(floorCards) lua.LValue{
	"empty": func(f floorCards) lua.LValue {
		return lua.LNumber(countWhere(f, func(c *DelveCard) bool { return c == nil }))
	},
	"kinds":  func(f floorCards) lua.LValue { return lua.LNumber(f.kinds()) },
	"fights": func(f floorCards) lua.LValue { return lua.LNumber(len(f.fights())) },
	"alone": func(f floorCards) lua.LValue {
		return lua.LNumber(countWhere(f.fights(), func(n int) bool { return n == 1 }))
	},
}

var floorQuestions = map[string]lua.LGFunction{
	"count": func(L *lua.LState) int {
		L.Push(lua.LNumber(viewed[floorCards](L, "floor").count(L.CheckString(2))))
		return 1
	},
	"starts_with": func(L *lua.LState) int {
		first := viewed[floorCards](L, "floor")[0]
		L.Push(lua.LBool(first != nil && first.Kind().matches(L.CheckString(2))))
		return 1
	},
}

// kinds is how many different ones there are. A Keeper is as much of a monster as any other.
func (f floorCards) kinds() int {
	seen := map[DelveKind]bool{}
	for _, c := range f {
		switch {
		case c == nil:
		case c.Kind().fights():
			seen[Monsters] = true
		default:
			seen[c.Kind().Kind] = true
		}
	}
	return len(seen)
}

// count is how many match a kind, a tag, or an ID, with every merged card counted.
func (f floorCards) count(what string) int {
	n := 0
	for _, c := range f {
		if c != nil && c.Kind().matches(what) {
			n += 1 + len(c.Pile)
		}
	}
	return n
}

// fights is how many cards of monsters are in each one.
func (f floorCards) fights() []int {
	var all []int
	joined := false
	for _, c := range f {
		if c == nil || !c.Kind().fights() {
			joined = false
			continue
		}
		if !joined {
			all = append(all, 0)
		}
		all[len(all)-1] += 1 + len(c.Pile)
		joined = true
	}
	return all
}

// viewed is whatever a function was called on.
func viewed[T any](L *lua.LState, name string) T {
	v, ok := L.CheckUserData(1).Value.(T)
	if !ok {
		L.ArgError(1, fmt.Sprintf("use %s:action(), not %s.action()", name, name))
	}
	return v
}

func onBoard(do func(*delver, int)) lua.LGFunction {
	return func(L *lua.LState) int {
		do(viewed[*delver](L, "row"), amount(L, 2))
		return 0
	}
}

// giving is for something you find, so the preview can say what a prize would pay.
func giving(text string, do func(*delver, int)) lua.LGFunction {
	return func(L *lua.LState) int {
		v, n := viewed[*delver](L, "row"), amount(L, 2)
		v.gives = append(v.gives, fmt.Sprintf(text, n))
		do(v, n)
		return 0
	}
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
	decline := 0
	if L.GetTop() > 2 {
		decline = amount(L, 3)
	}
	v.findClassCards(choices, decline)
	return 0
}

// bringOne puts one of the cards it's given on the board.
func bringOne(L *lua.LState) int {
	v := viewed[*delver](L, "row")
	var from []DelveCardID
	for i := 2; i <= L.GetTop(); i++ {
		id := known[DelveCardID](L, i, "delve card")
		if id.Kind().Kind != Monsters {
			L.ArgError(i, fmt.Sprintf("a dungeon only brings monsters, and %q isn't one", id))
		}
		from = append(from, id)
	}
	v.bring(from)
	return 0
}

// shuffleIn puts some cards in the deck.
func shuffleIn(L *lua.LState) int {
	v, id := viewed[*delver](L, "row"), known[DelveCardID](L, 2, "delve card")
	for range amount(L, 3) {
		v.Delve.Deck = append(v.Delve.Deck, v.Delve.newCard(id, 1))
	}
	shuffled(v.luck(), v.Delve.Deck)
	return 0
}
