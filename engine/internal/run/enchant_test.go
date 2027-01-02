package run

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"knifedrop/engine/player"
	"knifedrop/internal/check"
)

// Enchanted puts one enchant on some faces of these kinds of dice. Faces is a
// list as in Lua, and the ones it leaves out at the end have none.
func enchanted(effects, faces string, dice ...string) []string {
	changes := []string{`marks = {`, `enchants={it={name="Keen",effects={` + effects + `}}},marks = {`}
	for range 5 - strings.Count(faces, ",") {
		faces += `,""`
	}
	for _, kind := range dice {
		changes = append(changes, kind+`={`, kind+`={enchants={`+faces+`},`)
	}
	return changes
}

const everyFace = `"it","it","it","it","it","it"`

func gains(steps []Step) (out []int) {
	for _, s := range only(steps, "block") {
		out = append(out, s.Amount)
	}
	return out
}

// The card comes first, then each die with its binding before its enchant, and
// then equipment.
func TestOrderOfADie(t *testing.T) {
	r := supplied(t, eightJabs, slices.Concat(
		bound(`{when="played",op="block",amount=2}`, "Bone", "Cinder"),
		enchanted(`{when="played",op="block",amount=3}`, everyFace, "bone", "cinder"),
		carrying(`effects={{when="played",op="block",amount=4}}`),
		[]string{`name="Jab"`, `name="Jab",effects={{when="played",op="block",amount=1}}`, `art="jab", cost="any"`, `art="jab", cost="any and any"`})...)
	equal(t, "block", gains(told(t, r, attack(t, r))), []int{1, 2, 3, 2, 3, 4})
}

// Each roll of a borrowed die brings its own face. The binding keeps its own
// count, whatever the enchant does.
func TestEnchantOnADieThatPaysTwice(t *testing.T) {
	for faces, want := range map[string]int{`""`: 6, `"it"`: 9, `"","it"`: 9, `"it","it"`: 12, `"","","it"`: 6} {
		r := supplied(t, eightJabs, append(twoDice(`{when="power",op="add",amount=5,every=2}`), enchanted(`{when="power",op="add",amount=3}`, faces, "bone")...)...)
		got := only(payTwice(t, r), "hit")[0].Amount
		check.ErrorIf(t, got != want, "%s: hit for %d, want %d", faces, got, want)
	}
}

// A die that only landed hasn't paid for anything, even if it breaks a move.
// A binding doesn't wait for that.
func TestEnchantWaitsUntilYouPay(t *testing.T) {
	r := supplied(t, eightJabs, slices.Concat(
		bound(`{when="broken",op="block",amount=2}`, "Bone", "Cinder"),
		enchanted(`{when="broken",op="block",amount=3},{when="played",op="lose",amount=1,to="player"}`, everyFace, "bone", "cinder"),
		carrying(`effects={{when="rolled",op="damage",amount=10,to="enemies"}}`),
		[]string{`hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cleave"}`})...)
	c := choice(t, r, "borrow")
	f, err := r.Forecast(c)
	check.ErrorIf(t, err != nil || f.Uncertain, "%+v, %v", f, err)
	steps := told(t, r, c)
	check.ErrorIf(t, len(only(steps, "break")) == 0 || len(only(steps, "lose")) != 0, "%v", kinds(steps))
	for _, n := range gains(steps) {
		check.ErrorIf(t, n != 2, "the enchant answered a die that only landed")
	}
	check.ErrorIf(t, len(gains(steps)) == 0, "the binding didn’t answer")
}

// A charge card keeps each die with the face it had, also after a save.
func TestEnchantInACharge(t *testing.T) {
	r := supplied(t, `"jab","jab"`, append(enchanted(`{when="played",op="block",amount=3}`, everyFace, "bone"),
		"{1,2,3,4,5,6}", "{4,4,4,4,4,4}", `art="jab", cost="any"`, `art="jab", cost="charge:8"`)...)
	check.ErrorIf(t, len(gains(told(t, r, choice(t, r, "charge")))) != 0, "it works before you play the card")
	told(t, r, choice(t, r, "end"))
	r = restore(t, r)
	equal(t, "block", gains(told(t, r, attack(t, r))), []int{3, 3})
}

