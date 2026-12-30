package main

import (
	"fmt"
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

var testBox = gridBox{40, 160, 1826, 860}

// changeRun binds the displayed choice to the click that will record it.
func (a *testMenu) changeRun(c sim.Cheat, message string) func() {
	return func() { a.cheat(c, message) }
}

// testStars chooses how many stars a card you add has.
func (a *testMenu) testStars(p pen) {
	x := 960.0
	for n := 1; n <= sim.MostStars; n++ {
		x += a.testButton(p, fmt.Sprintf("stars %d", n), x, 90, howMany(n, "star"), a.stars == n, func() { a.stars = n }) + 8
	}
}

func howMany(n int, what string) string {
	return fmt.Sprintf("%d %s%s", n, what, pick(n == 1, "", "s"))
}

func (a *testMenu) testCards(p pen) {
	where := pick(a.view.Between, "your deck", "your hand and your deck")
	a.testLine(p, "Click a card to add it to "+where+".")
	a.testStars(p)
	a.testGrid(p, a.everything().Cards, a.addCard)
}

func (a *testMenu) testGear(p pen) {
	a.testLine(p, pick(a.view.Between, "Click a piece to add it. You put it on if you have a free slot.", "Click a piece to add it to your hand."))
	a.testStars(p)
	a.testGrid(p, a.everything().Gear, a.addGear)
	x := 40 + a.testButton(p, "slot", 40, 960, "Add a slot", false, func() { a.cheat(sim.Cheat{Do: sim.CheatSlots, To: a.view.Slots + 1}, "You have another slot") }) + 20
	p.write(label, 26, x, 986, bone, left, gearCount(a.view)+" used")
}

func (a *testMenu) addCard(c player.DeckCard) {
	a.cheat(sim.Cheat{Do: sim.CheatCard, ID: string(c.ID), To: c.Stars}, "Added "+c.Name)
}

// addGear puts it on too, if you can.
func (a *testMenu) addGear(c player.DeckCard) {
	a.addCard(c)
	if gear := first(a.view.Pack, func(piece player.Card) bool { return piece.ID == c.ID && piece.Playable }); gear != nil {
		a.do(sim.Command{Kind: sim.Equip, Num: gear.Num})
		a.hurry()
	}
}

// testGrid is every card that matches your search.
func (a *testMenu) testGrid(p pen, all []player.DeckCard, do func(player.DeckCard)) {
	const across, k = 9, .8
	some := slices.DeleteFunc(slices.Clone(all), func(c player.DeckCard) bool { return !a.matches(c.Name, c.Text, c.From, string(c.ID)) })
	a.long(p, testBox, across, cardHigh*k+30, len(some), func(i int, x, y float64) {
		c := some[i]
		a.gridCard(p, "test "+string(c.ID), deckFace(c), x+testBox.w/across/2, y, k, 1, about(c), func() { do(c) })
	})
}

// testRow is something with a name and what it does.
type testRow struct {
	id, name, side, text string
	sign                 sim.Sign
	mark                 *sim.DieMark // drawn instead of the sign
	on                   bool         // you have it
	do                   func()
}

func (a *testMenu) testRow(p pen, r testRow, x, y, w, h float64) {
	p.notched(x, y, w, h, 12, pick(r.on, lamp, pick(a.hot(r.id), pale, slate)))
	p.notched(x+4, y+4, w-8, h-8, 10, ink)
	if r.mark != nil {
		p.dieMark(*r.mark, x+44, y+h/2, 42)
	} else {
		p.signs(sim.Signs{r.sign}, x+20, y+h/2, 42, left, onDark)
	}
	p.fitted(bold, 26, x+84, y+24, w-250, bone, left, r.name)
	p.fitted(label, 20, x+w-16, y+24, 140, lamp, right, r.side)
	p.fittedParagraphLeft(20, x+84, y+42, w-104, h-50, pale, sentence(r.text))
	a.zone(zone{id: r.id, x: x, y: y, w: w, h: h, do: r.do, tip: saying(r.name, r.text)})
}

// testList is a page of those, in columns.
func (a *testMenu) testList(p pen, box gridBox, across int, rows []testRow) {
	const tall = 106
	w := box.w/float64(across) - 14
	a.long(p, box, across, tall, len(rows), func(i int, x, y float64) { a.testRow(p, rows[i], x, y, w, tall-12) })
}

func (a *testMenu) testFragments(p pen) {
	a.testLine(p, "Click a memory fragment to carry it. To put one in a card, go to Your cards.")
	var rows []testRow
	for _, f := range a.everything().Fragments {
		if n := a.carries(f.ID); a.matches(f.Name, f.Text, f.Class) {
			side := f.Class + pick(n > 0, " "+times(n), "")
			add := a.changeRun(sim.Cheat{Do: sim.CheatFragment, ID: string(f.ID)}, "Added "+f.Name)
			rows = append(rows, testRow{id: "test " + string(f.ID), sign: sim.Sign{Means: sim.SignFragment}, name: f.Name, side: side, text: f.Text, on: n > 0, do: add})
		}
	}
	a.testList(p, testBox, 3, rows)
}

func (a *testMenu) carries(id sim.FragmentID) int {
	n := 0
	for _, f := range a.view.Fragments {
		n += pick(f.ID == id, 1, 0)
	}
	return n
}

func (a *testMenu) testAuras(p pen) {
	a.testLine(p, pick(a.view.Between, "Click an effect to have it for the rest of the run.", "Click an effect to have it now."))
	x := 960.0
	x += a.testButton(p, "more", x, 90, "Add 1", !a.sheds, func() { a.sheds = false }) + 8
	a.testButton(p, "none", x, 90, "Take away", a.sheds, func() { a.sheds = true })
	var rows []testRow
	for _, each := range a.everything().Auras {
		have, stacks := a.has(each.ID)
		if !a.matches(each.Name, each.Text) || a.sheds && !have {
			continue
		}
		rows = append(rows, testRow{id: "test " + string(each.ID), sign: sim.Sign{Means: each.Sign.Means, Coin: each.Sign.Coin, Good: each.Sign.Good}, name: each.Name, side: pick(have, "You have "+fmt.Sprint(max(1, stacks)), ""), text: each.Text, on: have, do: func() {
			a.cheat(sim.Cheat{Do: sim.CheatAura, ID: string(each.ID), To: pick(a.sheds, 0, 1)}, pick(a.sheds, "Took away ", "Added ")+each.Name)
		}})
	}
	a.testList(p, testBox, 3, rows)
}

func (a *testMenu) has(id sim.AuraID) (have bool, stacks int) {
	if aura := auraByID(a.view.Auras, id); aura != nil {
		return true, aura.Stacks
	}
	return false, 0
}

// testOwn changes the cards you have.
func (a *testMenu) testOwn(p pen) {
	const k = .72
	a.testLine(p, pick(a.view.Between, "Click one of your cards to change it.", "You can only change your cards between fights."))
	some := slices.DeleteFunc(slices.Concat(a.view.Own, a.view.Extra), func(c player.Own) bool { return !a.matches(c.Name, c.Text, c.From) })
	a.long(p, gridBox{40, 160, 1190, 860}, 7, cardHigh*k+30, len(some), func(i int, x, y float64) {
		c := some[i]
		if c.Num == a.about {
			p.notched(x+85-cardWide*k/2-7, y-7, cardWide*k+14, cardHigh*k+14, 14, lamp)
		}
		a.gridCard(p, fmt.Sprintf("mine %d", c.Num), deckFace(c.DeckCard), x+85, y, k, 1, about(c.DeckCard), func() { a.about = c.Num })
	})
	if c := first(some, func(c player.Own) bool { return c.Num == a.about }); c != nil && a.view.Between {
		a.changing(p, *c)
	}
}

// changing is everything you could do to one card.
func (a *testMenu) changing(p pen, c player.Own) {
	const left0 = 1280.0
	p.fitted(bold, 36, left0, 184, 590, lamp, left, c.Name)
	x := left0
	for n := 1; n <= c.MostStars; n++ {
		stars := howMany(n, "star")
		set := a.changeRun(sim.Cheat{Do: sim.CheatStars, Num: c.Num, To: n}, c.Name+" has "+stars)
		x += a.testButton(p, fmt.Sprintf("set %d", n), x, 214, stars, c.Stars == n, set) + 8
	}
	x = left0
	for kind, words := range []string{sim.Equip: "Put on", sim.Unequip: "Take off"} {
		if do := (sim.Command{Kind: sim.CommandKind(kind), Num: c.Num}); words != "" && a.can(do) {
			x += a.testButton(p, words, x, 276, words, false, func() { a.do(do); a.hurry() }) + 8
		}
	}
	a.testButton(p, "remove", x, 276, "Remove it", false, a.changeRun(sim.Cheat{Do: sim.CheatRemove, Num: c.Num}, "Removed "+c.Name))
	a.imbuings(p, c, gridBox{left0, 344, 594, 676})
}

// imbuings is every fragment that could go in a card. Clicking the one it has takes it out.
func (a *testMenu) imbuings(p pen, c player.Own, box gridBox) {
	var can []player.Fragment
	for _, f := range a.everything().Fragments {
		if a.can(cheating(sim.Cheat{Do: sim.CheatImbue, ID: string(f.ID), Num: c.Num})) {
			can = append(can, f)
		}
	}
	if len(can) == 0 {
		return
	}
	tall := min(60, box.h/float64((len(can)+1)/2))
	for i, f := range can {
		in := c.Fragment != nil && c.Fragment.ID == f.ID
		y := box.y + tall*float64(i/2)
		change := sim.Cheat{Do: sim.CheatImbue, ID: pick(in, "", string(f.ID)), Num: c.Num}
		message := pick(in, "Took "+f.Name+" out of ", "Put "+f.Name+" in ") + c.Name
		row := testRow{id: "imbue " + string(f.ID), name: f.Name, side: f.Class, text: f.Text, on: in, do: a.changeRun(change, message)}
		a.smallRow(p, row, box.x+box.w/2*float64(i%2), y, box.w/2-8, tall-8)
	}
}

// smallRow leaves what it does for when you point at it.
func (a *testMenu) smallRow(p pen, r testRow, x, y, w, h float64) {
	p.notched(x, y, w, h, 8, pick(r.on, lamp, pick(a.hot(r.id), fog, slate)))
	p.fitted(bold, 23, x+14, y+h/2, w-120, pick(r.on, ink, bone), left, r.name)
	p.fitted(label, 18, x+w-12, y+h/2, 88, pick(r.on, ink, pale), right, r.side)
	a.zone(zone{id: r.id, x: x, y: y, w: w, h: h, do: r.do, tip: saying(r.name, r.text)})
}

// testYou is who you are, and everything about you that's a number.
func (a *testMenu) testYou(p pen) {
	v := a.view
	for i, n := range []struct {
		name string
		do   sim.CheatKind
		now  int
	}{
		{"Health", sim.CheatHealth, v.Health}, {"Maximum health", sim.CheatMaxHealth, v.Toughness}, {"Memories", sim.CheatMemories, v.Memories},
		{"Threat", sim.CheatThreat, v.Threat}, {"Equipment slots", sim.CheatSlots, v.Slots}, {"Imbue slots", sim.CheatImbueSlots, v.ImbueSlots},
	} {
		a.testNumber(p, n.name, n.do, n.now, 150+float64(i)*78)
	}
	a.testFight(p, 660)
	a.testWho(p)
}

func (a *testMenu) testNumber(p pen, name string, do sim.CheatKind, now int, y float64) {
	p.write(label, 30, 40, y+26, bone, left, name)
	p.write(bold, 36, 560, y+26, lamp, middle, fmt.Sprint(now))
	for _, b := range []struct {
		by int
		x  float64
	}{{-10, 350}, {-1, 440}, {1, 620}, {10, 700}} {
		a.testButton(p, fmt.Sprintf("%s %+d", do, b.by), b.x, y, fmt.Sprintf("%+d", b.by), false, a.changeRun(sim.Cheat{Do: do, To: max(0, now+b.by)}, ""))
	}
}

// testFight is what you can only do in one.
func (a *testMenu) testFight(p pen, y float64) {
	if a.view.Between {
		return
	}
	p.write(bold, 32, 40, y, lamp, left, "This fight")
	x := 40 + a.testButton(p, "refresh", 40, y+30, "Get back exertion, ability and charges", false, a.changeRun(sim.Cheat{Do: sim.CheatRefresh}, "You're fresh again")) + 12
	a.testButton(p, "win", x, y+30, "Win it", false, a.winNow)
}

func (a *testMenu) winNow() {
	a.pop()
	a.do(cheating(sim.Cheat{Do: sim.CheatWin}))
}

func (a *testMenu) testWho(p pen) {
	const x = 900.0
	p.write(bold, 32, x, 170, lamp, left, "Adventurer")
	at := x
	for _, who := range a.everything().Adventurers {
		at += a.testButton(p, "be "+string(who.ID), at, 196, who.Name, a.view.Adventurer.ID == who.ID, func() { a.become(who) }) + 12
	}
	who := a.view.Adventurer
	p.paragraph(plain, 23, x, 262, 960, pale, left, sentence(who.Passive))
	p.paragraph(plain, 23, x, 322, 960, pale, left, who.AbilityName+": "+who.Ability)
	p.write(bold, 32, x, 400, lamp, left, "Class")
	p.write(plain, 23, x+110, 400, pale, left, "This changes what you're offered, and what's always true of you.")
	for i, c := range a.everything().Classes {
		y := 430 + float64(i)*64
		a.testButton(p, "class "+string(c.ID), x, y, c.Name, a.view.Class.ID == c.ID, a.changeRun(sim.Cheat{Do: sim.CheatClass, ID: string(c.ID)}, "You're a "+c.Name))
		if len(c.ID.Kind(a.catalog).Deck) > 0 {
			a.testButton(p, "deck "+string(c.ID), x+320, y, "Swap your cards for its starting deck", false, a.changeRun(sim.Cheat{Do: sim.CheatDeck, ID: string(c.ID)}, "You have the "+c.Name+"'s cards"))
		}
	}
	a.testButton(p, "empty", x, 450+float64(len(a.everything().Classes))*64, "Remove all your cards, but not your equipment", false, a.changeRun(sim.Cheat{Do: sim.CheatDeck}, "Your deck is empty"))
}

// become swaps who's on the screen too.
func (a *testMenu) become(who player.Adventurer) {
	a.cheat(sim.Cheat{Do: sim.CheatAdventurer, ID: string(who.ID)}, "You're "+who.Name)
}

// testGrids deals you any grid on this level, or takes you straight to something that could be on one.
func (a *testMenu) testGrids(p pen) {
	if a.view.Row == nil {
		p.write(label, 32, 960, 500, bone, middle, "There are no grids, because this is only a fight")
		return
	}
	if !a.view.Between {
		x := 40 + a.testButton(p, "win", 40, 160, "Win this fight", false, a.winNow) + 20
		p.write(label, 28, x, 186, bone, left, "You can only leave a fight once it's over.")
		return
	}
	a.testLine(p, "Click a grid to deal it, or a place to be there now.")
	x := 760.0
	for i := range a.view.Row.Grids {
		words := fmt.Sprintf("Grid %d", i+1)
		x += a.testButton(p, fmt.Sprintf("grid %d", i+1), x, 90, words, i+1 == a.view.Row.Round, a.changeRun(sim.Cheat{Do: sim.CheatGrid, To: i + 1}, "Dealt "+words)) + 8
	}
	a.testList(p, testBox, 3, a.testPlaces())
}

func (a *testMenu) testPlaces() []testRow {
	var rows []testRow
	for _, c := range a.everything().Places {
		if !a.matches(c.Name, c.Text, string(c.ID)) {
			continue
		}
		rows = append(rows, testRow{id: "test " + string(c.ID), sign: sim.Sign{Means: cardSign(c.ID, c.Kind)}, name: c.Name, text: c.Text, do: func() {
			if a.do(cheating(sim.Cheat{Do: sim.CheatMeet, ID: string(c.ID)})) {
				a.panels = nil
			}
		}})
	}
	return rows
}
