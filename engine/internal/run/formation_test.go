package run

import (
	"knifedrop/internal/check"
	"strings"
	"testing"
)

// A temporary guard may expire naturally without a play dispelling it.
func TestForecastGuardExpiry(t *testing.T) {
	r := facing(t, []string{`turns=1,guard=2,protection=50,duration=1 enemy moves={"one","two"}`, `turns=1,damage=1`})
	end(t, r)
	f, err := r.Forecast(choice(t, r, "end"))
	check.NoError(t, err)
	check.ErrorIf(t, f.Foes[0].Releases || !f.Foes[0].GuardEnds, "wrong expiry: %+v", f.Foes[0])
	end(t, r)
	check.ErrorIf(t, foe(r).Guarding != 0, "guard did not expire")
}

// Both defenders can protect allies. Only their own prevention or release
// policy should change when the same card is aimed at a different rank.
func formation(t *testing.T) *Run {
	t.Helper()
	p := edited(t, func(s string) string {
		return strings.NewReplacer(
			"moves = {", `moves = {
                outer={name="Shield",guard=2,protection=50,duration=3,turns=1,preventable=true},
                inner={name="Brace",guard=3,protection=50,duration=3,turns=1,removable=true},
                mend={name="Heal",parts={{op="heal",amount=4}},threshold=10,turns=1},`,
			"enemies = {", `enemies = {
                one={name="One",hp=20,art="skeleton_warrior",moves={"outer","mend"}},
                two={name="Two",hp=20,art="skeleton_warrior",moves={"inner","cut"}},`,
			`team={"warrior","warrior"}`, `team={"one","two","warrior"}`,
			`deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={"jab","guard","haymaker"}`,
			`cost="high", damage=42`, `cost="free",delay=1`,
			`cost="any", block=10`, `cost="free",interrupt=true,dispel=true`,
			`cost="any", damage=12, bonus=5, mark="ember"`, `cost="free",damage=16`,
		).Replace(s)
	})
	r := begin(t, p)
	enter(t, r, "fight")
	return r
}
func aimRank(t *testing.T, r *Run, card, rank int) Command {
	t.Helper()
	v := r.View()
	return findCommand(t, r, func(c Command) bool { return c.Source == v.Deck[card-1].ID && c.Target == v.Combat.Foes[rank-1].ID })
}
func TestSeparateGuardPermissions(t *testing.T) {
	for _, rank := range []int{1, 2} {
		r := formation(t)
		move := aimRank(t, r, 2, rank)
		preview, err := r.Forecast(move)
		check.NoError(t, err)
		check.ErrorIf(t, preview.Break || preview.Interrupted != (rank == 1) || preview.Foe(move.Target).Cancelled != (rank == 1), "interruption %+v", preview)
		play(t, r, move)
		play(t, r, choice(t, r, "end"))
		line := r.View().Combat.Foes
		check.ErrorIf(t, (line[0].Guarding == 0) != (rank == 1) || line[1].Guarding != line[2].ID, "bad cast cancellation %+v", line)
	}
	r := formation(t)
	play(t, r, choice(t, r, "end"))
	r = restore(t, r)
	f, err := r.Forecast(aimRank(t, r, 1, 3))
	check.NoError(t, err)
	check.ErrorIf(t, f.Loss != 8 || f.Kill || f.Incoming != 7, "guard preview %+v", f)
	dispel := aimRank(t, r, 2, 2)
	preview, err := r.Forecast(dispel)
	check.NoError(t, err)
	check.ErrorIf(t, preview.Foes[0].Releases || !preview.Foe(dispel.Target).Releases, "wrong guard forecast: %+v", preview)
	play(t, r, dispel)
	line := r.View().Combat.Foes
	check.ErrorIf(t, line[0].Guarding != line[1].ID || line[1].Guarding != 0, "wrong link ended")
	c := aimRank(t, r, 1, 3)
	f, err = r.Forecast(c)
	check.NoError(t, err)
	hp := r.View().HP
	play(t, r, c)
	play(t, r, choice(t, r, "end"))
	check.ErrorIf(t, !f.Kill || f.Incoming != hp-r.View().HP, "release preview %+v", f)
	replay(t, r)
}

func TestDelayAndBreakHeal(t *testing.T) {
	r := formation(t)
	play(t, r, choice(t, r, "end"))
	delay := aimRank(t, r, 3, 1)
	preview, err := r.Forecast(delay)
	check.NoError(t, err)
	check.ErrorIf(t, preview.Delay != 1 || preview.Foe(delay.Target).Cancelled || preview.Interrupted || preview.Break, "delay forecast %+v", preview)
	play(t, r, delay)
	play(t, r, choice(t, r, "end"))
	e := r.View().Combat.Foes[0]
	check.ErrorIf(t, e.Parts[0].Text != "It recovers 4 health" || e.Due != 1, "delay cancelled heal")
	c := aimRank(t, r, 1, 1)
	f, err := r.Forecast(c)
	check.NoError(t, err)
	play(t, r, c)
	e = r.View().Combat.Foes[0]
	check.ErrorIf(t, !f.Break || !f.Foe(c.Target).Cancelled || e.Parts[0].Sign == "heal" || e.Guarding == 0, "break must cancel only the cast")
	replay(t, r)
}
