package main

import (
	"strings"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Seed seven offers two ones. Only the marked one kills the warrior,
// so swapping equal values must invalidate both sides of the prediction.
func TestQuickPlayAndManualOverride(t *testing.T) {
	a := openingHand(t)
	b := a.view.Combat
	card, target := b.Hand[0].ID, b.Foes[0].ID
	plain, ember := b.Rolls[0].ID, b.Rolls[3].ID
	a.click(zone{kind: "card", id: card})
	assertJab(t, a, target, plain, false, 14)
	a.release(zone{kind: "die", id: ember}, zone{kind: "card", id: card})
	assertJab(t, a, target, ember, true, 7)
	a.in = input{x: 564, y: 750}
	a.click(zone{kind: "card", id: card})
	if a.canAim() || a.aim.holds(ember) {
		t.Fatal("taking the die back left the attack ready")
	}
	a.click(zone{kind: "die", id: plain})
	assertJab(t, a, target, plain, false, 14)
	a.cancel()
	if a.aim != (selection{}) || a.run.View().Combat.Foes[0].HP != b.Foes[0].HP {
		t.Fatal("cancelling the selection committed a hit or kept a die")
	}
}

func openingHand(t *testing.T) *app {
	t.Helper()
	a := sandboxGame(t)
	a.newRun()
	a.useRoom(a.view.Stacks[1].ID)
	a.skip()
	return a
}

func assertJab(t *testing.T, a *app, target, roll engine.ID, kill bool, incoming int) {
	t.Helper()
	cmd, ok := a.combat().payment(a.aim, target)
	if !ok || cmd.Roll != roll {
		t.Fatal("wrong suggested payment", cmd)
	}
	f := a.forecast(cmd)
	if f.Kill != kill || f.Incoming != incoming || f.Uncertain || f.UnknownTarget {
		t.Fatal("forecast out of sync", f)
	}
}

// A card dragged directly to the enemy must use the same marked die
// as its hover preview, even when auto-payment would save that die.
func TestDragCardRespectsTrayChoice(t *testing.T) {
	a := openingHand(t)
	b := a.view.Combat
	a.click(zone{kind: "die", id: b.Rolls[3].ID})
	a.held = zone{kind: "card", id: b.Hand[0].ID}
	a.area("foe", b.Foes[0].ID, 600, 96, 200, 631)
	a.in = input{x: 700, y: 500, released: true}
	cmd, ok := a.considered()
	if !ok || cmd.Roll != b.Rolls[3].ID || !a.forecast(cmd).Kill {
		t.Fatal("drag lost the chosen roll", cmd)
	}
	a.handle()
	a.skip()
	if a.view.Combat.Foes[0].HP != 0 {
		t.Fatal("drag did not commit the preview")
	}
}

// Untargeted defence should commit with one click. Hover previews it
// without spending the die or reserving it on the hand.
func TestQuickBlock(t *testing.T) {
	a := openingHand(t)
	card := a.view.Combat.Hand[1]
	a.in = input{x: a.cardX(card.ID), y: 910}
	a.paymentAreas()
	cmd, ok := a.considered()
	if !ok || cmd.Roll != a.view.Combat.Rolls[0].ID || a.aim != (selection{}) {
		t.Fatal("unexpected preview", cmd, a.aim)
	}
	a.click(a.under())
	a.skip()
	if a.view.Combat.Block != card.Block || len(a.view.Combat.Rolls) != 3 {
		t.Fatal("block did not resolve with the suggested payment")
	}
}

// Exercise the real hit areas and compare the exact choice offered on hover
// with the one recorded after releasing the mouse.
func TestDragGuardOntoDie(t *testing.T) {
	t.Run("ordinary", func(t *testing.T) { dragGuard(t, false) })
	t.Run("during a cover", func(t *testing.T) { dragGuard(t, true) })
}

// A second card can be picked up while the first still awaits a die to cover.
func dragGuard(t *testing.T, covering bool) {
	t.Helper()
	h := handsOn(t, `{enemies={{id="warrior"}},deck={"paint","guard"},hand={"paint","guard"},faces={1,2,3,6},
		add={cards={paint={name="Paint",art="jab",cost="any",cover="wolf",block=1}}}}`)
	b := h.view.Combat
	guard, die := b.Hand[1].ID, b.Rolls[1].ID
	if covering {
		h.clickAt(h.cardX(b.Hand[0].ID), 910)
		check.FatalIf(t, !h.covering(), "expected a prompt to cover a die, got %+v", h.aim)
	}
	before := h.aim
	h.receive(input{x: h.cardX(guard), y: 910, pressed: true})
	h.handle()
	h.Draw(h.screen)
	if h.held.kind != "card" || h.held.id != guard {
		t.Fatal("did not pick up Guard", h.held)
	}
	x, y := h.find("die", die)
	h.receive(input{x: x, y: y})
	h.Draw(h.screen)
	c, ok := h.considered()
	check.FatalIf(t, !ok || c.Source != guard || c.Roll != die, "wrong drag preview %+v", c)
	check.ErrorIf(t, h.aim != before, "preview changed selection to %+v", h.aim)
	check.ErrorIf(t, h.forecast(c).Incoming != 0, "Guard should stop the whole hit")
	h.receive(input{x: x, y: y, released: true})
	h.handle()
	if got := h.run.Recording().Commands; len(got) != 1 || got[0] != c {
		t.Fatal("release disagrees with preview", got, c)
	}
}

// Both drag directions supply an explicit pair. A click on the same die
// instead finishes the existing cover. No rendering is needed to decide.
func TestCombatInputResolvesTheGesture(t *testing.T) {
	card, die := zone{kind: "card", id: 11}, zone{kind: "die", id: 2}
	a := combatInput{
		fight: &engine.Combat{
			Hand:  []engine.Card{{ID: 10, Cost: "any", Cover: "Wolf"}, {ID: 11, Cost: "any"}},
			Rolls: []engine.Roll{{ID: 1, Value: 1}, {ID: 2, Value: 2}},
		},
		choices: []engine.Command{
			{Action: "play", Source: 10, Roll: 1, Modify: 2},
			{Action: "play", Source: 11, Roll: 2},
		},
		aim: selection{card: 10, seats: [3]engine.ID{1}},
	}
	for _, pair := range [][2]zone{{card, die}, {die, card}} {
		if got := a.resolve(pair[0], pair[1], -1); got.command != a.choices[1] {
			t.Fatalf("drag %v gave %+v", pair, got)
		}
	}
	if got := a.resolve(die, die, -1); got.command != a.choices[0] {
		t.Fatal("click lost its cover", got)
	}
	if got := a.resolve(die, zone{kind: "foe", id: 5}, -1); got != (proposal{next: a.aim}) {
		t.Fatal("unsupported drag changed selection", got)
	}
	if got := a.resolve(zone{kind: "die", id: 1}, card, -1); !got.invalid || got.next != a.aim {
		t.Fatal("invalid payment changed selection", got)
	}
}

// A click that takes a die back must not advertise an automatic payment.
func TestRemoveSeatedDieHasNoPreview(t *testing.T) {
	a := combatInput{
		fight:   &engine.Combat{Hand: []engine.Card{{ID: 3, Cost: "any and any"}}, Rolls: []engine.Roll{{ID: 1, Value: 3}, {ID: 2, Value: 4}}},
		choices: []engine.Command{{Action: "play", Source: 3, Roll: 1, Extra: [2]engine.ID{2}}},
		aim:     selection{card: 3, seats: [3]engine.ID{1}},
	}
	card := zone{kind: "card", id: 3}
	remove, fill := a.resolve(card, card, 0), a.resolve(card, card, -1)
	check.ErrorIf(t, remove != (proposal{next: selection{card: 3}}), "removing a die proposed %+v", remove)
	check.ErrorIf(t, fill.command != a.choices[0], "card body proposed %+v", fill)
}

// Even a free card that covers a die still needs a separate decision about
// which one. A target cannot stand in for it.
func TestFreeCoverWaitsForADie(t *testing.T) {
	a := &app{}
	a.view.Combat = &engine.Combat{
		Hand:  []engine.Card{{ID: 10, Cost: "free", Cover: "Ember"}},
		Rolls: []engine.Roll{{ID: 1, Value: 3}, {ID: 2, Value: 3}},
	}
	a.choices = []engine.Command{
		{Action: "play", Source: 10, Modify: 1, Target: 9},
		{Action: "play", Source: 10, Modify: 2, Target: 9},
	}
	a.click(zone{kind: "card", id: 10})
	if !a.covering() || a.canAim() || a.panel != "" {
		t.Fatal("the card skipped the choice of die or opened a menu")
	}
	a.click(zone{kind: "die", id: 2})
	assertPayment(t, a, a.choices[1])
}

// Nobody should lose an enchant to a payment that they didn't choose.
func TestKeepsAnEnchantedDie(t *testing.T) {
	rolls := []engine.Roll{{ID: 1, Value: 3, Enchant: "Keen"}, {ID: 2, Value: 3}}
	c := engine.Cheapest(rolls, []engine.Command{{Roll: 1}, {Roll: 2}})
	if c.Roll != 2 {
		t.Fatalf("paid with die %d", c.Roll)
	}
}

// A die that you're holding pays last, whatever else it would save.
func TestKeepsAHeldDie(t *testing.T) {
	rolls := []engine.Roll{{ID: 1, Value: 1, Held: true}, {ID: 2, Value: 3, Enchant: "Keen"}, {ID: 3, Value: 3}}
	c := engine.Cheapest(rolls, []engine.Command{{Roll: 1}, {Roll: 2, Extra: [2]engine.ID{3}}})
	if c.Roll != 2 {
		t.Fatalf("paid with die %d", c.Roll)
	}
}

// Offer the more expensive pair first. The engine lists a payment in
// tray order, while the player may fill the right socket first.
func TestTwoSockets(t *testing.T) {
	a := &app{}
	a.view.Combat = &engine.Combat{
		Hand:  []engine.Card{{ID: 10, Cost: "any and any"}},
		Rolls: []engine.Roll{{ID: 1, Value: 5}, {ID: 2, Value: 1, MarkID: "wolf"}, {ID: 3, Value: 1}, {ID: 4, Value: 2}},
	}
	a.choices = []engine.Command{
		{Action: "play", Source: 10, Roll: 1, Extra: [2]engine.ID{3}, Target: 9},
		{Action: "play", Source: 10, Roll: 2, Extra: [2]engine.ID{4}, Target: 9},
		{Action: "play", Source: 10, Roll: 3, Extra: [2]engine.ID{4}, Target: 9},
	}
	a.click(zone{kind: "card", id: 10})
	if a.aim.seats != [3]engine.ID{3, 4} {
		t.Fatal("expected cheapest legal unmarked pair", a.aim)
	}
	a.cancel()
	a.in = input{x: 1016, y: 750}
	a.release(zone{kind: "die", id: 1}, zone{kind: "card", id: 10})
	if a.aim.seats != [3]engine.ID{0, 1} || a.canAim() || a.panel != "" {
		t.Fatal("first die skipped the second socket or opened a menu", a.aim)
	}
	if _, ok := a.combat().place(10, 1, 0); ok {
		t.Fatal("one physical die paid twice")
	}
	a.in = input{x: 987, y: 900}
	a.click(zone{kind: "card", id: 10})
	if a.aim.seats != [3]engine.ID{3, 1} || !a.canAim() {
		t.Fatal("quick fill displaced manual payment", a.aim)
	}
	assertPayment(t, a, a.choices[0])
	a.in = input{x: 1016, y: 750}
	a.release(zone{kind: "die", id: 4}, zone{kind: "card", id: 10})
	assertPayment(t, a, a.choices[2])
}

// Tabbing during a drop must not turn a specific socket into a click
// on the card body. Keyboard activation by itself ignores the cursor.
func TestSocketWithKeyboardFocus(t *testing.T) {
	a := &app{}
	a.view.Combat = &engine.Combat{
		Hand:  []engine.Card{{ID: 10, Cost: "any and any"}},
		Rolls: []engine.Roll{{ID: 1, Value: 5}, {ID: 2, Value: 3}},
	}
	a.choices = []engine.Command{{Action: "play", Source: 10, Roll: 1, Extra: [2]engine.ID{2}, Target: 9}}
	a.fan.at = map[engine.ID]cardPose{10: a.pose(10)}
	a.area("card", 10, 0, 0, 0, 0)
	a.in = input{x: 1016, y: 750}
	a.nav = zone{kind: "card", id: 10}
	a.held = zone{kind: "die", id: 1}
	check.FatalIf(t, a.under().kind != "card" || a.socketAt(10) != 1, "pointer missed the second socket")
	a.in.released = true
	a.handle()
	check.ErrorIf(t, a.aim.seats != [3]engine.ID{0, 1}, "drop missed the second socket: %+v", a.aim)
	a.in.released = false
	a.click(a.nav)
	check.ErrorIf(t, a.aim.seats != [3]engine.ID{2, 1}, "keyboard activation used the pointer: %+v", a.aim)
}

// Check the exact command that will be committed, including both roll IDs.
func assertPayment(t *testing.T, a *app, want engine.Command) {
	t.Helper()
	if cmd, ok := a.combat().payment(a.aim, want.Target); !ok || cmd != want {
		t.Fatalf("got payment %+v, want %+v", cmd, want)
	}
}

// A flexible socket cannot take the only five needed elsewhere. The
// marked three belongs in the middle even though it is last in the tray.
func TestMixedSockets(t *testing.T) {
	a := &app{}
	a.view.Combat = &engine.Combat{
		Hand:  []engine.Card{{ID: 10, Cost: "any and mark:ember and 5"}},
		Rolls: []engine.Roll{{ID: 1, Value: 5}, {ID: 2, Value: 2}, {ID: 3, Value: 3, MarkID: "ember"}},
	}
	a.choices = []engine.Command{{Action: "play", Source: 10, Roll: 1, Extra: [2]engine.ID{2, 3}, Target: 9}}
	if _, ok := a.combat().place(10, 1, 1); ok {
		t.Fatal("unmarked five accepted by the marked socket")
	}
	a.release(zone{kind: "die", id: 1}, zone{kind: "card", id: 10})
	a.release(zone{kind: "die", id: 2}, zone{kind: "card", id: 10})
	a.release(zone{kind: "die", id: 3}, zone{kind: "card", id: 10})
	if a.aim.seats != [3]engine.ID{2, 3, 1} || !a.canAim() {
		t.Fatal("could not arrange legal rolls", a.aim)
	}
}

func TestChargeAlwaysRequiresManualPayment(t *testing.T) {
	a := &app{}
	a.view.Combat = &engine.Combat{
		Hand:  []engine.Card{{ID: 10, Cost: "charge:8", Charged: 5}},
		Rolls: []engine.Roll{{ID: 1, Value: 2}, {ID: 2, Value: 3}},
	}
	a.choices = []engine.Command{
		{Action: "charge", Source: 10, Roll: 1},
		{Action: "play", Source: 10, Roll: 2, Target: 9},
	}
	a.click(zone{kind: "card", id: 10})
	if a.aim != (selection{card: 10}) || a.canAim() {
		t.Fatal("charge selected a contribution", a.aim)
	}
	a.click(zone{kind: "die", id: 2})
	if !a.canAim() || !a.aim.holds(2) {
		t.Fatal("manual final contribution was ignored")
	}
}

// Use the same hit zones as the game, including the card's upward
// motion on hover. Only a marked detail should explain itself.
func TestContextualCombatHelp(t *testing.T) {
	a := openingHand(t)
	for _, tc := range []struct {
		x, y float64
		want string
	}{
		{58, 695, ""}, {306, 695, ""}, {306, 728, "Ember"},
		{580, 910, ""}, {564, 750, "1 to 6"}, {564, 807, ""},
		{553, 944, ""}, {608, 944, "+5 damage"},
	} {
		a.now += 350 // Let each hover settle before checking its text.
		a.in = input{x: tc.x, y: tc.y}
		a.zones = nil
		a.paymentAreas()
		z := a.under()
		got := a.detail(z)
		if z.kind == "" || !strings.Contains(got, tc.want) || (tc.want == "" && got != "") {
			t.Errorf("at %v,%v over %s: got %q, want %q", tc.x, tc.y, z.kind, got, tc.want)
		}
	}
}

// A pair fills itself, and the die that breaks it moves to the open socket.
func TestPair(t *testing.T) {
	a := &app{}
	a.view.Combat = &engine.Combat{
		Hand:  []engine.Card{{ID: 10, Cost: "match:2 and any"}},
		Rolls: []engine.Roll{{ID: 1, Value: 4}, {ID: 2, Value: 2}, {ID: 3, Value: 4}},
	}
	a.choices = []engine.Command{{Action: "play", Source: 10, Roll: 1, Extra: [2]engine.ID{2, 3}, Target: 9}}
	for _, order := range [][3]engine.ID{{1, 2, 3}, {2, 1, 3}, {3, 1, 2}} {
		a.aim = selection{}
		for _, id := range order {
			a.release(zone{kind: "die", id: id}, zone{kind: "card", id: 10})
		}
		paired(t, a)
	}
	a.aim = a.combat().quick(10)
	paired(t, a)
	slots := engine.Sockets(a.view.Combat.Hand[0])
	if a.combat().fits(slots, [3]engine.ID{1, 2, 0}) || !a.combat().fits(slots, [3]engine.ID{1, 0, 2}) {
		t.Fatal("a four and a two are not a pair")
	}
}

// A new number starts a new pair, unless the die could be for another socket.
func TestChangePair(t *testing.T) {
	a := &app{}
	a.view.Combat = &engine.Combat{
		Hand:  []engine.Card{{ID: 10, Cost: "match:2"}, {ID: 11, Cost: "any and any"}, {ID: 12, Cost: "match:2 and any"}},
		Rolls: []engine.Roll{{ID: 1, Value: 4}, {ID: 2, Value: 4}, {ID: 3, Value: 5}, {ID: 4, Value: 5}, {ID: 5, Value: 6}},
	}
	for _, pair := range [][2]engine.ID{{1, 2}, {3, 4}} {
		a.choices = append(a.choices, engine.Command{Action: "play", Source: 10, Roll: pair[0], Extra: [2]engine.ID{pair[1]}, Target: 9},
			engine.Command{Action: "play", Source: 12, Roll: pair[0], Extra: [2]engine.ID{pair[1], 5}, Target: 9})
	}
	a.choices = append(a.choices, engine.Command{Action: "play", Source: 11, Roll: 1, Extra: [2]engine.ID{2}, Target: 9}, engine.Command{Action: "play", Source: 11, Roll: 3, Extra: [2]engine.ID{4}, Target: 9})
	for _, tc := range []struct {
		card, roll engine.ID
		slot       int
		seats      [3]engine.ID
		ok         bool
	}{
		{10, 3, -1, [3]engine.ID{3}, true}, {10, 3, 1, [3]engine.ID{0, 3}, true}, {10, 5, -1, [3]engine.ID{1, 2}, false},
		{11, 3, -1, [3]engine.ID{1, 2}, false},
		{12, 3, 0, [3]engine.ID{3}, true}, {12, 3, -1, [3]engine.ID{1, 2}, false},
	} {
		a.aim = selection{card: tc.card, seats: [3]engine.ID{1, 2}}
		got, ok := a.combat().place(tc.card, tc.roll, tc.slot)
		if ok != tc.ok || got.seats != tc.seats {
			t.Errorf("%+v: got %v %t", tc, got.seats, ok)
		}
	}
}

func paired(t *testing.T, a *app) {
	t.Helper()
	if a.aim.seats[2] != 2 || !a.canAim() {
		t.Fatal("the pair is apart", a.aim)
	}
}

// Only a hit that was blocked sounds blocked.
func TestBlockedHits(t *testing.T) {
	for _, tc := range []struct {
		event engine.Event
		want  bool
	}{
		{engine.Event{Kind: "hurt", Parts: []engine.Part{{Reason: "strike", Amount: 7}, {Reason: "block", Amount: -7}}}, true},
		{engine.Event{Kind: "hit", Parts: []engine.Part{{Reason: "attack", Amount: 7}, {Reason: "lasting block", Amount: -7}}}, true},
		{engine.Event{Kind: "hurt", Amount: 2, Parts: []engine.Part{{Reason: "strike", Amount: 7}, {Reason: "block", Amount: -5}}}, false},
		{engine.Event{Kind: "hit"}, false},
		{engine.Event{Kind: "block"}, false},
	} {
		if blocked(tc.event) != tc.want {
			t.Errorf("%+v", tc.event)
		}
	}
}
