package main

import (
	"os"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/session"
	"knifedrop/sim"
)

// controls drives the normal Update and Draw loop with scripted input so clicks
// use the zones the player actually sees, including their stacking order.
type controls struct {
	*app
	screen *ebiten.Image
}

func newControls(t *testing.T, bringing headless.Bringing) controls {
	t.Helper()
	return newBoard(t, bringing, headless.DelveSetup{ID: "crown", Row: []string{"rats[rat]"}})
}

func newBoard(t *testing.T, bringing headless.Bringing, delve headless.DelveSetup) controls {
	t.Helper()
	a := newTestApp(t)
	s, err := session.New(a.dir, headless.RunSetup{Seed: 1, Bringing: bringing, Delve: delve})
	if err != nil {
		t.Fatal(err)
	}
	a.enter(s)
	t.Cleanup(func() {
		if err := a.close(); err != nil {
			t.Error(err)
		}
	})
	a.w, a.h = wide, high
	a.script = &script{manual: true}
	return controls{a, ebiten.NewImage(wide, high)}
}

// frame keeps press and release on separate updates so the screen can change between them.
func (c controls) frame(t *testing.T, in input) {
	t.Helper()
	c.script.queue = append(c.script.queue, in)
	if err := c.Update(); err != nil {
		t.Fatal(err)
	}
	c.Draw(c.screen)
	if c.trouble != "" {
		t.Fatal(c.trouble)
	}
}

// button finds the centre of a visible control and checks whether it accepts clicks.
func (c controls) button(t *testing.T, id string, enabled bool) (float64, float64) {
	t.Helper()
	z := c.ptr.named(id)
	if z == nil || (z.do != nil) != enabled {
		t.Fatalf("expected control %q with enabled=%t, got %+v", id, enabled, z)
	}
	return z.x + z.w/2, z.y + z.h/2
}

func (c controls) click(t *testing.T, id string) {
	t.Helper()
	x, y := c.button(t, id, true)
	c.frame(t, input{x: x, y: y, pressed: true})
	c.frame(t, input{x: x, y: y, released: true})
}

// Opening another tree must turn its previews into choices without replacing
// the first keystone or spending a second currency.
func TestSecondTreeKeystone(t *testing.T) {
	c := newControls(t, headless.Bringing{Trees: []sim.TreeID{"brawler"}, Keepsakes: 1, Memories: 2})
	c.frame(t, input{})
	c.click(t, "keystone0")
	c.click(t, "go")
	c.finish(t)
	c.frame(t, input{})
	c.click(t, "talents")
	c.click(t, "tabshaman")
	c.button(t, "couldtotem", false)
	c.click(t, "open")
	c.finish(t)
	c.frame(t, input{})
	r := c.session.Run
	if r.Keepsakes != 0 || !slices.Contains(r.Trees, "shaman") {
		t.Fatal("opening Shaman should spend the keepsake")
	}
	c.click(t, "couldtotem")
	c.finish(t)
	c.frame(t, input{})
	if r.Keystone() != "striker" || !slices.Contains(r.Talents, "totem") || r.Memories != 2 {
		t.Fatalf("got talents %v and %d memories", r.Talents, r.Memories)
	}
	c.button(t, "keystone", false)
}

// endingTurn leaves an enemy animation playing over a disabled End Turn button.
func endingTurn(t *testing.T) controls {
	t.Helper()
	c := newControls(t, headless.Bringing{Deck: []sim.CardID{"punch"}})
	c.do(sim.Command{Kind: sim.WalkOn})
	c.finish(t)
	c.frame(t, input{})
	c.click(t, "end")
	c.button(t, "end", false)
	return c
}

// The release lands on the same zone ID, but now it belongs to the next turn.
func TestSkipDoesNotEndNextTurn(t *testing.T) {
	c := endingTurn(t)
	round := c.session.Run.Fight.Round
	x, y := c.button(t, "end", false)
	c.frame(t, input{x: x, y: y, pressed: true})
	c.button(t, "end", true)
	c.frame(t, input{x: x, y: y, released: true})
	if got := c.session.Run.Fight.Round; got != round {
		t.Fatalf("releasing the skip advanced round %d to %d", round, got)
	}
	c.click(t, "end")
	if c.session.Run.Fight.Round != round+1 {
		t.Fatal("a fresh click should end the turn")
	}
}

