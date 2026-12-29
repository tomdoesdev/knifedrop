package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

// controls drives the normal Update and Draw loop with scripted input so clicks
// use the zones the player actually sees, including their stacking order.
type controls struct {
	*app
	screen *ebiten.Image
}

func (c controls) combat() *combatScene { return c.scene.(*combatScene) }

func newControls(t *testing.T, bringing headless.Bringing) controls {
	t.Helper()
	return newBoard(t, bringing, oneFight("rats[debug_rat]"))
}

func newBoard(t *testing.T, bringing headless.Bringing, delve headless.DelveSetup) controls {
	t.Helper()
	a := newTestApp(t)
	s, err := session.New(a.catalog, a.dir, headless.RunSetup{Seed: 1, Bringing: bringing, Delve: delve})
	check.NoError(t, err)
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
	check.NoError(t, c.Update())
	c.Draw(c.screen)
	if c.trouble != "" {
		t.Fatal(c.trouble)
	}
}

// button finds the centre of a visible control and checks whether it accepts clicks.
func (c controls) button(t *testing.T, id string, enabled bool) (float64, float64) {
	t.Helper()
	z := c.ptr.named(id)
	check.FatalIf(t, z == nil || (z.do != nil) != enabled, "expected control %q with enabled=%t, got %+v", id, enabled, z)
	return z.x + z.w/2, z.y + z.h/2
}

func (c controls) click(t *testing.T, id string) {
	t.Helper()
	x, y := c.button(t, id, true)
	c.frame(t, input{x: x, y: y, pressed: true})
	c.frame(t, input{x: x, y: y, released: true})
}

// camping is having just reached a camp, with nothing on the way but somewhere to rest.
func camping(t *testing.T, bringing headless.Bringing, then ...string) controls {
	t.Helper()
	delve := oneFight("quiet_corner")
	delve.Path = append([]string{"debug_camp"}, then...)
	c := newBoard(t, bringing, delve)
	c.commitFight(t)
	c.finish(t)
	for range 4 {
		c.now += 2 * lookRound
		c.script.manual = false
		c.scene.tick()
		c.finish(t)
	}
	c.script.manual = true
	c.frame(t, input{})
	return c
}

// visiting is somewhere on the map that has something for you.
func visiting(t *testing.T, bringing headless.Bringing, stop string) controls {
	t.Helper()
	c := camping(t, bringing, stop)
	c.click(t, "go")
	c.finish(t)
	c.frame(t, input{})
	c.click(t, "cave2")
	c.finish(t)
	c.frame(t, input{})
	return c
}

// A fragment only goes in a card once you've said which, and then said yes.
func TestImbuingACard(t *testing.T) {
	c := newControls(t, headless.Bringing{Class: "debug_first", ImbueSlots: 1, Fragments: []sim.FragmentID{"debug_steadying"}, Deck: []sim.CardID{"debug_hit", "debug_hit"}})
	c.frame(t, input{})
	c.click(t, "own")
	c.click(t, "fragment0")
	own := c.session.Run.Cards
	c.click(t, fmt.Sprintf("own%d", own[1].Num))
	check.FatalIf(t, len(c.session.Run.Fragments) != 1, "choosing a card used the fragment")
	c.click(t, "imbue")
	c.settle(t)
	r := c.session.Run
	check.FatalIf(t, len(r.Fragments) != 0 || r.Cards[0].Fragment != "" || r.Cards[1].Fragment != "debug_steadying", "the wrong card has it: %+v", r.Cards)
}

// A camp shows what a card would turn into, and only takes your memories once you say so.
func TestAddingAStarAtACamp(t *testing.T) {
	c := camping(t, headless.Bringing{Deck: []sim.CardID{"debug_star_hit", "debug_star_hit"}, Memories: 9})
	r := c.session.Run
	c.click(t, "offer1")
	c.click(t, fmt.Sprintf("own%d", r.Cards[1].Num))
	c.click(t, "cancel")
	check.FatalIf(t, r.Memories != 9, "cancelling cost something")
	c.click(t, "offer1")
	c.click(t, fmt.Sprintf("own%d", r.Cards[1].Num))
	c.click(t, "confirm")
	c.settle(t)
	check.FatalIf(t, r.Memories != 4 || r.Cards[0].Stars() != 1 || r.Cards[1].Stars() != 2, "the wrong card has it, or it cost too much: %+v, %d memories", r.Cards, r.Memories)
	if c.where() != "map" {
		t.Errorf("you've used the camp, so it should be the map, and not %q", c.where())
	}
}

