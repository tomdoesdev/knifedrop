package run

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// Planning is a fight with one enemy that has 60 health. It prepares calm and
// then calmer, unless one of its plans says otherwise.
func planning(t *testing.T, plans string, changes ...string) *Run {
	t.Helper()
	return facing(t, []string{`turns=9,damage=1 enemy moves={"calm","calmer"},plans={` + plans + `}`}, append([]string{`brace={name=`, `
		calm={name="Calm",turns=1,damage=1,threshold=5,preventable=true},calmer={name="Calmer",turns=1,damage=1},
		wild={name="Wild",turns=1,damage=2},wilder={name="Wilder",turns=1,damage=3},last={name="Last",turns=1,damage=4},
		heavy={name="Heavy",turns=1,damage=5,steady=true},brace={name=`}, changes...)...)
}

func foe(r *Run) Enemy { return r.View().Combat.Foes[0] }

// The last plan that fits wins. It goes on where it was, and starts again after
// its last move. An enemy never goes back past a plan that stays.
func TestChoosingAPlan(t *testing.T) {
	r := planning(t, `{only={health=50},moves={"wild","wilder"}},{only={health=20},moves={"last"},stays=true},{only={health=10},moves={"heavy"}}`)
	check.ErrorIf(t, foe(r).Intent != "Calm", "it starts with %s", foe(r).Intent)
	for i, step := range []struct {
		hp   int
		then string
		new  bool
	}{
		{60, "Calmer", false}, {60, "Calm", false},
		{30, "Wild", true}, {30, "Wilder", false}, {30, "Wild", false},
		{31, "Calm", true}, {60, "Calmer", false},
		{12, "Last", true}, {60, "Last", false},
		{6, "Heavy", true}, {60, "Last", true}, {30, "Last", false},
	} {
		r.live.Combat.Foes[0].HP = step.hp
		changed := len(only(end(t, r), "plan")) == 1
		check.ErrorIf(t, foe(r).Intent != step.then || changed != step.new, "choice %d at %d health: %s, %t", i+1, step.hp, foe(r).Intent, changed)
		r = restore(t, r)
	}
}

// Nothing changes the move you see, and one card can pass two conditions.
func TestPlansWaitForAChoice(t *testing.T) {
	plans := `{only={health=90},moves={"wild"}},{only={health=30},moves={"last"}}`
	r := planning(t, plans, plainJab, `cost="any",effects={{when="played",op="lose",amount=45,to="target"}}`)
	play(t, r, attack(t, r))
	check.ErrorIf(t, foe(r).Intent != "Calm" || foe(r).HP != 15, "%+v", foe(r))
	agreed(t, r)
	check.ErrorIf(t, foe(r).Intent != "Last", "it skipped to %s", foe(r).Intent)

	r = planning(t, plans, plainJab, `cost="any",damage=45`)
	c := attack(t, r)
	f, err := r.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, !f.Break || f.Incoming != 0, "%+v", f)
	steps := play(t, r, c)
	equal(t, "steps", kinds(steps), []string{"paid", "hit", "break", "plan"})
	stopped := steps[2].Then.Combat.Foes[0]
	check.ErrorIf(t, stopped.Intent != "" || stopped.Due != 0 || stopped.Damage != 0 || len(stopped.Parts) != 0 || stopped.Stopped, "it has no move yet: %+v", stopped)
	check.ErrorIf(t, foe(r).Intent != "Last" || foe(r).Due != 2, "%+v", foe(r))
	replay(t, r)
}

