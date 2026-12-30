package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

const wholeRun = "../../scenarios/whole-run-through-the-board.jsonl"

// debugMoves adds how you move for some of the debug cards, to a file that's already there.
type debugMoves struct{ fs.FS }

func (d debugMoves) Open(name string) (fs.File, error) {
	const file = "moves/brawler.lua"
	if name != file {
		return d.FS.Open(name)
	}
	text, err := fs.ReadFile(d.FS, name)
	if err != nil {
		return nil, err
	}
	text = append(text, `
effect { id = "debug_jump", shader = "bolt", colour = "#ffffff", takes = 200, size = 100, goes = true, sparks = { count = 3, speed = 1, size = 1, takes = 300 } }
effect { id = "debug_arrow", shader = "arrow", colour = "#ffffff", takes = 200, size = 40, goes = true, lands = 150 }
effect { id = "debug_shout", shader = "rings", colour = "#ffffff", takes = 200, size = 100, sound = "joined" }
effect { id = "debug_blade", shader = "slash", colour = "#ffffff", takes = 200, size = 100 }
effect { id = "debug_shine", shader = "rise", colour = "#ffffff", takes = 200, size = 100 }
effect { id = "debug_glint", shader = "glint", colour = "#ffffff", takes = 200, size = 100, skin = true }
effect { id = "debug_shatter", shader = "splinter", colour = "#ffffff", takes = 100, size = 100, with = "debug_chill" }
effect { id = "debug_chill", shader = "glint", skin = true, colour = "#008bff", after = 50, takes = 200, size = 100, with = "debug_flakes" }
effect { id = "debug_flakes", shader = "snowflakes", colour = "#ffffff", after = 120, takes = 300, size = 100 }
effect { id = "debug_picture", picture = "debug", colour = "#ffffff", takes = 200, size = 100 }
effect { id = "debug_badge", picture = "shield", overhead = true, colour = "#ffffff", takes = 200, size = 40 }
effect { id = "debug_overhead", shader = "rings", overhead = true, colour = "#ffffff", takes = 200, size = 40 }
effect { id = "debug_split", picture = "shield", overhead = true, split = "fracture", colour = "#ffcc33", takes = 1500, size = 48, full = 6 }
aura { id = "debug_exposed", lasts = "debug_split" }
effect { id = "debug_halo", shader = "glint", picture = "debug", colour = "#ffffff", takes = 200, size = 100, skin = true, full = 1 }
effect { id = "debug_pull", shader = "gust", colour = "#ffffff", takes = 200, size = 100, back = true }
effect { id = "debug_guarded", shader = "shields", colour = "#ffffff", takes = 200, size = 100, solid = true, full = 1, link = { shader = "tether", colour = "#ffffff", size = 90, takes = 200 } }
card { id = "debug_three_hits", moves = { "jab", "cross", "hook" } }
card { id = "debug_chain_hit", moves = { "jab" }, target = "debug_pull" }
card { id = "debug_sweep", moves = { "kick" }, target = "debug_blade", self = "debug_shine" }
card { id = "debug_block", moves = { "brace" }, self = "debug_shine" }
aura { id = "debug_cleaving", hurts = "debug_jump" }
aura { id = "debug_guarded", lasts = "debug_guarded" }
aura { id = "debug_haloed", lasts = "debug_halo" }
effect { id = "debug_hovering", picture = "halo", hovers = "high", crosses = 400, colours = { "#ffffff", "#ffff00", "#ff0000" }, colour = "#ffffff", takes = 1000, size = 100, full = 1 }
aura { id = "debug_hovers", lasts = "debug_hovering" }
effect { id = "debug_hovering_too", picture = "debug", hovers = "high", colour = "#ffffff", takes = 1000, size = 100, full = 1 }
aura { id = "debug_hovers_too", lasts = "debug_hovering_too" }
effect { id = "debug_crossing", picture = "halo", hovers = "over", crosses = 400, colours = { "#0000ff" }, colour = "#0000ff", takes = 1000, size = 80, full = 1 }
aura { id = "debug_crosses", lasts = "debug_crossing" }
aura { id = "debug_rests", lasts = "debug_resting" }
effect { id = "debug_resting", picture = "halo", hovers = "high", crosses = 400, colours = { "#00ff00" }, colour = "#00ff00", takes = 1000, size = 100, full = 12 }
enemy { id = "debug_rat", attack = { moves = { "bite" }, target = "debug_blade" } }
enemy { id = "debug_goblin", attack = { moves = { "shoot" }, between = "debug_arrow", target = "debug_blade" } }
enemy { id = "debug_drummer", prepare = { moves = { "drum" }, self = "debug_shout" } }
enemy { id = "debug_skeleton_mage", prepare = { moves = { "cast" }, self = "none" } }`...)
	return fstest.MapFS{file: {Data: text}}.Open(name)
}

