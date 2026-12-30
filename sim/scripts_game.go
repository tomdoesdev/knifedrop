package sim

import (
	"fmt"
	"maps"
	"math"
	"slices"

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
	"dice_used":  func(f *Fight) lua.LValue { return lua.LNumber(f.DiceUsed()) },
	// What the dice on the card you're using add up to.
	"die_shows": func(f *Fight) lua.LValue { return lua.LNumber(f.DieShows()) },
	// Whether you borrowed a die this turn or last turn.
	"borrowed": func(f *Fight) lua.LValue { return lua.LBool(f.HasBorrowed()) },
	// Whether you overexerted last turn.
	"overexerted": func(f *Fight) lua.LValue { return lua.LBool(f.history.last.Overexerted > 0) },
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
	"aimed_card": func(m moment) lua.LValue { return lua.LString(m.aimedCard) },
	"stacks":     func(m moment) lua.LValue { return lua.LNumber(m.stacks) },
	"amount":     func(m moment) lua.LValue { return lua.LNumber(m.amount) },
	"size":       func(m moment) lua.LValue { return lua.LNumber(m.size) },
	"from": func(m moment) lua.LValue { // the enemy who's giving it to them, or nil
		if m.giver == You {
			return lua.LNil
		}
		return &lua.LUserData{Value: m.giver, Metatable: lua.LNil}
	},
	"moved":    func(m moment) lua.LValue { return lua.LBool(m.moved) },
	"in_front": func(m moment) lua.LValue { return lua.LBool(m.them != You && m.at.Front()) },
	"target": func(m moment) lua.LValue { // the enemy it's about, or nil
		if m.them == You {
			return lua.LNil
		}
		return &lua.LUserData{Value: aimedEnemy(m.them), Metatable: lua.LNil}
	},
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
	"max":   func(L *lua.LState) int { return answer(L, max(L.CheckNumber(1), L.CheckNumber(2))) },
	"floor": func(L *lua.LState) int { return answer(L, lua.LNumber(math.Floor(float64(L.CheckNumber(1))))) },
	"ceil":  func(L *lua.LState) int { return answer(L, lua.LNumber(math.Ceil(float64(L.CheckNumber(1))))) },
}

// actions is everything a script can do. Each one uses the same helper as a
// card without a script.
var actions = withQuestions(map[string]lua.LGFunction{
	"damage": onTarget(func(L *lua.LState, f *Fight, t Rank) { f.damage(t, amount(L, 3), typeArg(L, 4)) }),
	"sweep":  onTarget(func(L *lua.LState, f *Fight, t Rank) { f.sweep(t, amount(L, 3), typeArg(L, 4), false) }),
	"push":   onTarget(func(_ *lua.LState, f *Fight, t Rank) { f.push(t) }),
	"drag":   onTarget(func(_ *lua.LState, f *Fight, t Rank) { f.drag(t) }),
	"delay":  onTarget(func(_ *lua.LState, f *Fight, t Rank) { f.delay(t) }),

	"mend": onSomeone(func(L *lua.LState, f *Fight, who Subject) { f.mend(who, amount(L, 3)) }),
	"hurt": onSomeone(hurt),
	"cure": onSomeone(func(L *lua.LState, f *Fight, who Subject) { f.cure(who, known[EffectID](f.Catalog, L, 3, "effect")) }),
	"apply": onSomeone(func(L *lua.LState, f *Fight, who Subject) {
		f.giveAura(who, known[AuraID](f.Catalog, L, 3, "aura"), optionalAmount(L, 4, 1), Term{Turns: optionalAmount(L, 5, 0)})
	}),
	// Effective stacks can be capped across multiple sources. Clear the
	// complete set but only award the amount that was usable.
	"spend_all": auraAmount(func(_ *lua.LState, f *Fight, who Subject, id AuraID) int {
		n := f.Stacks(who, id)
		if n > 0 {
			f.spendAll(heldAura{who, id}.keptBy, true)
		}
		return n
	}),
	"spend": auraAmount(func(L *lua.LState, f *Fight, who Subject, id AuraID) int {
		return f.spend(who, id, optionalAmount(L, 4, 1), true)
	}),
	"call_back":         auraAmount(func(_ *lua.LState, f *Fight, who Subject, id AuraID) int { return f.callBack(who, id) }),
	"go_off":            auraAmount(func(_ *lua.LState, f *Fight, who Subject, id AuraID) int { return f.goOff(who, id) }),
	"as_if_called_back": auraAmount(func(_ *lua.LState, f *Fight, who Subject, id AuraID) int { return f.asIfCalledBack(who, id) }),

	"gain_block": numberAction("game", (*Fight).gainBlock),
	"heal":       numberAction("game", (*Fight).heal),
	"recover":    numberAction("game", (*Fight).calm),
	"tire":       numberAction("game", (*Fight).tire),
	"roll":       numberAction("game", (*Fight).rollMore),
	"roll_fewer": numberAction("game", (*Fight).rollFewer),
	"draw":       numberAction("game", (*Fight).drawSoon),
	"add_card":   addCard,

	"summon": summon,
})

func withQuestions(acts map[string]lua.LGFunction) map[string]lua.LGFunction {
	maps.Copy(acts, questions)
	return acts
}

