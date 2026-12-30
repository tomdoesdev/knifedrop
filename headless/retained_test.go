package headless

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
	"knifedrop/sim"
)

// Both engines get the same physical opening. The old and new generators
// deliberately differ, so inject Core's opening faces into the reference
// and stop before either game would generate another hand or roll.
type pair struct {
	t                    *testing.T
	original             *sim.Fight
	core                 *engine.Run
	ids                  []sim.RollIdentity
	rolls                []engine.Roll
	card                 int
	oldEvents, newEvents []string
}

func TestRetainedPayments(t *testing.T) {
	cat := testCatalog(t)
	for _, tc := range []struct {
		key, cost string
		damage    int
	}{
		{"debug_six", "6", 6}, {"debug_odd_even", "odd and even", 7}, {"debug_evens", "even and even", 8},
	} {
		p := matchedPack(t, tc.cost, tc.damage)
		for seed := range 24 {
			name := fmt.Sprintf("%s/seed-%d", tc.key, seed)
			t.Run(name, func(t *testing.T) {
				x := opening(t, p, cat, tc.key, seed)
				x.compare("deal")
				x.flip(seed % 4)
				x.compare("flip")
				x.pay()
			})
		}
	}
}

func matchedPack(t *testing.T, cost string, n int) *engine.Content {
	t.Helper()
	data, err := os.ReadFile("../assets/core/core.lua")
	check.NoError(t, err)
	source := strings.NewReplacer(
		`deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={"jab"}`,
		`"bone","cinder"`, `"bone","bone"`,
		`cost="any", damage=12`, fmt.Sprintf("cost=%q,damage=%d", cost, n),
		`team={"warrior","warrior"}`, `team={"warrior"}`,
		"hp=15", "hp=46", "damage=7, turns=1", "damage=24, turns=3,threshold=30",
	).Replace(string(data))
	p, err := engine.Load(fstest.MapFS{"core.lua": {Data: []byte(source)}})
	check.NoError(t, err)
	return p
}
func opening(t *testing.T, p *engine.Content, cat *sim.Catalog, key string, seed int) *pair {
	t.Helper()
	r, err := p.New(p.First(uint64(seed)))
	check.NoError(t, err)
	for _, room := range r.View().Stacks {
		if room.Kind == "fight" {
			_, err = r.Play(engine.Command{Number: 1, Action: "enter", Source: room.ID})
			check.NoError(t, err)
		}
	}
	rolls := r.View().Combat.Rolls
	line := fmt.Sprintf(`{"setup":{"seed":%d,"adventurer":"debug_roller","class":"debug_flipper","dice":[%d,%d,%d,%d],"hand":[%q],"enemies":[{"id":"debug_ogre","at":"r1"}]}}`, seed, rolls[0].Value, rolls[1].Value, rolls[2].Value, rolls[3].Value, key)
	ref := Reference(cat).(*reference)
	check.NoError(t, ref.Start([]byte(line)))
	f := ref.playing.Run.Fight
	ids := f.RollIdentities()
	slices.SortFunc(ids, func(a, b sim.RollIdentity) int { return a.Owner - b.Owner })
	return &pair{t: t, original: f, core: r, ids: ids, rolls: rolls, card: f.Hand[0].Num}
}

type sharedState struct{ Hand, Draw, Discard, HP, Countdown, Break, Damage int }

func (x *pair) compare(step string) {
	x.t.Helper()
	f := x.original
	b := x.core.View().Combat
	e, g := f.Enemies[0], b.Foes[0]
	before := sharedState{len(f.Hand), len(f.Draw), len(f.Discard), e.Health, f.Lands(e), f.ToBreak(e), f.Attack(e)}
	after := sharedState{len(b.Hand), b.Draw, b.Discard, g.HP, g.Due, g.Break, g.Damage}
	a, err := Capture(before, x.legal(true), x.oldEvents, x.oldDice())
	check.NoError(x.t, err)
	c, err := Capture(after, x.legal(false), x.newEvents, x.newDice())
	check.NoError(x.t, err)
	if err = a.Compare(c); err != nil {
		x.t.Fatalf("%s: %v", step, err)
	}
}

