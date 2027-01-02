package run

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// Lined is a line of enemies against a hand of Jabs with these effects. Each enemy
// waits, unless it says what its move is.
func lined(t *testing.T, jab string, foes ...string) *Run {
	t.Helper()
	for i, about := range foes {
		if !strings.HasPrefix(about, "turns=") {
			foes[i] = "turns=9,damage=1 enemy " + about
		}
	}
	return facing(t, foes, `name="Jab"`, `name="Jab",effects={`+jab+`}`, `damage=12`, `damage=1`,
		`deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={`+eightJabs+`}`)
}

func at(t *testing.T, r *Run, rank int) Command {
	t.Helper()
	who := r.View().Combat.Foes[rank-1].ID
	return findCommand(t, r, func(c Command) bool { return c.Action == "play" && c.Target == who })
}

// Order is the line by name, with a gap for anyone who died.
func order(r *Run) string {
	var all []string
	for _, e := range r.View().Combat.Foes {
		name := strings.TrimPrefix(e.Name, "Foe ")
		if e.HP == 0 {
			name = "-"
		}
		all = append(all, name)
	}
	return strings.Join(all, " ")
}

// Shown plays a choice, and checks each enemy's place against the forecast, now
// and at the start of the next turn.
func shown(t *testing.T, r *Run, c Command) []Step {
	t.Helper()
	f, err := r.Forecast(c)
	check.NoError(t, err)
	was := r.View().Combat.Foes
	steps := told(t, r, c)
	now := r.View().Combat.Foes
	for i, e := range was {
		o := f.Foe(e.ID)
		want := cmp.Or(o.Moves, i+1)
		if c.Action == "end" {
			want = cmp.Or(o.Ends, want)
		}
		dead := o.Kill || o.Falls || e.HP == 0
		check.ErrorIf(t, !dead && now[want-1].ID != e.ID, "%s: told rank %d, %+v", e.Name, want, o)
	}
	return steps
}

func TestMovingAnEnemy(t *testing.T) {
	for _, c := range []struct{ name, does, want string }{
		{"one place back", `op="push",amount=1`, "two one three"},
		{"to the back", `op="push",amount=2`, "two three one"},
		{"past the back", `op="push",amount=9`, "two three one"},
		{"forward from the front", `op="pull",amount=1`, "one two three"},
		{"the last one forward", `op="pull",amount=1,rank=3`, "one three two"},
		{"past the front", `op="pull",amount=9,rank=3`, "three one two"},
		{"a swap", `op="swap",place=3`, "three two one"},
		{"a swap with itself", `op="swap",place=1`, "one two three"},
		{"a swap with nobody", `op="swap",place=4`, "one two three"},
		{"nobody there", `op="push",amount=1,rank=5`, "one two three"},
	} {
		r := lined(t, `{when="played",`+c.does+`}`, "", "", "")
		steps := shown(t, r, at(t, r, 1))
		check.ErrorIf(t, order(r) != c.want, "%s: %s", c.name, order(r))
		moved, stuck := len(only(steps, "shift")) > 0, len(only(steps, "stay")) > 0
		check.ErrorIf(t, moved != (c.want != "one two three") || moved && stuck || stuck == (moved || c.name == "nobody there"), "%s: %v", c.name, kinds(steps))
	}
}

// A push keeps the gaps, and takes an empty place without passing anyone.
func TestMovingIntoAGap(t *testing.T) {
	const loud = `effects={{when="crossed",op="lasting",amount=5}}`
	r := lined(t, `{when="played",op="push",amount=1}`, loud, loud, loud)
	shown(t, r, at(t, r, 1))
	check.ErrorIf(t, order(r) != "two one three" || r.View().Combat.Foes[1].Lasting != 4, "%s", order(r))
	r = lined(t, `{when="hit",op="lose",amount=60,rank=2,only={ranks={1}}},{when="hit",op="push",amount=1}`, loud, loud, loud)
	shown(t, r, at(t, r, 1))
	foes := r.View().Combat.Foes
	check.ErrorIf(t, order(r) != "- one three" || foes[1].Lasting != 0, "%s %+v", order(r), foes[1])
	shown(t, r, at(t, r, 2))
	check.ErrorIf(t, order(r) != "- three one", "%s", order(r))
}

