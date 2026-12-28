package main

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

// fight is a fight. Attacks hang over whoever's making them, and come down a line each turn.
func (a *app) fight(p pen) {
	a.stage(a.camera.through(p))
	a.inFront(a.camera.beside(p))
	if a.flash > .02 {
		p.box(0, 0, wide, high, faint(pick(a.struckAt == a.now || a.now-a.struckAt < 200, white, red), a.flash*.4))
	}
}

// stage is the room, and everyone in it.
func (a *app) stage(p pen) {
	a.hall(p)
	a.endsOfTheLine(p)
	a.lines(a.camera.beside(p))
	a.drawRankDots(p)
	a.zone(zone{id: "field", w: wide, h: 790, drop: a.dropped, do: a.letGo})
	a.underfoot(p)
	a.camera.dimmed(p)
	a.stained(p)
	a.links(p)
	a.drawYou(p)
	for _, e := range slices.Backward(a.view.Enemies) {
		a.enemy(p, e)
	}
	a.scattered(p)
	a.flaring(p)
	a.placed(p)
	a.strike(p)
	a.waiting(p)
}

// inFront is what you're holding, and everything you can press.
func (a *app) inFront(p pen) {
	a.pips(p, 840)
	a.costs(p)
	a.gear(p)
	a.piles(p)
	a.chains(p)
	a.hand(p)
	a.arrow(p)
	a.endButton(p)
	a.topBar(p)
	a.waysToPlay(p)
	a.searching(p)
}

func pick[T any](yes bool, a, b T) T {
	if yes {
		return a
	}
	return b
}

// drawRankDots marks each rank on the floor and lights up the held card's effective range.
func (a *app) drawRankDots(p pen) {
	c := a.held()
	bonus := p.kit.colour(sim.SignBonusCard, onDark)
	for i := range sim.Rank(a.view.Ranks) {
		x := rankX(i)
		if _, aimed := a.aimingAt(i); aimed && len(c.Range) > 0 {
			p.dot(x, floor+54, 16, cream)
			p.dot(x, floor+54, 13, ink)
		}
		if c != nil && slices.Contains(c.Range, i) {
			p.glow(x, floor+54, 90, 34, bonus, .5)
			p.dot(x, floor+54, 13, ink)
			p.dot(x, floor+54, 10, bonus)
			continue
		}
		p.dot(x, floor+54, 9, hex("#7f7cb3"))
		p.dot(x, floor+54, 6, hex("#4b4378"))
	}
}

// hall is the room you're in, with a lamp on the left.
func (a *app) hall(p pen) {
	id := "crown"
	if a.view.Row != nil {
		id = a.view.Row.ID
	}
	p.picture(a.kit.picture("halls/"+id), -8, -8, wide+16, high+16)
	a.lamplight(p, 96, 262, 1)
}

func (a *app) lamplight(p pen, x, y, size float64) { a.lantern(p, x, y, size, 1) }

// lantern is a lamp hanging from the ceiling. It gives no light at 0, and all of it at 1.
func (a *app) lantern(p pen, x, y, size, light float64) {
	far := size * a.flicker()
	p.glow(x, y, 640*far, 640*far, hex("#ff9c4a"), .42*light)
	p.glow(x, y, 250*far, 250*far, hex("#ffe0a0"), .55*light)
	swing := p.shaded(.8*(1-light)).to(x, y-420*size)
	if !a.prefs.Still {
		swing = swing.turned(1.1 * math.Sin(a.now/1300))
	}
	swing.sized(size).picture(a.kit.picture("stops/lamp"), -60, 0, 120, 500)
}

// flicker is how far a flame's light reaches now, next to how far it usually does.
func (a *app) flicker() float64 {
	if a.prefs.Still {
		return 1
	}
	return 1 + .05*math.Sin(a.now/190) + .03*math.Sin(a.now/71)
}

// endsOfTheLine is the ground where they can reach you, and where they can shoot you from.
func (a *app) endsOfTheLine(p pen) {
	front, back := sim.Rank(a.view.FrontRanks), sim.Rank(a.view.Ranks-a.view.BackRanks)
	stretch(p, red, 600, rankX(front-1)+107)
	stretch(p, hex("#58aefc"), rankX(back)-107, rankX(sim.Rank(a.view.Ranks-1))+107)
}