// A card stops one move of each enemy, by damage or by interrupting. Each side
// hears about either in the same way.
func TestOneStopForEachCard(t *testing.T) {
	ward := spiked(`{when="broken",op="lasting",amount=3}`)
	for card, kind := range map[string]string{
		`damage=6,hits=3`:       "break",
		`interrupt=true`:        "interrupt",
		`interrupt=true,hits=2`: "interrupt",
		`damage=6,hits=2,effects={{when="hit",op="interrupt"},{when="played",op="interrupt"}}`: "interrupt",
	} {
		if !strings.Contains(card, "damage") {
			card += `,damage=6`
		}
		r := facing(t, []string{`turns=1,threshold=5,preventable=true,damage=1 enemy effects={{when="broken",op="block",amount=2}}`}, append(ward, plainJab, `cost="any",`+card, `deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={"jab","jab","jab","jab"}`)...)
		steps := play(t, r, attack(t, r))
		stops := slices.DeleteFunc(kinds(steps), func(k string) bool { return k != "break" && k != "interrupt" })
		equal(t, card, stops, []string{kind})
		check.ErrorIf(t, r.View().Combat.Lasting != 3 || len(only(steps, "block")) != 1 || foe(r).Due != 2 || foe(r).Break != 5, "%s: %v", card, kinds(steps))
		yours, its := slices.Index(kinds(steps), "lasting"), slices.Index(kinds(steps), "block")
		check.ErrorIf(t, yours > its, "%s: you answer first: %v", card, kinds(steps))
		play(t, r, attack(t, r))
		check.ErrorIf(t, r.View().Combat.Lasting != 6, "%s: a second card can stop the next move", card)
		replay(t, r)
	}
}

// Breaking and interrupting both end the guard that a move would release, and a
// script that answers gets no number.
func TestEitherStopReleasesAGuard(t *testing.T) {
	for _, card := range []string{`interrupt=true`, `damage=6`} {
		r := facing(t, []string{`turns=1,guard=2,protection=50,duration=5 enemy moves={"one","two"}`, `turns=1,threshold=1,preventable=true,releases=true,damage=1`}, plainJab,
			`cost="any",ranks={1},effects={{when="broken",script="number",text="x",to="self"}},`+card, `scripts = {`, `scripts = {number=function(n) return {op="lasting",amount=1+n} end,`)
		end(t, r)
		steps := play(t, r, attack(t, r))
		check.ErrorIf(t, len(only(steps, "unguard")) != 1 || r.View().Combat.Lasting != 1, "%s: %v, %d block", card, kinds(steps), r.View().Combat.Lasting)
	}
}

// Enemies change their plans from front to back. The dead never do.
func TestOrderOfChoices(t *testing.T) {
	line := make([]string, 2)
	for i, own := range []string{"one", "two"} {
		line[i] = `turns=1,threshold=3,damage=1 enemy moves={"` + own + `"},plans={{only={on="player",health=99},moves={"cut"}}}`
	}
	r := facing(t, line, plainJab, `cost="any",to="enemies",damage=5,effects={{when="played",op="lose",amount=1,to="self"}}`)
	steps := only(play(t, r, findCommand(t, r, func(c Command) bool { return cardName(r, c.Source) == "Jab" })), "plan")
	foes := r.View().Combat.Foes
	check.FatalIf(t, len(steps) != 2, "%d changed", len(steps))
	check.ErrorIf(t, steps[0].Source != foes[0].ID || steps[1].Source != foes[1].ID, "the back went first")
	r = facing(t, line, plainJab, `cost="any",damage=5,effects={{when="played",op="lose",amount=1,to="self"},{when="hit",op="damage",amount=99}}`)
	steps = play(t, r, attack(t, r))
	check.ErrorIf(t, len(only(steps, "break")) != 1 || len(only(steps, "plan")) != 0, "%v", kinds(steps))
}

// What answers an interrupt can win, or go wrong.
func TestAnswersToAnInterrupt(t *testing.T) {
	r := facing(t, []string{`turns=1,preventable=true,damage=1`}, append(spiked(`{when="broken",op="damage",amount=99}`), plainJab, `cost="any",interrupt=true,block=5,damage=6`)...)
	c := attack(t, r)
	f, err := r.Forecast(c)
	check.NoError(t, err)
	steps := play(t, r, c)
	check.ErrorIf(t, !f.Kill || !f.Interrupted || r.View().Decision != Reward || len(only(steps, "block")) != 0, "%+v %v", f, kinds(steps))

	r = facing(t, []string{`turns=1,preventable=true,damage=1`}, plainJab, `cost="any",interrupt=true,damage=6,effects={{when="broken",script="bad",text="x"}}`,
		`scripts = {`, `scripts = {bad=function(n,see) if see.turn > 0 then see.nothing.x = 1 end return {op="lose",amount=1} end,`)
	before, err := r.Save()
	check.NoError(t, err)
	_, err = r.Play(attack(t, r))
	after, _ := r.Save()
	check.ErrorIf(t, err == nil || string(before) != string(after), "the play went on: %v", err)
}