func newTestApp(t *testing.T) *app {
	t.Helper()
	t.Chdir("../..") // where assets is
	catalog, err := session.LoadDebugContent()
	check.NoError(t, err)
	files, err := session.Assets("look")
	check.NoError(t, err)
	k, err := newKit(debugMoves{files})
	check.NoError(t, err)
	return newApp(catalog, k, t.TempDir(), 1)
}

// Two drafts can reuse a card ID. The fallback animation must follow the
// card in this game even after another game has loaded a different draft.
func TestAnimationsUseOwnCatalog(t *testing.T) {
	k, err := newKit(os.DirFS("../../assets/look"))
	check.NoError(t, err)
	game := func(action string) *app {
		lua := fmt.Sprintf(`card { id = "debug_draft", name = "Draft", cost = 1, on_use = { %s } }`, action)
		catalog, err := sim.Compile(os.DirFS("../../assets/content"), fstest.MapFS{"draft.lua": {Data: []byte(lua)}})
		check.NoError(t, err)
		a := &app{}
		a.kit, a.catalog = k, catalog
		return a
	}
	attack, guard := game("damage(3)"), game("block(3)")
	usual := k.look.Usual()
	check.ErrorIf(t, attack.playing(sim.Card{ID: "debug_draft"}).Move(0) != usual.Attack, "lost the attack animation")
	check.ErrorIf(t, guard.playing(sim.Card{ID: "debug_draft"}).Move(0) != usual.Defend, "lost the defense animation")
}

// steps is everything in a recorded run, after the line that starts it.
func steps(t *testing.T) (first headless.Line, rest []string) {
	t.Helper()
	b, err := os.ReadFile(strings.TrimPrefix(wholeRun, "../../"))
	check.NoError(t, err)
	for lines := bufio.NewScanner(strings.NewReader(string(b))); lines.Scan(); {
		l, err := headless.Parse(lines.Bytes())
		check.NoError(t, err)
		switch {
		case l.Run != nil:
			first = l
		case l.Expect == nil && l.Note == "":
			rest = append(rest, lines.Text())
		}
	}
	return first, rest
}

// finish waits for everything to have been shown, without skipping any of it.
func (a *app) finish(t *testing.T) {
	t.Helper()
	const frame, most = 1000.0 / 60, 60 * 60
	a.dt = frame
	for range most {
		if a.next == nil && a.fade == nil {
			return
		}
		a.now += frame
		a.fading()
		a.rolling()
		a.move()
	}
	t.Fatal("it's still being shown a minute later")
}

// Whatever's played back, the screen ends up showing what's really true.
func TestTheScreenCatchesUp(t *testing.T) {
	a := newTestApp(t)
	first, rest := steps(t)
	s, err := session.New(a.catalog, a.dir, *first.Run)
	check.NoError(t, err)
	a.enter(s)
	recorded, err := session.New(a.catalog, t.TempDir(), *first.Run)
	check.NoError(t, err)
	for i, line := range rest {
		a.catchUpWith(t, recorded, i, line)
	}
	// Keep victory coverage even if a replacement recording ends in defeat
	// and agrees with its own final assertions.
	check.ErrorIf(t, recorded.Run.Outcome != sim.Won, "%s needs a winning run, got %s", wholeRun, recorded.Run.Outcome)
	if a.where() != "end" {
		t.Errorf("it finished at %q, and not at the end", a.where())
	}
	if err := errors.Join(a.close(), recorded.Close()); err != nil {
		t.Error(err)
	}
}

// catchUpWith does one line of a recording, unless the game's already walked on by itself.
func (a *app) catchUpWith(t *testing.T, recorded *session.Session, i int, line string) {
	t.Helper()
	v := player.Look(recorded.Run)
	a.panels = nil // your cards open by themselves when you find a fragment
	walked := play(t, recorded, line).Walk && a.onlyPassing(v)
	if walked {
		// Stair crossings are visible for one dwell before Update advances.
		a.scene.tick()
		a.finish(t)
		a.checkView(t)
		a.now += 2 * lookRound
		return
	}
	if err := a.line(line, false); err != nil || a.trouble != "" {
		t.Fatalf("line %d, %s: %v %s", i, line, err, a.trouble)
	}
	a.checkDrawing(t)
	a.finish(t)
	a.checkView(t)
	a.checkStage(t)
	a.now += 2 * lookRound // long enough to walk on by yourself
	a.checkDrawing(t)
}