// stretch is a strip of the floor, with its far edge lit.
func stretch(p pen, c color.RGBA, from, to float64) {
	p.shape(faint(c, .2), from, 676, to, 676, to+22, 776, from-22, 776)
	p.shape(faint(c, .75), from, 676, to, 676, to+1, 683, from-2, 683)
}

var rungs = []float64{405, 322, 243, 166}

// rungY is where a plan hangs, by how many turns until it lands.
func rungY(lands int) float64 { return rungs[min(len(rungs), max(1, lands))-1] }

// lines is the turns to come, with how hard they'll all hit on each.
func (a *app) lines(p pen) {
	for i, y := range rungs {
		if i == 0 {
			p.box(180, y-2, 1700, 4, faint(red, .53))
			p.symbol(sim.SignEnding, 146, y, 26, hex("#ffb3a8"))
		} else {
			p.dots(180, 1880, 9, y, 3, faint(bone, .17))
			for d := range i {
				p.dot(152-float64(d)*15, y, 4.5, hex("#86e0e6"))
			}
		}
		a.total(p, i, y)
	}
}

func (a *app) total(p pen, i int, y float64) {
	n := 0
	if i < len(a.view.Coming) {
		n = a.view.Coming[i]
	}
	line := sim.Signs{{Means: sim.SignDamaging, N: n}}
	switch {
	case i == 0 && n == 0:
		p.unhurt(youAt, y, 46)
	case i == 0:
		p.plaque(line, youAt, y, 46, blood, onlyIn(cream))
	case n > 0:
		p.signs(line, youAt, y, 34, middle, onlyIn(rose))
	}
}

// unhurt is a knife that won't do anything to you. A sign never says 0, so it's put together
// here.
func (p pen) unhurt(x, y, size float64) {
	const zero = "0"
	n := p.kit.width(bold, size*.92, zero) + size*.05
	w := n + size
	p.arrowed(x-w/2-size*.43, y-size*.68, w+size*.86, size*1.36, size*.27, ink)
	p.write(bold, size*.92, x-w/2, y, bone, left, zero)
	p.symbol(sim.SignDamaging, x-w/2+n+size/2, y, size, faint(bone, .6))
}

// aimedAt is the enemy or place you're aiming something at, or -1.
func (a *app) aimedAt() sim.Rank {
	if at := a.aimedTarget(); at >= 0 {
		return a.held().Targets[at].At
	}
	return -1
}

func rankID(at sim.Rank) string { return fmt.Sprintf("rank%d", at) }

func (a *app) drawYou(p pen) {
	v := a.view
	you := a.you()
	a.ailing(p, you, youTall)
	p = a.camera.beside(p)
	lose := v.Loses
	if c := a.held(); c != nil && !c.Targeted {
		lose = max(lose, c.Then.Loses)
	}
	p.health(youAt, floor+8, 250, v.Health, v.MaxHealth, lose, green)
	if v.Block > 0 {
		p.symbol(sim.SignBlocking, youAt-146, floor+22, 62, blue)
		p.carved(27, youAt-146, floor+19, 3, cream, ink, fmt.Sprint(v.Block))
		a.keptBlock(p)
	}
	if v.Dies {
		p.symbol(sim.SignDying, youAt, floor-youTall-44, 58, red)
	}
	a.coins(p, v.Auras, youAt, 30, 250, 0)
	a.zone(zone{id: "you", x: youAt - 110, y: floor - youTall, w: 220, h: youTall + coinsEnd - floor, drop: a.dropped, tip: func() *tip { return a.aboutYou() }})
}

// keptBlock is how much of your block stays, under the rest of it.
func (a *app) keptBlock(p pen) {
	if n := a.view.KeptBlock; n > 0 {
		p.symbol(sim.SignBlocking, youAt-146, floor+70, 40, lamp)
		p.carved(20, youAt-146, floor+68, 3, cream, ink, fmt.Sprint(n))
	}
}