// A delay without a move to put off waits for the next one, if that allows it.
func TestDelayWaitsForAMove(t *testing.T) {
	for next, due := range map[string]int{"wild": 4, "heavy": 2} {
		r := planning(t, `{only={health=99},moves={"`+next+`"}}`, plainJab,
			`cost="any",damage=6,effects={{when="hit",op="delay",amount=2,limit="turn"}}`)
		steps := play(t, r, attack(t, r))
		check.ErrorIf(t, len(only(steps, "wait")) != 1 || len(only(steps, "delay")) != 0 || foe(r).Due != due, "%s lands in %d: %v", next, foe(r).Due, kinds(steps))
		agreed(t, r)
	}
	r := planning(t, ``, plainJab, `cost="any",damage=6,effects={{when="hit",op="delay",amount=2},{when="hit",op="delay",amount=2}}`)
	c := attack(t, r)
	f, err := r.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, f.Foes[0].Waits != 4 || f.Delay != 0, "%+v", f.Foes[0])
	play(t, r, c)
	check.ErrorIf(t, foe(r).Due != 6, "two delays add up: due in %d", foe(r).Due)
	r = facing(t, []string{`turns=1,damage=1,steady=true enemy moves={"one","cut"}`}, spiked(`{when="struck",op="delay",amount=2}`)...)
	f, err = r.Forecast(choice(t, r, "end"))
	check.NoError(t, err)
	check.ErrorIf(t, f.Foes[0].Waits != 2 || f.Foes[0].Delay != 0, "the move you see still lands: %+v", f.Foes[0])
	agreed(t, r)
	check.ErrorIf(t, foe(r).Due != 3, "a steady move doesn't shield the next one: due in %d", foe(r).Due)
}

// A forecast never depends on a move that the player hasn't seen. These fights
// look the same, so everything that the player is told has to be the same too.
func TestForecastKeepsTheNextMoveSecret(t *testing.T) {
	bells := []string{
		`{when="turn",op="interrupt",to="enemies"}`, `{when="turn",op="damage",amount=3,to="enemies"}`, `{when="turn",op="delay",amount=2,to="enemies"}`,
		`{when="struck",op="delay",amount=2}`, `{when="turn",op="interrupt",to="enemies"},{when="broken",op="lasting",amount=3}`,
		`{when="turn",script="look",text="x",to="player"}`, `{when="turn_end",op="damage",amount=9,to="enemies"}`,
	}
	hidden := []string{`turns=1,damage=1`, `turns=3,damage=9,threshold=2,preventable=true`, `turns=1,steady=true,parts={{op="lose",amount=5,to="player"}}`}
	for _, bell := range bells {
		for _, broken := range []string{"0", "1"} {
			first := foreseen(t, bell, broken, hidden[0])
			for _, next := range hidden[1:] {
				check.ErrorIf(t, !reflect.DeepEqual(first, foreseen(t, bell, broken, next)), "broken=%s, %s: %s shows", broken, bell, next)
			}
		}
	}
}

// Foreseen is every forecast before an enemy makes its hidden next move. The
// one about ending the turn has to come true.
func foreseen(t *testing.T, bell, broken, next string) (all []Forecast) {
	t.Helper()
	r := facing(t, []string{`turns=1,damage=4,threshold=15 enemy moves={"one"},plans={{only={health=99},moves={"next"}}}`}, append(spiked(bell), fury, `rules={broken=`+broken+`},cards = {`,
		`brace={name=`, `next={name="Next",`+next+`},brace={name=`, `scripts = {`, `scripts = {look=function(n,see) return {op="lasting",amount=1+see.enemies[1].damage} end,`, `damage=12`, `damage=5`)...)
	play(t, r, attack(t, r))
	for _, c := range r.Choices() {
		f, err := r.Forecast(c)
		check.NoError(t, err)
		all = append(all, f)
	}
	f, err := r.Forecast(choice(t, r, "end"))
	check.NoError(t, err)
	was := r.View().HP
	end(t, r)
	check.ErrorIf(t, !f.Open && f.Incoming != was-r.View().HP, "%s with %s: told %d, lost %d", bell, next, f.Incoming, was-r.View().HP)
	return all
}

