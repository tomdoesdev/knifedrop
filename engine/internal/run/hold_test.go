package run

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	combat "knifedrop/engine/internal/fight/state"
	"knifedrop/internal/check"
)

// Holding gives these dice an enchant that lets you hold them, and a plain
// kind of die called Chip.
func holding(effects, faces string, dice ...string) []string {
	changes := enchanted(effects, faces, dice...)
	changes[1] = strings.Replace(changes[1], `name="Keen"`, `name="Keen",holds=true`, 1)
	return append(changes, `spirit={`, `chip={faces={1,2,3,4,5,6},name="Chip"},spirit={`)
}

func grows(n int) string { return fmt.Sprintf(`{when="held",op="grow",amount=%d,die="chip"}`, n) }

// Fours is four dice that always land on 4, and that you can hold.
func fours(t *testing.T, effects string, changes ...string) *Run {
	t.Helper()
	return supplied(t, eightJabs, slices.Concat(holding(effects, everyFace, "bone", "cinder"), []string{"{1,2,3,4,5,6}", "{4,4,4,4,4,4}"}, changes)...)
}

func rolled(r *Run) []Roll { return r.View().Combat.Rolls }

func values(rolls []Roll) (out []int) {
	for _, r := range rolls {
		out = append(out, r.Value)
	}
	return out
}

// WithRoll is a move with one of the rolls, counting from 0.
func withRoll(r *Run, action string, roll int) Command {
	return Command{Number: r.View().Number, Action: action, Roll: rolled(r)[roll].ID}
}

func offers(r *Run, action string) (out []ID) {
	for _, c := range r.Choices() {
		if c.Action == action {
			out = append(out, c.Roll)
		}
	}
	return out
}

// EndTurn plays the end of the turn, and checks that the forecast knew every
// die that you kept.
func endTurn(t *testing.T, r *Run) []Step {
	t.Helper()
	c := choice(t, r, "end")
	f, err := r.Forecast(c)
	check.NoError(t, err)
	steps := told(t, r, c)
	if r.View().Combat != nil && !f.Open {
		remembered(t, f, steps)
	}
	return steps
}

// Remembered compares the dice in a forecast with the ones that were there
// when your turn began. Anything else in the tray was rolled.
func remembered(t *testing.T, f Forecast, steps []Step) {
	t.Helper()
	var got []string
	last := steps[len(steps)-1].Then.Combat
	for _, x := range last.Rolls {
		known := slices.ContainsFunc(f.Kept(), func(k Roll) bool { return k.ID == x.ID }) ||
			slices.ContainsFunc(only(steps, "split"), func(s Step) bool { return s.Target == x.ID })
		if known {
			got = append(got, looks(x))
		}
	}
	var want []string
	for _, x := range f.Kept() {
		want = append(want, looks(x))
	}
	slices.Sort(got)
	slices.Sort(want)
	equal(t, "kept dice", got, want)
}

func looks(r Roll) string { return fmt.Sprint(r.Value, r.Growth, r.Mark, r.Enchant) }

// A die that you hold is there next turn with the same face, and the others
// roll as usual. You choose again each turn, and the number goes on growing.
func TestHoldTwice(t *testing.T) {
	r := fours(t, grows(1))
	held := rolled(r)[1]
	told(t, r, withRoll(r, "hold", 1))
	check.ErrorIf(t, !rolled(r)[1].Held || r.View().Combat.NextDice != 4, "%+v", rolled(r)[1])
	for turn, want := range []int{5, 6} {
		steps := endTurn(t, r)
		now := rolled(r)
		check.ErrorIf(t, now[0].ID != held.ID || now[0].Die != held.Die || now[0].Held || now[0].Growth != turn+1, "turn %d: %+v", turn, now[0])
		equal(t, "dice", values(now), []int{want, 4, 4, 4})
		check.ErrorIf(t, len(only(steps, "grow")) != 1, "%v", kinds(steps))
		told(t, r, withRoll(r, "hold", 0))
	}
	told(t, r, withRoll(r, "release", 0))
	endTurn(t, r)
	equal(t, "rolled again", values(rolled(r)), []int{4, 4, 4, 4})
}