func (a *app) aboutYou() *tip {
	v := a.view
	t := says(v.Adventurer.Name, v.Adventurer.Passive)
	if v.KeptBlock > 0 {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignBlocking, N: v.KeptBlock}}, text: "Permanent block. It stays until damage uses it up, or the fight ends"})
	}
	if v.Loses > 0 {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignHurting, N: v.Loses}}, text: pick(v.Dies, "Health you lose when your turn ends. This kills you", "Health you lose when your turn ends")})
	}
	if v.Dodges.Damage > 0 {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignDodged, N: v.Dodges.Damage}}, text: fmt.Sprintf("Damage you dodge. This uses %d exertion", v.Dodges.Cost)})
	}
	t.rows = append(t.rows, a.aurasInWords(a.affecting(v.Auras))...)
	if v.Warning != "" {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignBadCard}}, text: v.Warning})
	}
	return t
}

func (a *app) aurasInWords(auras []player.Aura) []tipRow {
	var rows []tipRow
	for _, each := range auras {
		rows = append(rows, tipRow{signs: a.auraSign(each), name: each.Name, lasts: each.Lasts, text: sentence(each.Text)})
	}
	return rows
}

func (a *app) auraSign(each player.Aura) sim.Signs {
	s := each.Sign
	s.Turns, s.N = each.Left, each.Stacks
	if s.N == 0 {
		s.N = each.Sign.N
	}
	return sim.Signs{s}
}

// affecting is whatever's true about someone for now. Your class's effects aren't, unless they've
// something to count, because they're always true and have a screen of their own.
func (a *app) affecting(auras []player.Aura) []player.Aura {
	return slices.DeleteFunc(slices.Clone(auras), func(each player.Aura) bool {
		return each.Stacks == 0 && a.kit.picture("coins/"+string(each.ID)) == nil
	})
}

// Where the coins under someone go. Two rows have to fit between their health and your cards.
const (
	coinsAt     = floor + 84
	coinsEnd    = coinsAt + 26 // you can point at them as far down as this
	coinsApart  = 35.0
	coinsPaired = 25.0 // the biggest they can be in two rows
	coinsSmall  = 20.0 // any smaller than this in one row, and they go in two
	dotRoom     = 32.0 // for the dot that marks a rank, in the middle of the upper row
)

// coins is what's stuck to someone. The gap is for anything the upper of two rows has to go around.
// How strong each one is only shows when you point at them, because it never changes.
func (a *app) coins(p pen, auras []player.Aura, x, size, room, gap float64) {
	var line sim.Signs
	for _, each := range a.affecting(auras) {
		sign := a.auraSign(each)[0]
		sign.N = each.Stacks
		line = append(line, sign)
	}
	groups, size := a.kit.layCoins(line, size, room, gap)
	for _, g := range groups {
		p.signs(g.line, x+g.x, g.y, size, g.from, onDark)
	}
}

// coinGroup is some coins side by side. Its place is from the middle of whoever has them.
type coinGroup struct {
	line sim.Signs
	x, y float64
	from align
}

// layCoins splits them into two rows if they'd be too small to read in one, and says how big to
// make them.
func (k *kit) layCoins(line sim.Signs, size, room, gap float64) ([]coinGroup, float64) {
	fits := func(size float64, row sim.Signs, room float64) float64 {
		return size * min(1, room/max(1, k.signsWidth(row, size)))
	}
	if one := fits(size, line, room); one >= coinsSmall {
		return []coinGroup{{line, 0, coinsAt, middle}}, one
	}
	const upper, lower = coinsAt - coinsApart*.8, coinsAt + coinsApart*.2
	side := (len(line) + 1) / 4 // of the gap
	most := min(size, coinsPaired)
	if gap == 0 {
		half := (len(line) + 1) / 2
		return []coinGroup{{line[:half], 0, upper, middle}, {line[half:], 0, lower, middle}}, fits(most, line[:half], room)
	}
	groups := []coinGroup{{line[:side], -gap / 2, upper, right}, {line[side : 2*side], gap / 2, upper, left}, {line[2*side:], 0, lower, middle}}
	return groups, min(fits(most, groups[0].line, (room-gap)/2), fits(most, groups[2].line, room))
}