// What can't be known is open, but only if it could change a number.
func TestForecastIsOpenAboutTheNextMove(t *testing.T) {
	for bell, open := range map[string]bool{
		`{when="turn",op="interrupt",to="enemies"}`:                                          false,
		`{when="turn",op="interrupt",to="enemies"},{when="broken",op="heal",amount=3}`:       true,
		`{when="turn",op="damage",amount=3,to="enemies"},{when="broken",op="heal",amount=3}`: true,
		`{when="turn",script="look",text="x",to="player"}`:                                   true,
		`{when="turn",script="health",text="x",to="player"}`:                                 false,
	} {
		r := facing(t, []string{`turns=1,damage=4`}, append(spiked(bell), `scripts = {`, `scripts = {look=function(n,see) return {op="lasting",amount=1+see.enemies[1].turns} end,
			health=function(n,see) return {op="lasting",amount=see.enemies[1].health} end,`)...)
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		check.ErrorIf(t, f.Open != open || f.Foes[0].Interrupted || f.Foes[0].Break, "%s: %+v", bell, f)
	}
}

// An effect, a newcomer and a die can each depend on a move that's hidden, in the
// middle of an action too. What an enemy does to its own side is nothing that you
// answer, and a blocked hit breaks nothing.
func TestWhatAForecastDoubts(t *testing.T) {
	late := []string{`brace={name=`, `secret={name="Hidden",turns=1,damage=1},brace={name=`, `king={name=`, `late={name="Late",art="warrior",hp=20,moves={"secret"},effects={{when="broken",op="lose",amount=4,to="player"}}},king={name=`,
		`scripts = {`, `scripts = {look=function(n,see) return {op="lose",amount=1+see.enemies[2].damage} end,`}
	hush := func(op string) []string {
		return append(spiked(`{when="turn_end",op="aura",aura="hush",to="self"}`), fury, `auras={hush={name="Hush",fades="effect",effects={{when="turn",to="enemies",`+op+`},{when="ended",op="lose",amount=7,to="player"}}}},cards = {`)
	}
	wall := spiked(`{when="broken",op="lasting",amount=3},{when="turn",op="damage",amount=2,to="enemies"}`)
	for name, c := range map[string]struct {
		moves, changes []string
		open           bool
	}{
		"an aura that interrupts": {[]string{`turns=1,damage=1`}, hush(`op="interrupt"`), true},
		"an aura that delays":     {[]string{`turns=1,damage=1`}, hush(`op="delay",amount=1`), true},
		"a look at a newcomer":    {[]string{`turns=1,parts={{summon="late"},{script="look",text="x",to="player"}}`}, late, true},
		"a hit on a newcomer":     {[]string{`turns=1,parts={{summon="late"},{op="damage",amount=5,to="others"}}`}, late, true},
		"a stopped newcomer":      {[]string{`turns=1,parts={{summon="late"},{op="interrupt",rank=2}}`}, late, true},
		"a die that answers":      {[]string{`turns=1,damage=1`}, bound(`{when="rolled",op="damage",amount=3,to="enemies"},{when="broken",op="lose",amount=6,to="player"}`, "Bone", "Cinder"), true},
		"its own side":            {[]string{`turns=1,damage=4`, `turns=1,parts={{op="damage",amount=2,to="others"},{damage=3}}`}, spiked(`{when="broken",op="lasting",amount=3}`), false},
		"a blocked hit":           {[]string{`turns=1,parts={{op="lasting",amount=40},{damage=4}}`}, wall, false},
	} {
		r := facing(t, c.moves, c.changes...)
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		check.ErrorIf(t, f.Open != c.open, "%s: %+v", name, f)
	}
}

// The second enemy passes the first after it acted, then the third before it
// acts. Only the hidden next move can change which crossing spends the effect.
func crossing(t *testing.T, effect, next string, changes ...string) *Run {
	t.Helper()
	return facing(t, []string{
		`turns=1,damage=1 enemy moves={"one","later"}`,
		`turns=1,parts={{op="pull",amount=1,to="self"},{op="swap",place=3,to="self"}} enemy effects={{` + effect + `}}`,
		`turns=1,preventable=true,damage=12`,
	}, append(changes, `brace={name=`, `later={name="Later",turns=2,damage=3,`+next+`},brace={name=`)...)
}