// You're shown every quiet stop as you reach it, even straight after you've walked away from another.
func TestReachingAMerchant(t *testing.T) {
	c := visiting(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}, Memories: 3}, "debug_market")
	if c.where() != "stop" {
		t.Fatalf("it's at %q, and not at the merchant", c.where())
	}
	i := slices.IndexFunc(c.view.Row.Visit.Offers, func(o player.Offer) bool { return o.Name == "Debug Imbue Slot" })
	c.click(t, fmt.Sprintf("offer%d", i))
	c.settle(t)
	if r := c.session.Run; r.ImbueSlots != 1 || r.Memories != 0 {
		t.Fatalf("got %d slots and %d memories", r.ImbueSlots, r.Memories)
	}
	c.button(t, fmt.Sprintf("offer%d", i), false)
	c.click(t, "go")
	c.settle(t)
	if c.where() != "map" {
		t.Errorf("it's at %q, and not on the map", c.where())
	}
}

// Finding a fragment you could use takes you straight to your cards.
func TestChoosingAFragment(t *testing.T) {
	c := visiting(t, headless.Bringing{Class: "debug_first", Deck: []sim.CardID{"debug_hit"}, ImbueSlots: 1}, "debug_shrine")
	was := c.view.Row.FoundFragments
	if c.where() != "choose" || len(was) != 3 {
		t.Fatalf("it's at %q, with %d fragments", c.where(), len(was))
	}
	c.click(t, "reroll")
	c.settle(t)
	check.FatalIf(t, c.view.Row.Rerolls != 0 || c.ptr.named("reroll") != nil, "you can only ask for others once")
	want := c.view.Row.FoundFragments[1].ID
	c.click(t, "found1")
	c.settle(t)
	c.settle(t)
	own, ok := c.top().(*cardPanel)
	check.ErrorIf(t, !ok || own.heldFragment() == nil || own.heldFragment().ID != want, "expected to put %s in a card, got %T", want, c.top())
}

// endingTurn leaves an enemy animation playing over a disabled End Turn button.
func endingTurn(t *testing.T) controls {
	t.Helper()
	c := newControls(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}})
	c.commitFight(t)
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
	check.FatalIf(t, c.session.Run.Fight.Round != round+1, "a fresh click should end the turn")
}

// Moving after a skip over a card must not pick up its replacement for a drop.
func TestSkipDoesNotDragNextHand(t *testing.T) {
	c := endingTurn(t)
	x, y := c.button(t, cardZone(0), true)
	c.frame(t, input{x: x, y: y, pressed: true})
	x, y = c.button(t, rankID(0), true)
	c.frame(t, input{x: x, y: y})
	check.FatalIf(t, c.ptr.dragging || c.holding(), "moving the skip gesture picked up a card from the next turn")
	c.frame(t, input{x: x, y: y, released: true})
	check.FatalIf(t, c.next != nil, "dropping the skip gesture played a card")
}

// A gameplay shortcut during playback must not act on the unseen turn.
func TestKeyboardDuringPlayback(t *testing.T) {
	c := endingTurn(t)
	round := c.session.Run.Fight.Round
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeyE}})
	check.FatalIf(t, c.session.Run.Fight.Round != round || c.next == nil, "E should leave playback and the next turn alone")
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeySpace}})
	c.button(t, "end", true)
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeyE}})
	check.FatalIf(t, c.session.Run.Fight.Round != round+1, "E should end the turn after skipping")
}

func (c controls) at(t *testing.T, id string) input {
	t.Helper()
	z := c.ptr.named(id)
	check.FatalIf(t, z == nil, "there's no %q on the screen", id)
	return input{x: z.x + z.w/2, y: z.y + z.h/2}
}

func (c controls) key(t *testing.T, k ebiten.Key) {
	t.Helper()
	c.frame(t, input{x: c.ptr.x, y: c.ptr.y, keys: []ebiten.Key{k}})
}

