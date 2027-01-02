package content

import (
	"cmp"
	"fmt"
	"slices"
)

// A Plan takes the place of an enemy's moves while its check passes. An enemy only
// looks at its plans when it chooses a move, and the last one that fits wins.
type Plan struct {
	Only  Check
	Moves []string
	Stays bool   // the enemy never goes back to an earlier plan
	Text  string // when it changes, for a check that the game can't describe
}

// Every lists the moves that an enemy has in any plan.
func (e Enemy) Every() []string {
	all := slices.Clone(e.Moves)
	for _, x := range e.Plans {
		all = append(all, x.Moves...)
	}
	return all
}

// Possible finds a plan that the enemy could never follow. All includes the enemy
// itself, but any can be about someone else.
func (x Plan) possible(v *checks, at string, hp int, later []Plan) {
	about := func(c Check) string { return cmp.Or(c.On, "self") }
	n, whose := x.Only.Health, about(x.Only)
	if n <= 0 || hp <= 0 {
		return
	}
	if hp == 1 {
		v.want(whose != "self" && whose != "all", at, "with 1 health, it’s never hurt and still alive, so it can’t check its own health")
		return
	}
	lowest := (99 + hp) / hp
	v.want(n >= lowest || whose != "self" && whose != "all", at, fmt.Sprintf("with %d health, the lowest it can check for is %d", hp, lowest))
	wins := func(y Plan) bool {
		return y.Only.Health >= n && about(y.Only) == whose && !y.Only.Held() && len(y.Only.Ranks) == 0
	}
	v.want(!slices.ContainsFunc(later, wins), at, "a later plan always wins over this one, so put the lowest health last")
}

// An enemy chooses between two actions, so there's no die or target to ask about.
func (p *Pack) plan(v *checks, at string, x Plan) {
	v.want(len(x.Moves) > 0, at, "need moves")
	refs(v, at, p.Moves, x.Moves...)
	v.want(!x.Only.Empty(), at, "say when the enemy changes to this with only")
	v.want(x.Only.Mark == "", at, "a plan has no die to check for a mark")
	v.want(x.Only.On != "target", at, "a plan has no target to check, so use player")
	x.Only.validate(v, at, p)
	p.checkSecrets(v, at, x.Only, x.Text)
}