// Changing your mind is free, and the same move twice never undoes itself.
func TestChangeYourMind(t *testing.T) {
	r := fours(t, grows(1))
	id := rolled(r)[2].ID
	for range 2 {
		told(t, r, withRoll(r, "hold", 2))
		reject(t, r, withRoll(r, "hold", 2))
		equal(t, "to release", offers(r, "release"), []ID{id})
		told(t, r, withRoll(r, "release", 2))
		reject(t, r, withRoll(r, "release", 2))
		equal(t, "to release", offers(r, "release"), nil)
	}
	endTurn(t, r)
	equal(t, "dice", values(rolled(r)), []int{4, 4, 4, 4})
	check.ErrorIf(t, rolled(r)[0].ID == id, "the die wasn’t rolled")
}

// You can hold as many as allow it. They come first, in the order you saw them,
// and each one answers the start of the turn in that order.
func TestHoldSeveral(t *testing.T) {
	r := fours(t, grows(1))
	before := rolled(r)
	for _, i := range []int{3, 0, 2, 1} {
		told(t, r, withRoll(r, "hold", i))
	}
	steps := endTurn(t, r)
	check.ErrorIf(t, len(only(steps, "grow")) != 4, "%v", kinds(steps))
	for i, x := range rolled(r) {
		check.ErrorIf(t, x.ID != before[i].ID || x.Value != 5, "die %d is %+v", i, x)
		check.ErrorIf(t, only(steps, "grow")[i].Target != x.ID, "out of order")
	}
}

// Only the face that's up counts, and the die has to be there next turn.
func TestWhatYouCanHold(t *testing.T) {
	r := supplied(t, eightJabs, holding(grows(1), `"it","","","it"`, "bone")...)
	var want []ID
	for _, x := range rolled(r) {
		if x.Enchant != "" {
			want = append(want, x.ID)
		}
	}
	equal(t, "faces", offers(r, "hold"), want)

	r = fours(t, grows(1))
	c := choice(t, r, "borrow")
	told(t, r, c)
	for _, id := range offers(r, "hold") {
		for _, x := range rolled(r) {
			check.ErrorIf(t, x.ID == id && x.Die == c.Source, "you can hold a die that you borrowed")
		}
	}
	check.ErrorIf(t, len(offers(r, "hold")) != 3, "%v", offers(r, "hold"))
	endTurn(t, r)
	check.ErrorIf(t, len(offers(r, "hold")) != 3, "the loan isn’t paid back: %v", offers(r, "hold"))
}

// An extra die can only be held while it has another turn left.
func TestHoldAnExtraDie(t *testing.T) {
	for turns, want := range map[int]bool{0: true, 1: false, 2: true} {
		r := fours(t, grows(1), `name="Jab"`, fmt.Sprintf(`name="Jab",effects={{when="played",op="roll",amount=1,turns=%d}}`, turns))
		told(t, r, attack(t, r))
		last := len(rolled(r)) - 1
		id := rolled(r)[last].ID
		check.ErrorIf(t, slices.Contains(offers(r, "hold"), id) != want, "%d turns: %v", turns, !want)
		if want {
			told(t, r, withRoll(r, "hold", last))
			endTurn(t, r)
			check.ErrorIf(t, rolled(r)[0].ID != id, "it’s gone")
			check.ErrorIf(t, slices.Contains(offers(r, "hold"), id) != (turns == 0), "its last turn is wrong")
		}
	}
}

// Nothing lends out a die that you're holding. Once you hold them all, there's
// nothing left to borrow.
func TestBorrowAroundAHeldDie(t *testing.T) {
	r := fours(t, grows(1))
	for i := range rolled(r) {
		check.ErrorIf(t, !r.View().Combat.LoanOpen, "no loan after holding %d", i)
		told(t, r, withRoll(r, "hold", i))
		for _, c := range r.Choices() {
			check.ErrorIf(t, c.Action == "borrow" && c.Source == rolled(r)[i].Die, "you can borrow a held die")
		}
	}
	check.ErrorIf(t, r.View().Combat.LoanOpen, "a loan with nothing to borrow")
	told(t, r, withRoll(r, "release", 0))
	check.ErrorIf(t, !r.View().Combat.LoanOpen, "still no loan")
}