func (c controls) settle(t *testing.T) {
	t.Helper()
	c.finish(t)
	c.frame(t, input{x: c.ptr.x, y: c.ptr.y})
}

func oneFight(card string) headless.DelveSetup {
	return headless.DelveSetup{ID: "debug_dungeon", Shape: &sim.Board{Wide: 1, Floors: 1}, Row: []string{card}}
}

func (c controls) commitFight(t *testing.T) {
	t.Helper()
	c.do(sim.Command{Kind: sim.SelectSlot, Place: 1})
	c.finish(t)
	c.do(sim.Command{Kind: sim.CommitLine})
}

var twoRats = oneFight("rats[debug_rat+debug_rat]")

// Whoever you're shown hitting is who Enter hits, wherever the mouse was left.
func TestEnterHitsWhoYouSee(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}}, twoRats)
	c.commitFight(t)
	c.settle(t)
	first := c.session.Run.Fight.Enemies[0].Subject()

	c.frame(t, c.at(t, rankID(1)))
	c.key(t, ebiten.Key1)
	if c.combat().aimedAt() != 1 {
		t.Fatalf("aiming at %v, and not whoever the mouse is over", c.combat().aimedAt())
	}
	c.key(t, ebiten.KeyArrowLeft)
	if _, aimed := c.combat().aimingAt(1); aimed || c.combat().aimedAt() != 0 {
		t.Fatal("the arrow keys should win over a mouse that hasn't moved")
	}
	c.frame(t, c.at(t, rankID(1)))
	check.FatalIf(t, c.combat().aimedAt() != 1, "moving the mouse should aim again")
	c.frame(t, c.at(t, "you"))
	check.FatalIf(t, c.combat().aimedAt() != 1, "moving the mouse to something else shouldn't lose who you're aiming at")
	c.key(t, ebiten.KeyEnter)
	if left := c.session.Run.Fight.Enemies; len(left) != 1 || left[0].Subject() != first {
		t.Errorf("a hit kills a rat, and it should have been the second: %+v", left)
	}
}

// A keyword explains itself, and it's still part of its card.
func TestPointingAtAKeyword(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"debug_ethereal"}}, twoRats)
	c.commitFight(t)
	c.settle(t)
	card := c.at(t, cardZone(0))
	c.frame(t, card)
	c.frame(t, card)
	i := slices.IndexFunc(c.ptr.last, func(z zone) bool { return z.tag == sim.Ethereal })
	check.FatalIf(t, i < 0, "you can't point at its keyword")
	z := c.ptr.last[i]
	word := input{x: z.x + z.w/2, y: z.y + z.h/2}
	c.frame(t, word)
	if tip := c.ptr.pointedAt().tip(); !c.combat().raised(0) || tip.title != "Ethereal" || tip.rows[0].text != sentence(sim.Ethereal.Explain()) {
		t.Errorf("raised: %t, and it says %+v", c.combat().raised(0), tip)
	}
	c.frame(t, input{x: word.x, y: word.y, pressed: true})
	c.frame(t, input{x: word.x, y: word.y - 40})
	c.frame(t, input{x: word.x, y: word.y - 40})
	if !c.combat().dragged(0) || slices.ContainsFunc(c.ptr.last, func(z zone) bool { return z.tag != "" }) {
		t.Error("you should be able to drag the card by its keyword, and then it shouldn't get in the way")
	}
}

// If you're not shown hitting anyone, Enter shows you first.
func TestEnterShowsYouFirst(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}}, twoRats)
	c.commitFight(t)
	c.settle(t)
	c.click(t, cardZone(0))
	check.FatalIf(t, c.combat().aimedAt() != -1, "the mouse isn't over anyone")
	c.key(t, ebiten.KeyEnter)
	check.FatalIf(t, c.next != nil || c.combat().aimedAt() != 0, "Enter should aim at the first one, and not hit them yet")
	c.key(t, ebiten.KeyEnter)
	check.ErrorIf(t, c.next == nil, "now it should hit them")
}

// A run that goes wrong as it's played back can't be carried on with, so it's never opened.
func TestABrokenReplayIsNotOpened(t *testing.T) {
	a := newTestApp(t)
	name := a.path("broken.jsonl")
	check.NoError(t, os.WriteFile(name, []byte(`{"start":{"seed":7}}`+"\n"+`{"open":true}`), 0o644))
	if err := a.replay(name); err == nil || a.session != nil {
		t.Errorf("got %v, want it to say what went wrong, and not start", err)
	}
}