// health is a bar, with the part that's about to go in stripes.
func (p pen) health(x, y, w float64, now, most, lose int, c color.RGBA) {
	const tall = 28.0
	p.box(x-w/2, y, w, tall, ink)
	in := w - 8
	part := func(n int) float64 { return in * min(1, max(0, float64(n)/float64(max(1, most)))) }
	p.box(x-in/2, y+4, in, tall-8, hex("#46293a"))
	p.box(x-in/2, y+4, part(now), tall-8, c)
	if lose = min(lose, now); lose > 0 {
		from, wide := x-in/2+part(now-lose), part(now)-part(now-lose)
		p.box(from, y+4, wide, tall-8, rose)
		for s := 0.0; s+5 < wide; s += 11 {
			p.shape(cream, from+s+5, y+4, from+min(wide, s+10), y+4, from+s+5, y+tall-4, from+s, y+tall-4)
		}
	}
	p.carved(26, x, y+tall/2, 3.4, cream, ink, fmt.Sprint(max(0, now)))
}

func foeHeight(e player.Enemy) float64 {
	switch {
	case e.MaxHealth >= 60:
		return 196
	case e.MaxHealth >= 34:
		return 188
	}
	return foeTall
}

func (a *app) enemy(p pen, e player.Enemy) {
	who := a.people[e.Num]
	if who == nil || who.gone {
		return
	}
	t, aimed := a.aimingAt(e.At)
	if !aimed {
		t.Loses = a.otherLoss(e.At)
		t.Dies = t.Loses > 0 && t.Loses >= e.Health
	}
	if at := a.targetAt(e.At); at != nil {
		p.glow(who.x, 560, 120, 175, pick(at.Super, p.kit.colour(sim.SignBonusCard, onDark), pale), pick(aimed, .55, .24))
	}
	a.ailing(p, who, foeHeight(e))
	if who.died == 0 {
		a.aboutThem(a.camera.beside(p), e, who, t)
	}
}

// aimingAt is what would happen to whoever's there, if you're aiming something at them.
// Otherwise it's nothing.
func (a *app) aimingAt(at sim.Rank) (player.Target, bool) {
	t := a.targetAt(at)
	if t == nil || a.aimedAt() != at {
		return player.Target{}, false
	}
	return *t, true
}

// otherLoss previews cleave and area attacks on the enemies they would
// actually hit, without making those secondary targets selectable.
func (a *app) otherLoss(at sim.Rank) int {
	if target := a.targetAt(a.aimedAt()); target != nil {
		return target.Others[at]
	}
	if c := a.considering(); c != nil {
		return c.Losses[at]
	}
	return 0
}

// aboutThem is everything around an enemy: their health, and what they're about to do.
func (a *app) aboutThem(p pen, e player.Enemy, who *actor, t player.Target) {
	wide := pick(e.MaxHealth >= 34, 210.0, 138)
	p.health(who.x, floor+8, wide, e.Health, e.MaxHealth, t.Loses, hex("#e0483a"))
	if e.Shelter.Percent > 0 {
		p.sheltered(who.x-wide/2-4, floor+22)
	}
	a.coins(p, e.Auras, who.x, 27, 206, dotRoom)
	a.plan(p, e, who.x, t.Breaks)
	if t.Dies {
		p.symbol(sim.SignDying, who.x, 545, 96, red)
	}
	a.zone(zone{id: rankID(e.At), x: who.x - 105, y: 130, w: 210, h: coinsEnd - 130, do: a.aimAt(e.At), drop: a.aimAt(e.At), tip: func() *tip { return a.aboutEnemy(e) }})
}

// sheltered is the shield on the end of someone's health bar, while hits hardly hurt them.
func (p pen) sheltered(x, y float64) {
	p.symbol(sim.SignBlocking, x, y, 58, ink)
	p.box(x, y-15, 13, 24, ink) // half of it is hollow, and the bar would show through
	p.symbol(sim.SignBlocking, x, y, 46, blue)
}

func (a *app) aimAt(at sim.Rank) func() {
	return func() {
		if a.targetAt(at) != nil {
			a.use(at, "", nil)
		}
	}
}

