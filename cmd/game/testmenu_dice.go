package main

import (
	"fmt"

	"knifedrop/sim"
)

// testDice changes the dice you have for the run. Click one, or one of its sides, and then what to do to it.
func (a *testMenu) testDice(p pen) {
	if !a.view.Between {
		a.testLine(p, "You can only change your dice between fights.")
		return
	}
	a.testLine(p, "Click a die, or one side of it. Then choose an enchantment or a kind.")
	for i, n := range a.view.OwnDice {
		a.testDie(p, i+1, n, 160+float64(i)*106)
	}
	a.about = min(a.about, len(a.view.OwnDice))
	a.testKinds(p)
	a.testEnchantments(p)
}

func (a *testMenu) testDie(p pen, own int, n sim.DieNet, y float64) {
	const x, w, h = 40.0, 700.0, 96.0
	id := fmt.Sprintf("mine die%d", own)
	p.notched(x, y, w, h, 12, pick(a.about == own, lamp, pick(a.hot(id), pale, slate)))
	p.notched(x+4, y+4, w-8, h-8, 10, ink)
	p.blankDie(n, x+50, y+h/2-4, 54)
	p.dieMarks(n.Marks, x+50, y+h/2+26, 24)
	a.zone(zone{id: id, x: x, y: y, w: w, h: h, tip: func() *tip { return aboutDie(n, n.Name) }, do: func() { a.about, a.side = own, 0 }})
	body := p.kit.bodyOf(n)
	for i, s := range n.Sides {
		sx := x + 150 + float64(i)*92
		side := fmt.Sprintf("%s side%d", id, i+1)
		p.flatSide(body, s, sx, y+h/2-6, 52, a.about == own && a.side == i+1)
		a.zone(zone{id: side, x: sx - 46, y: y, w: 92, h: h, do: func() { a.about, a.side = own, i+1 }})
	}
}

// testKinds is what the die you've chosen could be. Without one, you get another die.
func (a *testMenu) testKinds(p pen) {
	const left0 = 780.0
	p.write(bold, 28, left0, 184, lamp, left, pick(a.about == 0, "Get another die", fmt.Sprintf("Turn die %d into", a.about)))
	x := left0
	for _, n := range a.everything().Dice {
		x += a.testButton(p, "kind "+string(n.Kind), x, 210, n.Name, false, a.changeRun(sim.Cheat{Do: sim.CheatDie, ID: string(n.Kind), Num: a.about}, "You have a "+n.Name)) + 8
	}
	if a.about == 0 {
		return
	}
	x = left0
	x += a.testButton(p, "another", x, 274, "Get another instead", false, func() { a.about, a.side = 0, 0 }) + 8
	x += a.testButton(p, "bare", x, 274, "Take off its enchantments", false, a.changeRun(sim.Cheat{Do: sim.CheatEnchant, Num: a.about}, "Took them off")) + 8
	a.testButton(p, "lose", x, 274, "Lose it", false, a.changeRun(sim.Cheat{Do: sim.CheatDie, Num: a.about}, "Lost it"))
}

// testEnchantments is each one that could go where you've chosen.
func (a *testMenu) testEnchantments(p pen) {
	if a.about == 0 {
		return
	}
	var rows []testRow
	for _, e := range a.everything().Enchantments {
		c := sim.Cheat{Do: sim.CheatEnchant, ID: string(e.ID), Num: a.about, To: a.side}
		if a.can(cheating(c)) && a.matches(e.Name, e.Text) {
			rows = append(rows, a.enchantmentRow(e, c))
		}
	}
	a.testList(p, gridBox{780, 350, 1086, 670}, 2, rows)
}

func (a *testMenu) enchantmentRow(e sim.DieMark, c sim.Cheat) testRow {
	where := pick(c.To == 0, "All of it", fmt.Sprintf("Side %d", c.To))
	return testRow{id: "test " + string(e.ID), name: e.Name, side: where, text: markWords(e), mark: &e, do: a.changeRun(c, "Added "+e.Name)}
}