// If a save fails, the screen still shows what you did, and says so.
func TestAFailedSaveStillShows(t *testing.T) {
	a := newTestApp(t)
	s, err := session.Start(a.catalog, a.dir, 7, headless.Choice{Adventurer: "debug_marta"})
	check.NoError(t, err)
	a.enter(s)
	if err := os.Mkdir(a.path("save.json.new"), 0o755); err != nil { // so it can't be written
		t.Fatal(err)
	}
	a.do(player.Look(s.Run).Choices[0].Command)
	a.finish(t)
	a.checkView(t)
	check.ErrorIf(t, a.trouble == "", "you should know it might not be saved")
	if err := a.close(); err != nil {
		t.Error(err)
	}
}

// readingTheLog opens it after a long fight, so there's more than you can see at once.
func readingTheLog(t *testing.T) controls {
	t.Helper()
	c := newControls(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}})
	c.commitFight(t)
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
	rows := c.history.logRows()
	hidden := len(rows) - logRows
	check.FatalIf(t, hidden <= logWheel, "there should be more above, but there are only %d lines", hidden)
	for _, turn := range []struct {
		by   float64
		want int
	}{{0, 0}, {1, logWheel}, {1000, hidden}, {-1000, 0}} {
		c.frame(t, input{scroll: turn.by})
		check.ErrorIf(t, &c.history.logRows()[0] != &rows[0], "scrolling rebuilt the log")
		check.ErrorIf(t, c.history.turned != turn.want, "after turning the wheel by %v, it's %d lines back, and not %d", turn.by, c.history.turned, turn.want)
	}
}

// Reading the log never does anything to the fight.
func TestPuttingTheLogAway(t *testing.T) {
	c := readingTheLog(t)
	round := c.view.Round
	c.frame(t, input{scroll: 1})
	c.click(t, "logtab1")
	if !c.history.did || c.history.turned != 0 {
		t.Errorf("it should be at the end of what you did: %+v", c.history)
	}
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeyE}})
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeyL}})
	check.ErrorIf(t, c.top() != nil || c.session.Run.Fight.Round != round, "L should only have put it away, but %T is open in round %d", c.top(), c.session.Run.Fight.Round)
}

// Exercise the actual overlay buttons, including cancel and the second quick
// slot. A preview must never spend the charge of the first item by accident.
func TestPreparingAndActivatingGear(t *testing.T) {
	c := newControls(t, headless.Bringing{Adventurer: "debug_pip", Deck: []sim.CardID{"debug_boots", "debug_sword", "debug_shield"}, Equipped: []sim.CardID{"debug_bell"}})
	c.frame(t, input{})
	c.click(t, "gear")
	c.click(t, "off0")
	c.settle(t)
	c.click(t, "equip0")
	c.settle(t)
	c.click(t, "equip0")
	c.settle(t)
	c.click(t, "done")
	c.commitFight(t)
	c.settle(t)
	c.click(t, "gear1")
	c.button(t, "grant", false)
	c.click(t, "cancelGear")
	check.FatalIf(t, c.view.UsedItem, "the preview used the item")
	c.click(t, "gear1")
	c.click(t, "activate")
	c.settle(t)
	check.FatalIf(t, !c.view.UsedItem || c.view.Equipped[1].Uses != 0, "expected one bonus card from the second slot")
	c.key(t, ebiten.Key1)
	c.settle(t)
	if got := c.session.Run.Fight; len(got.Equipped) != 3 || got.Equipped[2].ID != "debug_shield" || len(got.Loadout()) != 2 {
		t.Fatal("playing equipment changed what you start with")
	}
}

// Without a free slot, there's nothing to click, and the pack says why.
func TestNoSlotsToFill(t *testing.T) {
	c := newControls(t, headless.Bringing{Adventurer: "debug_marta", Deck: []sim.CardID{"debug_shield"}})
	c.frame(t, input{})
	c.click(t, "gear")
	if z := c.ptr.named("equip0"); z == nil || z.do != nil {
		t.Fatal("equipped something without a slot for it")
	}
}