// Both turns must look alike until the first enemy chooses again.
func TestCrossingKeepsTheNextMoveSecret(t *testing.T) {
	var forecasts []Forecast
	for next, loss := range map[string]int{"preventable=true": 13, "preventable=false": 1} {
		r := crossing(t, `when="crossed",to="passed",op="interrupt",limit="turn"`, next)
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		forecasts = append(forecasts, f)
		check.ErrorIf(t, !f.Open || f.Uncertain, "a limited interrupt can change the estimate: %+v", f)
		check.ErrorIf(t, r.View().Combat.Foes[2].Stopped || f.Foes[2].Cancelled, "the third move could still land")
		hp := r.View().HP
		end(t, r)
		check.ErrorIf(t, hp-r.View().HP != loss, "%s lost %d, want %d", next, hp-r.View().HP, loss)
		replay(t, r)
	}
	check.ErrorIf(t, !reflect.DeepEqual(forecasts[0], forecasts[1]), "the forecast gave away the next move")
}

// A steady move can leave a delay unused just as an uninterruptible move
// can leave an interrupt unused. Unlimited effects always reach the third.
func TestCrossingSpendsOnlyLimitedEffects(t *testing.T) {
	for _, tc := range []struct {
		effect, next string
		loss         int
		open         bool
	}{
		{`op="delay",amount=1,limit="fight"`, "steady=true", 1, true},
		{`op="delay",amount=1,limit="fight"`, "steady=false", 13, true},
		{`op="delay",amount=1`, "steady=true", 1, false},
		{`op="interrupt"`, "preventable=true", 1, false},
	} {
		r := crossing(t, `when="crossed",to="passed",`+tc.effect, tc.next)
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		before := r.View()
		end(t, r)
		loss := before.HP - r.View().HP
		check.ErrorIf(t, loss != tc.loss || f.Open != tc.open || f.Uncertain, "%+v: lost %d, open %v", tc, loss, f.Open)
		check.ErrorIf(t, !f.Open && loss != f.Incoming, "%+v: lost %d, forecast %d", tc, loss, f.Incoming)
		check.ErrorIf(t, before.Combat.Foes[2].Stopped == tc.open, "%+v: wrong warning", tc)
	}
}

// One visible target guarantees use of the group effect, regardless of
// whether the first enemy's next move would accept it too.
func TestGroupStopSpendsOneUse(t *testing.T) {
	for _, tc := range []struct{ fade, effect string }{
		{`fades="effect",`, `op="interrupt"`},
		{"", `op="interrupt",limit="turn"`},
		{"", `op="interrupt"`},
		{`fades="amount",`, `op="delay",amount=1`},
		{"", `op="delay",amount=1,limit="fight"`},
	} {
		snare := `auras={snare={name="Snare",` + tc.fade + `effects={{when="crossed",to="others",` + tc.effect + `}}}},cards = {`
		for _, next := range []string{"preventable=true,steady=false", "preventable=false,steady=true"} {
			r := crossing(t, `when="turn_end",to="self",op="aura",aura="snare"`, next, fury, snare)
			f, err := r.Forecast(choice(t, r, "end"))
			check.NoError(t, err)
			check.ErrorIf(t, f.Open || f.Uncertain || f.Incoming != 1 || !r.View().Combat.Foes[2].Stopped,
				"%+v with %s should guarantee the stop: %+v", tc, next, f)
			agreed(t, r)
		}
	}
}

// A visible target guarantees that the group spends its use, but the
// other target's broken hook can still change the player's health.
func TestGroupStopWithHiddenReaction(t *testing.T) {
	for next, loss := range map[string]int{"preventable=true": 6, "preventable=false": 1} {
		r := facing(t, []string{
			`turns=1,damage=1 enemy moves={"one","later"},effects={{when="broken",op="lose",amount=5,to="player"}}`,
			`turns=1,parts={{op="pull",amount=1,to="self"}} enemy effects={{when="crossed",to="others",op="interrupt",limit="turn"}}`,
			`turns=1,preventable=true,damage=12`,
		}, `brace={name=`, `later={name="Later",turns=2,damage=3,`+next+`},brace={name=`)
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		check.ErrorIf(t, !f.Open || f.Incoming != 1, "expected an estimate with a warning: %+v", f)
		hp := r.View().HP
		end(t, r)
		check.ErrorIf(t, hp-r.View().HP != loss, "%s lost %d, want %d", next, hp-r.View().HP, loss)
	}
}

