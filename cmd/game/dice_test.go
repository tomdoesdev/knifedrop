package main

import (
	"fmt"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

const debugOgre = `"enemies":[{"id":"debug_ogre","at":"r1"}]`

// rolled is a fight where your dice show 1, 5, 3 and 2.
func rolled(t *testing.T, class, hand string) controls {
	t.Helper()
	c := fightControls(t, fmt.Sprintf(`"adventurer":"debug_roller","class":%q,"dice":[1,5,3,2],"hand":[%s],%s`, class, hand, debugOgre))
	c.lands(t)
	return c
}

// lands waits for your dice to get to the tray, and onto your cards.
func (c controls) lands(t *testing.T) {
	t.Helper()
	c.settle(t)
	c.combat().landDice()
	for range 40 {
		c.frame(t, nowhere)
	}
}

// showing is where to press the first die that shows a number.
func (c controls) showing(t *testing.T, n int) string {
	t.Helper()
	for _, d := range c.view.Dice.Now {
		if d.Shows == n {
			return dieZone(d.Num)
		}
	}
	t.Fatalf("no die shows %d", n)
	return ""
}

func (c controls) shows() []int {
	var all []int
	for _, d := range c.view.Dice.Now {
		all = append(all, d.Shows)
	}
	slices.Sort(all)
	return all
}

func (c controls) hasDice(t *testing.T, want ...int) {
	t.Helper()
	check.FatalIf(t, !slices.Equal(c.shows(), want), "your dice show %v, and should show %v", c.shows(), want)
}

func (c controls) drag(t *testing.T, from, to string) {
	t.Helper()
	at := c.at(t, from)
	at.pressed = true
	c.frame(t, at)
	drop := c.at(t, to)
	c.frame(t, drop)
	drop.released = true
	c.frame(t, drop)
}

func (c controls) targetHealth() int { return c.view.Enemies[0].Health }

// refuses is doing something that the game says no to.
func (c controls) refuses(t *testing.T, id string) {
	t.Helper()
	x, y := c.button(t, id, true)
	c.script.queue = append(c.script.queue, input{x: x, y: y, pressed: true}, input{x: x, y: y, released: true})
	check.NoError(t, c.Update())
	check.NoError(t, c.Update())
	check.FatalIf(t, c.trouble == "", "it let you")
	c.trouble = ""
}

func TestDragDiceOntoACard(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_odd_even"`)
	before := c.targetHealth()
	c.drag(t, c.showing(t, 2), cardZone(0))
	c.lands(t)
	c.hasDice(t, 1, 2, 3, 5)
	check.FatalIf(t, c.combat().from != "", "one die isn't enough to play it")
	c.drag(t, c.showing(t, 5), cardZone(0))
	check.FatalIf(t, c.combat().from != "hand", "it should be ready to aim")
	c.click(t, rankID(sim.Rank(0)))
	c.lands(t)
	c.hasDice(t, 1, 3)
	check.ErrorIf(t, c.targetHealth() != before-7, "it did %d", before-c.targetHealth())
}

func TestCardsChooseTheLowestDice(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_high"`)
	c.click(t, cardZone(0))
	c.hasDice(t, 1, 2, 3, 5) // you can still change your mind
	c.click(t, rankID(sim.Rank(0)))
	c.lands(t)
	c.hasDice(t, 1, 2, 5)
}

// It has to use what you've already put there, even if something lower would do.
func TestCardsFinishWhatYouStarted(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_odd_even"`)
	c.drag(t, c.showing(t, 5), cardZone(0))
	c.lands(t)
	c.click(t, cardZone(0))
	c.click(t, rankID(sim.Rank(0)))
	c.lands(t)
	c.hasDice(t, 1, 3)
}

func TestPickUpDiceWithTheKeyboard(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_high"`)
	c.key(t, ebiten.KeyTab)
	c.key(t, ebiten.KeyTab)
	second := c.view.Dice.Now[1]
	check.FatalIf(t, c.combat().from != "die" || c.combat().which != second.Num, "it isn't the second die")
	c.key(t, ebiten.Key1)
	check.ErrorIf(t, c.combat().from != "hand", "it should be ready to aim")
}

// On a card you only see its spots, and not a small die.
func TestDiceSettleIntoSockets(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_odd_even"`)
	c.drag(t, c.showing(t, 2), cardZone(0))
	c.lands(t)
	num := c.combat().seated[c.view.Hand[0].Num][0]
	check.FatalIf(t, !c.combat().sprite(num).seated, "it isn't in the socket")
	c.click(t, dieZone(num))
	c.lands(t)
	check.ErrorIf(t, c.combat().sprite(num).seated, "it's back in the tray, so it should look like a die")
}

func TestTakeADieBack(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_odd_even"`)
	c.click(t, c.showing(t, 2))
	c.click(t, cardZone(0))
	c.lands(t)
	card := c.view.Hand[0].Num
	check.FatalIf(t, len(c.combat().seated[card]) != 1, "it isn't on the card")
	c.click(t, c.showing(t, 2))
	check.ErrorIf(t, len(c.combat().seated[card]) != 0, "it's still on the card")
}

func TestADieThatDoesNotFit(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_six","debug_no_cost"`)
	c.refuses(t, cardZone(0)) // nothing shows 6
	c.click(t, c.showing(t, 5))
	c.refuses(t, cardZone(0))
	c.click(t, c.showing(t, 5))
	c.refuses(t, cardZone(1)) // it's free
	c.hasDice(t, 1, 2, 3, 5)
	c.click(t, cardZone(1))
	c.lands(t)
	check.ErrorIf(t, len(c.view.Hand) != 1, "a free card needs no dice")
}

func TestChargeACard(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_charged"`)
	before := c.targetHealth()
	for _, n := range []int{5, 3, 2} {
		c.drag(t, c.showing(t, n), cardZone(0))
		c.lands(t)
	}
	held := c.view.Hand[0].Dice.Held
	check.FatalIf(t, held != 10 || c.targetHealth() != before, "it has %d", held)
	c.refuses(t, cardZone(0)) // it isn't full
	c.click(t, "borrow")
	c.lands(t)
	c.key(t, ebiten.KeyE)
	c.lands(t)
	check.FatalIf(t, len(c.view.Dice.Now) != 3, "you borrowed one, so you have %d", len(c.view.Dice.Now))
}

// You never need the exact number. Whatever's over is wasted.
func TestTheLastDieCanBeTooHigh(t *testing.T) {
	c := fightControls(t, `"adventurer":"debug_roller","dice":[5,5,4,1],"hand":["debug_charged"],`+debugOgre)
	c.lands(t)
	for _, n := range []int{5, 5, 4} {
		c.click(t, c.showing(t, n))
		c.click(t, cardZone(0))
		c.lands(t)
	}
	c.hasDice(t, 1)
	check.ErrorIf(t, c.view.Hand[0].Dice.Held != 12, "it has %d", c.view.Hand[0].Dice.Held)
}

// Filling a card is never playing it. You choose when.
func TestAFullCardWaits(t *testing.T) {
	c := fightControls(t, `"adventurer":"debug_roller","dice":[6,6,1,1],"hand":["debug_charged"],`+debugOgre)
	c.lands(t)
	before := c.targetHealth()
	for range 2 {
		c.drag(t, c.showing(t, 6), cardZone(0))
		c.lands(t)
	}
	check.FatalIf(t, c.combat().from != "" || len(c.view.Hand) != 1 || c.view.Hand[0].Dice.Left() != 0, "it should be full, and still in your hand")
	c.click(t, c.showing(t, 1))
	c.refuses(t, cardZone(0)) // it doesn't need any more
	c.click(t, cardZone(0))
	c.click(t, rankID(sim.Rank(0)))
	c.lands(t)
	c.hasDice(t, 1, 1)
	check.ErrorIf(t, c.targetHealth() != before-9, "it did %d", before-c.targetHealth())
}

func TestBorrowOnlyOnce(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_high"`)
	c.key(t, ebiten.KeyR)
	c.lands(t)
	c.key(t, ebiten.KeyR)
	c.lands(t)
	check.ErrorIf(t, len(c.view.Dice.Now) != 5 || c.view.Dice.Next != 3, "you have %d, and %d next", len(c.view.Dice.Now), c.view.Dice.Next)
}

func TestAbilitiesChangeDice(t *testing.T) {
	for _, one := range []struct {
		class  string
		press  []int
		raise  string
		want   []int
		health int
	}{
		{class: "debug_flipper", press: []int{1}, want: []int{2, 3, 5, 6}},
		{class: "debug_matcher", press: []int{1, 5}, want: []int{2, 3, 5, 5}},
		{class: "debug_raiser", press: []int{1}, raise: "raise4", want: []int{2, 3, 4, 5}, health: 3},
		{class: "debug_keeper", press: []int{5}, want: []int{1, 2, 3}},
	} {
		t.Run(one.class, func(t *testing.T) {
			c := rolled(t, one.class, `"debug_high"`)
			before := c.view.Health
			c.click(t, "ability")
			for _, n := range one.press {
				c.click(t, c.showing(t, n))
			}
			if one.raise != "" {
				c.click(t, one.raise)
			}
			c.lands(t)
			c.hasDice(t, one.want...)
			check.ErrorIf(t, before-c.view.Health != one.health, "you lost %d health", before-c.view.Health)
		})
	}
}

// What you see when they stop has to be what the rules rolled.
func TestDiceLandOnTheirNumbers(t *testing.T) {
	for _, s := range dieFaces {
		up := atRest(s.shows)
		for _, other := range dieFaces {
			check.ErrorIf(t, other.shows != s.shows && up.apply(other.out)[2] >= up.apply(s.out)[2], "%d looks like %d", s.shows, other.shows)
		}
	}
}

func TestTurningADieGetsThere(t *testing.T) {
	for _, from := range dieFaces {
		for _, to := range dieFaces {
			axis, angle := turning(atRest(from.shows), atRest(to.shows))
			got, want := rotation(axis, angle).after(atRest(from.shows)), atRest(to.shows)
			for i := range got {
				far := point3{got[i][0] - want[i][0], got[i][1] - want[i][1], got[i][2] - want[i][2]}
				check.ErrorIf(t, far.dot(far) > .000001, "turning %d to %d misses by %v", from.shows, to.shows, far)
			}
		}
	}
}

func TestOppositeSidesAddUpTo7(t *testing.T) {
	for _, a := range dieFaces {
		for _, b := range dieFaces {
			check.ErrorIf(t, a.out.dot(b.out) == -1 && a.shows+b.shows != 7, "%d is opposite %d", a.shows, b.shows)
		}
		x, y := a.right, a.down
		cross := point3{x[1]*y[2] - x[2]*y[1], x[2]*y[0] - x[0]*y[2], x[0]*y[1] - x[1]*y[0]}
		check.ErrorIf(t, cross != a.out, "%d is inside out", a.shows)
	}
}

func TestDiceRollAndThenWait(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_high"`)
	c.do(sim.Command{Kind: sim.Borrow})
	for range 60 * 4 {
		c.frame(t, nowhere)
		if len(c.view.Dice.Now) == 5 {
			break
		}
	}
	check.FatalIf(t, len(c.view.Dice.Now) != 5, "it never rolled")
	c.frame(t, nowhere)
	fresh := c.combat().dice[len(c.combat().dice)-1]
	check.FatalIf(t, !fresh.rolling(c.now), "it didn't roll")
	c.hurry()
	c.frame(t, nowhere)
	check.ErrorIf(t, fresh.rolling(c.now), "it's still rolling after you skipped it")
}

func TestStillDiceDoNotTumble(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_high"`)
	c.prefs.Still = true
	c.do(sim.Command{Kind: sim.Borrow})
	c.lands(t)
	for _, s := range c.combat().dice {
		check.ErrorIf(t, s.rolling(c.now), "die %d is rolling", s.num)
	}
}

// A card that comes up looks like one you can use. You can still read the others.
func TestUnusableCardsStayDown(t *testing.T) {
	c := rolled(t, "debug_flipper", `"debug_six","debug_high"`) // nothing shows 6
	for i, comes := range []bool{false, true} {
		for range 20 { // it follows the mouse a frame later
			c.frame(t, c.at(t, cardZone(i)))
		}
		z := c.ptr.pointedAt()
		check.FatalIf(t, z == nil || z.id != cardZone(i) || z.tip() == nil, "you can't read card %d", i)
		check.ErrorIf(t, c.combat().raised(i) != comes, "card %d: raised is %t", i, !comes)
		check.ErrorIf(t, (c.combat().sprites[i].k > .9) != comes, "card %d is drawn at %v", i, c.combat().sprites[i].k)
	}
}