// Past 6 the die stays at 6, and the rest is a plain die for this turn. Nobody
// rolled it, so nothing answers it.
func TestGrowPastSix(t *testing.T) {
	r := fours(t, grows(5), carrying(`effects={{when="rolled",op="lasting",amount=1}}`)...)
	told(t, r, withRoll(r, "hold", 0))
	was := r.View().Combat.Lasting
	steps := endTurn(t, r)
	equal(t, "dice", values(rolled(r)), []int{6, 4, 4, 4, 3})
	check.ErrorIf(t, r.View().Combat.Lasting-was+lostShield(steps) != 3, "something answered the new die")
	chip := rolled(r)[4]
	check.ErrorIf(t, chip.Enchant != "" || chip.Mark != "" || slices.Contains(offers(r, "hold"), chip.ID), "%+v", chip)
	check.ErrorIf(t, r.View().Combat.NextDice != 4, "%d next turn", r.View().Combat.NextDice)

	told(t, r, withRoll(r, "hold", 0))
	endTurn(t, r)
	equal(t, "all of it is left over", values(rolled(r)), []int{6, 4, 4, 4, 5})
	endTurn(t, r)
	equal(t, "without holding", values(rolled(r)), []int{4, 4, 4, 4})
}

// LostShield is the lasting block that hits took.
func lostShield(steps []Step) (n int) {
	for _, s := range only(steps, "hurt") {
		for _, x := range s.Parts {
			if x.Reason == "lasting block" {
				n -= x.Amount
			}
		}
	}
	return n
}

// Without room, the rest is lost. A 6 that can't grow says nothing.
func TestGrowWithoutRoom(t *testing.T) {
	r := fours(t, grows(5), `classes = {`, `rules={maxdice=4},classes = {`)
	for _, want := range [][]int{{2}, nil} {
		told(t, r, withRoll(r, "hold", 0))
		steps := endTurn(t, r)
		equal(t, "dice", values(rolled(r)), []int{6, 4, 4, 4})
		equal(t, "grown by", amounts(only(steps, "grow")), want)
		check.ErrorIf(t, len(only(steps, "split")) != 0, "%v", kinds(steps))
	}
}

func amounts(steps []Step) (out []int) {
	for _, s := range steps {
		out = append(out, s.Amount)
	}
	return out
}

// Turning a die over or rolling it again ends what it gained.
func TestGrowthEnds(t *testing.T) {
	r := fours(t, grows(1))
	told(t, r, withRoll(r, "hold", 0))
	endTurn(t, r)
	told(t, r, withRoll(r, "hold", 0))
	preview := rolled(r)[0].AbilityValue
	told(t, r, withRoll(r, "ability", 0))
	now := rolled(r)[0]
	check.ErrorIf(t, now.Held || now.Growth != 0 || now.Value != 4 || preview != 4, "turned: %+v, told %d", now, preview)
	told(t, r, withRoll(r, "hold", 0)) // the new face allows it too
	endTurn(t, r)
	equal(t, "grown from the new face", values(rolled(r))[:1], []int{5})
	endTurn(t, r)
	equal(t, "rolled", values(rolled(r)), []int{4, 4, 4, 4})
}

// A loan rolls the same die again. What the first roll gained stays on it.
func TestBorrowAGrownDie(t *testing.T) {
	r := fours(t, grows(1))
	die := rolled(r)[0].Die
	told(t, r, withRoll(r, "hold", 0))
	endTurn(t, r)
	told(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "borrow" && c.Source == die }))
	equal(t, "dice", values(rolled(r)), []int{5, 4, 4, 4, 4})
	for i, x := range rolled(r) {
		check.ErrorIf(t, x.Die == die && slices.Contains(offers(r, "hold"), x.ID), "you can hold roll %d of a loan", i)
	}
}

// The new number pays like any other, also after it went into a card.
func TestPayWithAGrownDie(t *testing.T) {
	r := fours(t, grows(1), `art="jab", cost="any"`, `art="jab", stays=true, cost="charge:11"`)
	told(t, r, withRoll(r, "hold", 0))
	endTurn(t, r)
	told(t, r, withRoll(r, "hold", 0))
	id := rolled(r)[0].ID
	told(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "charge" && c.Roll == id }))
	inCards := func() (n int) {
		for _, c := range r.View().Combat.Hand {
			n += c.Charged
		}
		return n
	}
	check.ErrorIf(t, inCards() != 5 || r.View().Combat.NextDice != 4, "charged %d", inCards())
	endTurn(t, r)
	r = restore(t, r)
	check.ErrorIf(t, inCards() != 5, "charged %d a turn later", inCards())
	equal(t, "the die is back", values(rolled(r)), []int{4, 4, 4, 4})
}

