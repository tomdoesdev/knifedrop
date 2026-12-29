package sim

import (
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// A modifier reads only the current fight and its triggering moment. Keep
// the inputs alongside the arithmetic so invalid hooks fail at load time.
type modifier struct {
	read factReader
	uses []relative
}

func modifierIn(v lua.LValue) modifier {
	if u, ok := v.(*lua.LUserData); ok {
		if mod, ok := u.Value.(modifier); ok {
			return mod
		}
	}
	if n, ok := whole(v); ok && n >= 0 {
		return modifier{read: func(*Fight, moment) int { return n }}
	}
	q := quantityIn(v)
	if q.Fixed < 1 {
		return modifier{}
	}
	return modifier{uses: q.By, read: func(_ *Fight, m moment) int { return q.in(m) }}
}

// Divide where the author put the slash. For example n * (exertion / 4)
// awards n per full group, while n * size / 100 scales before rounding.
func divide(number *lua.LTable) lua.LGFunction {
	return func(L *lua.LState) int {
		x := modifierIn(L.Get(1))
		divisor, ok := whole(L.Get(2))
		if x.read == nil || !ok || divisor < 1 {
			L.RaiseError("divide a modifier by a positive whole number")
		}
		mod := modifier{uses: x.uses, read: func(f *Fight, m moment) int { return x.read(f, m) / divisor }}
		return answer(L, &lua.LUserData{Value: mod, Metatable: number})
	}
}

// Only questions about a specific amount can use size.
func (w When) hasSize() bool {
	switch w {
	case beforeBreath, beforeBreak, beforeUnbreakable, beforeHit, beforeHitBehind, beforeHeal:
		return true
	}
	return false
}

func (mod modifier) check(d *definition, when When) {
	d.reject(when == beforeBreath && slices.Contains(mod.uses, byStrength), "%s has no effect strength", when)
	d.reject(!when.hasSize() && slices.Contains(mod.uses, bySize), "%s has no size", when)
}