// Map identities only once. A changed owner, face or removed roll must
// compare differently even when all four visible values are the same.
func (x *pair) oldDice() (out [4]int) {
	for _, d := range x.original.RollIdentities() {
		index := slices.IndexFunc(x.ids, func(id sim.RollIdentity) bool { return id.Roll == d.Roll })
		if d.Owner != x.ids[index].Owner {
			x.t.Fatal("owner changed")
		}
		out[index] = d.Face
	}
	return out
}
func (x *pair) newDice() (out [4]int) {
	for _, d := range x.core.View().Combat.Rolls {
		index := slices.IndexFunc(x.rolls, func(id engine.Roll) bool { return id.ID == d.ID })
		if d.Die != x.rolls[index].Die {
			x.t.Fatal("owner changed")
		}
		out[index] = d.Face
	}
	return out
}
func (x *pair) flip(i int) {
	err := x.apply(sim.Command{Kind: sim.UseAbility, Dice: []int{x.ids[i].Roll}},
		engine.Command{Action: "ability", Number: x.core.View().Number, Roll: x.rolls[i].ID})
	check.NoError(x.t, err)
}
func (x *pair) commands(mask int) (sim.Command, engine.Command) {
	b := x.core.View().Combat
	old := sim.Command{Kind: sim.PlayCard, Num: x.card, Target: x.original.Enemies[0].At}
	c := engine.Command{Action: "play", Number: x.core.View().Number, Target: b.Foes[0].ID, Source: x.core.View().Deck[0].ID}
	for i, d := range x.rolls {
		if mask&(1<<i) != 0 {
			c.SetPayment(len(old.Dice), d.ID)
			old.Dice = append(old.Dice, x.ids[i].Roll)
		}
	}
	return old, c
}

// Check each subset explicitly. Both games' suggestion lists can choose
// a different representative of a pair of indistinguishable fives.
func (x *pair) legal(old bool) []int {
	var list []int
	choices := x.core.Choices()
	for mask := 1; mask < 15; mask++ {
		a, b := x.commands(mask)
		ok := slices.Contains(choices, b)
		if old {
			ok = x.original.Check(a) == nil
		}
		if ok {
			list = append(list, mask)
		}
	}
	return list
}
func (x *pair) pay() {
	old, c := x.commands(0)
	if err := x.apply(old, c); err == nil {
		x.t.Fatal("free payment accepted")
	}
	x.compare("refused")
	masks := x.legal(true)
	if len(masks) == 0 {
		return
	}
	old, c = x.commands(masks[len(masks)-1])
	pred, err := x.original.Predict(old)
	check.NoError(x.t, err)
	next, err := x.core.Forecast(c)
	check.NoError(x.t, err)
	if pred.Losses[old.Target] != next.Loss || pred.Breaks != next.Break || pred.Then.Loses != next.Incoming {
		x.t.Fatalf("preview %+v vs %+v", pred, next)
	}
	check.NoError(x.t, x.apply(old, c))
	x.compare("paid")
}
func (x *pair) apply(old sim.Command, c engine.Command) error {
	events, left := x.original.Apply(old)
	steps, right := x.core.Play(c)
	if (left == nil) != (right == nil) {
		x.t.Fatalf("acceptance %v vs %v", left, right)
	}
	x.oldEvents, x.newEvents = nil, nil
	names := map[sim.EventKind]string{sim.DieTurned: "ability", sim.CardPlayed: "paid", sim.EnemyHurt: "hit"}
	for _, e := range events {
		if name := names[e.Kind]; name != "" {
			x.oldEvents = append(x.oldEvents, name)
		}
	}
	for _, step := range steps {
		x.newEvents = append(x.newEvents, step.Kind)
	}
	return right
}