// An aura can spend its last stack in its own gained hook. The hidden
// move determines whether the first snare expires and charges its cost.
func TestGainedAuraCanFadeOnAHiddenMove(t *testing.T) {
	const snare = `auras={snare={name="Snare",fades="effect",effects={{when="gained",op="interrupt",to="self"},{when="ended",op="lose",amount=5,to="player"}}}},cards = {`
	var forecasts []Forecast
	for next, loss := range map[string]int{"preventable=true": 11, "preventable=false": 6} {
		r := crossing(t, `when="crossed",to="passed",op="aura",aura="snare"`, next, fury, snare)
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		check.ErrorIf(t, !f.Open || f.Uncertain || f.Incoming != 6, "expected an estimate with a warning: %+v", f)
		forecasts = append(forecasts, f)
		hp, twin := r.View().HP, restore(t, r)
		end(t, r)
		end(t, twin)
		identical(t, r, twin)
		check.ErrorIf(t, hp-r.View().HP != loss, "%s lost %d, want %d", next, hp-r.View().HP, loss)
		replay(t, r)
	}
	check.ErrorIf(t, !reflect.DeepEqual(forecasts[0], forecasts[1]), "the forecast gave away the next move")
}

// A permanent aura can answer both crossings just like the same effect
// on the enemy itself. The visible attack is guaranteed to be stopped.
func TestUnlimitedAuraKeepsTheStop(t *testing.T) {
	const snare = `auras={snare={name="Snare",effects={{when="crossed",to="passed",op="interrupt"}}}},cards = {`
	for _, next := range []string{"preventable=true", "preventable=false"} {
		r := crossing(t, `when="turn_end",to="self",op="aura",aura="snare"`, next, fury, snare)
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		check.ErrorIf(t, f.Open || f.Uncertain || f.Incoming != 1, "expected a definite forecast: %+v", f)
		check.ErrorIf(t, !r.View().Combat.Foes[2].Stopped, "the aura always stops the third enemy")
		agreed(t, r)
	}
}

// A delay can use up stacks or a use limit on the unseen move. An
// aura that only fades with time still has its second delay either way.
func TestDelaySpendsOnlyStacksOrUses(t *testing.T) {
	for _, tc := range []struct {
		fade, limit, next string
		open              bool
		loss              int
	}{
		{`fades="amount",`, "", "steady=true", true, 1},
		{`fades="amount",`, "", "steady=false", true, 13},
		{"", `limit="turn",`, "steady=false", true, 13},
		{`fades="turn",`, "", "steady=false", false, 1},
	} {
		snare := `auras={snare={name="Snare",` + tc.fade + `effects={{` + tc.limit + `when="crossed",to="passed",op="delay",amount=1}}}},cards = {`
		r := crossing(t, `when="turn_end",to="self",op="aura",aura="snare"`, tc.next, fury, snare)
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		before := r.View()
		check.ErrorIf(t, f.Open != tc.open || before.Combat.Foes[2].Stopped == tc.open, "%+v: wrong warning", tc)
		end(t, r)
		check.ErrorIf(t, before.HP-r.View().HP != tc.loss, "%+v: lost %d", tc, before.HP-r.View().HP)
	}
}

// Everything at the end of your turn is one action, and so is each enemy's turn.
func TestActionsOutsideYourTurn(t *testing.T) {
	r := facing(t, []string{`turns=1,threshold=3,damage=1`}, spiked(`{when="turn_end",op="damage",amount=5,to="enemies"},{when="turn_end",op="damage",amount=5,to="enemies"},{when="turn",op="damage",amount=5,to="enemies",only={on="any",health=99}}`)...)
	equal(t, "steps", slices.DeleteFunc(kinds(agreed(t, r)), func(k string) bool { return k == "hit" }), []string{"break", "countdown", "turn", "break"})
	check.ErrorIf(t, foe(r).Due != 2, "due in %d", foe(r).Due)

	r = facing(t, []string{`turns=1,parts={{op="interrupt",rank=2},{op="delay",rank=2,amount=1},{op="interrupt",rank=2}}`, `turns=1,preventable=true,damage=9`})
	check.ErrorIf(t, !r.View().Combat.Foes[1].Stopped, "the number says that it lands")
	steps := agreed(t, r)
	equal(t, "steps", kinds(steps), []string{"act", "interrupt", "wait", "countdown", "turn"})
	check.ErrorIf(t, r.View().Combat.Foes[1].Due != 2, "due in %d", r.View().Combat.Foes[1].Due)
}