func play(t *testing.T, s *session.Session, line string) headless.Line {
	t.Helper()
	l, err := headless.Parse([]byte(line))
	check.NoError(t, err)
	if _, err := s.Play(l); err != nil {
		t.Fatalf("%s: %v", line, err)
	}
	return l
}

// beatRats wins the first fight on a board, and leaves you wherever the game goes by itself.
func beatRats(t *testing.T) controls {
	t.Helper()
	bringing := headless.Bringing{Deck: []sim.CardID{"debug_hit"}, Equipped: []sim.CardID{"debug_sword"}}
	c := newBoard(t, bringing, headless.DelveSetup{ID: "debug_dungeon", Shape: &sim.Board{Wide: 1, Floors: 3}, Row: []string{"rats[debug_rat+debug_rat]", "quiet_corner", "rats[debug_rat+debug_rat]"}, Links: [][]int{{1}, {1}}})
	c.script = nil
	for _, line := range []string{`{"select":1}`, `{"select":2}`, `{"select":3}`, `{"commit":true}`, `{"activate":"debug_sword"}`, `{"play":"debug_sword_swing"}`, `{"pick":"none"}`} {
		check.NoError(t, c.line(line, false))
		c.finish(t)
	}
	for range 2 {
		c.now += 2 * lookRound
		c.scene.tick()
		c.finish(t)
	}
	return c
}

// You go past anything on the way without stopping, and then wait until you're ready to fight.
func TestGettingReadyForTheNextFight(t *testing.T) {
	c := beatRats(t)
	c.now += 2 * lookRound
	c.scene.tick()
	c.finish(t)
	if r := c.view.Row; c.where() != "path" || r.At != 2 || nextStep(r) == nil || nextStep(r).Place != 3 {
		t.Fatalf("it's at %q, place %d, and not getting ready for the last one", c.where(), r.At)
	}
	c.script = &script{}
	c.frame(t, input{})
	c.click(t, "gear")
	c.click(t, "off0")
	c.finish(t)
	check.ErrorIf(t, len(c.session.Run.Worn) != 0, "you couldn't change your equipment")
	c.pop()
	c.frame(t, input{})
	c.click(t, "go")
	c.finish(t)
	if c.where() != "fight" || c.session.Run.Number != 2 {
		t.Errorf("it's at %q in fight %d, and not in the second", c.where(), c.session.Run.Number)
	}
	c.checkView(t)
	c.checkStage(t)
}

func (a *app) checkView(t *testing.T) {
	t.Helper()
	// Force all deferred targets so this also compares every prediction
	// with the eager projection used by the terminal.
	for i := range a.view.Hand {
		a.view.Hand[i].Inspect()
	}
	check.FatalIf(t, !reflect.DeepEqual(a.view, player.Look(a.session.Run)), "round %d: the screen isn't showing how things stand", a.view.Round)
}

// checkStage makes sure there's one person for everyone in the fight.
func (a *app) checkStage(t *testing.T) {
	t.Helper()
	if a.where() != "fight" {
		return
	}
	for _, e := range a.view.Enemies {
		check.ErrorIf(t, a.people[e.Num] == nil, "there's nobody standing where %s should be", e.Name)
	}
	check.ErrorIf(t, len(a.people) != len(a.view.Enemies)+1, "there are %d people on the stage, and %d enemies", len(a.people), len(a.view.Enemies))
}

// checkDrawing makes sure that drawing the screen doesn't move anything on it, or do anything.
// If it did, the game would go at a different speed when the screen's drawn less often.
func (a *app) checkDrawing(t *testing.T) {
	t.Helper()
	a.move()
	a.w, a.h = wide, high
	before := a.moving()
	a.Draw(ebiten.NewImage(wide, high))
	if after := a.moving(); after != before {
		t.Fatalf("drawing %q changed something:\n%s\n%s", a.where(), before, after)
	}
}

