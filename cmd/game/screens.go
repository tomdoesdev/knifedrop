package main

import (
	"fmt"
	"math"

	"knifedrop/engine"
	"knifedrop/look"
)

const fadeTime, walkTime = 260., 2600.

func (a *app) scene(p pen) {
	a.screen(p)
	if a.run != nil && !a.run.Finished() {
		a.menuButton(p, 1872, 32)
	}
	if a.panel != "" {
		a.overlay(p)
	}
	if t := a.now - a.changed; t < fadeTime {
		a.veil(p, faint(ink, 1-t/fadeTime))
	}
}

func (a *app) screen(p pen) {
	switch a.view.Decision {
	case "":
		a.focusing(p, func() { a.title(p) })
	case engine.Table:
		a.table(p)
	case engine.Fight:
		a.fight(p)
	case engine.Camp, engine.Reward, engine.Carve, engine.Visit:
		a.visit(p)
	case engine.Pick:
		a.backdrop(p.stretched(1, 1+a.extra/high), "halls/"+a.view.Hall, 8)
		a.veil(p, faint(ink, .68))
		a.dialogue(p, "keep_one", len(a.view.Offers))
	case engine.Victory, engine.Defeat:
		a.focusing(p, func() { a.ending(p) })
		a.unlocked(p, 135)
	}
}

func (a *screens) menuButton(p pen, x, y float64) {
	a.area("menu", 0, x-39, y-31, 78, 62)
	p.symbol("menu", x, y, 35, pick(a.highlighted("menu", 0), lamp, bone))
}

func (a *screens) visit(p pen) {
	v := a.view
	a.backdrop(p.stretched(1, 1+a.extra/high), "halls/"+v.Hall, 8)
	a.lamplight(p, 96, 262+a.extra/2, 1)
	a.posed(p, v.Art, 350, 845*(1+a.extra/high), 420)
	a.veil(p, faint(ink, .32))
	if a.layoutDemo == nil {
		a.hud(p)
	}
	switch offers := len(v.Offers); {
	case v.Decision == engine.Reward:
		a.dialogue(p, pick(offers > 0, "take_one", "reward"), offers)
	case v.Decision == engine.Carve:
		a.dialogue(p, pick(v.Active.Carving.Binding != "", "bind", "carve"), len(v.Dice))
	case v.Decision == engine.Camp:
		a.dialogue(p, "camp", 0)
	case v.Active.Kind == "smith":
		a.blacksmith(p)
	default:
		a.dialogue(p, v.Active.Kind+pick(offers > 0, "_card", ""), offers)
	}
}

// Isolate the flame from the bench on the other half of the camp sheet.
func (a *screens) fire(p pen, x, y, size float64) {
	q := p.to(x, y).sized(size)
	q.glow(0, 0, 346*a.flicker(), 261, ember, .47)
	q.to(-176, -198).portrait(352, 374).picture(a.kit.picture("stops/camp"), 0, -46, 784, 378)
	for i := range 10 {
		t := math.Mod(a.idling()/1375+float64(i)*.138, 1)
		q.diamond(math.Sin(float64(i)*4+t)*97, 57-t*220, 5*(1-t), lamp)
	}
}

// The ending uses the doorway, the walk and the fallen pose. It reads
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
	if a.lone {
		return
	}
	a.button(p, "new", 0, x+280, 930, 560, "Wake up again")
	a.link(p, "title", 0, x+280, 1030, 290, "Title screen")
}

func (a *screens) gotOut(p pen) {
	a.backdrop(p, "halls/won", 8)
	who := a.kit.puppet(a.view.Art)
	walk := who.Moves.Clips["walk"]
	x := 1000 + 240*look.Ease((a.now-a.since)/walkTime)
	pose := a.breathing(who.ID, 1)
	if a.now-a.since < walkTime && len(walk) > 0 {
		pose = who.At(walk, who.Pose(walk[len(walk)-1].Pose), math.Mod(a.now, walk.Takes()))
	}
	p.puppet(who, pose, x, 890, 330)
}
