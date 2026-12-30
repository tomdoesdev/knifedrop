package player_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// Put the same deterministic setup through the normal player view and commands.
func previewFight(t testing.TB, s headless.Setup) *sim.Run {
	t.Helper()
	f, err := headless.StartFight(testCatalog(t), s)
	if err != nil {
		t.Fatal(err)
	}
	return sim.SingleFight(f)
}

// Two fights indistinguishable to the player must yield identical views,
// including card previews, the searchable deck and non-JSON choice fields.
func TestDrawOrderIsPrivate(t *testing.T) {
	r := previewFight(t, headless.Setup{
		Seed: 7, Hand: []sim.CardID{"debug_chain_hit", "debug_well_rested"},
		Draw:    []sim.CardID{"debug_hit", "debug_block", "debug_far_hit"},
		Enemies: []headless.EnemySetup{{ID: "debug_skeleton"}},
	})
	before := player.Look(r)
	if len(before.Draw) != 3 || len(before.Search) != 3 {
		t.Fatal("the player should see the contents of the pile")
	}
	find := sim.Command{Kind: sim.PlayCard, Num: r.Fight.Hand[1].Num, Way: sim.Find, Find: []int{r.Fight.Draw[0].Num, r.Fight.Draw[1].Num}}
	known, err := r.Fight.Predict(find)
	if err != nil {
		t.Fatal(err)
	}
	slices.Reverse(r.Fight.Draw)
	if after, err := r.Fight.Predict(find); err != nil || !reflect.DeepEqual(known, after) {
		t.Fatalf("the chosen cards should not depend on the draw order: %+v, %v", after, err)
	}
	if !reflect.DeepEqual(before, player.Look(r)) {
		t.Fatal("changing only the draw order changed the view")
	}
}

// Look at everything before each move, and compare that with a run where nobody looks until afterwards.
func TestLookingDoesNotPlay(t *testing.T) {
	cat := testCatalog(t)
	for seed := range uint64(8) {
		deal := func() *sim.Run {
			return start(t, cat, headless.RunSetup{Seed: seed, Bringing: headless.Bringing{Adventurer: "debug_marta", Memories: 40, Deck: []sim.CardID{"debug_finish", "debug_hit", "debug_block"}},
				Delve: headless.DelveSetup{ID: "debug_dungeon", Stacks: [][]string{{"debug_market", "debug_surprise", "debug_fight"}, {"debug_fight", "debug_memory"}, {"debug_elite"}}}})
		}
		seen, control := deal(), deal()
		luck := rand.New(rand.NewPCG(seed, 6))
		for n := 0; n < 40 && seen.Outcome == sim.Ongoing; n++ {
			player.Look(seen)
			player.Frame(seen)
			legal := seen.Legal()
			compareMove(t, seen, control, legal[luck.IntN(len(legal))])
		}
	}
}

// Comparing events as well as the screen catches extra rolls and duplicate
// messages even when neither changes the player's current choices.
func compareMove(t *testing.T, a, b *sim.Run, c sim.Command) {
	t.Helper()
	x, err := a.Apply(c)
	if err != nil {
		t.Fatal(err)
	}
	y, err := b.Apply(c)
	if err != nil {
		t.Fatal(err)
	}
	if a.Delve.Rolled != b.Delve.Rolled || !reflect.DeepEqual(x, y) || !reflect.DeepEqual(player.Look(a), player.Look(b)) {
		t.Fatalf("looking changed play at %+v", c)
	}
}

// A push deals two directly, then the aura hits the same enemy in its new rank.
// The hover should show the kill on the original rank and keep the card text honest.
func TestPreviewIncludesMovementReactions(t *testing.T) {
	r := previewFight(t, headless.Setup{
		Seed: 1, Hand: []sim.CardID{"debug_push_hit"},
		Auras:   headless.Auras{"debug_recoil": {Stacks: 1}},
		Enemies: []headless.EnemySetup{{ID: "debug_ogre", Health: 5, Step: 1}},
	})
	target := player.Look(r).Hand[0].Targets[0]
	if _, err := r.Apply(sim.Command{Kind: sim.PlayCard, Num: r.Fight.Hand[0].Num, Target: target.At}); err != nil {
		t.Fatal(err)
	}
	if r.Outcome != sim.Won || !target.Dies || target.Loses != 5 || target.At != 0 || len(target.Others) != 0 {
		t.Fatalf("forecast %+v, outcome %v", target, r.Outcome)
	}
	if text := target.Words.String(); !strings.Contains(text, "Deal 2 damage.") {
		t.Fatalf("card text includes aura damage: %q", text)
	}
}