// Read-only scripts see only these queries.
var questions = map[string]lua.LGFunction{
	"aura_tagged": func(L *lua.LState) int {
		cat := self(L).Catalog
		a := known[AuraID](cat, L, 2, "aura").Kind(cat)
		return answer(L, lua.LBool(!a.private && a.HasTag(scriptTag(L))))
	},
	"effect_tagged": func(L *lua.LState) int {
		cat := self(L).Catalog
		id := known[EffectID](cat, L, 2, "effect")
		return answer(L, lua.LBool(slices.Contains(id.Tags(cat), scriptTag(L))))
	},
	"has_aura_tag":        asksAbout(func(L *lua.LState, f *Fight, who Subject) bool { return f.HasAuraTag(who, scriptTag(L)) }),
	"has_effect_tag":      asksAbout(func(L *lua.LState, f *Fight, who Subject) bool { return f.HasEffectTag(who, scriptTag(L)) }),
	"aura_tag_stacks":     tagAmount((*Fight).AuraTagStacks),
	"effect_tag_strength": tagAmount((*Fight).EffectTagStrength),
	"stacks":              auraAmount(func(_ *lua.LState, f *Fight, who Subject, id AuraID) int { return f.Stacks(who, id) }),
	"turns_left":          auraAmount(func(_ *lua.LState, f *Fight, who Subject, id AuraID) int { return f.turnsLeft(who, id) }),
	"has": asksAbout(func(L *lua.LState, f *Fight, who Subject) bool {
		return f.Has(who, known[EffectID](f.Catalog, L, 3, "effect"))
	}),
	"can_guard":    asksAbout(func(_ *lua.LState, f *Fight, who Subject) bool { return f.ward(who, f.guards()) != You }),
	"is_guarding":  asksAbout(func(_ *lua.LState, f *Fight, who Subject) bool { return f.isGuarding(who) }),
	"enemy_stacks": countOnEnemies,
	"paid_with": func(L *lua.LState) int {
		f := self(L)
		return answer(L, lua.LBool(f.PaidWith(known[EnchantmentID](f.Catalog, L, 2, "enchantment"))))
	},
}

// A dead target answers false without evaluating the question.
func asksAbout(read func(*lua.LState, *Fight, Subject) bool) lua.LGFunction {
	return func(L *lua.LState) int {
		who, ok := subject(L, 2)
		return answer(L, lua.LBool(ok && read(L, self(L), who)))
	}
}

// A missing subject has no stacks to count or spend.
func auraAmount(read func(*lua.LState, *Fight, Subject, AuraID) int) lua.LGFunction {
	return func(L *lua.LState) int {
		n := 0
		if who, ok := subject(L, 2); ok {
			f := self(L)
			n = read(L, f, who, known[AuraID](f.Catalog, L, 3, "aura"))
		}
		return answer(L, lua.LNumber(n))
	}
}

// countOnEnemies adds up how much of an aura every enemy has.
func countOnEnemies(L *lua.LState) int {
	f := self(L)
	return answer(L, lua.LNumber(f.onEnemies(known[AuraID](f.Catalog, L, 2, "aura"))))
}

// hurt is only for auras, because it isn't a hit.
func hurt(L *lua.LState, f *Fight, who Subject) {
	if f.cause == "" {
		L.RaiseError("only an aura can use hurt. Cards and items use damage")
	}
	f.hurt(who, amount(L, 3), typeArg(L, 4))
}

func addCard(L *lua.LState) int {
	f := self(L)
	id := CardID(L.CheckString(2))
	if !id.Known(f.Catalog) || !id.Kind(f.Catalog).Negative() {
		L.ArgError(2, fmt.Sprintf("there's no negative card called %q", id))
	}
	f.slip(id)
	return 0
}

// summon answers with whether there was room.
func summon(L *lua.LState) int {
	f := self(L)
	id := known[EnemyID](f.Catalog, L, 2, "enemy")
	if f.source.enemy == You {
		L.RaiseError("only an enemy's move can summon anyone")
	}
	return answer(L, lua.LBool(f.summon(id)))
}

// The rest read what a script passed in.

// Event targets follow their original enemy through earlier reactions.
// A literal rank (e.g. behind) intentionally refers to a board position.
type aimedEnemy Subject

func onTarget(do func(*lua.LState, *Fight, Rank)) lua.LGFunction {
	return func(L *lua.LState) int {
		value := L.CheckUserData(2).Value
		if id, ok := value.(aimedEnemy); ok {
			f := self(L)
			if i := f.enemyNumbered(Subject(id)); i >= 0 {
				do(L, f, f.Enemies[i].At)
			}
			return 0
		}
		t, ok := value.(Rank)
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

func self(L *lua.LState) *Fight { return viewed[*Fight](L, "game") }

// subject reads game.you, a target, or an enemy's own "me". There's nobody there
// if a target has already died.
func subject(L *lua.LState, arg int) (Subject, bool) {
	switch v := L.CheckUserData(arg).Value.(type) {
	case aimedEnemy:
		return Subject(v), self(L).enemyNumbered(Subject(v)) >= 0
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
func known[ID contentID](cat *Catalog, L *lua.LState, arg int, what string) ID {
	id := ID(L.CheckString(arg))
	if !id.Known(cat) {
		L.ArgError(arg, fmt.Sprintf("there's no %s called %q", what, id))
	}
	return id
}

// optionalAmount defaults only omitted arguments. Explicit nil still fails validation.
func optionalAmount(L *lua.LState, arg, fallback int) int {
	if L.GetTop() < arg {
		return fallback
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