// A face shows its enchant beside its mark. The same enchant on two faces is
// only explained once, with what it gives. An extra die has what its kind has.
func TestSeeEnchants(t *testing.T) {
	r := supplied(t, eightJabs, slices.Concat(
		enchanted(`{when="played",op="aura",aura="warm"}`, `"","it","it"`, "cinder"),
		[]string{`classes = {`, `auras={warm={name="Warm",effects={{when="turn",op="block",amount=1}}}},classes = {`,
			`name="Jab"`, `name="Jab",effects={{when="played",op="roll",amount=1,die="cinder"}}`})...)
	told(t, r, attack(t, r))
	b := r.View().Combat
	for _, d := range []player.Die{r.View().Dice[3], b.Pool[4]} {
		var faces, explained []string
		for _, side := range d.Faces {
			faces = append(faces, side.Mark+side.Enchant)
		}
		for _, x := range d.Explains {
			explained = append(explained, x.Name+": "+strings.Join(x.Effects, ", "))
		}
		equal(t, "faces", faces, []string{"Ember", "EmberKeen", "EmberKeen", "Ember", "Ember", "Ember"})
		equal(t, "explained", explained, []string{"Keen: When you spend it · Gain Warm", "Warm: At the start of your turn · Gain 1 block"})
	}
	names := func(all []Condition) (out []string) {
		for _, x := range all {
			out = append(out, x.Name)
		}
		return out
	}
	equal(t, "on the card", names(b.Hand[0].Explains), []string{"Cinder die with Keen"})
}

// An enchant can roll a die that has it too.
func TestEnchantThatRollsItself(t *testing.T) {
	r := supplied(t, eightJabs, enchanted(`{when="played",op="roll",amount=1,die="bone"}`, everyFace, "bone", "cinder")...)
	told(t, r, attack(t, r))
	check.ErrorIf(t, len(r.View().Combat.Rolls) != 4, "%d dice left", len(r.View().Combat.Rolls))
}

// Every moment that comes after paying reaches the enchant.
func TestEnchantAfterTheHit(t *testing.T) {
	r := supplied(t, eightJabs, append(enchanted(`{when="hit",op="block",amount=3},{when="broken",op="block",amount=4}`, everyFace, "bone", "cinder"),
		`hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cleave"}`, `damage=12`, `damage=11`, `damage=1`, `damage=11`)...)
	got := gains(told(t, r, attack(t, r)))
	slices.Sort(got)
	equal(t, "block", got, []int{3, 4})
}

// An enchant that asks for a mark only looks at its own die.
func TestEnchantAsksAboutItself(t *testing.T) {
	r := supplied(t, eightJabs, append(enchanted(`{when="played",op="block",amount=3,only={mark="ember"}}`, everyFace, "bone", "cinder"),
		`art="jab", cost="any"`, `art="jab", cost="any and mark:ember"`)...)
	equal(t, "block", gains(told(t, r, attack(t, r))), []int{3})
}

// A broken enchant is reported by the name that the author gave it.
func TestBrokenEnchantIsNamed(t *testing.T) {
	r := supplied(t, eightJabs, append(enchanted(`{when="played",script="half",text="x"}`, everyFace, "bone", "cinder"),
		`scripts = {`, `scripts = {half=function() return {op="block",amount=0.5} end,`)...)
	_, err := r.Play(attack(t, r))
	check.ErrorIf(t, err == nil || !strings.Contains(errors.Unwrap(err).Error(), "enchants.it effect 1 on played"), "%v", errors.Unwrap(err))
}
