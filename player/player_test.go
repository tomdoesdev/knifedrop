package player_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

func TestMain(m *testing.M) {
	if err := sim.Load(os.DirFS("../assets/content")); err != nil {
		panic(err)
	}
	m.Run()
}

func start(t *testing.T, setup headless.RunSetup) *sim.Run {
	t.Helper()
	r, _, err := headless.StartRun(setup)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func startUsual(t *testing.T, seed uint64) *sim.Run {
	t.Helper()
	setup, err := headless.Choice{}.Setup(seed)
	if err != nil {
		t.Fatal(err)
	}
	return start(t, setup)
}

// Every choice you're offered works, whatever happens.
func TestChoicesWork(t *testing.T) {
	names := map[string]bool{}
	for seed := range uint64(12) {
		r, luck := startUsual(t, seed), rand.New(rand.NewPCG(seed, 1))
		for n := 0; n < 400 && r.Outcome == sim.Ongoing; n++ {
			checkChoices(t, r, names)
			playOn(t, r, luck)
		}
	}
	for _, want := range []string{"Walk the stair", "Undo", "Walk on", "Camp", "Stairs", "Open the Vault", "Rest"} {
		if !names[want] {
			t.Errorf("%q never came up in %v", want, names)
		}
	}
}

// checkChoices also notes the names of the ones that have come up.
func checkChoices(t *testing.T, r *sim.Run, names map[string]bool) {
	t.Helper()
	for _, c := range player.Look(r).Choices {
		if c.Name == "" || c.Note == "" {
			t.Fatalf("a choice with nothing on it: %+v", c)
		}
		names[c.Name] = true
		if err := r.Check(c.Command); err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
	}
}

// playOn does anything you could, against enemies weak enough for runs to go on.
func playOn(t *testing.T, r *sim.Run, luck *rand.Rand) {
	t.Helper()
	for i := range r.Fight.Enemies {
		r.Fight.Enemies[i].Health = min(r.Fight.Enemies[i].Health, 3)
	}
	legal := r.Legal()
	c := legal[luck.IntN(len(legal))]
	if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.WalkOn || c.Kind == sim.TakePath }); i >= 0 && luck.IntN(3) == 0 {
		c = legal[i]
	}
	if _, err := r.Apply(c); err != nil {
		t.Fatal(err)
	}
}