// Moving after a skip over a card must not pick up its replacement for a drop.
func TestSkipDoesNotDragNextHand(t *testing.T) {
	c := endingTurn(t)
	x, y := c.button(t, cardZone(0), true)
	c.frame(t, input{x: x, y: y, pressed: true})
	x, y = c.button(t, rankID(0), true)
	c.frame(t, input{x: x, y: y})
	if c.ptr.dragging || c.holding() {
		t.Fatal("moving the skip gesture picked up a card from the next turn")
	}
	c.frame(t, input{x: x, y: y, released: true})
	if c.next != nil {
		t.Fatal("dropping the skip gesture played a card")
	}
}

// A gameplay shortcut during playback must not act on the unseen turn.
func TestKeyboardDuringPlayback(t *testing.T) {
	c := endingTurn(t)
	round := c.session.Run.Fight.Round
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeyE}})
	if c.session.Run.Fight.Round != round || c.next == nil {
		t.Fatal("E should leave playback and the next turn alone")
	}
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeySpace}})
	c.button(t, "end", true)
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeyE}})
	if c.session.Run.Fight.Round != round+1 {
		t.Fatal("E should end the turn after skipping")
	}
}

// Resetting puts back a card you've moved, whether you click or press R. Then there's nothing
// left to reset.
func TestResettingTheBoard(t *testing.T) {
	c := newControls(t, headless.Bringing{Talents: []sim.TalentID{"striker"}})
	c.frame(t, input{})
	c.button(t, "reset", false)
	for _, reset := range []func(){
		func() { c.click(t, "reset") },
		func() { c.frame(t, input{keys: []ebiten.Key{ebiten.KeyR}}) },
	} {
		c.click(t, "place0")
		c.click(t, "place4")
		c.finish(t)
		c.frame(t, input{})
		if row := c.view.Row.Places; row[0].Card != nil || row[4].Card == nil {
			t.Fatal("the rats should have moved")
		}
		reset()
		c.finish(t)
		c.frame(t, input{})
		if row := c.view.Row.Places; row[0].Card == nil || row[4].Card != nil {
			t.Fatal("the rats should be back where they started")
		}
		c.button(t, "reset", false)
	}
}

func (c controls) at(t *testing.T, id string) input {
	t.Helper()
	z := c.ptr.named(id)
	if z == nil {
		t.Fatalf("there's no %q on the screen", id)
	}
	return input{x: z.x + z.w/2, y: z.y + z.h/2}
}

func (c controls) key(t *testing.T, k ebiten.Key) {
	t.Helper()
	c.frame(t, input{x: c.ptr.x, y: c.ptr.y, keys: []ebiten.Key{k}})
}

// drag goes from the middle of one thing to the middle of another.
func (c controls) drag(t *testing.T, from, to string) {
	t.Helper()
	c.dragTo(t, from, c.at(t, to))
}

func (c controls) dragTo(t *testing.T, from string, over input) {
	t.Helper()
	down := c.at(t, from)
	down.pressed = true
	c.frame(t, down)
	c.frame(t, over)
	over.released = true
	c.frame(t, over)
}

func (c controls) settle(t *testing.T) {
	t.Helper()
	c.finish(t)
	c.frame(t, input{x: c.ptr.x, y: c.ptr.y})
}

var twoRats = headless.DelveSetup{ID: "crown", Row: []string{"rats[rat+rat]"}}

// Whoever you're shown hitting is who Enter hits, wherever the mouse was left.
func TestEnterHitsWhoYouSee(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"punch"}}, twoRats)
	c.do(sim.Command{Kind: sim.WalkOn})
	c.settle(t)
	first := c.session.Run.Fight.Enemies[0].Subject()

	c.frame(t, c.at(t, rankID(1)))
	c.key(t, ebiten.Key1)
	if c.aimedAt() != 1 {
		t.Fatalf("aiming at %v, and not whoever the mouse is over", c.aimedAt())
	}
	c.key(t, ebiten.KeyArrowLeft)
	if _, aimed := c.aimingAt(1); aimed || c.aimedAt() != 0 {
		t.Fatal("the arrow keys should win over a mouse that hasn't moved")
	}
	c.frame(t, c.at(t, rankID(1)))
	if c.aimedAt() != 1 {
		t.Fatal("moving the mouse should aim again")
	}
	c.frame(t, c.at(t, "you"))
	if c.aimedAt() != 1 {
		t.Fatal("moving the mouse to something else shouldn't lose who you're aiming at")
	}
	c.key(t, ebiten.KeyEnter)
	if left := c.session.Run.Fight.Enemies; len(left) != 1 || left[0].Subject() != first {
		t.Errorf("a punch kills a rat, and it should have been the second: %+v", left)
	}
}

