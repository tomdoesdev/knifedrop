package sim

import (
	"fmt"
	"math"

	lua "github.com/yuin/gopher-lua"
)

// gameFields is everything a script can know about the fight. Leave out
// anything hidden from the player, such as the draw pile, because enemies use
// these too.
var gameFields = map[string]func(*Fight) lua.LValue{
	"round":      func(f *Fight) lua.LValue { return lua.LNumber(f.Round) },
	"health":     func(f *Fight) lua.LValue { return lua.LNumber(f.Health) },
	"max_health": func(f *Fight) lua.LValue { return lua.LNumber(f.MaxHealth()) },
	"block":      func(f *Fight) lua.LValue { return lua.LNumber(f.Guard()) },
	"exertion":   func(f *Fight) lua.LValue { return lua.LNumber(f.Exertion) },
	"strains":    func(f *Fight) lua.LValue { return lua.LNumber(f.Strains()) },
	"you":        func(f *Fight) lua.LValue { return &lua.LUserData{Value: You, Metatable: lua.LNil} },
	"locked":     func(f *Fight) lua.LValue { return lua.LNumber(f.Locked) },
	"attacks":    func(f *Fight) lua.LValue { return lua.LNumber(f.attacks) },
	"winded":     func(f *Fight) lua.LValue { return lua.LBool(f.Winded) },
}

// enemyFields is what an enemy knows about itself.
var enemyFields = map[string]func(Enemy) lua.LValue{
	"health":     func(e Enemy) lua.LValue { return lua.LNumber(e.Health) },
	"max_health": func(e Enemy) lua.LValue { return lua.LNumber(e.MaxHealth()) },
	"in_front":   func(e Enemy) lua.LValue { return lua.LBool(e.At.Front()) },
	"last": func(e Enemy) lua.LValue { // what it did last, or nil if it hasn't done anything
		if !e.acted {
			return lua.LNil
		}
		return lua.LString(e.kind().plan[e.step].name)
	},
}

// momentFields is what an aura's hooks know about it.
var momentFields = map[string]func(moment) lua.LValue{
	"stacks": func(m moment) lua.LValue { return lua.LNumber(m.stacks) },
	"amount": func(m moment) lua.LValue { return lua.LNumber(m.amount) },
	"size":   func(m moment) lua.LValue { return lua.LNumber(m.size) },
	"from": func(m moment) lua.LValue { // the enemy who's giving it to them, or nil
		if m.giver == You {
			return lua.LNil
		}
		return &lua.LUserData{Value: m.giver, Metatable: lua.LNil}
	},
	"moved":    func(m moment) lua.LValue { return lua.LBool(m.moved) },
	"in_front": func(m moment) lua.LValue { return lua.LBool(m.them != You && m.at.Front()) },
	"behind": func(m moment) lua.LValue { // the rank right behind them, even if they've just died, or nil
		if m.them == You || (m.at + 1).Waiting() {
			return lua.LNil
		}
		return &lua.LUserData{Value: m.at + 1, Metatable: lua.LNil}
	},
	"health":     func(m moment) lua.LValue { return lua.LNumber(m.attack.health) },
	"max_health": func(m moment) lua.LValue { return lua.LNumber(m.attack.full) },
	"slow":       func(m moment) lua.LValue { return lua.LBool(m.attack.slow) },
	"item":       func(m moment) lua.LValue { return lua.LString(m.candidate.ID) },
	"is_attack":  func(m moment) lua.LValue { return lua.LBool(m.isAttack) },
	"why": func(m moment) lua.LValue { // nil unless it's being removed
		if m.why == "" {
			return lua.LNil
		}
		return lua.LString(m.why)
	},
}

// mathFunctions leaves out random numbers, which have to come from the fight.
var mathFunctions = map[string]lua.LGFunction{
	"max": func(L *lua.LState) int {
		L.Push(max(L.CheckNumber(1), L.CheckNumber(2)))
		return 1
	},
	"floor": func(L *lua.LState) int {
		L.Push(lua.LNumber(math.Floor(float64(L.CheckNumber(1)))))
		return 1
	},
	"ceil": func(L *lua.LState) int {
		L.Push(lua.LNumber(math.Ceil(float64(L.CheckNumber(1)))))
		return 1
	},
}

// actions is everything a script can do. Each one uses the same helper as a
// card without a script.
var actions = map[string]lua.LGFunction{
	"damage": onTarget(func(L *lua.LState, f *Fight, t Rank) { f.damage(t, amount(L, 3), typeArg(L, 4)) }),
	"sweep":  onTarget(func(L *lua.LState, f *Fight, t Rank) { f.sweep(t, amount(L, 3), typeArg(L, 4)) }),
	"push":   onTarget(func(_ *lua.LState, f *Fight, t Rank) { f.push(t) }),
	"drag":   onTarget(func(_ *lua.LState, f *Fight, t Rank) { f.drag(t) }),
	"delay":  onTarget(func(_ *lua.LState, f *Fight, t Rank) { f.delay(t) }),

	"mend": onSomeone(func(L *lua.LState, f *Fight, who Subject) { f.mend(who, amount(L, 3)) }),
	"hurt": onSomeone(hurt),
	"cure": onSomeone(func(L *lua.LState, f *Fight, who Subject) { f.cure(who, known[EffectID](L, 3, "effect")) }),
	"apply": onSomeone(func(L *lua.LState, f *Fight, who Subject) {
		f.giveAura(who, known[AuraID](L, 3, "aura"), stacksArg(L, 4), Term{})
	}),
	"spend": spendAura,

	"gain_block": onYou((*Fight).gainBlock),
	"heal":       onYou((*Fight).heal),
	"recover":    onYou((*Fight).calm),
	"tire":       onYou((*Fight).tire),
	"draw":       onYou((*Fight).drawSoon),
	"add_card":   addCard,

	"summon": summon,
	"stacks": countAura,
	"has":    hasEffect,

	"enemy_stacks": countOnEnemies,
	"turns_left":   countTurns,
	"can_guard":    canGuard,
	"is_guarding":  isGuarding,
}

