package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Convert a printed point back into stage coordinates independently of
// the inverse hit test. Both sockets must track a moving physical copy.
func facePoint(v cardPose, x, y float64) input {
	s, c := math.Sincos(v.tilt * math.Pi / 180)
	return input{x: v.x + v.scale*((x-110)*c-y*s), y: v.y + v.scale*((x-110)*s+y*c)}
}

func trialHand(n int) *screens {
	hand := make([]engine.Card, n)
	for i := range hand {
		hand[i] = engine.Card{ID: engine.ID(i + 1), Cost: "any and any", Name: "Pair"}
	}
	a := &screens{}
	a.view.Combat = &engine.Combat{Hand: hand}
	return a
}

// Ten copies stress the drawing code only. This does not change the
// number of cards that the rules let a player draw.
func TestFanCoversBothEdges(t *testing.T) {
	for n := 2; n <= 10; n++ {
		for i := 0; i < n; i++ {
			checkFanEdges(t, n, i)
		}
	}
}

func checkFanEdges(t *testing.T, n, i int) {
	t.Helper()
	top := fanCard(i, n, i)
	if top.x-raisedHalf < 410 || top.x+raisedHalf > 1554 || top.y+281*top.scale > high-bottomMargin+1 {
		t.Fatalf("lift outside tray: %d/%d", i, n)
	}
	checkNeighbours(t, top, n, i)
}

// Check each adjoining stack edge, including when only one neighbour exists.
func checkNeighbours(t *testing.T, top cardPose, n, i int) {
	t.Helper()
	for _, side := range []int{-1, 1} {
		j := i + side
		if j < 0 || j >= n {
			continue
		}
		v := fanCard(j, n, i)
		if !v.contains(top.x+float64(side)*(raisedHalf-4), 920) {
			t.Fatalf("gap beside %d/%d on side %d", i, n, side)
		}
		checkExposedCosts(t, v, top, n, j)
	}
}

func checkExposedCosts(t *testing.T, v, top cardPose, n, j int) {
	t.Helper()
	for k := range 2 {
		seat := v.socket(k, 2)
		at := facePoint(v, seat.x, seat.y+17*seat.scale)
		if top.contains(at.x, at.y) {
			t.Fatalf("hidden socket %d on neighbour %d/%d", k, j, n)
		}
	}
}

// The first card should lift, remain under the pointer and let the player
// reach either socket. Leaving it returns focus to the chosen copy.
func TestFanPointerAndSelection(t *testing.T) {
	a := trialHand(5)
	a.in = input{x: 453, y: 875}
	a.aim = selection{card: 3, seats: [3]engine.ID{11, 12}}
	for range 24 {
		a.now += frame
		a.zones = nil
		a.handAreas()
		if z := a.under(); z.kind != "card" || z.id != 1 {
			t.Fatal("outer card lost hover", z)
		}
		checkMovingSockets(t, a)
	}
	a.in = input{x: 710, y: 400}
	a.handAreas()
	if a.fan.top != 3 || a.aim.seats != [3]engine.ID{11, 12} {
		t.Fatal("lost reservation", a.aim)
	}
}

func checkMovingSockets(t *testing.T, a *screens) {
	t.Helper()
	prev := a.in
	v := a.fan.at[1]
	for k := range 2 {
		seat := v.socket(k, 2)
		a.in = facePoint(v, seat.x, seat.y+17*seat.scale)
		if a.under().id != 1 || a.socketAt(1) != k {
			t.Fatalf("missed moving socket %d at %+v", k, v)
		}
	}
	a.in = prev
}

// Only the main stat moves into the coloured band, even on a mixed card.
func TestHandDetails(t *testing.T) {
	c := engine.Card{Damage: 7, Block: 4, Bonus: 3, Mark: "Spark", Interrupt: true, Dispel: true, Effects: []string{"Special"}}
	want := []string{"Block 4", "+3 with Spark", "Interrupt cast", "Dispel guard", "Special"}
	desc := handLines(c)
	if b := bandFor(c); b.value != 7 || b.symbol != "damage" || !slices.Equal(desc.Lines, want) || desc.BonusLine != 1 {
		t.Fatal(b, desc)
	}
	if b := bandFor(engine.Card{Block: 8}); b.value != 8 || b.symbol != "block" {
		t.Fatal(b)
	}
	if b := bandFor(engine.Card{Delay: 1}); b.symbol == "block" {
		t.Fatal("utility shown as block")
	}
}

// The same physical roll belongs on only one card, even for duplicate
// copies, and stays in the socket selected by the player.
func TestReservedRolls(t *testing.T) {
	a := openingHand(t)
	first := a.view.Combat.Hand[0].ID
	die := a.view.Combat.Rolls[3]
	a.aim = selection{card: first, seats: [3]engine.ID{0, die.ID}}
	if seats := a.reservedRolls(first); seats[0].ID != 0 || seats[1].ID != die.ID || seats[1].MarkID != die.MarkID {
		t.Fatalf("moved or changed the reserved die: %v", seats)
	}
	if other := a.reservedRolls(a.view.Combat.Hand[1].ID); other[1].ID != 0 {
		t.Fatal("a second card borrowed the reservation")
	}
}

const longRule = "Every 2nd time, once a fight · Roll 1 extra die for this fight if you paid with Ember"

// Long rules go onto more rows, and never off the card.
func TestLongCardText(t *testing.T) {
	a := openingHand(t)
	for name, c := range map[string]engine.Card{
		"none":  {},
		"short": {Effects: []string{"Draw 1 card"}, EffectSigns: []string{"draw"}},
		"long":  {Effects: []string{longRule}, EffectSigns: []string{"die"}},
		"all":   {Damage: 5, Bonus: 3, Mark: "Ember", Interrupt: true, Effects: []string{longRule, "Draw 1 card", longRule}},
	} {
		desc := handLines(c)
		size, lines := a.kit.handText(c, desc)
		check.ErrorIf(t, len(lines) != len(desc.Lines), "%s: %d of %d lines", name, len(lines), len(desc.Lines))
		check.ErrorIf(t, name == "long" && size < 12, "long text is only %g", size)
		for i, line := range lines {
			top, end := line.y-size/2, line.y+size*rowStep*float64(len(line.rows)-1)+size/2
			check.ErrorIf(t, math.Abs(top-178) > detailTall/2+1 || math.Abs(end-178) > detailTall/2+1, "%s: line %d is off the card, from %g to %g", name, i, top, end)
		}
	}
}

// A resting card shows when it has more to say.
func TestRestingCardText(t *testing.T) {
	k := openingHand(t).kit
	got := k.brief([]string{longRule}, 114, 2)
	check.ErrorIf(t, len(got) != 2 || !strings.HasSuffix(got[1], "…"), "%q", got)
	got = k.brief([]string{"Draw 1 card"}, 114, 2)
	check.ErrorIf(t, !slices.Equal(got, []string{"Draw 1 card"}), "%q", got)
}
