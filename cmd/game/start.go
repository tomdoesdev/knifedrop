package main

import (
	"math"
	"slices"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

// Where the knives hang on the first screen, and how big they are.
var hanging = [][3]float64{{620, 250, 1.5}, {800, 170, 1.05}, {975, 330, 2.1}, {1150, 210, 1.25}, {1320, 280, 1.7}, {1480, 150, .95}, {1640, 235, 1.35}, {1780, 170, 1}}

const ground850 = 856.0 // where the floor is on these screens

func (a *app) cell(p pen, dark float64) {
	p.picture(a.kit.picture("halls/title"), -8, -8, wide+16, high+16)
	a.lamplight(p, 96, 262, 1)
	p.box(0, 0, wide, high, faint(ink, dark))
}

// posed is anyone standing about on a screen that isn't part of a run.
func (a *app) posed(p pen, id string, x, floor, tall float64) {
	p.puppet(a.kit.puppet(id), a.breathing(id, len(id)), x, floor, tall)
}

// title is the first thing you see.
func (a *app) title(p pen) {
	a.cell(p, .15)
	for i, k := range hanging {
		x, y, s := k[0], k[1], k[2]
		q := p.to(x, 0)
		if !a.prefs.Still {
			q = q.turned(1.4 * math.Sin(a.now/1100+float64(i)*1.7))
		}
		q.box(-2, 0, 4, y-26*s, faint(bone, .45))
		q.symbol(sim.SignDamaging, 0, y+22*s, 104*s, pick(s > 1.4, red, hex("#8d8fae")))
	}
	a.posed(p, "marta", 330, ground850, 400)
	p.write(bold, 236, 560, 640, ink, left, "Knifedrop")
	p.write(bold, 236, 560, 626, bone, left, "Knifedrop")
	x := 820.0
	if session.CanContinue(a.dir) {
		a.bigButton(p, "go", 800, 856, sim.SignThen, "Carry on", true, a.carryOn)
		x = 1230
	}
	a.bigButton(p, pick(x > 1000, "new", "go"), x, 856, sim.SignThen, "Wake up", x < 1000, a.to("who"))
	p.arrowed(x+230, 808, 130, 96, 21, pick(a.hot("menu"), slate, ink))
	p.symbol("menu", x+295, 856, 46, bone)
	a.zone(zone{id: "menu", x: x + 230, y: 808, w: 130, h: 96, do: a.opens("menu"), tip: says("Settings")})
}

func (a *app) to(scene string) func() {
	return func() { a.turn(func() { a.scene, a.over = scene, "" }) }
}

func (a *app) goBack(p pen, scene string) {
	p.arrowed(34, 960, 130, 86, 19, pick(a.hot("back"), slate, ink))
	p.to(99, 1003).turned(180).symbol(sim.SignThen, 0, 0, 44, bone)
	a.zone(zone{id: "back", x: 34, y: 960, w: 130, h: 86, do: a.to(scene)})
}

// who is choosing an adventurer.
func (a *app) who(p pen) {
	a.cell(p, .42)
	everyone := sim.Adventurers()
	step := (wide - 80) / float64(len(everyone))
	for i, one := range everyone {
		chosen := one.ID == a.choice.Adventurer
		x := 40 + step*float64(i)
		if chosen {
			p.glow(x+190, 560, 430, 470, hex("#ffcf7a"), .4)
		}
		pick(chosen, p, p.faded(.6)).posedBy(a, string(one.ID), x+190, 540)
		a.person(p, one, x+370, min(560, step-390), chosen)
		a.zone(zone{id: "who" + string(one.ID), x: x, y: 200, w: step, h: 680, do: func() { a.choice.Adventurer = one.ID }})
	}
	a.bigButton(p, "go", wide/2, 986, sim.SignThen, "Go on", true, a.to("doors"))
	a.goBack(p, "title")
}

func (p pen) posedBy(a *app, id string, x, tall float64) { a.posed(p, id, x, ground850, tall) }

func (a *app) person(p pen, one sim.Adventurer, x, w float64, chosen bool) {
	const y, h = 240.0, 580.0
	p.notched(x, y, w, h, 20, pick(chosen, lamp, pick(a.hot("who"+string(one.ID)), slate, hex("#2a2140"))))
	p.notched(x+6, y+6, w-12, h-12, 17, ink)
	p.write(bold, 58, x+38, y+68, bone, left, one.Name)
	p.fitted(bold, 28, x+38, y+122, w-76, lamp, left, treeName(one.Tree))
	lines := []tipRow{
		{nil, one.Passive},
		{firstLine(one.Signs), one.AbilityName + ". " + one.Ability},
		{sim.Signs{{Means: sim.SignEachTurn}, {Means: sim.SignThen}, {Means: sim.SignBreathing, N: one.Recovery}}, "Breath they get back each turn"},
		{sim.Signs{{Means: "bag", N: one.Slots}}, "How much their belt holds"},
	}
	at := y + 166
	for _, r := range lines {
		indent := 0.0
		if len(r.signs) > 0 {
			p.fittedSigns(r.signs, x+38, at+20, 36, 150, left, onDark)
			indent = 172
		}
		at += max(56, p.paragraph(plain, 24, x+38+indent, at+4, w-76-indent, bone, left, r.text)+26)
	}
}

func firstLine(lines []sim.Signs) sim.Signs {
	if len(lines) == 0 {
		return nil
	}
	return lines[0]
}

func treeName(id sim.TreeID) string {
	for _, t := range sim.Trees() {
		if t.ID == id {
			return t.Name
		}
	}
	return ""
}

// doors is choosing a dungeon.
func (a *app) doors(p pen) {
	p.picture(a.kit.picture("halls/stone"), -8, -8, wide+16, high+16)
	all := sim.Delves()
	step := min(580, (wide-100)/float64(len(all)))
	for i, d := range all {
		a.door(p, d, wide/2+(float64(i)-float64(len(all)-1)/2)*step)
	}
	a.goBack(p, "who")
}

func (a *app) door(p pen, d sim.DelvePlan, x float64) {
	id := "door" + d.ID
	lit := a.hot(id)
	if lit {
		p.glow(x, 420, 400, 420, lamp, .35)
		p.picture(a.kit.picture("doors/lit"), x-280, 52, 560, 620)
	}
	p.picture(a.kit.picture("doors/"+d.ID), x-280, 52, 560, 620)
	keeper := string(d.Keeper)
	a.posed(p, keeper, x, 638, 250)
	p.notched(x-250, 682, 500, 290, 18, pick(lit, lamp, hex("#2a2140")))
	p.notched(x-244, 688, 488, 278, 15, ink)
	p.fitted(bold, 36, x, 728, 450, bone, middle, d.Keeper.Kind().Name)
	p.paragraph(plain, 23, x, 762, 440, faint(bone, .8), middle, d.Text)
	for i, room := range groundIn(d) {
		p.to(x+(float64(i)-1)*146-66, 868).room(room, .33)
	}
	a.zone(zone{id: id, x: x - 260, y: 60, w: 520, h: 910, do: func() { a.choice.Delve = d.ID; a.turn(a.begin) }, tip: says(d.Name, d.Text)})
}

// room is a small picture of a place.
func (p pen) room(id sim.DelveCardID, k float64) {
	q := p.sized(k)
	q.picture(p.kit.picture("rooms/"+string(id.Kind().Kind)), 0, 0, roomWide, roomHigh)
	q.picture(p.kit.picture("board/"+string(id)), 0, 0, roomWide, roomHigh)
}

// groundIn is some of the terrain you'd find there.
func groundIn(d sim.DelvePlan) []sim.DelveCardID {
	const most = 3
	var all []sim.DelveCardID
	seen := map[sim.DelveCardID]bool{}
	for _, level := range d.Levels {
		for _, id := range level.Deck {
			if id.Kind().Kind == sim.Terrain && !seen[id] && len(all) < most {
				seen[id] = true
				all = append(all, id)
			}
		}
	}
	return all
}

// ending is how it all turned out.
func (a *app) ending(p pen) {
	if a.view.Won {
		a.gotOut(p)
		return
	}
	a.theEnd(p)
}

func (a *app) gotOut(p pen) {
	p.picture(a.kit.picture("halls/won"), -8, -8, wide+16, high+16)
	who := a.you().puppet
	walk := who.Moves.Clips["walk"]
	x := 1000 + 240*look.Ease((a.now-a.since)/2600)
	pose := a.breathing(who.ID, 1)
	if a.now-a.since < 2600 && len(walk) > 0 {
		pose = who.At(walk, who.Pose(walk[len(walk)-1].Pose), modulo(a.now, walk.Takes()))
	}
	p.puppet(who, pose, x, 890, 330)
	a.outcome(p, 90, "You\ngot out")
}

func (a *app) theEnd(p pen) {
	a.cell(p, .5)
	p.glow(1010, 570, 450, 450, hex("#d5301f"), .45)
	if len(a.view.Enemies) > 0 {
		e := a.view.Enemies[0]
		a.posed(p, string(e.ID), 940, 862, 560)
	}
	who := a.you().puppet
	p.faded(.85).to(370, 846).turned(-86).puppet(who, who.Pose("hurt"), 0, 110, 330)
	a.outcome(p, 1230, "That’s\nthe end")
}

// outcome is what the run came to.
func (a *app) outcome(p pen, x float64, words string) {
	v := a.view
	p.paragraph(bold, 112, x, 130, 700, bone, left, words)
	p.paragraph(plain, 26, x, 424, 600, faint(bone, .85), left, v.Ending)
	p.notched(x, 500, 600, 200, 14, faint(ink, .9))
	line := sim.Signs{{Means: "heart", N: max(0, v.Health)}, {Means: sim.SignThreat, N: v.Threat}, {Means: sim.SignAnyCard, N: countCards(v.Deck)}}
	if v.Row != nil {
		line = append(line, sim.Sign{Means: sim.SignGoingDown, N: v.Row.Level}, sim.Sign{Means: sim.SignCollar, N: v.Row.Collars})
	}
	line = append(line, sim.Sign{Means: sim.SignBadCard, N: v.Strains})
	line = slices.DeleteFunc(line, func(s sim.Sign) bool { return s.N == 0 })
	for i, s := range line {
		p.signs(sim.Signs{s}, x+110+float64(i%3)*190, 552+float64(i/3)*92, 44, middle, onDark)
	}
	if name, rest := remembered(v.Trees); name != "" {
		p.notched(x, 722, 600, 110, 14, faint(ink, .9))
		p.symbol(sim.SignYou, x+56, 777, 46, lamp)
		p.fitted(bold, 34, x+100, 760, 470, bone, left, name)
		p.fitted(plain, 24, x+100, 800, 470, faint(bone, .85), left, rest)
	}
	a.bigButton(p, "go", x+280, 930, sim.SignThen, "Wake up again", true, a.to("who"))
}

func countCards(deck []player.DeckCard) int {
	n := 0
	for _, c := range deck {
		n += c.Count
	}
	return n
}

// remembered is who you were, and the talents that came of it.
func remembered(trees []player.Tree) (name, rest string) {
	for _, t := range trees {
		if i := slices.IndexFunc(t.Keystones, func(k player.Keystone) bool { return k.Taken }); i >= 0 {
			name += pick(name == "", "", " and ") + t.Keystones[i].Name
			rest = adding(rest, slices.Concat(t.Keystones[i].Steps...))
		}
		rest = adding(rest, t.Minors)
	}
	return name, rest
}

func adding(all string, talents []player.Talent) string {
	for _, m := range talents {
		if m.Taken {
			all += pick(all == "", "", ", ") + m.Name
		}
	}
	return all
}