// A fixed enemy holds its place. A swap can jump over it.
func TestFixed(t *testing.T) {
	for _, c := range []struct {
		does, want string
		rank       int
	}{
		{`op="push",amount=2`, "one two three", 1},
		{`op="push",amount=2`, "one two three", 2},
		{`op="pull",amount=2`, "one two three", 3},
		{`op="swap",place=2`, "one two three", 1},
		{`op="swap",place=1`, "one two three", 2},
		{`op="swap",place=3`, "three two one", 1},
	} {
		r := lined(t, `{when="played",`+c.does+`}`, "", "fixed=true", "")
		f, err := r.Forecast(at(t, r, c.rank))
		check.NoError(t, err)
		shown(t, r, at(t, r, c.rank))
		check.ErrorIf(t, order(r) != c.want, "%s from %d: %s", c.does, c.rank, order(r))
		check.ErrorIf(t, f.Foes[c.rank-1].Stays != (c.want == "one two three"), "%s from %d: %+v", c.does, c.rank, f.Foes[c.rank-1])
	}
	r := lined(t, "", "fixed=true", "")
	check.ErrorIf(t, !slices.Contains(r.View().Combat.Foes[0].Effects, "Nothing moves it or pushes past it"), "%v", r.View().Combat.Foes[0].Effects)
}

// A dead one holds nothing.
func TestFixedUntilItDies(t *testing.T) {
	r := lined(t, `{when="played",op="lose",amount=60,rank=2},{when="played",op="push",amount=2}`, "", "fixed=true", "")
	shown(t, r, at(t, r, 1))
	check.ErrorIf(t, order(r) != "- three one", "%s", order(r))
}

// The one that was passed answers first, once for each step. A swap passes only
// whoever it changes places with.
func TestCrossing(t *testing.T) {
	trap := func(n int) string {
		return fmt.Sprintf(`effects={{when="crossed",op="lose",amount=%d,to="passed"}}`, n)
	}
	for does, want := range map[string][]int{
		`op="push",amount=2`: {2, 1, 3, 1},
		`op="push",amount=1`: {2, 1},
		`op="swap",place=3`:  {3, 1},
	} {
		r := lined(t, `{when="played",`+does+`}`, trap(1), trap(2), trap(3))
		one := r.View().Combat.Foes[0].ID
		lost := only(shown(t, r, at(t, r, 1)), "lose")
		equal(t, does, amounts(lost), want)
		check.ErrorIf(t, lost[0].Target != one || lost[1].Source != one, "%+v", lost)
	}
}

// Whoever dies on the way goes no further.
func TestDeathEndsAPush(t *testing.T) {
	r := lined(t, `{when="played",op="push",amount=2}`, "", `effects={{when="crossed",op="damage",amount=60,to="passed"}}`, `effects={{when="crossed",op="lasting",amount=1}}`)
	steps := shown(t, r, at(t, r, 1))
	check.ErrorIf(t, order(r) != "two - three" || len(only(steps, "shift")) != 1 || r.View().Combat.Foes[2].Lasting != 0, "%s %v", order(r), kinds(steps))
}

// The card counts ranks as they were when you played it, so a push can't earn a
// bonus, a check or another enemy to hit.
func TestACardCountsTheOldRanks(t *testing.T) {
	r := lined(t, `{when="played",op="push",amount=1},{when="hit",op="lasting",amount=5,to="player",only={ranks={2}}}`, "", "")
	r2 := lined(t, `{when="played",op="push",amount=1}`+`,{when="hit",op="lasting",amount=5,only={ranks={1}}}`, "", "")
	shown(t, r, at(t, r, 1))
	shown(t, r2, at(t, r2, 1))
	check.ErrorIf(t, r.View().Combat.Lasting != 0 || r2.View().Combat.Lasting != 5, "%d and %d", r.View().Combat.Lasting, r2.View().Combat.Lasting)

	for bonus, want := range map[string]int{`bonusranks={1},rankbonus=7`: 8, `bonusranks={2},rankbonus=7`: 1} {
		r := facing(t, []string{"turns=9,damage=1", "turns=9,damage=1"}, `name="Jab"`, `name="Jab",`+bonus+`,effects={{when="played",op="push",amount=1}}`, `damage=12`, `damage=1`,
			`deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={`+eightJabs+`}`, `bonus=5, mark="ember"`, `once=false`)
		shown(t, r, at(t, r, 1))
		check.ErrorIf(t, r.View().Combat.Foes[1].HP != 60-want, "%s: %+v", bonus, r.View().Combat.Foes[1])
	}

	r = facing(t, []string{"turns=9,damage=1", "turns=9,damage=1", "turns=9,damage=1"}, `name="Jab"`, `name="Jab",to="enemies",ranks={1,2},hits=2,effects={{when="played",op="swap",place=3,rank=1},{when="hit",op="push",amount=1}}`,
		`damage=12`, `damage=1`, `deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={`+eightJabs+`}`, `bonus=5, mark="ember"`, `once=false`)
	shown(t, r, choice(t, r, "play"))
	hp := map[string]int{}
	for _, e := range r.View().Combat.Foes {
		hp[e.Name] = e.HP
	}
	check.ErrorIf(t, hp["Foe one"] != 58 || hp["Foe two"] != 58 || hp["Foe three"] != 60, "%v", hp)
}