// A mark from a card stays on a die for as long as you hold it.
func TestHoldACoveredDie(t *testing.T) {
	r := supplied(t, eightJabs, slices.Concat(holding(grows(1), everyFace, "bone", "cinder"),
		[]string{"{1,2,3,4,5,6}", "{4,4,4,4,4,4}", `name="Jab"`, `name="Jab",cover="wolf"`})...)
	id := rolled(r)[0].ID
	told(t, r, findCommand(t, r, func(c Command) bool { return c.Modify == id }))
	for range 2 {
		told(t, r, withRoll(r, "hold", 0))
		endTurn(t, r)
		check.ErrorIf(t, rolled(r)[0].ID != id || rolled(r)[0].MarkID != "wolf", "%+v", rolled(r)[0])
	}
	endTurn(t, r)
	for _, x := range rolled(r) {
		check.ErrorIf(t, x.MarkID == "wolf", "the mark is still there")
	}
}

// Your auras start your turn. Then everything answers the new dice, then the
// dice you held, and then equipment and enemies start the turn.
func TestWhenAHeldDieWorks(t *testing.T) {
	block := func(when string, n int) string { return fmt.Sprintf(`{when=%q,op="block",amount=%d}`, when, n) }
	r := fours(t, block("held", 3)+`,`+block("played", 50), slices.Concat(
		carrying(`effects={`+block("rolled", 2)+`,`+block("turn", 4)+`}`),
		[]string{`classes = {`, `auras={on={name="On",effects={` + block("turn", 1) + `}}},classes = {`, `name="Jab"`, `name="Jab",effects={{when="played",op="aura",aura="on"}}`})...)
	told(t, r, attack(t, r))
	told(t, r, withRoll(r, "hold", 0))
	told(t, r, withRoll(r, "hold", 1))
	equal(t, "block", gains(endTurn(t, r)), []int{1, 2, 2, 3, 3, 4})
}

// Holding a die isn't paying with it. Its enchant only works for the moment
// itself, and nothing else takes its mark for a payment.
func TestHoldingIsNotPaying(t *testing.T) {
	r := supplied(t, eightJabs, slices.Concat(
		holding(`{when="held",op="damage",amount=10,to="enemies"},{when="broken",op="block",amount=3}`, everyFace, "cinder"),
		bound(`{when="broken",op="block",amount=2}`, "Cinder"),
		carrying(`effects={{when="broken",op="block",amount=5,only={mark="ember"}},{when="broken",op="block",amount=1}}`),
		[]string{`hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cleave"}`})...)
	told(t, r, withRoll(r, "hold", 3))
	steps := endTurn(t, r)
	got := gains(steps)
	check.ErrorIf(t, len(only(steps, "break")) == 0 || slices.Contains(got, 3) || slices.Contains(got, 5), "%v gave %v", kinds(steps), got)
	check.ErrorIf(t, !slices.Contains(got, 1) || !slices.Contains(got, 2), "%v", got)
}

// A script sees the number that the die has by now, and a forecast can be sure
// of it, because you can see that die.
func TestScriptSeesAHeldDie(t *testing.T) {
	for _, body := range []string{"amount=n", "amount=see.paid[1].value"} {
		r := fours(t, grows(1)+`,{when="held",script="look",to="player",text="x"}`, `scripts = {`, `scripts = {look=function(n,see) return {op="lasting",`+body+`} end,`)
		told(t, r, withRoll(r, "hold", 0))
		f, err := r.Forecast(choice(t, r, "end"))
		check.ErrorIf(t, err != nil || f.Open, "%s: %+v, %v", body, f, err)
		steps := endTurn(t, r)
		check.ErrorIf(t, only(steps, "lasting")[0].Amount != 5, "%s gave %+v", body, only(steps, "lasting"))
	}
}

// Only you have dice, so a die grows once however many a script reaches, and
// not at all if it only reaches enemies. The loader can't try this script,
// because it needs a die to look at.
func TestScriptGrowsOnce(t *testing.T) {
	for to, want := range map[string]int{"player": 5, "all": 5, "enemies": 4} {
		r := fours(t, `{when="held",script="look",to="`+to+`",text="x"}`, `scripts = {`, `scripts = {look=function(n,see) return {op="grow",die="chip",amount=see.paid[1].value-3} end,`)
		told(t, r, withRoll(r, "hold", 0))
		endTurn(t, r)
		equal(t, to, values(rolled(r)), []int{want, 4, 4, 4})
	}
}