// questions are what a script can ask, even if it can't change anything.
var questions = map[string]lua.LGFunction{"stacks": countAura, "has": hasEffect, "enemy_stacks": countOnEnemies, "turns_left": countTurns, "can_guard": canGuard, "is_guarding": isGuarding}

// spendAura answers with how many there were to use up.
func spendAura(L *lua.LState) int {
	n := 0
	if who, ok := subject(L, 2); ok {
		n = self(L).spend(who, known[AuraID](L, 3, "aura"), stacksArg(L, 4), true)
	}
	L.Push(lua.LNumber(n))
	return 1
}

func countAura(L *lua.LState) int {
	n := 0
	if who, ok := subject(L, 2); ok {
		n = self(L).Stacks(who, known[AuraID](L, 3, "aura"))
	}
	L.Push(lua.LNumber(n))
	return 1
}

// countOnEnemies adds up how much of an aura every enemy has.
func countOnEnemies(L *lua.LState) int {
	L.Push(lua.LNumber(self(L).onEnemies(known[AuraID](L, 2, "aura"))))
	return 1
}

// countTurns answers with 0 if time doesn't end it.
func countTurns(L *lua.LState) int {
	n := 0
	if who, ok := subject(L, 2); ok {
		n = self(L).turnsLeft(who, known[AuraID](L, 3, "aura"))
	}
	L.Push(lua.LNumber(n))
	return 1
}

func hasEffect(L *lua.LState) int {
	who, ok := subject(L, 2)
	L.Push(lua.LBool(ok && self(L).Has(who, known[EffectID](L, 3, "effect"))))
	return 1
}

// hurt is only for auras, because it isn't a hit.
func hurt(L *lua.LState, f *Fight, who Subject) {
	if f.cause == "" {
		L.RaiseError("only an aura can use hurt. Cards and items use damage")
	}
	f.hurt(who, amount(L, 3), typeArg(L, 4))
}

func addCard(L *lua.LState) int {
	id := CardID(L.CheckString(2))
	if !id.Known() || !id.Kind().Negative() {
		L.ArgError(2, fmt.Sprintf("there's no negative card called %q", id))
	}
	self(L).slip(id)
	return 0
}

// summon answers with whether there was room.
func summon(L *lua.LState) int {
	id := known[EnemyID](L, 2, "enemy")
	if self(L).source.enemy == You {
		L.RaiseError("only an enemy's move can summon anyone")
	}
	L.Push(lua.LBool(self(L).summon(id)))
	return 1
}

// The rest read what a script passed in.

func onTarget(do func(*lua.LState, *Fight, Rank)) lua.LGFunction {
	return func(L *lua.LState) int {
		t, ok := L.CheckUserData(2).Value.(Rank)
		if !ok {
			L.ArgError(2, "this needs a target")
		}
		do(L, self(L), t)
		return 0
	}
}

func onSomeone(do func(*lua.LState, *Fight, Subject)) lua.LGFunction {
	return func(L *lua.LState) int {
		if who, ok := subject(L, 2); ok {
			do(L, self(L), who)
		}
		return 0
	}
}

func onYou(do func(*Fight, int)) lua.LGFunction {
	return func(L *lua.LState) int {
		do(self(L), amount(L, 2))
		return 0
	}
}

func self(L *lua.LState) *Fight {
	f, ok := L.CheckUserData(1).Value.(*Fight)
	if !ok {
		L.ArgError(1, "use game:action(), not game.action()")
	}
	return f
}

// subject reads game.you, a target, or an enemy's own "me". There's nobody there
// if a target has already died.
func subject(L *lua.LState, arg int) (Subject, bool) {
	switch v := L.CheckUserData(arg).Value.(type) {
	case Subject:
		return v, true
	case Enemy:
		return v.num, true
	case Rank:
		if i := self(L).enemyAt(v); i >= 0 {
			return self(L).Enemies[i].num, true
		}
		return You, false
	}
	L.ArgError(arg, "this needs a target, game.you, or me")
	return You, false
}

// known reads an ID, and checks that it means something.
func known[ID contentID](L *lua.LState, arg int, what string) ID {
	id := ID(L.CheckString(arg))
	if !id.Known() {
		L.ArgError(arg, fmt.Sprintf("there's no %s called %q", what, id))
	}
	return id
}

// stacksArg is 1 if it's left out.
func stacksArg(L *lua.LState, arg int) int {
	if L.GetTop() < arg {
		return 1
	}
	return amount(L, arg)
}

// typeArg is physical, if it's left out.
func typeArg(L *lua.LState, arg int) DamageType {
	t := DamageType(L.OptString(arg, string(Physical)))
	if !t.Known() {
		L.ArgError(arg, fmt.Sprintf("there's no damage called %q", t))
	}
	return t
}

func amount(L *lua.LState, arg int) int {
	n, ok := whole(L.CheckNumber(arg))
	if !ok || n < 0 {
		L.ArgError(arg, "this needs a whole number, 0 or more")
	}
	return n
}
