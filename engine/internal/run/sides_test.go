package run

import (
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// duel is a fight with the given enemies, effects and card text. Every test
// here writes its own, so a change to the shared pack can't alter a rule.
func duel(t *testing.T, changes ...string) *Run {
	t.Helper()
	p := edited(t, func(s string) string {
		s = strings.Replace(s, `cards = {`, `effects={ward={op="block",amount=3},sting={op="damage",amount=2}},cards = {`, 1)
		for i := 0; i < len(changes); i += 2 {
			check.ErrorIf(t, !strings.Contains(s, changes[i]), "the test pack has no %q to change", changes[i])
		}
		return strings.NewReplacer(changes...).Replace(s)
	})
	r := begin(t, p)
	enter(t, r, "fight")
	return r
}

func foesEffects(effects string) []string {
	return []string{`hp=15, moves={"cut","cleave"}`, `hp=15, moves={"cut"}, effects={` + effects + `}`}
}

// Bound gives these kinds of dice a binding with the effects.
func bound(effects string, dice ...string) []string {
	changes := []string{`dice = {`, `bindings={bound={name="Bound",effects={` + effects + `}}},dice = {`}
	for _, name := range dice {
		name = `name="` + name + ` die"`
		changes = append(changes, name, name+`,binding="bound"`)
	}
	return changes
}

func only(steps []Step, kind string) (out []Step) {
	for _, s := range steps {
		if s.Kind == kind {
			out = append(out, s)
		}
	}
	return out
}

func end(t *testing.T, r *Run) []Step {
	t.Helper()
	return play(t, r, choice(t, r, "end"))
}

// Two things share one effect and use it at different times. One of them
// also changes how much, and the shared effect stays as it was.
func TestSharedEffect(t *testing.T) {
	r := duel(t, append(bound(`{when="played",effect="ward",amount=5}`, "Cinder"), `name="Jab"`, `name="Jab",effects={{when="played",effect="ward"}}`)...)
	for die, want := range map[int]int{0: 3, 3: 8} {
		again := restore(t, r)
		c := attack(t, again)
		c.Roll = again.View().Combat.Rolls[die].ID
		play(t, again, c)
		check.ErrorIf(t, again.View().Combat.Block != want, "die %d gave %d block", die, again.View().Combat.Block)
		replay(t, again)
	}
}

// An enemy's block protects that enemy until it next acts, and never you.
func TestEnemyBlock(t *testing.T) {
	r := duel(t, foesEffects(`{when="turn",op="block",amount=4}`)...)
	b := r.View().Combat
	check.ErrorIf(t, b.Block != 0 || b.Foes[0].Block != 4 || b.Foes[1].Block != 4, "block %+v", b.Foes)
	c := attack(t, r)
	f, err := r.Forecast(c)
	check.NoError(t, err)
	play(t, r, c)
	b = r.View().Combat
	check.ErrorIf(t, f.Foe(c.Target).Loss != 8 || b.Foes[0].HP != 7 || b.Foes[0].Block != 0, "hit %+v %+v", f, b.Foes[0])
	end(t, restore(t, r))
	end(t, r)
	check.ErrorIf(t, r.View().Combat.Foes[1].Block != 4, "block added up")
	replay(t, r)
}

// Lasting block is used after ordinary block and stays for the next turn.
func TestLastingBlock(t *testing.T) {
	r := duel(t, `cost="any", block=10`, `cost="any", block=3, effects={{when="played",op="lasting",amount=10}}`)
	play(t, r, defence(t, r))
	end(t, r)
	r = restore(t, r)
	b, hp := r.View().Combat, r.View().HP
	check.ErrorIf(t, hp != 49 || b.Block != 0 || b.Lasting != 0, "health %d block %d lasting %d", hp, b.Block, b.Lasting)
	replay(t, r)

	r = duel(t, `cost="any", block=10`, `cost="any", block=3, effects={{when="played",op="lasting",amount=20}}`)
	play(t, r, defence(t, r))
	end(t, r)
	r = restore(t, r)
	check.ErrorIf(t, r.View().Combat.Lasting != 9 || r.View().HP != 50, "kept %d", r.View().Combat.Lasting)
	replay(t, r)
}

// Hitting back can end the fight for either side, in the middle of a turn.
func TestHittingBack(t *testing.T) {
	r := duel(t, append(foesEffects(""), `ability="turn"}`, `ability="turn",gear={"spikes"}}`,
		`gear = {`, `gear = { spikes={name="Spikes",art="guard",effects={{when="struck",op="damage",amount=99}}},`)...)
	c := choice(t, r, "end")
	f, err := r.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, f.Incoming != 14 || !f.Foes[0].Falls || !f.Foes[1].Falls, "forecast %+v", f)
	check.ErrorIf(t, f.Foes[0].Cancelled || f.Foes[1].Cancelled, "retaliation hid an attack that landed")
	play(t, r, c)
	check.ErrorIf(t, r.View().Decision != Reward || r.View().HP != 36, "both attackers should be dead")
	replay(t, r)

	r = duel(t, foesEffects(`{when="struck",op="damage",amount=99}`)...)
	c = attack(t, r)
	f, err = r.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, !f.Lethal || f.Incoming != 50 || f.Foe(c.Target).Kill, "forecast %+v", f)
	play(t, r, c)
	check.ErrorIf(t, r.View().Decision != Defeat || r.View().LastEnemy != "skeleton_warrior", "should have died to spikes")
	replay(t, r)
}