// If you're not shown hitting anyone, Enter shows you first.
func TestEnterShowsYouFirst(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"punch"}}, twoRats)
	c.do(sim.Command{Kind: sim.WalkOn})
	c.settle(t)
	c.click(t, cardZone(0))
	if c.aimedAt() != -1 {
		t.Fatal("the mouse isn't over anyone")
	}
	c.key(t, ebiten.KeyEnter)
	if c.next != nil || c.aimedAt() != 0 {
		t.Fatal("Enter should aim at the first one, and not hit them yet")
	}
	c.key(t, ebiten.KeyEnter)
	if c.next == nil {
		t.Error("now it should hit them")
	}
}

// A tool can come off a card that's fixed in place, by clicking it or dragging it away.
func TestTakingBackATool(t *testing.T) {
	c := newBoard(t, headless.Bringing{Talents: []sim.TalentID{"striker"}}, headless.DelveSetup{ID: "crown", Row: []string{"bone_king:3!"}, Belt: []string{"rope"}})
	c.frame(t, input{})
	rope := rowZone(c.view.Row.Belt[0].Num)
	for how, back := range map[string]func(){
		"clicking":             func() { c.click(t, rope) },
		"dragging to the belt": func() { c.drag(t, rope, "slot0") },
		"dragging it off":      func() { c.dragTo(t, rope, input{x: 240, y: 780}) },
	} {
		c.drag(t, "slot0", "place0")
		c.settle(t)
		if len(c.view.Row.Places[0].Card.Tools) != 1 || c.view.Row.Belt[0] != nil {
			t.Fatal("the rope should be on the Bone King")
		}
		back()
		c.settle(t)
		if len(c.view.Row.Places[0].Card.Tools) != 0 || c.view.Row.Belt[0] == nil {
			t.Fatalf("%s should put the rope back on your belt", how)
		}
	}
}

// The same goes for monsters who've merged with one that's fixed.
func TestSplittingAGroup(t *testing.T) {
	c := newBoard(t, headless.Bringing{Talents: []sim.TalentID{"striker"}}, headless.DelveSetup{ID: "crown", Row: []string{"rats[rat]!"}, Hand: []string{"rats[rat]"}})
	c.frame(t, input{})
	rats := rowZone(c.view.Row.Hand[0].Num)
	c.drag(t, rats, "place0")
	c.settle(t)
	if len(c.view.Row.Places[0].Card.Pile) != 1 {
		t.Fatal("they should have merged")
	}
	c.click(t, rats)
	c.settle(t)
	if len(c.view.Row.Places[0].Card.Pile) != 0 || len(c.view.Row.Hand) != 1 {
		t.Error("they should be back in your hand")
	}
}

// You can use your belt on what's ahead as you walk, and you don't walk on while you do.
func TestUsingYourBeltAsYouWalk(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"punch"}}, headless.DelveSetup{ID: "crown", Row: []string{"quiet_corner", "skeletons[skeleton]"}, Belt: []string{"rope"}})
	c.script.manual = false
	c.do(sim.Command{Kind: sim.WalkOn})
	c.settle(t)
	c.click(t, "slot0")
	c.linger(t)
	c.click(t, "strip1")
	c.settle(t)
	if tools := c.view.Row.Places[1].Card.Tools; len(tools) != 1 {
		t.Fatal("the rope should be on the skeletons")
	}
	c.click(t, "strip1")
	c.settle(t)
	if c.view.Row.Belt[0] == nil {
		t.Fatal("clicking it again should take the rope back")
	}
	c.drag(t, "slot0", "strip1")
	c.settle(t)
	c.frame(t, input{})
	c.now += 2 * lookRound
	c.frame(t, input{})
	c.settle(t)
	f := c.session.Run.Fight
	if c.where() != "fight" || f.Stacks(f.Enemies[0].Subject(), "immobilized") == 0 {
		t.Error("you should have walked on by yourself, and met a skeleton who can't move")
	}
}