func sentence(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (a *app) aboutEnemy(e player.Enemy) *tip {
	t := noting(e.Name, e.Plan, unsaid(e))
	if e.Breaks > 0 {
		t.rows = slices.Insert(t.rows, 1, tipRow{signs: sim.Signs{{Means: sim.SignBreaking, N: e.Breaks}}, text: "Damage you need to break this move"})
	}
	if text := e.Shelter.Describe(); text != "" {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignBlocking}}, text: text})
	}
	if e.FromBack {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignRetreats}}, text: "It must be in the back ranks to do this"})
	}
	t.rows = append(t.rows, a.aurasInWords(e.Auras)...)
	if e.Leaves != "" {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignDying}}, text: "If you defeat it, " + e.Leaves})
	}
	return t
}

// unsaid is what the things in their plan mean, apart from any that's already on them, because
// that has a row of its own.
func unsaid(e player.Enemy) []sim.Note {
	return slices.DeleteFunc(slices.Clone(e.Notes), func(n sim.Note) bool {
		return slices.ContainsFunc(e.Auras, func(on player.Aura) bool { return on.Name == n.Name && on.Text == n.Text })
	})
}

// plan is what someone's about to do, on a cord over their head. The lower it is, the sooner.
func (a *app) plan(p pen, e player.Enemy, x float64, breaks bool) {
	if at := a.snapped[e.Num]; at > 0 && a.now-at < 620 {
		t := (a.now - at) / 620
		p.faded(1-t).to(x, a.signsAt[e.Num]+140*t*t).turned(40*t).symbol(sim.SignBreaking, 0, 0, 110-20*t, lamp)
	}
	if len(e.Signs) == 0 {
		return
	}
	y := a.signsAt[e.Num]
	p.box(x-1.5, 70, 3, max(0, y-90), faint(bone, .47))
	q := p
	if breaks {
		q = p.faded(.35)
	}
	a.hangs(q, e, x, y)
	if breaks {
		p.symbol(sim.SignBreaking, x, y, 100, ink)
		p.symbol(sim.SignBreaking, x, y, 88, lamp)
	}
}

func (a *app) hangs(p pen, e player.Enemy, x, y float64) {
	size, c, on := 44.0, ink, onDark
	if e.Lands == 1 {
		size, c, on = 52, pick(e.Hits > 0, blood, plum), onlyIn(cream)
	}
	if w := a.kit.signsWidth(e.Signs[0], size); w > 178 {
		size *= 178 / w
	}
	p.plaque(uncounted(e.Signs[0]), x, y, size, c, on)
	a.more(p, e, x, y+size*.68+17)
}

// uncounted leaves off how strong each coin is. Pointing at whoever's giving it out says so.
func uncounted(line sim.Signs) sim.Signs {
	line = slices.Clone(line)
	for i := range line {
		if line[i].Coin {
			line[i].N = 0
		}
	}
	return line
}

// breaking is whether you might be about to break an attack, because you're thinking about
// hitting someone, or looking at them.
func (a *app) breaking(e player.Enemy) bool {
	return e.Breaks > 0 && (a.hot(rankID(e.At)) || harms(a.considering()))
}

func harms(c *player.Card) bool {
	return c != nil && slices.ContainsFunc(slices.Concat(c.Signs...), func(s sim.Sign) bool {
		return s.Means == sim.SignDamaging || s.Means == sim.SignSweeping
	})
}

// more is whatever else there is to say about a plan, under it.
func (a *app) more(p pen, e player.Enemy, x, y float64) {
	lines := slices.Clone(e.Signs[1:])
	if a.breaking(e) {
		lines = slices.Insert(lines, 0, sim.Signs{{Means: sim.SignBreaking, N: e.Breaks}})
	}
	for _, line := range lines {
		line = uncounted(line)
		w := min(200, a.kit.signsWidth(line, 25)+24)
		p.box(x-w/2, y-17, w, 33, ink)
		on := onDark
		if line[0].Means == sim.SignBreaking {
			on = onlyIn(lamp)
		}
		p.fittedSigns(line, x, y, 25, w-20, middle, on)
		y += 34
	}
}

