package run

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/engine/player"
	"knifedrop/internal/check"
)

// Random auras meet in ways that nobody would think to write down. Whatever
// they do, a forecast tells the truth, a saved fight goes on in the same way
// and nothing mentions the hidden one.
func TestAnyAuras(t *testing.T) {
	fights := 0
	for seed := range uint64(150) {
		w := author{rand.New(rand.NewPCG(seed, 1))}
		c, err := loaded(w.edit)
		if err != nil {
			continue // the loader may refuse a mix that can't work
		}
		fights++
		r := begin(t, c)
		enter(t, r, "fight")
		for turn := 0; turn < 14 && r.View().Decision == Fight; turn++ {
			honest(t, seed, r, w.pick(r))
		}
		replay(t, r)
	}
	check.ErrorIf(t, fights < 60, "only %d fights", fights)
}

type author struct{ *rand.Rand }

func (w author) one(of ...string) string { return of[w.IntN(len(of))] }

// Play a few cards between the ends of turns.
func (w author) pick(r *Run) Command {
	choices := r.Choices()
	if w.IntN(3) == 0 {
		for _, c := range choices {
			if c.Action == "end" {
				return c
			}
		}
	}
	return choices[w.IntN(len(choices))]
}

func (w author) edit(s string) string {
	var auras []string
	for _, key := range []string{"red", "blue", "secret"} {
		about := fmt.Sprintf("name=%q", key)
		if key == "secret" {
			about = "hidden=true"
		}
		auras = append(auras, fmt.Sprintf("%s={%s,harmful=%t,turns=%d,most=%d%s%s%s,effects={%s}}", key, about, w.IntN(2) == 0, w.IntN(4), w.number(0, 0, 3),
			w.one("", "", `,ends="hit"`, `,ends="attack"`), w.one("", "", `,fades="turn"`, `,fades="effect"`, `,fades="amount"`),
			w.one("", `,again="restart"`, `,again="extend"`, `,again="apart"`), w.effects("turn", "turn", "turn_end", "incoming", "power", "hurt", "struck", "expire", "gained")))
	}
	return strings.NewReplacer(`cut={name="Cut", damage=7, turns=1}`, `cut={name="Cut",turns=1,threshold=`+w.one("0", "4")+`,preventable=true,parts={`+w.parts()+`}}`, `cleave={name="Cleave", damage=15, turns=2, threshold=10}`, `cleave={name="Cleave",damage=3,hits=2,turns=2,threshold=5}`,
		`classes = {`, `auras={`+strings.Join(auras, ",")+`},classes = {`, `damage=12`, `damage=2`,
		`name="Jab"`, `name="Jab",extradice=`+w.one("0", "0", "1")+w.one("", "", ",hits=2", ",hits=3")+w.habit()+`,effects={`+w.effects("played", "hit", "power")+`}`, `name="Guard"`, `name="Guard"`+w.habit()+`,effects={`+w.effects("played", "played")+`}`,
		`name="Bone die"`, `name="Bone die",effects={`+w.effects("rolled", "played")+`}`,
		`hp=15, moves={"cut","cleave"}`, `hp=`+w.one("60", "60", "9")+`, moves={"cut","cleave"},effects={`+w.effects("hit", "struck", "hurt", "turn")+`}`, `health=50`, `health=`+w.one("90", "90", "20")).Replace(s)
}

// Parts are what a random move does, in any order.
func (w author) parts() string {
	guarded := false
	var out []string
	for range 1 + w.IntN(3) {
		part := w.one(`damage=2`, `damage=2,hits=2`, `damage=1,hits=3`, `guard=2,protection=50,duration=2`,
			`op="lasting",amount=2,rank=2,text="x"`, `op="drain",amount=2,text="x"`, `op="drain",amount=1,rank=1,text="x"`, `op="heal",amount=3,to="enemies",text="x"`,
			`op="aura",aura="red",to="others",text="x"`, `op="aura",aura="blue",to="player",text="x"`, `op="aura",aura="secret",to="enemies",text="x"`)
		if strings.HasPrefix(part, "guard") {
			if guarded {
				continue
			}
			guarded = true
		}
		out = append(out, "{"+part+"}")
	}
	return strings.Join(out, ",")
}

func (w author) habit() string { return w.one("", "", ",once=true", ",stays=true", ",starts=true") }

// About is a check on the dice or the enemy in a moment that has them.
func (w author) about(moment string) string {
	if moment == "played" || moment == "rolled" {
		return `,only={mark="ember"}`
	}
	if moment == "hit" || moment == "power" || moment == "struck" {
		return `,only={ranks={2}}`
	}
	return ""
}

func (w author) number(of ...int) int { return of[w.IntN(len(of))] }