// The choice of a card comes after everyone else's.
func TestEnemiesChooseBeforeAPick(t *testing.T) {
	r := planning(t, `{only={health=95},moves={"wild"}}`, plainJab, `cost="any",damage=6,reveal={"guard"},thenblock=3`)
	play(t, r, attack(t, r))
	check.ErrorIf(t, r.View().Decision != Pick || foe(r).Intent != "Wild", "%s with %s", r.View().Decision, foe(r).Intent)
	twin := restore(t, r)
	for _, x := range []*Run{r, twin} {
		play(t, x, x.Choices()[0])
	}
	identical(t, r, twin)
	replay(t, r)
}

// Stopping a move can make way for the same one again. The number you see is
// still about the one that's stopped, and the forecast isn't sure.
func TestNumberOfAMoveThatComesAgain(t *testing.T) {
	r := facing(t, []string{`turns=1,threshold=3,damage=4`}, append(spiked(`{when="turn_end",op="damage",amount=5,to="enemies"}`), fury, `rules={broken=0},cards = {`)...)
	check.ErrorIf(t, foe(r).Damage != 4 || !foe(r).Stopped, "%+v", foe(r))
	f, err := r.Forecast(choice(t, r, "end"))
	check.NoError(t, err)
	check.ErrorIf(t, !f.Open || !f.Foes[0].Break || !f.Foes[0].Cancelled, "%+v", f)
	check.ErrorIf(t, len(only(end(t, r), "strike")) != 1, "the next move is due at once")
}

// A first move from threat comes before any plan, and the enemy chooses after.
func TestThreatBeforePlans(t *testing.T) {
	c := edited(t, func(s string) string {
		return strings.NewReplacer(`gaol={next="vault",`, `gaol={next="vault",danger={{{enemy="warrior",move="rush"}}},`,
			`hp=15, moves={"cut","cleave"}`, `hp=15, moves={"cut","cleave"},plans={{only={ranks={1}},moves={"volley"}}}`).Replace(s)
	})
	r := begin(t, c)
	r.live.Board.Threat = 1
	for id := range r.live.Board.Exposed {
		r.live.Board.Exposed[id] = 1
	}
	enter(t, r, "fight")
	foes := r.View().Combat.Foes
	check.ErrorIf(t, foes[0].Intent != "Rush" || foes[1].Intent != "Rush", "%s, %s", foes[0].Intent, foes[1].Intent)
	check.ErrorIf(t, foes[0].Plans[0] != "At rank 1, it changes its plan", "%q", foes[0].Plans)
	end(t, r)
	foes = r.View().Combat.Foes
	check.ErrorIf(t, foes[0].Intent != "Volley" || foes[1].Intent != "Cut", "%s, %s", foes[0].Intent, foes[1].Intent)
}

// A plan can call someone that threat changes, so the room has to say so.
func TestDangerKnowsPlans(t *testing.T) {
	c := edited(t, func(s string) string {
		return strings.NewReplacer(`danger={{{enemy="bow",move="rush"}}}`, `danger={{{enemy="late",move="rush"}}}`,
			`enemies = {`, `enemies = {late={name="Late",art="warrior",hp=9,moves={"cut"}},`, `moves = {`, `moves = {call={name="Call",turns=1,summon="late"},`,
			`hp=18,moves={"volley","cut"}`, `hp=18,moves={"volley","cut"},plans={{only={health=50},moves={"call"}}}`).Replace(s)
	})
	check.ErrorIf(t, len(affects(c.p, []string{"bow"}, c.p.Chapters["vault"].Danger[0])) != 1, "the enemy that a plan could call was left out")
}