// An enemy's own check counts where it is now, and your next card too.
func TestOthersCountTheNewRanks(t *testing.T) {
	r := lined(t, `{when="played",op="push",amount=1},{when="hit",op="block",amount=1,only={ranks={2}}}`, `effects={{when="struck",op="lasting",amount=4,only={ranks={2}}}}`, "")
	shown(t, r, at(t, r, 1))
	b := r.View().Combat
	check.ErrorIf(t, b.Foes[1].Lasting != 4 || b.Block != 0, "%+v", b.Foes[1])
	shown(t, r, at(t, r, 2))
	check.ErrorIf(t, r.View().Combat.Block != 1, "the next card counted old ranks")
}

// An enemy takes everything along.
func TestEverythingMovesAlong(t *testing.T) {
	r := facing(t, []string{"turns=2,guard=2,protection=50,duration=3", "turns=3,damage=4,threshold=20", "turns=9,damage=1"}, `name="Jab"`, `name="Jab",effects={{when="played",op="push",amount=1}}`,
		`damage=12`, `damage=2`, `deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={`+eightJabs+`}`, `bonus=5, mark="ember"`, `once=false`)
	end(t, r)
	end(t, r)
	before := r.View().Combat.Foes
	check.ErrorIf(t, before[0].Guarding != before[1].ID || before[0].ProtectedRank != 2, "%+v", before[0])
	shown(t, r, at(t, r, 2))
	after := r.View().Combat.Foes
	two := after[2]
	shown(t, r, at(t, r, 1))
	moved := r.View().Combat.Foes
	check.ErrorIf(t, moved[1].ID != before[0].ID || moved[1].Guarding != two.ID || moved[1].Protection != 50 || moved[0].Guarding != 0, "%+v", moved)
	check.ErrorIf(t, two.ID != before[1].ID || two.HP != 59 || two.Due != 1 || two.Break != 19 || after[0].ProtectedRank != 3, "%+v and %+v", after[0], two)
}

// A guard looks at its rank when it lands, and its sign says if it's for nobody.
func TestAGuardForNobody(t *testing.T) {
	r := lined(t, `{when="played",op="push",amount=1}`, "turns=1,guard=2,protection=50,duration=3,removable=true", "")
	text := func(rank int) string { return r.View().Combat.Foes[rank-1].Parts[0].Vain }
	foes := r.View().Combat.Foes
	equal(t, "queued guard", foes[0].MoveTargets, []ID{foes[1].ID})
	check.ErrorIf(t, text(1) != "", "%s", text(1))
	shown(t, r, at(t, r, 1))
	check.ErrorIf(t, !strings.Contains(text(2), "its own rank"), "%q", text(2))
	check.ErrorIf(t, len(r.View().Combat.Foes[1].MoveTargets) > 0, "a defender lights itself")
	end(t, r)
	check.ErrorIf(t, r.View().Combat.Foes[1].Guarding != 0, "it guards itself")
	r = lined(t, "", "turns=1,guard=5,protection=50,duration=3", "")
	check.ErrorIf(t, text(1) != "nobody is there now", "%q", text(1))
	check.ErrorIf(t, len(r.View().Combat.Foes[0].MoveTargets) > 0, "an empty rank has a target")
}

// Your card is over before the enemies act, so your equipment counts where they are
// by then. The forecast goes straight on, and has to agree.
func TestTheOldRanksEndWithTheCard(t *testing.T) {
	r := facing(t, []string{"turns=1,damage=5", "turns=9,damage=1"}, append(spiked(`{when="incoming",op="add",amount=4,only={ranks={1}}},{when="hit",op="push",amount=1}`),
		`damage=12`, `damage=1`, `deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={`+eightJabs+`}`)...)
	hit := at(t, r, 1)
	f, err := r.Forecast(hit)
	check.NoError(t, err)
	hp := r.View().HP
	shown(t, r, hit)
	end(t, r)
	check.ErrorIf(t, f.Incoming != 5 || hp-r.View().HP != 5, "told %d, lost %d", f.Incoming, hp-r.View().HP)
}

