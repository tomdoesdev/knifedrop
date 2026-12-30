package player_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/sim"
)

// Each test can share one set of definitions across its runs.
func testCatalog(t testing.TB) *sim.Catalog {
	t.Helper()
	cat, err := sim.Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"))
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func start(t *testing.T, cat *sim.Catalog, setup headless.RunSetup) *sim.Run {
	t.Helper()
	r, _, err := headless.StartRun(cat, setup)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func startUsual(t *testing.T, cat *sim.Catalog, seed uint64) *sim.Run {
	t.Helper()
	setup, err := headless.Choice{}.Setup(cat, seed)
	if err != nil {
		t.Fatal(err)
	}
	return start(t, cat, setup)
}

// Every choice you're offered works, whatever happens.
func TestChoicesWork(t *testing.T) {
	cat := testCatalog(t)
	names := map[string]bool{}
	for seed := range uint64(12) {
		// The same seeds still exercise archived grid choices as well as the new table.
		setup, err := headless.Choice{}.Setup(cat, seed)
		check.NoError(t, err)
		tryChoices(t, start(t, cat, setup), seed, names)
		board := sim.TheBoard()
		setup.Delve.Shape = &board
		tryChoices(t, start(t, cat, setup), seed, names)
	}
	for _, want := range []string{"Walk the stair", "Undo", "Walk on", "Leave the Camp", "Leave the Vault", "Leave shop", "Leave camp", "Fight"} {
		if !names[want] {
			t.Errorf("%q never came up in %v", want, names)
		}
	}
}

func tryChoices(t *testing.T, r *sim.Run, seed uint64, names map[string]bool) {
	t.Helper()
	luck := rand.New(rand.NewPCG(seed, 1))
	for n := 0; n < 400 && r.Outcome == sim.Ongoing; n++ {
		checkChoices(t, r, names)
		playOn(t, r, luck)
	}
}

// checkChoices also notes the names of the ones that have come up.
func checkChoices(t *testing.T, r *sim.Run, names map[string]bool) {
	t.Helper()
	v := player.Look(r)
	// A reload has no last fight. The board should show the same information
	// whether we got here by winning a fight or resuming its save.
	check.ErrorIf(t, v.Between && (v.Round != 0 || v.UsedItem || v.UsedAbility), "the board still reports the previous fight's turn")
	for _, c := range v.Choices {
		check.FatalIf(t, c.Name == "" || c.Note == "", "a choice with nothing on it: %+v", c)
		names[c.Name] = true
		err := r.Check(c.Command)
		check.FatalIf(t, err != nil, "%s: %v", c.Name, err)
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
	if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.WalkOn }); i >= 0 && luck.IntN(3) == 0 {
		c = legal[i]
	}
	if _, err := r.Apply(c); err != nil {
		t.Fatal(err)
	}
}

// lookAt is what you'd see in a fight set up by hand, after doing some things.
func lookAt(t *testing.T, lines ...string) player.View {
	t.Helper()
	p, err := headless.Play(testCatalog(t), "fight", strings.NewReader(strings.Join(lines, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	return player.Look(p.Run)
}

func TestHowYouAreStanding(t *testing.T) {
	const setup = `{"setup":{"seed":1,"always":["debug_striker"],"hand":["debug_weave","debug_chain_hit","debug_blind"],"draw":["debug_block"],"exertion":%d,"enemies":[{"id":"debug_rat","at":"r1","health":40}]}}`
	for _, c := range []struct {
		what  string
		lines []string
		want  sim.Footing
	}{
		{"fresh", []string{fmt.Sprintf(setup, 0)}, sim.Footing{Fleet: true, Damage: 9}},
		{"debug_weaving", []string{fmt.Sprintf(setup, 4), `{"play":"debug_weave"}`}, sim.Footing{Fleet: true, Attacks: 3}},
		{"out of breath", []string{fmt.Sprintf(setup, 9)}, sim.Footing{Fleet: true}},
		{"after overexerting", []string{fmt.Sprintf(setup, 9), `{"play":"debug_chain_hit","at":"r1"}`}, sim.Footing{Flat: true}},
		{"not a Striker", []string{`{"setup":{"seed":1,"hand":["debug_block"],"enemies":[{"id":"debug_rat","at":"r1"}]}}`}, sim.Footing{}},
	} {
		if got := lookAt(t, c.lines...).Footing; got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.what, got, c.want)
		}
	}
}

// Blinding someone gets your footing back after overexerting, but only if you kept some cards, and
// so got enough breath back to play it. Otherwise it would overexert you again.
func TestBlindingSaysItSteadiesYou(t *testing.T) {
	for hand, want := range map[string]bool{`"debug_far_hit","debug_block","debug_block"`: true, `"debug_far_hit"`: false} {
		v := lookAt(t, fmt.Sprintf(`{"setup":{"seed":1,"always":["debug_striker"],"hand":[%s],"draw":["debug_blind","debug_block"],"exertion":9,"enemies":[{"id":"debug_rat","at":"r1","health":40}]}}`, hand),
			`{"play":"debug_far_hit","at":"r1"}`)
		i := slices.IndexFunc(v.Hand, func(c player.Card) bool { return c.ID == "debug_blind" })
		if sand := v.Hand[i]; sand.Targets[0].Then.Steadies != want || sand.Overexerts == want {
			t.Errorf("holding %s: %+v", hand, sand)
		}
	}
}

// A card says what it will do to each enemy, so that has to come true.
func TestCardsKeepTheirPromises(t *testing.T) {
	cat := testCatalog(t)
	kept := 0
	for seed := range uint64(60) {
		kept += countPromises(t, cat, seed)
	}
	if kept < 200 {
		t.Errorf("only checked %d promises", kept)
	}
}

// countPromises plays a fight with every card it can, and counts the promises kept.
func countPromises(t *testing.T, cat *sim.Catalog, seed uint64) (kept int) {
	t.Helper()
	class := []sim.ClassID{"debug_first", "debug_always"}[seed%2]
	r := start(t, cat, headless.RunSetup{Seed: seed, Adventurer: "debug_marta", Class: class, Always: []sim.AuraID{"debug_worked_up"},
		Delve: headless.DelveSetup{ID: "debug_dungeon", Shape: &sim.Board{Wide: 1, Floors: 1}, Row: []string{"ogre[debug_ogre+debug_skeleton+debug_rat]"}}})
	play(t, r, headless.Line{Select: 1})
	play(t, r, headless.Line{Commit: true})
	for v := player.Look(r); !v.Over; {
		line, aim := firstAimed(v)
		was := slices.Clone(r.Fight.Enemies)
		play(t, r, line)
		next := player.Look(r)
		if aim != nil && next.Round == v.Round {
			kept++
			checkPromise(t, fmt.Sprintf("seed %d: %s", seed, line.Play), *aim, was, r.Fight.Enemies)
			if !next.Between { // nothing's coming once you've won
				checkComing(t, fmt.Sprintf("seed %d: %s", seed, line.Play), aim.Then.Turn, next)
			}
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
		return headless.Line{End: true}, nil
	}
	card := v.Hand[i]
	aim = &card.Targets[len(card.Targets)-1]
	return headless.Line{Play: headless.CardRef(card.ID), At: &aim.At}, aim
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

// checkComing is whether what you were told would still hit you is what's coming now.
func checkComing(t *testing.T, what string, said *sim.TurnPreview, now player.View) {
	t.Helper()
	if said == nil || said.Loses != now.Loses || said.Dies != now.Dies || !slices.Equal(said.Coming, now.Coming) {
		t.Fatalf("%s promised %+v, but now you'd lose %d (dies: %v), with %v coming", what, said, now.Loses, now.Dies, now.Coming)
	}
}

// The text-only view, the number beside the damage icon and the separate
// target preview must agree while leaving the underlying card unchanged.
func TestLiveDescriptions(t *testing.T) {
	v := lookAt(t, `{"setup":{"seed":1,"adventurer":"debug_marta","exertion":4,"hand":["debug_chain_hit","debug_strike","debug_block"],"always":["debug_thunderhead"],"auras":{"debug_charged":2},"enemies":[{"id":"debug_ogre","at":"r1","auras":{"vulnerability":{"stacks":3,"until":"hit"}}},{"id":"debug_rat","at":"r2","health":2}]}}`)
	checkHitText(t, v.Hand[0])
	checkHitTargets(t, v.Hand[0])
	if got := v.Hand[1]; got.Strikes || got.Text != "Deal 12 damage to a rank now." {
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
func checkHitText(t *testing.T, hit player.Card) {
	t.Helper()
	if hit.Text != hit.Words.String() || hit.Text != "Deal 5 damage." || !hit.Words[1].Boosted {
		t.Fatal(hit.Text)
	}
	if hit.Critical.String() != "Draw 1 bonus card." || hit.Super != "In ranks 1 and 2: Draw 1 bonus card." {
		t.Fatal(hit.Super)
	}
}

// Check both the larger damage against a vulnerable enemy and overkill.
func checkHitTargets(t *testing.T, hit player.Card) {
	t.Helper()
	if a := hit.Targets[0]; a.Loses != 8 || !strings.HasPrefix(a.Words.String(), "Deal 8 damage.") {
		t.Fatal(a)
	}
	if b := hit.Targets[1]; b.Loses != 2 || !strings.HasPrefix(b.Words.String(), "Deal 5 damage.") {
		t.Fatal(b)
	}
}

// Both the ordinary start and the preview must be free of implicit equipment.
// An explicit scenario copy lets us inspect the exact granted card before use.
func TestEquipmentInView(t *testing.T) {
	cat := testCatalog(t)
	r := startUsual(t, cat, 1)
	v := player.Look(r)
	if v.Slots != 0 || len(v.Pack)+len(v.Equipped) != 0 {
		t.Fatal("expected no slots")
	}
	r = start(t, cat, headless.RunSetup{Seed: 1, Bringing: headless.Bringing{Deck: []sim.CardID{"debug_gauntlet"}, Equipped: []sim.CardID{"debug_boots", "debug_sword"}}, Delve: headless.DelveSetup{ID: "debug_dungeon", Shape: &sim.Board{Wide: 1, Floors: 1}, Row: []string{"ogre[debug_ogre]"}}})
	play(t, r, headless.Line{Select: 1})
	play(t, r, headless.Line{Commit: true})
	v = player.Look(r)
	g := v.Equipped[1]
	if !g.Quick || g.Uses != 1 || g.Grant == nil || g.Grant.Cost != 2 || !strings.Contains(g.Grant.Text, "ranks 1 and 2") {
		t.Fatalf("missing grant preview: %+v", g)
	}
	if gear := v.Hand[0]; !gear.Playable {
		t.Fatal("playing equipment shouldn't need a slot")
	}
}

// Something you only wear can't be used, but the card it gives you is there to
// play, and says so.
func TestWornEquipmentInView(t *testing.T) {
	r := start(t, testCatalog(t), headless.RunSetup{Seed: 1, Bringing: headless.Bringing{Deck: []sim.CardID{"debug_hit"}, Equipped: []sim.CardID{"debug_gauntlet"}}, Delve: headless.DelveSetup{ID: "debug_dungeon", Shape: &sim.Board{Wide: 1, Floors: 1}, Row: []string{"ogre[debug_ogre]"}}})
	play(t, r, headless.Line{Select: 1})
	play(t, r, headless.Line{Commit: true})
	v := player.Look(r)
	if g := v.Equipped[0]; g.Quick || g.Playable || g.Uses != 0 || len(g.Notes) != 2 {
		t.Fatalf("it should only say what it gives you: %+v", g)
	}
	if c := v.Hand[0]; c.ID != "debug_fire" || !c.BonusCard || !c.Playable || c.Timely {
		t.Fatalf("expected an ordinary bonus card: %+v", c)
	}
}

// Both a targeted cleave and an unaimed swing must show their second victim.
// Looking at the two previews cannot consume the sword's first-hit bonus.
func TestGreatswordForecast(t *testing.T) {
	r := start(t, testCatalog(t), headless.RunSetup{Seed: 1, Bringing: headless.Bringing{Deck: []sim.CardID{"debug_hit"}, Equipped: []sim.CardID{"debug_sword"}}, Delve: headless.DelveSetup{ID: "debug_dungeon", Shape: &sim.Board{Wide: 1, Floors: 1}, Row: []string{"ogre[debug_ogre+debug_ogre]"}}})
	play(t, r, headless.Line{Select: 1})
	play(t, r, headless.Line{Commit: true})
	play(t, r, headless.Line{Activate: "debug_sword"})
	hand := player.Look(r).Hand
	if hand[0].Targets[0].Others[1] != 3 || hand[1].Losses[0] != 6 || hand[1].Losses[1] != 9 {
		t.Fatal("missing cleave or swing damage")
	}
}

// Inspect the actual card text exposed to both clients, including the
// detailed scout view where the obsolete neighbour bonus used to appear.
func TestStairMonsterPreview(t *testing.T) {
	cat := testCatalog(t)
	for _, k := range cat.DelveCards() {
		if k.Kind != sim.Monsters {
			continue
		}
		c := &sim.DelveCard{ID: k.ID, Level: 1}
		if strings.Contains(c.Text(cat), "treasure beside") {
			t.Errorf("%s still advertises a placement bonus: %s", k.ID, c.Text(cat))
		}
	}
}