// Fixed changes come first, then percentages, whichever order they're in.
// Both sides can change a hit, and a reduced one never goes below nothing.
func TestHitSize(t *testing.T) {
	for effects, want := range map[string]int{
		`{when="power",op="boost",amount=50},{when="power",op="add",amount=2}`:                                        13,
		`{when="power",op="add",amount=2},{when="power",op="boost",amount=50}`:                                        13,
		`{when="power",op="reduce",amount=99}`:                                                                        0,
		`{when="power",op="boost",amount=50},{when="power",op="weaken",amount=50}`:                                    7,
		`{when="power",op="weaken",amount=100}`:                                                                       0,
		`{when="power",op="stop"},{when="power",op="add",amount=9}`:                                                   0,
		`{when="hit",op="lasting",amount=1},{when="power",op="reduce",amount=1}, {when="incoming",op="add",amount=9}`: 6,
	} {
		r := duel(t, foesEffects(effects)...)
		c := choice(t, r, "end")
		f, err := r.Forecast(c)
		check.NoError(t, err)
		shown := r.View().Combat.Foes[0].Damage
		end(t, r)
		check.ErrorIf(t, 50-r.View().HP != 2*want || f.Incoming != 2*want || shown != want, "%s: lost %d, forecast %d, shown %d", effects, 50-r.View().HP, f.Incoming, shown)
		replay(t, r)
	}
	r := duel(t, foesEffects(`{when="incoming",op="reduce",amount=5}`)...)
	c := attack(t, r)
	play(t, r, c)
	check.ErrorIf(t, r.View().Combat.Foes[0].HP != 8, "took %d", 15-r.View().Combat.Foes[0].HP)
}

// An attack that does nothing at all hasn't landed.
func TestStoppedAttackDoesNotLand(t *testing.T) {
	r := duel(t, foesEffects(`{when="power",op="stop"},{when="hit",op="heal",amount=5},{when="struck",op="block",amount=6}`)...)
	check.ErrorIf(t, len(only(end(t, r), "heal")) != 0, "a stopped attack counted as a hit")
	play(t, r, attack(t, r))
	check.ErrorIf(t, r.View().Combat.Foes[0].Block != 6, "a real one didn't")
}

// A forecast covers everyone an effect can reach, now and after the turn.
func TestForecastEveryEnemy(t *testing.T) {
	r := duel(t, `name="Jab"`, `name="Jab",effects={{when="played",effect="sting",to="enemies"}}`,
		`ability="turn"}`, `ability="turn",gear={"coil"}}`,
		`gear = {`, `gear = { coil={name="Coil",art="guard",effects={{when="turn",op="lose",amount=1,to="enemies"}}},`,
		`damage=12`, `damage=11`)
	c := attack(t, r)
	f, err := r.Forecast(c)
	check.NoError(t, err)
	a, b := f.Foes[0], f.Foes[1]
	check.ErrorIf(t, a.Loss != 13 || a.Kill || a.Later != 1 || !a.Falls || b.Loss != 2 || b.Later != 1 || b.Falls, "forecast %+v", f)
	before := r.View().Combat.Foes
	play(t, r, c)
	for i, e := range r.View().Combat.Foes {
		check.ErrorIf(t, before[i].HP-e.HP != f.Foes[i].Loss, "enemy %d lost %d", i, before[i].HP-e.HP)
	}
	replay(t, r)
}