// linger waits longer than it'd usually take to walk on.
func (c controls) linger(t *testing.T) {
	t.Helper()
	c.now += 2 * lookRound
	c.frame(t, input{x: c.ptr.x, y: c.ptr.y})
	if c.next != nil || !c.walking() {
		t.Fatal("you shouldn't walk on while you're using your belt")
	}
	c.button(t, "go", true)
}

// A run that goes wrong as it's played back can't be carried on with, so it's never opened.
func TestABrokenReplayIsNotOpened(t *testing.T) {
	a := newTestApp(t)
	name := a.path("broken.jsonl")
	if err := os.WriteFile(name, []byte(`{"start":{"seed":7}}`+"\n"+`{"rest":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.replay(name); err == nil || a.session != nil {
		t.Errorf("got %v, want it to say what went wrong, and not start", err)
	}
}

// If a save fails, the screen still shows what you did, and says so.
func TestAFailedSaveStillShows(t *testing.T) {
	a := newTestApp(t)
	s, err := session.Start(a.dir, 7, headless.Choice{})
	if err != nil {
		t.Fatal(err)
	}
	a.enter(s)
	if err := os.Mkdir(a.path("save.json.new"), 0o755); err != nil { // so it can't be written
		t.Fatal(err)
	}
	a.do(sim.Command{Kind: sim.Remember, Talent: "striker"})
	a.finish(t)
	a.checkView(t)
	if a.view.Undecided || a.trouble == "" {
		t.Error("you should have a keystone, and know it might not be saved")
	}
	if err := a.close(); err != nil {
		t.Error(err)
	}
}

// Opening, choosing and cancelling a replacement must not spend a memory.
// Only confirmation commits the named copy to the new talent.
func TestTalentExchange(t *testing.T) {
	c := newControls(t, headless.Bringing{Talents: []sim.TalentID{sim.BareHands, "striker", "monk"}, Memories: 3})
	c.frame(t, input{})
	c.click(t, "talents")
	c.click(t, "talenttoe_to_toe")
	c.click(t, "trade1")
	c.click(t, "cancelTrade")
	r := c.session.Run
	if r.Memories != 3 || r.Cards[0].ID != "flurry_of_blows" {
		t.Fatal("cancel changed the run")
	}
	c.click(t, "talenttoe_to_toe")
	c.click(t, "trade1")
	c.click(t, "confirmTrade")
	c.finish(t)
	if r.Memories != 0 || r.Cards[0].ID != "dazing_headbutt" || r.Cards[1].ID != "flurry_of_blows" {
		t.Fatalf("wrong exchange: %v, %d memories", r.Cards, r.Memories)
	}
}

// readingTheLog opens it after a long fight, so there's more than you can see at once.
func readingTheLog(t *testing.T) controls {
	t.Helper()
	c := newControls(t, headless.Bringing{Deck: []sim.CardID{"punch"}})
	c.do(sim.Command{Kind: sim.WalkOn})
	c.finish(t)
	for range 14 {
		c.do(sim.Command{Kind: sim.EndTurn})
		c.hurry()
	}
	c.frame(t, input{})
	c.click(t, "log")
	return c
}

// It opens at the end, and turns back no further than the start.
func TestTurningBackTheLog(t *testing.T) {
	c := readingTheLog(t)
	hidden := len(c.logRows()) - logRows
	if hidden <= logWheel {
		t.Fatalf("there should be more above, but there are only %d lines", hidden)
	}
	for _, turn := range []struct {
		by   float64
		want int
	}{{0, 0}, {1, logWheel}, {1000, hidden}, {-1000, 0}} {
		c.frame(t, input{scroll: turn.by})
		if c.turned != turn.want {
			t.Errorf("after turning the wheel by %v, it's %d lines back, and not %d", turn.by, c.turned, turn.want)
		}
	}
}

// Reading the log never does anything to the fight.
func TestPuttingTheLogAway(t *testing.T) {
	c := readingTheLog(t)
	round := c.view.Round
	c.frame(t, input{scroll: 1})
	c.click(t, "logtab1")
	if want := (logbook{did: true}); c.logbook != want {
		t.Errorf("it should be at the end of what you did: %+v", c.logbook)
	}
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeyE}})
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeyL}})
	if c.over != "" || c.session.Run.Fight.Round != round {
		t.Errorf("L should only have put it away, but %q is open in round %d", c.over, c.session.Run.Fight.Round)
	}
}