func (w author) effects(when ...string) string {
	var out []string
	for range 1 + w.IntN(2) {
		moment := w.one(when...)
		do := w.one(`op="aura",aura="red"`, `op="aura",aura="blue"`, `op="aura",aura="secret"`, `op="lose"`, `op="drain"`, `op="block"`, `op="lasting"`, `op="heal"`, `op="cleanse"`)
		to := `,to="` + w.one("self", "self", "player", "enemies") + `"`
		if w.IntN(4) == 0 {
			do, to = w.supply(), ""
		}
		if moment == "power" || moment == "incoming" {
			do, to = w.one(`op="add"`, `op="reduce"`, `op="boost"`), ""
		}
		only := w.one("", "", "", `,only={aura="red"}`, `,only={aura="secret"}`, `,only={on="player",aura="blue",none=true}`, w.about(moment)) + w.pace(moment)
		out = append(out, fmt.Sprintf(`{when=%q,%s%s,amount=%d%s,text="x"}`, moment, do, to, 1+w.IntN(3), only))
	}
	return strings.Join(out, ",")
}

// Pace limits an effect at a moment that comes often, and asks about a mark at
// one that always has a die.
func (w author) pace(moment string) string {
	switch moment {
	case "gained", "expire":
		return ""
	case "turn", "turn_end":
		return w.one("", "", `,every=2`, `,limit="fight"`)
	case "played":
		return w.one("", "", `,every=2`, `,limit="card"`, `,limit="turn"`, `,limit="fight"`, `,every=2,limit="turn"`)
	}
	return w.one("", "", `,every=3`, `,limit="card"`, `,limit="turn"`, `,limit="fight"`, `,every=2,limit="turn"`)
}

// Supply is what only one side can have, so it says who by itself.
func (w author) supply() string {
	return w.one(`op="draw"`, `op="roll"`, `op="roll",die="cinder",turns=1`, `op="roll",turns=2`, `to="enemies",op="delay"`)
}

// Honest plays a choice and compares it with what the player was told.
func honest(t *testing.T, seed uint64, r *Run, c Command) {
	t.Helper()
	if c.Action != "end" && c.Action != "play" {
		return
	}
	f, err := r.Forecast(c)
	check.NoError(t, err)
	was, twin := r.View(), restore(t, r)
	steps := play(t, r, c)
	play(t, twin, c)
	check.ErrorIf(t, !reflect.DeepEqual(r.View(), twin.View()), "seed %d: a saved fight went differently", seed)
	text, err := json.Marshal([]any{was, f, steps, r.View()})
	check.NoError(t, err)
	check.ErrorIf(t, strings.Contains(string(text), "secret"), "seed %d: told a secret", seed)
	if c.Action == "play" {
		kept(t, seed, was, twin, func(o player.Outcome) int { return o.Loss }, f)
		if twin.View().Decision == Fight {
			play(t, twin, choice(t, twin, "end"))
		}
	}
	if !f.Uncertain && !f.Open {
		lasted(t, seed, was, twin, f)
		foretold(t, seed, c, was, steps, r.View().Combat == nil)
	}
}

// Foretold compares the number over each enemy with how hard it hit. An enemy
// that dies, or beats you, can stop before the end of its attack.
func foretold(t *testing.T, seed uint64, c Command, was View, steps []Step, over bool) {
	t.Helper()
	if c.Action != "end" {
		return
	}
	hits := landed(steps)
	for i, e := range was.Combat.Foes {
		told, hit := warned(e), hits[e.ID]
		cut := len(hit) < len(told) && (over || fell(steps, i))
		if cut {
			told = told[:len(hit)]
		}
		check.ErrorIf(t, e.Due == 1 && !slices.Equal(told, hit), "seed %d: %s said %v and hit %v", seed, e.Name, told, hit)
	}
}

// Fell says if an enemy died.
func fell(steps []Step, foe int) bool {
	return slices.ContainsFunc(steps, func(s Step) bool { return s.Then.Combat != nil && s.Then.Combat.Foes[foe].HP == 0 })
}

// Landed lists how hard each enemy hit, before block.
func landed(steps []Step) map[ID][]int {
	hits := map[ID][]int{}
	for _, s := range only(steps, "hurt") {
		if len(s.Parts) > 0 && s.Parts[0].Reason == "strike" {
			hits[s.Source] = append(hits[s.Source], size(s.Parts))
		}
	}
	return hits
}

func warned(e Enemy) (out []int) {
	for _, x := range e.Parts {
		out = append(out, x.Hits...)
	}
	return out
}

// Size is a hit before block takes some of it.
func size(parts []player.Part) (n int) {
	for _, x := range parts {
		if x.Reason != "block" && x.Reason != "lasting block" && x.Reason != "remaining health" {
			n += x.Amount
		}
	}
	return n
}

// Lasted compares the forecast with the start of the next turn.
func lasted(t *testing.T, seed uint64, was View, twin *Run, f Forecast) {
	t.Helper()
	after := twin.View()
	check.ErrorIf(t, was.HP-after.HP != f.Incoming || f.Lethal != (after.Decision == Defeat), "seed %d: lost %d, told %+v", seed, was.HP-after.HP, f)
	kept(t, seed, was, twin, func(o player.Outcome) int { return o.Loss + o.Later }, f)
}

// Kept compares what each enemy lost with what the player was told.
func kept(t *testing.T, seed uint64, was View, now *Run, told func(player.Outcome) int, f Forecast) {
	t.Helper()
	b := now.View().Combat
	if b == nil {
		return
	}
	for i, e := range b.Foes {
		check.ErrorIf(t, was.Combat.Foes[i].HP-e.HP != told(f.Foes[i]), "seed %d: %+v", seed, f.Foes[i])
	}
}