// The fifth slot used to sit beneath the first card in a five-card hand.
// Exercise the actual click zones so a card cannot silently intercept the click.
func TestPipCanReachLastSlot(t *testing.T) {
	c := newControls(t, headless.Bringing{Adventurer: "debug_pip", Deck: []sim.CardID{"debug_block", "debug_block", "debug_block", "debug_block", "debug_block", "debug_block"}, Equipped: []sim.CardID{"debug_boots", "debug_hook", "debug_bell", "debug_sword", "debug_shield"}})
	c.commitFight(t)
	c.settle(t)
	c.click(t, "gear4")
	c.settle(t)
	check.FatalIf(t, c.view.Block != 5 || c.view.Equipped[4].Uses != 1, "fifth slot is obscured by the hand")
}

// Merge from the map, then swap what's left at a merchant.
func TestMergingAndSwapping(t *testing.T) {
	c := visiting(t, headless.Bringing{Deck: []sim.CardID{"debug_hit", "debug_shield", "debug_shield", "debug_shield", "debug_hook", "debug_hook", "debug_hook"}}, "debug_market")
	check.FatalIf(t, !c.view.CanMerge, "you should be able to merge something")
	c.click(t, "gear")
	c.click(t, "merge_equip0")
	c.settle(t)
	if got := c.session.Run.Cards[1]; got.ID != "debug_shield" || got.Stars() != 2 {
		t.Fatalf("got %+v", got)
	}
	check.FatalIf(t, c.ptr.named("merge_equip0") != nil, "there's nothing left to merge")
	c.click(t, "done")
	c.swapFor(t, "debug_hook")
}

// swapFor gives 2 spares of a piece for the first thing you could swap them for.
func (c controls) swapFor(t *testing.T, spare sim.CardID) {
	t.Helper()
	i := slices.IndexFunc(c.view.Row.Visit.Offers, func(o player.Offer) bool { return o.CanSwap })
	check.FatalIf(t, i < 0, "you should be able to swap for something")
	want := c.view.Row.Visit.Offers[i].Card.ID
	c.click(t, fmt.Sprintf("swap%d", i))
	c.click(t, "spare0")
	check.ErrorIf(t, !c.holding(), "the first spare should be held until the trade is confirmed")
	check.FatalIf(t, c.ptr.named("confirm") != nil, "1 spare isn't enough")
	c.click(t, "spare1")
	c.click(t, "confirm")
	c.settle(t)
	if r := c.session.Run; r.SparesOf(spare) != 0 || r.Memories != 0 || !slices.ContainsFunc(r.Cards, func(c sim.Card) bool { return c.ID == want }) {
		t.Fatalf("swapping for %s left you with %v and %v", want, r.Cards, r.Spares)
	}
}

// A modal can open a second modal. Back restores each exact instance,
// and no covered control can spend a card or end the turn.
func TestBackRestoresPanels(t *testing.T) {
	c := newControls(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}})
	c.commitFight(t)
	c.settle(t)
	fight, round := c.combat(), c.view.Round
	c.key(t, ebiten.KeyD)
	deck := c.top()
	c.click(t, "menu")
	settings := c.top()
	c.click(t, "every")
	check.FatalIf(t, len(c.panels) != 3 || c.ptr.named("leave") != nil, "the symbol page must mask settings")
	c.key(t, ebiten.KeyE)
	for _, want := range []overlay{settings, deck, nil} {
		c.key(t, ebiten.KeyEscape)
		check.FatalIf(t, c.top() != want, "returned to %T, want %T", c.top(), want)
	}
	check.ErrorIf(t, c.scene != fight || c.next != nil || c.session.Run.Fight.Round != round, "the fight changed under a panel")
}

// A slow frame can contain several updates. Closing a panel before the
// next redraw must retire all callbacks to that panel.
func TestCloseBeforeRedraw(t *testing.T) {
	a := newTestApp(t)
	a.openSettings()
	a.zone(zone{id: "leave", do: func() { t.Fatal("received a stale click") }})
	a.back()
	a.press1("leave")
}