// Losing health ignores block and guards and never breaks a move.
func TestLoseHealth(t *testing.T) {
	r := duel(t, append(foesEffects(`{when="turn",op="block",amount=9}`), `damage=7, turns=1`, `damage=7, turns=1, threshold=3`,
		`name="Jab"`, `name="Jab",effects={{when="played",op="lose",amount=4,to="others"}}`, `damage=12`, `damage=1`)...)
	steps := play(t, r, attack(t, r))
	b := r.View().Combat
	check.ErrorIf(t, b.Foes[0].HP != 15 || b.Foes[0].Block != 8 || b.Foes[1].HP != 11 || b.Foes[1].Block != 9, "line %+v", b.Foes)
	check.ErrorIf(t, len(only(steps, "break")) != 0, "broke a move")
}

// Everyone hears the moments that are about them, once each.
func TestMoments(t *testing.T) {
	r := duel(t, append(foesEffects(`{when="hurt",op="lasting",amount=1},{when="broken",op="lasting",amount=10},{when="fallen",op="lasting",amount=100},{when="died",op="lose",amount=2},{when="turn_end",op="block",amount=5}`),
		`damage=7, turns=1`, `damage=7, turns=1, threshold=10`)...)
	c := attack(t, r)
	play(t, r, c)
	line := r.View().Combat.Foes
	check.ErrorIf(t, line[0].Lasting != 11 || line[1].Lasting != 0, "hurt and broken %+v", line)
	steps := end(t, r)
	check.ErrorIf(t, len(only(steps, "block")) != 2 || r.View().Combat.Foes[0].Block != 5, "turn end")
	r = restore(t, r)
	before, after := slay(t, r, c.Target)
	check.ErrorIf(t, after != before-2, "the dead enemy's effect took %d", before-after)
	check.ErrorIf(t, r.View().Combat.Foes[1].Lasting != 100, "fallen %+v", r.View().Combat.Foes)
	replay(t, r)
}

// Slay attacks one enemy until it dies, and gives your health around the last play.
func slay(t *testing.T, r *Run, id ID) (before, after int) {
	t.Helper()
	for r.live.Combat.Health(id) > 0 {
		next := slices.IndexFunc(r.Choices(), func(c Command) bool { return c.Action == "play" && c.Target == id })
		if next < 0 {
			end(t, r)
			continue
		}
		before = r.View().HP
		play(t, r, r.Choices()[next])
	}
	return before, r.View().HP
}

// What a die will show is secret. The forecast says that it could matter,
// and gives nothing away.
func TestRolledIsSecret(t *testing.T) {
	r := duel(t, append(bound(`{when="rolled",script="high",to="self",text="Above 3, gain that much block that lasts"}`, "Cinder"),
		`scripts = {`, `scripts = {high=function(n) if n>3 then return {op="lasting",amount=n} end return {op="lasting",amount=0} end,`)...)
	c := choice(t, r, "end")
	f, err := r.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, !f.Open || f.Uncertain || f.Incoming != 14, "forecast %+v", f)
	other := restore(t, r)
	other.live.Rolls++
	g, err := other.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, f != g, "the forecast depends on a hidden roll")
	for range 4 {
		before := r.View().Combat.Lasting
		end(t, r)
		if r.View().Combat == nil {
			break
		}
		v := r.View().Combat
		die := v.Rolls[3].Value
		check.ErrorIf(t, v.Lasting > die && die <= 3 && before == 0, "gained %d from a %d", v.Lasting, die)
	}
	replay(t, r)
}

// Two enemies that set each other off can't trap the player.
func TestEndlessReactionsStop(t *testing.T) {
	r := duel(t, foesEffects(`{when="turn_end",op="lose",amount=1,to="self"},{when="hurt",op="heal",amount=1},{when="hurt",op="lose",amount=1,to="others"}`)...)
	_, err := r.Forecast(choice(t, r, "end"))
	check.NoError(t, err)
	skips(t, r, choice(t, r, "end"), "enemies.warrior effect 3 on hurt", "enemies.warrior effect 1 on turn_end")
	replay(t, r)
}

// An enemy's effects are never a surprise.
func TestEnemyEffectsAreShown(t *testing.T) {
	r := duel(t, foesEffects(`{when="struck",effect="sting"},{when="turn",op="block",amount=4,to="others"}`)...)
	check.ErrorIf(t, !slices.Equal(r.View().Combat.Foes[0].Effects, []string{
		"After an attack hits it · You take 2 damage",
		"At the start of your turn · Every other enemy gains 4 block",
	}), "%q", r.View().Combat.Foes[0].Effects)
}
