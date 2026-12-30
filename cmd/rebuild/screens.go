package main

import (
	"fmt"
	"math"

	"knifedrop/engine"
	"knifedrop/look"
)

func (a *app) scene(p pen) {
	a.screen(p)
	if a.run != nil && !a.run.Finished() {
		a.menuButton(p, 1872, 32)
	}
	if a.panel != "" {
		a.overlay(p)
	}
	if t := a.now - a.changed; t < 260 {
		a.veil(p, faint(ink, 1-t/260))
	}
}

func (a *app) screen(p pen) {
	switch a.view.Decision {
	case "":
		a.title(p)
	case engine.Table:
		a.table(p)
	case engine.Fight:
		a.fight(p)
	case engine.Camp, engine.Reward, engine.Visit:
		a.visit(p)
	case engine.Pick:
		a.pickCard(p)
	case engine.Victory, engine.Defeat:
		a.ending(p)
		if a.slot.Slot != nil && a.slot.Unlocked != "" {
			p.fitted(bold, 45, 960, 135, 1320, candle, middle, "Chapter unlocked · "+a.slot.Unlocked)
		}
	}
}

func (a *screens) menuButton(p pen, x, y float64) {
	a.area("menu", 0, x-39, y-31, 78, 62)
	p.symbol("menu", x, y, 35, pick(a.under().kind == "menu", lamp, bone))
}

func (a *screens) visit(p pen) {
	v := a.view
	a.backdrop(p, "halls/"+v.Hall, 8)
	a.lamplight(p, 96, 262, 1)
	a.posed(p, v.Art, 350, 845, 420)
	a.veil(p, faint(ink, .32))
	a.hud(p)
	q := p.to(590, 155)
	q.notched(0, 0, 1080, 736, 30, ridge)
	q.notched(5, 5, 1070, 726, 26, ink)
	if v.Decision == engine.Visit {
		a.service(p, q)
		return
	}
	if v.Decision == engine.Camp {
		a.camp(p, q)
		return
	}
	q.write(label, 30, 540, 76, candle, middle, "REWARD")
	q.glow(540, 236, 380, 220, lamp, .28)
	q.symbol("super", 540, 238, 182, candle)
	q.fitted(bold, 69, 540, 411, 940, cream, middle, v.Active.Prize)
	q.fittedParagraph(36, 540, 486, 945, 100, bone, v.Active.Benefit)
	a.button(p, "claim", v.Active.ID, 1130, 791, 510, "Collect")
}

func (a *screens) camp(p, q pen) {
	a.fire(q, 540, 209, 1)
	q.write(bold, 66, 540, 373, cream, middle, "Camp")
	text := fmt.Sprintf("Restore %d health.", a.view.Heal)
	if a.view.Heal == 0 {
		text = "You're at full health."
	}
	if a.available("forget") {
		text += " You can forget a card instead."
	}
	q.fitted(label, 31, 540, 450, 981, bone, middle, text)
	a.button(p, "rest", a.view.Active.ID, 870, 704, 440, "Rest")
	if a.available("forget") {
		a.button(p, "forgetting", 0, 1390, 704, 440, "Forget")
	}
	a.link(p, "leave", 0, 1130, 823, 290, "Return to stacks")
}

// Isolate the flame from the bench on the other half of the camp sheet.
func (a *screens) fire(p pen, x, y, size float64) {
	q := p.to(x, y).sized(size)
	q.glow(0, 0, 346*a.flicker(), 261, ember, .47)
	q.to(-176, -198).portrait(352, 374).picture(a.kit.picture("stops/camp"), 0, -46, 784, 378)
	for i := range 10 {
		t := math.Mod(a.now/1375+float64(i)*.138, 1)
		q.diamond(math.Sin(float64(i)*4+t)*97, 57-t*220, 5*(1-t), lamp)
	}
}

// The ending uses the original doorway, walk and fallen pose. It reads
// the settled summary after the last animation, without consulting battle state.
func (a *screens) ending(p pen) {
	x := 90.
	words := "You\ngot out"
	description := fmt.Sprintf("You escaped with %d health left.", a.view.HP)
	if a.view.Decision == engine.Victory {
		a.gotOut(p)
	} else {
		a.cell(p, .5)
		p.glow(1010, 570, 450, 450, blood, .45)
		a.posed(p, a.view.LastEnemy, 940, 862, 530)
		who := a.kit.puppet(a.view.Art)
		p.faded(.85).to(370, 846).turned(-86).puppet(who, who.Pose("hurt"), 0, 110, 330)
		x, words = 1190, "That’s\nthe end"
		description = "You fell in " + a.view.Chapter + "."
	}
	p.paragraph(bold, 112, x, 130, 700, bone, left, words)
	p.fitted(plain, 28, x, 448, 620, bone, left, description)
	p.notched(x, 500, 600, 200, 14, faint(ink, .9))
	p.symbol("heart", x+68, 564, 53, green)
	p.write(bold, 45, x+117, 564, green, left, fmt.Sprint(a.view.HP))
	p.symbol("card", x+315, 564, 49, bone)
	p.write(bold, 45, x+370, 564, bone, left, fmt.Sprint(len(a.view.Deck)))
	p.write(label, 29, x+45, 647, bone, left, fmt.Sprintf("Phase %d    ·    %d fights won", a.view.Phase, a.view.Wins))
	p.notched(x, 722, 600, 110, 14, faint(ink, .9))
	p.fitted(bold, 36, x+300, 778, 540, candle, middle, a.view.Name+"   ·   "+a.view.Title)
	a.button(p, "new", 0, x+280, 930, 560, "Wake up again")
	a.link(p, "title", 0, x+280, 1030, 290, "Title screen")
}

func (a *screens) gotOut(p pen) {
	a.backdrop(p, "halls/won", 8)
	who := a.kit.puppet(a.view.Art)
	walk := who.Moves.Clips["walk"]
	x := 1000 + 240*look.Ease((a.now-a.since)/2600)
	pose := a.breathing(who.ID, 1)
	if a.now-a.since < 2600 && len(walk) > 0 {
		pose = who.At(walk, who.Pose(walk[len(walk)-1].Pose), math.Mod(a.now, walk.Takes()))
	}
	p.puppet(who, pose, x, 890, 330)
}