// A landing can set off something else, and a script there still can't see that
// die in a forecast.
func TestScriptSeesADieThatLands(t *testing.T) {
	r := supplied(t, eightJabs, append(carrying(`effects={{when="rolled",op="damage",amount=10,to="enemies"},{when="broken",script="look",to="player",text="x"}}`),
		`hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cleave"}`,
		`scripts = {`, `scripts = {look=function(n,see) return {op="lasting",amount=#see.paid} end,`)...)
	c := choice(t, r, "borrow")
	f, err := r.Forecast(c)
	check.ErrorIf(t, err != nil || !f.Open, "%+v, %v", f, err)
	got := amounts(only(told(t, r, c), "lasting"))
	check.ErrorIf(t, len(got) == 0 || slices.ContainsFunc(got, func(n int) bool { return n != 1 }), "saw %v dice", got)
}

// The same goes for a held die that looks at the others.
func TestHeldScriptPeeks(t *testing.T) {
	r := fours(t, `{when="held",script="look",to="player",text="x"}`, `scripts = {`, `scripts = {look=function(n,see) return {op="grow",die="chip",amount=#see.dice} end,`)
	told(t, r, withRoll(r, "hold", 0))
	f, err := r.Forecast(choice(t, r, "end"))
	check.ErrorIf(t, err != nil || !f.Open, "%+v, %v", f, err)
	endTurn(t, r)
	equal(t, "dice", values(rolled(r)), []int{6, 4, 4, 4, 2})
}

// A play shows what you'd keep too. Dice that you don't hold were never yours
// to count on, and a fight that's over has no next turn.
func TestForecastOfHeldDice(t *testing.T) {
	r := fours(t, grows(3))
	forecast := func(c Command) Forecast {
		f, err := r.Forecast(c)
		check.NoError(t, err)
		return f
	}
	check.ErrorIf(t, len(forecast(choice(t, r, "end")).Kept()) != 0, "it counts on dice that you don’t hold")
	told(t, r, withRoll(r, "hold", 0))
	c := findCommand(t, r, func(c Command) bool { return c.Action == "play" && c.Target != 0 && c.Roll == rolled(r)[1].ID })
	equal(t, "after a play", values(forecast(c).Kept()), []int{6, 1})
	c.Roll = rolled(r)[0].ID
	check.ErrorIf(t, len(forecast(c).Kept()) != 0, "you spent it")
	equal(t, "one more", values(forecast(withRoll(r, "release", 0)).Kept()), nil)
	equal(t, "another", values(forecast(withRoll(r, "hold", 1)).Kept()), []int{6, 6, 1, 1})

	r = fours(t, `{when="held",op="damage",amount=99,to="enemies"}`)
	told(t, r, withRoll(r, "hold", 0))
	told(t, r, withRoll(r, "hold", 1)) // this one never gets its turn
	check.ErrorIf(t, len(forecast(choice(t, r, "end")).Kept()) != 0, "a next turn after you win")
	told(t, r, choice(t, r, "end"))
	check.ErrorIf(t, r.View().Combat != nil, "still fighting")
}

// A save can't claim a hold or a number that the rules don't allow.
func TestForgedHold(t *testing.T) {
	for name, damage := range map[string]func(*battle){
		"no enchant": func(b *battle) { b.Rolled[2].Held = true },
		"borrowed":   func(b *battle) { b.Borrowed = b.Rolled[0].Die.ID; b.Rolled[0].Held = true },
		"past six":   func(b *battle) { b.Rolled[0].Growth = 3 },
		"below":      func(b *battle) { b.Rolled[0].Growth = -1 },
		"plain face": func(b *battle) { b.Rolled[2].Growth = 1 },
		"twice": func(b *battle) {
			b.Rolled[0].Held = true
			b.Rolled[1].Die = b.Rolled[0].Die
		},
		"in a card":  func(b *battle) { charged(b).Held = true },
		"paid seven": func(b *battle) { charged(b).Growth = 3 },
	} {
		r := supplied(t, fourJabs, slices.Concat(holding(grows(1), everyFace, "bone"), []string{"{1,2,3,4,5,6}", "{4,4,4,4,4,4}", `art="jab", cost="any"`, `art="jab", cost="charge:30"`})...)
		told(t, r, choice(t, r, "end"))
		told(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "charge" && c.Roll == rolled(r)[2].ID }))
		restore(t, r)
		damage(r.live.Combat)
		data, err := r.Save()
		check.NoError(t, err)
		_, err = r.content.Restore(data)
		check.ErrorIf(t, err == nil, "accepted a forged hold: %s", name)
	}
}

// Charged is the first die in a card.
func charged(b *battle) *combat.Result {
	for id := range b.Charges {
		return &b.Charges[id][0]
	}
	return nil
}