// Going there and back is staying, and so is being passed twice. What an enemy can't
// do by itself doesn't count if another one moves it.
func TestStaying(t *testing.T) {
	r := lined(t, `{when="played",op="push",amount=1},{when="played",op="pull",amount=2}`, "", "")
	f, err := r.Forecast(at(t, r, 1))
	check.NoError(t, err)
	check.ErrorIf(t, f.Foes[0].Moves != 0 || f.Foes[1].Moves != 0, "%+v", f.Foes[:2])
	shown(t, r, at(t, r, 1))

	const forward = `turns=1,parts={{op="pull",amount=1,to="self"},{damage=3}}`
	r = facing(t, []string{forward, forward})
	c := choice(t, r, "end")
	f, err = r.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, f.Foes[0].Stays || f.Foes[0].Ends != 2, "%+v", f.Foes[0])
	shown(t, r, c)

	r = lined(t, `{when="played",op="push",amount=1}`, "", `turns=1,parts={{op="pull",amount=1,to="self"}}`)
	f, err = r.Forecast(at(t, r, 2))
	check.NoError(t, err)
	check.ErrorIf(t, !f.Foes[1].Stays || f.Foes[1].Ends != 1, "the play didn’t move it, and its own move will: %+v", f.Foes[1])
}

// Someone who dies doesn't stay, even if the push that came first was blocked.
func TestTheDeadDontStay(t *testing.T) {
	const push = `{when="played",op="push",amount=1}`
	for name, r := range map[string]*Run{
		"blocked by the end":      lined(t, push+`,{when="played",op="lose",amount=60}`, ""),
		"moved, and then blocked": lined(t, push+`,`+push+`,{when="played",op="lose",amount=60}`, "", ""),
	} {
		f, err := r.Forecast(at(t, r, 1))
		check.NoError(t, err)
		check.ErrorIf(t, !f.Foes[0].Kill || f.Foes[0].Stays, "%s: %+v", name, f.Foes[0])
	}
	r := facing(t, []string{`turns=1,parts={{op="pull",amount=1,to="self"}}`, `turns=1,parts={{op="lose",amount=60,rank=1}}`})
	f, err := r.Forecast(choice(t, r, "end"))
	check.NoError(t, err)
	check.ErrorIf(t, !f.Foes[0].Falls || f.Foes[0].Stays, "%+v", f.Foes[0])
}

// A swap can be a part of a move, and a shared effect can name its place.
func TestSwapsFromElsewhere(t *testing.T) {
	r := facing(t, []string{"turns=9,damage=1", "turns=9,damage=1", `turns=1,parts={{op="swap",place=1,to="self"}}`})
	shown(t, r, choice(t, r, "end"))
	check.ErrorIf(t, order(r) != "three two one", "%s", order(r))
	r = facing(t, []string{"turns=9,damage=1", "turns=9,damage=1"}, `name="Jab"`, `name="Jab",effects={{when="played",effect="trade"}}`, `effects={ward=`, `effects={trade={op="swap",place=2},ward=`)
	shown(t, r, at(t, r, 1))
	check.ErrorIf(t, order(r) != "two one", "%s", order(r))
}

// The loader tries a script once, without a fight. If it only moves enemies later, the
// play refuses to move them all.
func TestAScriptMovesOneEnemy(t *testing.T) {
	for to, fine := range map[string]bool{"target": true, "enemies": false, "others": false, "all": false} {
		r := facing(t, []string{"turns=9,damage=1", "turns=9,damage=1", "turns=9,damage=1"}, `name="Jab"`, `name="Jab",effects={{when="played",script="late",to="`+to+`",text="x"}}`,
			`scripts = {`, `scripts = {late=function(n,see) return see.turn>0 and {op="push",amount=1} or {} end,`)
		_, err := r.Forecast(at(t, r, 1))
		check.ErrorIf(t, (err == nil) != fine, "to %s: %v", to, err)
	}
}

