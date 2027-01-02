package run

import (
	"cmp"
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

// Pick any move, but hold dice and end turns more often than chance would.
func (w author) pick(r *Run) Command {
	wanted, choices := w.one("hold", "end", "play", ""), r.Choices()
	if some := slices.DeleteFunc(slices.Clone(choices), func(c Command) bool { return c.Action != wanted }); len(some) > 0 {
		choices = some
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
	changes := []string{`cut={name="Cut", damage=7, turns=1}`, `cut={name="Cut",turns=1,threshold=` + w.one("0", "4") + `,preventable=true,parts={` + w.parts() + `}}`, `cleave={name="Cleave", damage=15, turns=2, threshold=10}`, `cleave={name="Cleave",damage=3,hits=2,turns=2,threshold=5}`,
		`classes = {`, `auras={` + strings.Join(auras, ",") + `},classes = {`, `damage=12`, `damage=2`,
		`name="Jab"`, `name="Jab",extradice=` + w.one("0", "0", "1") + w.one("", "", ",hits=2", ",hits=3") + w.habit() + `,effects={` + w.effects("played", "hit", "power") + `}`, `name="Guard"`, `name="Guard"` + w.habit() + `,effects={` + w.effects("played", "played") + `}`}
	changes = append(changes, bound(w.effects("rolled", "played"), "Bone")...)
	changes = append(changes, holding(w.held()+","+w.effect(w.one("played", "hit", "power", "broken"), ""), w.one(`"it","","it"`, `"","","","it","it","it"`), "bone", "cinder")...)
	changes = append(changes,
		`hp=15, moves={"cut","cleave"}`, `hp=`+w.one("60", "60", "9")+`, moves={"cut","cleave"},`+w.plans()+`effects={`+w.effects("hit", "struck", "hurt", "turn")+`}`, `team={"warrior","warrior"}`, `team={"warrior","`+w.one("warrior", "other")+`","warrior"}`, `enemies = {`, `enemies = {other={name="Other",art="warrior",hp=30,`+w.one(`moves={"cut"},effects={`+w.crossing()+`}`, `moves={"cleave"},fixed=true`)+`},`, `health=50`, `health=`+w.one("90", "90", "20"))
	return strings.NewReplacer(changes...).Replace(s)
}

// Plans change what the enemy does, by anything that it can check.
func (w author) plans() string {
	var out []string
	for range w.IntN(3) {
		out = append(out, `{moves={`+w.one(`"cleave"`, `"cut","crush"`, `"volley"`)+`},stays=`+w.one("true", "false")+`,text="x",only={`+
			w.one(`health=70`, `health=30`, `on="player",health=60`, `on="any",health=20`, `aura="red"`, `aura="secret"`, `ranks={2}`, `health=50,aura="blue",none=true`)+`}}`)
	}
	return `plans={` + strings.Join(out, ",") + `},`
}

// Parts are what a random move does, in any order.
func (w author) parts() string {
	guarded := false
	var out []string
	for range 1 + w.IntN(3) {
		part := w.one(`damage=2`, `damage=2,hits=2`, `damage=1,hits=3`, `guard=2,protection=50,duration=2`,
			`op="lasting",amount=2,rank=2,text="x"`, `op="drain",amount=2,text="x"`, `op="drain",amount=1,rank=1,text="x"`, `op="heal",amount=3,to="enemies",text="x"`,
			`op="push",amount=1,to="self",text="x"`, `op="swap",place=1,rank=2,text="x"`, `op="pull",amount=2,rank=3,text="x"`, `op="aura",aura="red",to="others",text="x"`, `op="aura",aura="blue",to="player",text="x"`, `op="aura",aura="secret",to="enemies",text="x"`)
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
		out = append(out, w.effect(moment, w.pace(moment)))
	}
	return strings.Join(out, ",")
}

func (w author) effect(moment, pace string) string {
	do := w.one(`op="aura",aura="red"`, `op="aura",aura="blue"`, `op="aura",aura="secret"`, `op="lose"`, `op="drain"`, `op="block"`, `op="lasting"`, `op="heal"`, `op="cleanse"`)
	to := `,to="` + w.one("self", "self", "player", "enemies") + `"`
	if w.IntN(4) == 0 {
		do, to = w.supply(), ""
	}
	amount := fmt.Sprintf(",amount=%d", 1+w.IntN(3))
	if w.IntN(12) == 0 {
		do, to, amount = `op="interrupt"`, `,to="enemies"`, ""
	}
	if w.IntN(8) == 0 {
		do, to, amount = w.moving(), "", ""
	}
	if moment == "power" || moment == "incoming" {
		amount = cmp.Or(amount, ",amount=1")
		do, to = w.one(`op="add"`, `op="reduce"`, `op="boost"`), ""
	}
	only := w.one("", "", "", `,only={aura="red"}`, `,only={aura="secret"}`, `,only={on="player",aura="blue",none=true}`, `,only={on="any",health=50}`, `,only={on="player",health=70}`, w.about(moment)) + pace
	return fmt.Sprintf(`{when=%q,%s%s%s%s,text="x"}`, moment, do, to, amount, only)
}

func (w author) moving() string {
	return w.one(`op="push",amount=1,rank=1`, `op="push",amount=1,rank=2`, `op="pull",amount=1,rank=2`, `op="pull",amount=2,rank=3`, `op="swap",place=1,rank=2`, `op="swap",place=3,rank=1`)
}

// Crossing is what an enemy does when it changes places. It has a limit, because
// it can set itself off.
func (w author) crossing() string {
	e := w.effect("crossed", `,limit="turn"`)
	return w.one(e, strings.Replace(e, `to="enemies"`, `to="passed"`, 1))
}

// Held is what a die does for being held: it grows, or anything else.
func (w author) held() string {
	if w.IntN(2) == 0 {
		return w.effect("held", "")
	}
	return grows(1 + w.IntN(6))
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
	f, err := r.Forecast(c)
	check.NoError(t, err)
	was, twin := r.View(), restore(t, r)
	steps := attempt(t, r, c)
	// The same final health can hide a different order of hits and reactions.
	again := attempt(t, twin, c)
	check.ErrorIf(t, !reflect.DeepEqual(steps, again), "seed %d: the steps changed after loading", seed)
	check.ErrorIf(t, !reflect.DeepEqual(r.View(), twin.View()), "seed %d: a saved fight went differently", seed)
	text, err := json.Marshal([]any{was, f, steps, r.View()})
	check.NoError(t, err)
	check.ErrorIf(t, strings.Contains(string(text), "secret"), "seed %d: told a secret", seed)
	if c.Action != "end" {
		kept(t, seed, was, twin, func(o player.Outcome) int { return o.Loss }, f, false)
		if twin.View().Decision == Fight {
			attempt(t, twin, choice(t, twin, "end"))
		}
	}
	if !f.Uncertain && !f.Open {
		lasted(t, seed, was, twin, f)
		foretold(t, seed, c, was, steps, r.View().Combat == nil)
	}
}

// Foretold compares the number over each enemy with how hard it hit. An enemy
// that dies, or beats you, can stop before the end of its attack. One that
// something else stops never begins it.
func foretold(t *testing.T, seed uint64, c Command, was View, steps []Step, over bool) {
	t.Helper()
	if c.Action != "end" {
		return
	}
	hits := landed(steps)
	for _, e := range was.Combat.Foes {
		told, hit := promised(e), hits[e.ID]
		cut := len(hit) < len(told) && (over || fell(steps, e.ID))
		if cut {
			told = told[:len(hit)]
		}
		check.ErrorIf(t, e.Due == 1 && !slices.Equal(told, hit), "seed %d: %s said %v and hit %v", seed, e.Name, told, hit)
	}
}

// Fell says if an enemy died.
func fell(steps []Step, id ID) bool {
	return slices.ContainsFunc(steps, func(s Step) bool {
		return s.Then.Combat != nil && slices.ContainsFunc(s.Then.Combat.Foes, func(e Enemy) bool { return e.ID == id && e.HP == 0 })
	})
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

// Promised is each hit that an enemy shows, if its move is coming.
func promised(e Enemy) (out []int) {
	if e.Stopped {
		return nil
	}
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
	kept(t, seed, was, twin, func(o player.Outcome) int { return o.Loss + o.Later }, f, true)
	for _, k := range f.Kept() {
		there := after.Combat != nil && slices.ContainsFunc(after.Combat.Rolls, func(x Roll) bool { return looks(x) == looks(k) && (k.ID == 0 || k.ID == x.ID) })
		check.ErrorIf(t, !there, "seed %d: promised %+v", seed, k)
	}
}

// Kept compares what each enemy lost and where it is with what the player was told.
func kept(t *testing.T, seed uint64, was View, now *Run, told func(player.Outcome) int, f Forecast, later bool) {
	t.Helper()
	b := now.View().Combat
	if b == nil {
		return
	}
	for i, e := range was.Combat.Foes {
		o := f.Foe(e.ID)
		at := slices.IndexFunc(b.Foes, func(x Enemy) bool { return x.ID == e.ID })
		check.ErrorIf(t, e.HP-b.Foes[at].HP != told(o), "seed %d: %+v", seed, o)
		rank := cmp.Or(o.Moves, i+1)
		if later {
			rank = cmp.Or(o.Ends, rank)
		}
		check.ErrorIf(t, b.Foes[at].HP > 0 && at+1 != rank, "seed %d: at rank %d, told %+v", seed, at+1, o)
	}
}