// Overexertion ends the turn. The enemy's own Burning tick is not part of the attack.
func TestPreviewStopsBeforeEnemyTurn(t *testing.T) {
	r := previewFight(t, headless.Setup{
		Seed: 1, Hand: []sim.CardID{"debug_hit"}, Exertion: sim.BarSize - 1,
		Enemies: []headless.EnemySetup{{ID: "debug_ogre", Step: 1, Auras: headless.Auras{"burning": {Stacks: 3}}}},
	})
	target := player.Look(r).Hand[0].Targets[0]
	f := r.Fight
	hp := f.Enemies[0].Health
	if _, err := r.Apply(sim.Command{Kind: sim.PlayCard, Num: r.Fight.Hand[0].Num, Target: target.At}); err != nil {
		t.Fatal(err)
	}
	if target.Loses != 12 || target.Then.Next == nil || target.Then.Next.Used != f.Exertion || hp-f.Enemies[0].Health != target.Loses+3 {
		t.Fatalf("forecast %+v, lost %d, exertion %d", target, hp-f.Enemies[0].Health, f.Exertion)
	}
}

// Looking at either quick action should leave both charges available. Each
// hover predicts its own command, including actions that move the enemy.
func TestPreviewQuickActions(t *testing.T) {
	r := previewFight(t, headless.Setup{
		Seed: 1, Bringing: headless.Bringing{Adventurer: "debug_marksman", Equipped: []sim.CardID{"debug_boots"}},
		Enemies: []headless.EnemySetup{{ID: "debug_ogre", Step: 1}},
	})
	v := player.Look(r)
	if r.Fight.UsedItem || r.Fight.UsedAbility || r.Fight.Equipped[0].Spent != 0 || r.Fight.AbilityLeft() != 2 {
		t.Fatal("hover spent a charge")
	}
	checkQuickAction(t, r.Fight, sim.UseAbility, v.AbilityTargets)
	checkQuickAction(t, r.Fight, sim.Activate, v.Equipped[0].Targets)
}

// Use a fresh fight for each action so neither changes the other's target.
func checkQuickAction(t *testing.T, f *sim.Fight, kind sim.CommandKind, targets []player.Target) {
	t.Helper()
	if len(targets) != 1 {
		t.Fatalf("%v: missing target", kind)
	}
	g := f.Copy(0)
	cmd := sim.Command{Kind: kind, Target: targets[0].At}
	if kind == sim.Activate {
		cmd.Num = f.Equipped[0].Num
	}
	if _, err := g.Apply(cmd); err != nil {
		t.Fatal(err)
	}
	if lost := f.Enemies[0].Health - g.Enemies[0].Health; lost == 0 || lost != targets[0].Loses {
		t.Fatalf("%v: lost %d after forecast %+v", kind, lost, targets[0])
	}
}

func fullHand(t testing.TB) *sim.Run {
	s := headless.Setup{Seed: 1, Hand: slices.Repeat([]sim.CardID{"debug_hit"}, 8)}
	for at := range sim.Rank(sim.Ranks) {
		s.Enemies = append(s.Enemies, headless.EnemySetup{ID: "debug_ogre", At: at, Step: 1})
	}
	return previewFight(t, s)
}

// A preview belongs to its frame even if animation playback already has
// a newer state queued. Inspecting a physical copy twice reuses its targets.
func TestFrameOwnsItsPredictions(t *testing.T) {
	r := fullHand(t)
	want, frame := player.Look(r), player.Frame(r)
	if len(frame.Hand[0].Targets) >= len(want.Hand[0].Targets) {
		t.Fatal("idle frame simulated every possible aim")
	}
	if _, err := r.Apply(sim.Command{Kind: sim.PlayCard, Num: r.Fight.Hand[0].Num}); err != nil {
		t.Fatal(err)
	}
	for i := range frame.Hand {
		card := frame.Hand[i].Inspect()
		if &card.Targets[0] != &card.Inspect().Targets[0] {
			t.Fatal("repeated hover replaced its cache")
		}
	}
	if !reflect.DeepEqual(want, frame) {
		t.Fatal("deferred targets differ from the original projection")
	}
}

func BenchmarkFrame(b *testing.B) {
	r := fullHand(b)
	b.ReportAllocs()
	for b.Loop() {
		player.Frame(r)
	}
}

// Every card can target every rank. This catches repeated simulation per hover.
func BenchmarkFullHandPreview(b *testing.B) {
	r := fullHand(b)
	b.ReportAllocs()
	for b.Loop() {
		player.Look(r)
	}
}