// Each enemy acts once, in the order they stand as the enemies start.
func TestMovesDuringTheEnemiesTurn(t *testing.T) {
	r := facing(t, []string{`turns=1,parts={{op="push",amount=2,to="self"},{damage=1}}`, `turns=1,parts={{op="pull",amount=1,rank=3},{damage=2}}`, `turns=1,damage=3`})
	equal(t, "hits", amounts(only(shown(t, r, choice(t, r, "end")), "hurt")), []int{1, 2, 3})
	check.ErrorIf(t, order(r) != "two one three", "%s", order(r))

	// What happens at the end of your turn comes before that.
	r = facing(t, []string{`turns=1,damage=1`, `turns=1,damage=2`}, spiked(`{when="turn_end",op="swap",place=2,rank=1}`)...)
	equal(t, "hits", amounts(only(shown(t, r, choice(t, r, "end")), "hurt")), []int{2, 1})
}

// The number over an enemy knows who will be in front of whom.
func TestWarningAfterAPush(t *testing.T) {
	r := facing(t, []string{`turns=1,parts={{op="push",amount=1,to="self"}}`, `turns=1,damage=5 enemy effects={{when="power",op="add",amount=4,only={ranks={1}}}}`})
	check.ErrorIf(t, r.View().Combat.Foes[1].Damage != 9, "%+v", r.View().Combat.Foes[1])
	agreed(t, r)
}

// Nothing moved, so the limit is still there.
func TestStayingUsesNoLimit(t *testing.T) {
	r := facing(t, []string{"turns=9,damage=1", "turns=9,damage=1"}, append(spiked(`{when="hit",op="push",amount=1,limit="fight"}`),
		`damage=12`, `damage=1`, `deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={`+eightJabs+`}`)...)
	shown(t, r, at(t, r, 2))
	check.ErrorIf(t, order(r) != "one two", "%s", order(r))
	shown(t, r, at(t, r, 1))
	check.ErrorIf(t, order(r) != "two one", "the limit was gone")
	shown(t, r, at(t, r, 1))
	check.ErrorIf(t, order(r) != "two one", "the limit did nothing")
}

// Two that keep changing places never stop by themselves. They're enemies, so the
// play goes on without the rest.
func TestEndlessCrossing(t *testing.T) {
	const back = `effects={{when="crossed",op="swap",place=2,to="self"}}`
	r := lined(t, `{when="played",op="push",amount=1}`, back, back)
	_, err := r.Forecast(at(t, r, 1))
	check.NoError(t, err)
	attempt(t, r, at(t, r, 1))
	check.ErrorIf(t, len(r.Skipped()) == 0, "nothing was left out")
}

func TestMovingMistakes(t *testing.T) {
	for want, effect := range map[string]string{
		"swap needs a place from 1 to 6": `{when="played",op="swap"}`,
		"only swap has a place":          `{when="played",op="push",amount=1,place=2}`,
		"push needs an amount":           `{when="played",op="push"}`,
		"swap has no amount":             `{when="played",op="swap",amount=1,place=2}`,
		"moves one enemy at a time":      `{when="played",op="pull",amount=1,to="enemies"}`,
		"only works on an enemy":         `{when="played",op="push",amount=1,to="player"}`,
		"only crossed has someone":       `{when="played",op="push",amount=1,to="passed"}`,
		"crossed never happens to this":  `{when="crossed",op="damage",amount=1,to="passed"}`,
		"pull can never move":            `{when="played",op="pull",amount=1,rank=1}`,
		"push can never move":            `{when="played",op="push",amount=1,rank=6}`,
		"swap can never move":            `{when="played",op="swap",place=2,rank=2}`,
		"would do nothing to whoever":    `{when="played",op="aura",aura="crossing"}`,
	} {
		_, err := loaded(func(s string) string {
			s = strings.Replace(s, `classes = {`, `auras={crossing={name="Crossing",effects={{when="crossed",op="block",amount=1}}}}, classes = {`, 1)
			return strings.Replace(s, `name="Jab"`, `name="Jab",effects={`+effect+`}`, 1)
		})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want), "want %q, got %v", want, err)
	}
	for want, about := range map[string]string{
		"changes places with a fixed enemy": `moves={"cut"},fixed=true,effects={{when="crossed",op="lasting",amount=1}}`,
		"it’s fixed, so it can’t push":      `moves={"cut"},fixed=true,effects={{when="struck",op="push",amount=1,to="self"}}`,
		"it’s fixed, so it can’t swap":      `moves={"cut","hop"},fixed=true`,
	} {
		_, err := loaded(func(s string) string {
			s = strings.Replace(s, `moves = {`, `moves = { hop={name="Hop",turns=1,parts={{op="swap",place=1,to="self"}}},`, 1)
			return strings.Replace(s, `hp=15, moves={"cut","cleave"}`, `hp=15, `+about, 1)
		})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want), "want %q, got %v", want, err)
	}
}