// lookAt is what you'd see in a fight set up by hand, after doing some things.
func lookAt(t *testing.T, lines ...string) player.View {
	t.Helper()
	p, err := headless.Play("fight", strings.NewReader(strings.Join(lines, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	return player.Look(p.Run)
}

func TestHowYouAreStanding(t *testing.T) {
	const setup = `{"setup":{"seed":1,"talents":["striker"],"hand":["weave","jab","pocket_sand"],"draw":["brace"],"exertion":%d,"enemies":[{"id":"rat","at":"r1","health":40}]}}`
	for _, c := range []struct {
		what  string
		lines []string
		want  sim.Footing
	}{
		{"fresh", []string{fmt.Sprintf(setup, 0)}, sim.Footing{Fleet: true, Damage: 9}},
		{"weaving", []string{fmt.Sprintf(setup, 4), `{"play":"weave"}`}, sim.Footing{Fleet: true, Attacks: 3}},
		{"out of breath", []string{fmt.Sprintf(setup, 9)}, sim.Footing{Fleet: true}},
		{"after overexerting", []string{fmt.Sprintf(setup, 9), `{"play":"jab","at":"r1"}`}, sim.Footing{Flat: true}},
		{"not a Striker", []string{`{"setup":{"seed":1,"hand":["brace"],"enemies":[{"id":"rat","at":"r1"}]}}`}, sim.Footing{}},
	} {
		if got := lookAt(t, c.lines...).Footing; got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.what, got, c.want)
		}
	}
}

// The Pocket Sand you're given for overexerting gets your footing back, but only if you kept a card, and
// so got enough breath back to play it. Otherwise it would overexert you again.
func TestPocketSandSaysItSteadiesYou(t *testing.T) {
	for hand, want := range map[string]bool{`"lunge","brace"`: true, `"lunge"`: false} {
		v := lookAt(t, fmt.Sprintf(`{"setup":{"seed":1,"talents":["striker"],"hand":[%s],"draw":["brace","brace"],"exertion":9,"enemies":[{"id":"rat","at":"r1","health":40}]}}`, hand),
			`{"play":"lunge","at":"r1"}`)
		i := slices.IndexFunc(v.Hand, func(c player.Card) bool { return c.ID == "pocket_sand" })
		if sand := v.Hand[i]; sand.Targets[0].Then.Steadies != want || sand.Overexerts == want {
			t.Errorf("holding %s: %+v", hand, sand)
		}
	}
}

// A card says what it will do to each enemy, so that has to come true.
func TestCardsKeepTheirPromises(t *testing.T) {
	kept := 0
	for seed := range uint64(60) {
		kept += countPromises(t, seed)
	}
	if kept < 200 {
		t.Errorf("only checked %d promises", kept)
	}
}

// countPromises plays a fight with every card it can, and counts the promises kept.
func countPromises(t *testing.T, seed uint64) (kept int) {
	t.Helper()
	keystone := []string{"heavy_hands", "striker"}[seed%2]
	r := start(t, headless.RunSetup{Seed: seed, Adventurer: "marta", Talents: []sim.TalentID{"bare_hands", sim.TalentID(keystone), "worked_up"},
		Delve: headless.DelveSetup{ID: "crown", Row: []string{"ogre", "skeletons", "rats"}}})
	play(t, r, headless.Line{Walk: true})
	for v := player.Look(r); !v.Over; {
		line, aim := firstAimed(v)
		was := slices.Clone(r.Fight.Enemies)
		play(t, r, line)
		next := player.Look(r)
		if aim != nil && next.Round == v.Round {
			kept++
			checkPromise(t, fmt.Sprintf("seed %d: %s", seed, line.Play), *aim, was, r.Fight.Enemies)
		}
		v = next
	}
	return kept
}

func play(t *testing.T, r *sim.Run, line headless.Line) {
	t.Helper()
	c, err := line.Command(r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Apply(c); err != nil {
		t.Fatal(err)
	}
}

// firstAimed plays the first card you can aim at someone, at whoever is furthest
// away. If there isn't one, it ends your turn, and aims at nobody.
func firstAimed(v player.View) (line headless.Line, aim *player.Target) {
	i := slices.IndexFunc(v.Hand, func(c player.Card) bool { return len(c.Targets) > 0 && !c.Item })
	if i < 0 {
		return endTurn(v), nil
	}
	card := v.Hand[i]
	aim = &card.Targets[len(card.Targets)-1]
	return headless.Line{Play: headless.CardRef(card.ID), At: &aim.At}, aim
}

// endTurn does that, or first discards what it has to.
func endTurn(v player.View) headless.Line {
	if v.Drop == 0 {
		return headless.Line{End: true}
	}
	var line headless.Line
	for _, c := range v.Hand {
		if c.Spare && len(line.Drop) < v.Drop {
			line.Drop = append(line.Drop, headless.CardRef(c.ID))
		}
	}
	return line
}

// checkPromise follows whoever you aimed at, because a card can move them.
func checkPromise(t *testing.T, what string, aim player.Target, was, now []sim.Enemy) {
	t.Helper()
	i := slices.IndexFunc(was, func(e sim.Enemy) bool { return e.At == aim.At })
	before, after := was[i].Health, 0
	j := slices.IndexFunc(now, func(e sim.Enemy) bool { return e.Subject() == was[i].Subject() })
	if j >= 0 {
		after = now[j].Health
	}
	if before-after != aim.Loses || (j < 0) != aim.Dies {
		t.Fatalf("%s promised %d (dies: %v), but it went from %d to %d", what, aim.Loses, aim.Dies, before, after)
	}
}

// The text-only view, the number beside the damage icon and the separate
// target preview must agree while leaving the underlying card unchanged.
func TestLiveDescriptions(t *testing.T) {
	v := lookAt(t, `{"setup":{"seed":1,"adventurer":"marta","exertion":4,"hand":["jab","lightning","brace"],"talents":["thunderhead"],"auras":{"charged":2},"enemies":[{"id":"ogre","at":"r1","auras":{"vulnerability":{"stacks":3,"until":"hit"}}},{"id":"rat","at":"r2","health":2}]}}`)
	checkJabText(t, v.Hand[0])
	checkJabTargets(t, v.Hand[0])
	if got := v.Hand[1]; got.Strikes || got.Text != "Strike a spot for 12 damage now." {
		t.Fatal(got.Text, got.Strikes)
	}
	if got := v.Hand[2].Text; got != "Gain 4 block." {
		t.Fatal(got)
	}
	if who := v.Adventurer; who.Description.String() != who.Ability || who.Ability != "Recover 4 exertion." {
		t.Fatal(who)
	}
}

// The terminal includes the same position bonus that sits below the dots.
func checkJabText(t *testing.T, jab player.Card) {
	t.Helper()
	if jab.Text != jab.Words.String() || jab.Text != "Deal 5 damage." || !jab.Words[1].Boosted {
		t.Fatal(jab.Text)
	}
	if jab.Critical.String() != "Draw 1 bonus card." || jab.Super != "Critical effect in the front two spots — Draw 1 bonus card." {
		t.Fatal(jab.Super)
	}
}

// Check both the larger damage against a vulnerable enemy and overkill.
func checkJabTargets(t *testing.T, jab player.Card) {
	t.Helper()
	if a := jab.Targets[0]; a.Loses != 8 || !strings.HasPrefix(a.Words.String(), "Deal 8 damage.") {
		t.Fatal(a)
	}
	if b := jab.Targets[1]; b.Loses != 2 || !strings.HasPrefix(b.Words.String(), "Deal 5 damage.") {
		t.Fatal(b)
	}
}

// Both the ordinary start and the preview must be free of implicit equipment.
// An explicit scenario copy lets us inspect the exact granted card before use.
func TestEquipmentInView(t *testing.T) {
	r := startUsual(t, 1)
	v := player.Look(r)
	if v.Slots != 3 || len(v.Pack)+len(v.Equipped) != 0 {
		t.Fatal("expected three empty slots")
	}
	r = start(t, headless.RunSetup{Seed: 1, Bringing: headless.Bringing{Deck: []sim.CardID{"burning_gauntlet"}, Equipped: []sim.CardID{"iron_boots", "greatsword"}}, Delve: headless.DelveSetup{ID: "crown", Row: []string{"ogre[ogre]"}}})
	play(t, r, headless.Line{Walk: true})
	v = player.Look(r)
	g := v.Equipped[1]
	if !g.Quick || g.Uses != 1 || g.Grant == nil || g.Grant.Cost != 2 || !strings.Contains(g.Grant.Text, "ranks 1 and 2") {
		t.Fatalf("missing grant preview: %+v", g)
	}
	if swaps := v.Hand[0].Swaps; len(swaps) != 1 || len(swaps[0].Command.Remove) != 1 || r.Check(swaps[0].Command) != nil {
		t.Fatalf("wrong equipment choices: %v", swaps)
	}
}

// Something you only wear has no quick action to offer, but the card it gives you is there to
// play, and says so.
func TestWornEquipmentInView(t *testing.T) {
	r := start(t, headless.RunSetup{Seed: 1, Bringing: headless.Bringing{Deck: []sim.CardID{"punch"}, Equipped: []sim.CardID{"burning_gauntlet"}}, Delve: headless.DelveSetup{ID: "crown", Row: []string{"ogre[ogre]"}}})
	play(t, r, headless.Line{Walk: true})
	v := player.Look(r)
	if g := v.Equipped[0]; g.Quick || g.Playable || g.Uses != 0 || len(g.Notes) != 2 {
		t.Fatalf("it should only say what it gives you: %+v", g)
	}
	if c := v.Hand[0]; c.ID != "flamethrower" || !c.BonusCard || !c.Playable || c.Timely {
		t.Fatalf("expected an ordinary bonus card: %+v", c)
	}
}

// Both a targeted cleave and an unaimed swing must show their second victim.
// Looking at the two previews cannot consume the sword's first-hit bonus.
func TestGreatswordForecast(t *testing.T) {
	r := start(t, headless.RunSetup{Seed: 1, Bringing: headless.Bringing{Deck: []sim.CardID{"punch"}, Equipped: []sim.CardID{"greatsword"}}, Delve: headless.DelveSetup{ID: "crown", Row: []string{"ogre[ogre+ogre]"}}})
	play(t, r, headless.Line{Walk: true})
	play(t, r, headless.Line{Activate: "greatsword"})
	hand := player.Look(r).Hand
	if hand[0].Targets[0].Others[1] != 3 || hand[1].Losses[0] != 6 || hand[1].Losses[1] != 9 {
		t.Fatal("missing cleave or swing damage")
	}
}