// A fast screen asks for the same picture more than once. It's only drawn when something's changed.
func TestNothingIsDrawnTwice(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = wide, high
	screen := ebiten.NewImage(wide, high)
	draws := func(screen *ebiten.Image) bool {
		before := a.kit.cards.drawn
		a.Draw(screen)
		return a.kit.cards.drawn != before
	}
	check.ErrorIf(t, !draws(screen) || draws(screen), "it should be drawn the first time, and not the second")
	check.ErrorIf(t, len(a.ptr.last) == 0, "you should still be able to press what's on it")
	a.now++
	check.ErrorIf(t, !draws(screen), "it's later, so it should be drawn again")
	check.ErrorIf(t, !draws(ebiten.NewImage(wide, high)), "it's a new screen, so it's empty until it's drawn")
}

// moving is where everything that moves has got to.
func (a *app) moving() string {
	cards, people := map[int]sprite{}, map[sim.Subject]string{}
	for i, s := range a.activeHand() {
		cards[-i] = *s
	}
	for num, who := range a.people {
		people[num] = fmt.Sprint(who.x, who.goal, who.usual, who.pose)
	}
	return fmt.Sprintln(a.next != nil, len(a.floats), len(a.fliers), len(a.beats), a.signsAt, cards, people)
}

// Your hand gets to where it's going even if the screen's hardly ever drawn.
func TestYourHandMovesWithoutBeingDrawn(t *testing.T) {
	game := &app{}
	game.runControls = game
	a := &combatScene{playfield: &game.playfield}
	a.dt, a.scene = 1000.0/60, a
	a.view.Hand = []player.Card{{ID: "debug_chain_hit"}, {ID: "debug_blind"}, {ID: "debug_weave"}}
	a.people = map[sim.Subject]*actor{}
	for range 60 {
		game.move()
	}
	for i, s := range a.sprites {
		if x, y, _, _, _ := a.inRow(i); math.Hypot(s.x-x, s.y-y) > 1 {
			t.Errorf("card %d is at %.0f, %.0f after a second, and not %.0f, %.0f", i, s.x, s.y, x, y)
		}
	}
	check.ErrorIf(t, len(a.sprites) != len(a.view.Hand), "there are %d cards on the screen, and %d in your hand", len(a.sprites), len(a.view.Hand))
}

func TestSkippingShowsTheSame(t *testing.T) {
	a := newTestApp(t)
	s, err := session.Start(a.catalog, a.dir, 3, headless.Choice{})
	check.NoError(t, err)
	a.enter(s)
	for range 400 {
		legal := s.Run.Legal()
		if len(legal) == 0 {
			break
		}
		a.do(legal[len(legal)/2])
		a.hurry()
		a.now += 100
		a.checkView(t)
	}
	if err := a.close(); err != nil {
		t.Error(err)
	}
}

func TestCardsInYourHandKeepTheirPlace(t *testing.T) {
	a := &combatScene{playfield: &playfield{}}
	hand := func(ids ...sim.CardID) {
		a.view.Hand = nil
		for i, id := range ids {
			a.view.Hand = append(a.view.Hand, player.Card{ID: id, Num: i})
			a.view.Hand[i].Num = 0
		}
		a.follow()
	}
	hand("debug_chain_hit", "debug_blind", "debug_chain_hit")
	first, sand, last := a.sprites[0], a.sprites[1], a.sprites[2]
	hand("debug_chain_hit", "debug_chain_hit", "debug_weave")
	check.ErrorIf(t, a.sprites[0] != first || a.sprites[1] != last, "the cards you kept should be the same ones")
	check.ErrorIf(t, len(a.fliers) != 1 || a.sprites[2] == sand, "the one that went should have flown off")
}

func TestScriptSteps(t *testing.T) {
	s := newScript("click 10 20; # not one\nwait 5\n\n")
	if want := []string{"click 10 20", "# not one", "wait 5"}; !reflect.DeepEqual(s.steps, want) {
		t.Errorf("got %q", s.steps)
	}
	if err := s.do(nil, s.steps[0]); err != nil || len(s.queue) != 5 {
		t.Errorf("a click should move, press, and let go: %d, %v", len(s.queue), err)
	}
	if err := s.do(nil, s.steps[1]); err == nil {
		t.Error("that isn't a step")
	}
}