// A health check is about whoever the effect says, and never about the dead.
func TestHealthCheck(t *testing.T) {
	for only, blocks := range map[string][]int{
		`on="target",health=50`:             {0, 2, 2},
		`on="any",health=25`:                {0, 0, 2},
		`on="all",health=50`:                {0, 2, 2},
		`health=99`:                         {0, 0, 0},
		`on="target",aura="fury",health=99`: {0, 0, 0}, // it never has the aura
	} {
		r := facing(t, []string{`turns=9,damage=1`}, fury, furyAura, plainJab, `cost="any",damage=1,effects={{when="played",op="lasting",amount=2,to="self",only={`+only+`}}}`,
			`deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={"jab","jab","jab","jab"}`)
		var got []int
		for _, hp := range []int{31, 30, 15} {
			r.live.Combat.Foes[0].HP = hp
			before := r.View().Combat.Lasting
			play(t, r, attack(t, r))
			got = append(got, r.View().Combat.Lasting-before)
		}
		equal(t, only, got, blocks)
	}
	r := facing(t, []string{`turns=9,damage=1`, `turns=9,damage=1`}, plainJab, `cost="any",damage=1,effects={{when="played",op="lose",amount=99,to="target"},{when="played",op="lasting",amount=2,to="self",only={on="target",health=50}}}`)
	play(t, r, attack(t, r))
	check.ErrorIf(t, r.View().Combat.Lasting != 0, "the dead passed a check")
	r = facing(t, []string{`turns=1,damage=9,hits=2 enemy effects={{when="struck",op="block",amount=1,only={health=50}}}`}, spiked(`{when="hurt",op="lasting",amount=4,only={health=70}}`)...)
	agreed(t, r)
	check.ErrorIf(t, r.View().Combat.Lasting != 4, "50 to 41 to 32, so once: %d", r.View().Combat.Lasting)
}

func TestPlanMistakes(t *testing.T) {
	for plan, want := range map[string]string{
		`moves={"cut"}`:                                                   "say when the enemy changes",
		`only={health=30}`:                                                "need moves",
		`only={health=30},moves={"nothing"}`:                              "nothing",
		`only={health=100},moves={"cut"}`:                                 "from 1 to 99",
		`only={health=-1},moves={"cut"}`:                                  "from 1 to 99",
		`only={mark="ember"},moves={"cut"}`:                               "no die to check",
		`only={on="target",health=9},moves={"cut"}`:                       "no target to check",
		`only={on="any"},moves={"cut"}`:                                   "check for an aura, a tag or health",
		`only={aura="sly"},moves={"cut"}`:                                 "a hidden aura needs its own text",
		`only={tag="bad"},moves={"cut"}`:                                  "a check for a tag needs its own text",
		`only={ranks={7}},moves={"cut"}`:                                  "from 1 to 6",
		`only={health=6},moves={"cut"}`:                                   "the lowest it can check for is 7",
		`only={health=30,least=2},moves={"cut"}`:                          "least, most and none need an aura or a tag",
		`only={health=30},moves={"cut"}},{only={health=30},moves={"cut"}`: "plan 1: a later plan always wins",
		`only={on="player",health=5,ranks={1}},moves={"cut"}},{only={on="player",health=50},moves={"cut"}`: "plan 1: a later plan always wins",
		`only={health=30},moves={"cut"},turns=2`:                                                           "turns: unknown field",
	} {
		_, err := loaded(func(s string) string {
			return strings.NewReplacer(`hp=15, moves={"cut","cleave"}`, `hp=15, moves={"cut","cleave"},plans={{`+plan+`}}`, fury, `auras={sly={hidden=true,tags={"bad"}}},cards = {`).Replace(s)
		})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want), "%s: expected %q, got %v", plan, want, err)
	}
	_, err := loaded(func(s string) string {
		return strings.Replace(s, `hp=15, moves={"cut","cleave"}`, `hp=1, moves={"cut"},plans={{only={health=50},moves={"cut"}}}`, 1)
	})
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "with 1 health"), "%v", err)
	_, err = loaded(func(s string) string {
		return strings.Replace(s, `hp=15, moves={"cut","cleave"}`, `hp=15, moves={"cut","cleave"},effects={{when="died",op="lose",amount=1,to="player",only={health=50}}}`, 1)
	})
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "the dead have no health"), "%v", err)
}