// strike is lightning.
func (a *app) strike(p pen) {
	since := a.now - a.struckAt
	if a.struckAt == 0 || since > 320 {
		return
	}
	x, q := rankX(a.struck), p.faded(1-since/320)
	q.glow(x, 420, 260, 460, hex("#bff4f7"), .8)
	q.shape(white, x+34, 0, x-46, 330, x-4, 322, x-38, 690, x+58, 262, x+12, 272, x+70, 0)
}

// waiting is who's behind them, and who'll be getting back up.
func (a *app) waiting(p pen) {
	if n := len(a.view.Waiting); n > 0 {
		p.plaque(sim.Signs{{Means: "them", N: n, Plus: true}}, 1850, 560, 30, ink, onDark)
		a.zone(zone{id: "waiting", x: 1800, y: 535, w: 110, h: 50, tip: saying("Waiting for room", a.view.Waiting...)})
	}
	if n := len(a.view.GettingUp); n > 0 {
		p.plaque(sim.Signs{{Means: sim.SignDying, N: n}, {Means: sim.SignThen}, {Means: sim.SignGrowing}}, 1800, 610, 30, ink, onDark)
		a.zone(zone{id: "rising", x: 1700, y: 585, w: 210, h: 50, tip: saying("Getting back up next turn, unless you defeat the others first", a.view.GettingUp...)})
	}
}

// spot is where something you've put in the line is. If it isn't the first in its rank, it's a
// little to the right of the one before.
type spot struct {
	player.Placed
	i     int // which it is in the view
	x     float64
	along float64 // how far right of the middle of its rank
}

func (s spot) id() string { return fmt.Sprintf("placed%d", s.Num) }

func (a *app) spots() []spot {
	var all []spot
	count := map[sim.Rank]int{}
	for i, each := range a.view.Placed {
		along := 26 * float64(count[each.At])
		all = append(all, spot{Placed: each, i: i, x: rankX(each.At) + along, along: along})
		count[each.At]++
	}
	return all
}

// underfoot is what you've put in the line. Whoever's there stands in front of it, and the first
// in a rank is in front of the rest.
func (a *app) underfoot(p pen) {
	for _, s := range slices.Backward(a.spots()) {
		switch {
		case a.from == "placed" && a.which == s.i:
			p.glow(s.x, floor-30, 150, 130, lamp, .85)
		case a.hot(s.id()):
			p.glow(s.x, floor-30, 140, 120, pale, .4)
		}
		a.standing(p, s)
	}
}

// standing is one of them, or its card if nobody's drawn it.
func (a *app) standing(p pen, s spot) {
	const size, feet = 190.0, 200.0 / 240 // how far down the picture the floor is
	if img := a.kit.picture(placedArt(s.ID)); img != nil {
		p.picture(img, s.x-size/2, floor-size*feet, size, size)
		return
	}
	p.to(s.x-84, floor-86).turned(-3).sized(.28).card(faceOf(s.ID, s.Name, s.Face))
}

func placedArt(id sim.CardID) string { return "placed/" + string(id) }

// placed is what you can do with what's in the line, and the empty places you could put more.
func (a *app) placed(p pen) {
	for _, s := range a.spots() {
		if s.Left > 0 {
			p.signs(sim.Signs{{Means: sim.SignLater, N: s.Left}}, s.x-84-s.along, floor-78-s.along*1.2, 26, middle, onDark)
		}
		a.placedZone(s)
	}
	a.emptyRanks(p)
}

// placedZone is where you point at one. If someone's standing there, it's only the edge of it, so
// you can still point at them.
func (a *app) placedZone(s spot) {
	z := zone{id: s.id(), x: s.x - 80, y: floor - 110, w: 160 - s.along, h: 135, tip: func() *tip { return noting(s.Name, s.Text, s.Notes) }}
	if a.taken(s.At) {
		z.x, z.w = s.x-105, 47
	}
	if len(s.Moves) > 0 {
		z.do, z.lift = func() { a.choose("placed", s.i) }, func() { a.pickUp("placed", s.i) }
	}
	a.zone(z)
}