// Skipping sends both cards before a frame can rematch sprites. Each must
// leave from its own position, even when all three have the same face.
func TestSkippingSendsTheRightCopies(t *testing.T) {
	game := &app{}
	a := &combatScene{playfield: &game.playfield}
	game.scene = a
	for i := 1; i <= 3; i++ {
		a.view.Hand = append(a.view.Hand, player.Card{ID: "debug_block", Num: i})
	}
	a.follow()
	for i, s := range a.sprites {
		s.x = float64(i + 1)
	}
	line := game.planEvents([]sim.Event{
		{Kind: sim.CardCleared, Card: sim.Card{ID: "debug_block", Num: 2}},
		{Kind: sim.CardFaded, Card: sim.Card{ID: "debug_block", Num: 3}},
	})
	line.playOut()
	check.ErrorIf(t, len(a.view.Hand) != 1 || a.view.Hand[0].Num != 1, "kept the wrong copy")
	check.ErrorIf(t, len(a.fliers) != 2 || a.fliers[0].x != 2 || a.fliers[1].x != 3, "sent the wrong sprites")
}

// A reused card number in a new encounter is a fresh deal. Only cards
// already in flight can keep moving over the intervening room.
func TestEachFightDealsAFreshHand(t *testing.T) {
	a := &app{}
	hand := []player.Card{{ID: "debug_hit", Num: 1}, {ID: "debug_block", Num: 2}}
	deal := func(cards []player.Card) *combatScene {
		a.present(player.View{Hand: cards})
		a.showScene(a.destination(a.view, a.scene))
		fight := a.scene.(*combatScene)
		fight.follow()
		return fight
	}
	first := deal(hand)
	first.sprites[0].x = 42
	a.fliers = []flier{{x: 71}}
	a.showScene(&rewardScene{roomScene{runUI: &a.runUI}})
	second := deal(hand[:1])
	check.ErrorIf(t, second.sprites[0].x != drawX, "the card skipped its deal")
	check.ErrorIf(t, len(a.fliers) != 1 || a.fliers[0].x != 71, "a previous hand changed the cards in flight")
}

// An aura note can have the same words as a different aura or keyword.
func TestPlanNotesUseAuraIdentity(t *testing.T) {
	on := player.Aura{ID: "debug_a", Name: "Shared", Text: "effect"}
	e := player.Enemy{Auras: []player.Aura{on}, Notes: []sim.Note{
		{Sign: sim.Sign{Coin: true, Means: "debug_a"}, Name: "Other name", Text: on.Text},
		{Sign: sim.Sign{Coin: true, Means: "debug_b"}, Name: on.Name, Text: on.Text},
		{Sign: sim.Sign{Coin: true, Means: "debug_a"}, Name: on.Name, Text: "stronger effect"},
		{Sign: sim.Sign{Means: "debug_a"}, Name: on.Name, Text: on.Text},
	}}
	check.ErrorIf(t, !reflect.DeepEqual(unsaid(e), e.Notes[1:]), "lost a distinct note or repeated an active aura")
}

// A broken rule spoils only its own forecast. The rest of the fight can still be drawn, and the
// damage coming this turn is a question mark, and not a promise that you're safe.
func TestABrokenRuleCanBeDrawn(t *testing.T) {
	a := newTestApp(t)
	const broken = `
effect { id = "debug_brittle", name = "Brittle", text = "Test",
  before_attack = function(game) if game.block > 0 then error("brittle") end return 0 end,
  on_wait = function(game) if game.block > 0 then error("brittle") end end }
aura { id = "debug_brittle", name = "Brittle", effects = { debug_brittle = 1 }, max_stacks = 1 }`
	cat, err := sim.Compile(os.DirFS("assets/content"), os.DirFS("scenarios/content"), fstest.MapFS{"draft.lua": {Data: []byte(broken)}})
	check.NoError(t, err)
	a.catalog = cat
	s, err := session.Replay(cat, a.dir, "fight", strings.NewReader(`{"setup":{"seed":1,"always":["debug_brittle"],"hand":["debug_hit","debug_block"],"draw":["debug_block"],"enemies":[{"id":"debug_rat","at":"r1","health":40}]}}`))
	check.NoError(t, err)
	a.enter(s)
	defer func() { check.NoError(t, a.close()) }()
	a.checkDrawing(t)
	check.NoError(t, a.line(`{"play":"debug_block"}`, false))
	a.finish(t)
	a.checkDrawing(t)
	check.ErrorIf(t, a.trouble != "" || s.Crashed != nil, "a preview stopped the game: %s", a.trouble)
	check.ErrorIf(t, !a.view.Unknown || len(a.view.Hand) == 0, "want your hand, and a turn nobody can predict")
}