// A scripted command can complete behind a menu. Keep the global panel,
// but never expose a dialog targeting the room that was just left.
func TestLeavingARoomClosesItsDialogs(t *testing.T) {
	c := newControls(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}})
	c.frame(t, input{})
	c.click(t, "gear")
	c.openSettings()
	settings := c.top()
	c.commitFight(t)
	c.settle(t)
	check.FatalIf(t, c.top() != settings || !c.fighting(), "lost settings during the transition")
	c.back()
	check.ErrorIf(t, c.top() != nil, "still showing %T from the stairs", c.top())
}

// Starting a second trial must not keep selections bound to the first
// session, even if both happen to have matching card numbers.
func TestLeavingARunRetiresItsControls(t *testing.T) {
	a := newTestApp(t)
	c := opensTests(t, a)
	c.debug.about = 5
	c.openLog()
	c.wakeAt(c.title())
	check.ErrorIf(t, c.session != nil || c.debug != nil || c.history != nil || c.runControls != nil, "still holding the old run")
	check.ErrorIf(t, c.top() != nil || len(c.ptr.last) != 0, "old controls survived the restart")
}

// A command can change legal routes in place. Neither the old callback
// nor the old path highlight may survive the new view before a redraw.
func TestVisibleViewRetiresOldLayoutAndInput(t *testing.T) {
	a := runUI{}
	v := player.View{Row: &player.Row{}, Deck: []player.DeckCard{{Count: 3}}, Choices: []player.Choice{{Command: sim.Command{Kind: sim.TakePath, Num: 1}}}}
	a.present(v)
	g := a.chart(0)
	check.FatalIf(t, g.paths[1] == nil || a.hud.deck != "3", "missing route or deck total")
	a.zone(zone{id: "go", do: func() { t.Fatal("stale action") }})
	v.Choices, v.Deck = nil, nil
	a.present(v)
	a.press1("go")
	check.ErrorIf(t, a.chart(0).paths[1] != nil || a.hud.deck != "0", "old layout survived its view")
	check.ErrorIf(t, a.chart(90).down <= g.down, "the chart did not resize")
}

// Choosing the upgraded card must leave the other copy selectable. Drive
// both buttons to verify that the same numbers reach the resolver in order.
func TestFindSeparatesUpgrades(t *testing.T) {
	a := scriptedFight(t, `"hand":["debug_well_rested"],"draw":["debug_star_hit","debug_star_hit"],"grown":[{"card":"debug_star_hit","upgrades":2}],"enemies":[{"id":"debug_rat","at":"r1"}]`)
	a.w, a.h = wide, high
	a.script = &script{manual: true}
	c := controls{a, ebiten.NewImage(wide, high)}
	c.settle(t)
	c.click(t, cardZone(0))
	c.click(t, "way0")
	c.click(t, "find1")
	c.button(t, "find1", false)
	c.click(t, "find0")
	c.settle(t)
	if h := c.view.Hand; len(h) != 2 || h[0].Stars != 3 || h[1].Stars != 1 {
		t.Fatalf("found the wrong copies: %v", h)
	}
}

func TestLeaveRetriesCheckpoint(t *testing.T) {
	a := newTestApp(t)
	s, err := session.Start(a.catalog, a.dir, 7, headless.Choice{Adventurer: "debug_marta"})
	check.NoError(t, err)
	a.enter(s)
	temp := a.path("save.json.new")
	check.NoError(t, os.Mkdir(temp, 0755))
	a.do(player.Look(s.Run).Choices[0].Command)
	a.finish(t)
	// Compare the entire playable checkpoint. Two adjacent positions
	// can have the same number of available moves.
	want := savedPosition(t, s.Run)
	a.openSettings()
	a.top().(*settingsPanel).leave()
	if _, ok := a.top().(*saveFailure); !ok || a.session == nil {
		t.Fatal("left while unsaved")
	}
	a.pop()
	check.NoError(t, os.Remove(temp))
	a.top().(*settingsPanel).leave()
	a.finish(t)
	resumed, err := session.Continue(a.catalog, a.dir)
	check.NoError(t, err)
	defer func() { check.NoError(t, resumed.Close()) }()
	if s.Unsaved() || savedPosition(t, resumed.Run) != want {
		t.Fatal("last move missing")
	}
}

func savedPosition(t *testing.T, run *sim.Run) string {
	t.Helper()
	save, err := run.Save()
	check.NoError(t, err)
	b, err := json.Marshal(save)
	check.NoError(t, err)
	return string(b)
}