// taken is whether an enemy's standing in a rank.
func (a *app) taken(at sim.Rank) bool {
	return slices.ContainsFunc(a.view.Enemies, func(e player.Enemy) bool { return e.At == at })
}

func (a *app) emptyRanks(p pen) {
	c := a.held()
	if c == nil {
		return
	}
	for _, t := range c.Targets {
		if a.taken(t.At) {
			continue
		}
		x := rankX(t.At)
		p.glow(x, floor+30, 110, 60, lamp, pick(a.aimedAt() == t.At, .8, .4))
		p.dot(x, floor+40, 15, lamp)
		p.dot(x, floor+40, 9, ink)
		a.zone(zone{id: rankID(t.At), x: x - 105, y: 300, w: 210, h: 490, do: a.aimAt(t.At), drop: a.aimAt(t.At)})
	}
}

// chains is any you've started, and what finishing would earn.
func (a *app) chains(p pen) {
	for i, c := range a.view.Chains {
		n := len(c.Done)
		x, y := 406.0+float64(i)*210, 936.0
		p.arrowed(x-100, y-20, 200, 40, 9, pale)
		p.symbol(sim.SignChaining, x-70, y, 27, ink)
		p.write(bold, 21, x-48, y, ink, left, fmt.Sprintf("%d/%d", n, n+len(c.Left)))
		p.symbol(sim.SignThen, x+18, y, 15, ink)
		p.symbol(sim.SignBonusCard, x+52, y, 30, p.kit.colour(sim.SignBonusCard, onPaper))
		a.zone(zone{id: fmt.Sprintf("chain%d", i), x: x - 100, y: y - 20, w: 200, h: 40, tip: saying(c.Earns, "You've played "+join(c.Done), "Next: "+join(c.Left))})
	}
}

func join(names []string) string {
	all := ""
	for i, n := range names {
		all += pick(i == 0, "", ", then ") + n
	}
	return all
}

// arrow goes from the card you're holding to where you're pointing.
func (a *app) arrow(p pen) {
	c := a.held()
	if c == nil || len(c.Targets) == 0 {
		return
	}
	x, y := a.heldAt()
	u, v := a.in.x, a.in.y
	if at := a.aimedAt(); at >= 0 {
		u, v = rankX(at)-54, 575
	}
	if math.Hypot(u-x, v-y) < 60 || v > 800 {
		return
	}
	bend := (u - x) * .1
	for _, each := range []struct {
		thick float64
		c     color.RGBA
	}{{20, ink}, {10, lamp}} {
		p.bow(x, y, u, v, bend, each.thick, each.c)
	}
	p.arrowhead(u, v)
}

// bow is a dashed line that leaves upwards and arrives sideways.
func (p pen) bow(x, y, u, v, bend, thick float64, c color.RGBA) {
	const steps = 22
	at := func(t float64) (float64, float64) {
		cx, cy := x-bend, v+(y-v)*.12
		return (1-t)*(1-t)*x + 2*t*(1-t)*cx + t*t*u, (1-t)*(1-t)*y + 2*t*(1-t)*cy + t*t*v
	}
	for i := range steps {
		ax, ay := at(float64(i) / steps)
		bx, by := at((float64(i) + .64) / steps)
		p.curve(ax, ay, bx, by, (bx-ax)/3, thick, c)
	}
}

func (p pen) arrowhead(x, y float64) {
	p.shape(ink, x-14, y-38, x+48, y, x-14, y+38)
	p.shape(lamp, x-6, y-26, x+37, y, x-6, y+26)
}

// heldAt is the top of the card you're holding.
func (a *app) heldAt() (x, y float64) {
	if a.from == "ability" {
		return abilityX + 44, 960
	}
	if a.from == "hand" && a.which < len(a.sprites) {
		s := a.sprites[a.which]
		return s.x, s.y - cardHigh*s.k
	}
	if a.from == "placed" && a.which < len(a.view.Placed) {
		return rankX(a.view.Placed[a.which].At), floor - 90
	}
	n := len(a.view.Equipped)
	return gearX(a.which, n) + gearStep(n)/2, 960
}
