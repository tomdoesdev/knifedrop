package main

import (
	"cmp"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

// fight is a fight. Attacks hang over whoever's making them, and come down a line each turn.
func (a *combatScene) draw(p pen) {
	p = p.to(a.jolt())
	a.stage(a.camera.through(p.to(0, a.lowered())))
	a.inFront(a.camera.beside(p))
	if a.flash > .02 {
		a.veil(p, faint(pick(a.struckAt == a.now || a.now-a.struckAt < 200, white, red), a.flash*.4))
	}
}

// stage is the room, and everyone in it. The pen has already been lowered, and this lowers where you can press.
func (a *combatScene) stage(p pen) {
	a.shift += a.lowered()
	defer func() { a.shift -= a.lowered() }()
	a.backdrop(p, hallName(a.view.Row), 8)
	p.box(0, high, wide, lift+1, ink) // under the picture, which has been lifted
	a.endsOfTheLine(p)
	a.lines(a.camera.beside(p))
	a.lamplight(p, 512, 276, .84)
	a.totals(a.camera.beside(p))
	a.drawRankDots(p)
	a.zone(zone{id: "field", y: a.ceiling(), w: wide, h: 790 - a.ceiling(), drop: a.dropped, do: a.letGo})
	a.underfoot(p)
	a.veil(p, a.camera.dimmed())
	a.stained(p)
	a.links(p)
	a.drawYou(p)
	for _, e := range slices.Backward(a.view.Enemies) {
		a.enemy(p, e)
	}
	a.scattered(p)
	a.crossings(p)
	a.flaring(p)
	a.placed(p)
	a.strike(p)
}

// inFront is what you're holding, and everything you can press.
func (a *combatScene) inFront(p pen) {
	a.atBottom(p, a.yours)
	a.atBottom(p, a.piles)
	a.atBottom(p, a.redrawButton)
	a.atBottom(p, a.chains)
	a.hand(p)
	a.looseDice(p)
	a.arrow(p)
	a.atBottom(p, a.endButton)
	a.topBar(p)
	a.atTop(p, a.waiting)
	a.atBottom(p, a.waysToPlay)
	a.atBottom(p, a.swaps)
	a.atBottom(p, a.bendingNow)
	a.atBottom(p, a.choosingDice)
	a.searching(p)
}

func pick[T any](yes bool, a, b T) T {
	if yes {
		return a
	}
	return b
}

// drawRankDots marks each rank on the floor and lights up the held card's effective range.
func (a *combatScene) drawRankDots(p pen) {
	c := a.held()
	bonus := p.kit.colour(sim.SignBonusCard, onDark)
	aimed := a.aimedAt()
	for i := range sim.Rank(a.view.Ranks) {
		x := rankX(i)
		if aimed == i && len(c.Range) > 0 {
			p.dot(x, floor+54, 16, cream)
			p.dot(x, floor+54, 13, ink)
		}
		if c != nil && slices.Contains(c.Range, i) {
			p.glow(x, floor+54, 90, 34, bonus, .5)
			p.dot(x, floor+54, 13, ink)
			p.dot(x, floor+54, 10, bonus)
			continue
		}
		p.dot(x, floor+54, 9, fog)
		p.dot(x, floor+54, 6, rankFloor)
	}
}

// hall is the room you're in, with a lamp on the left.
func (a *runUI) hall(p pen) {
	a.backdrop(p, hallName(a.view.Row), 8)
	a.lamplight(p, 96, 262, 1)
}

func (a *ui) lamplight(p pen, x, y, size float64) { a.lantern(p, x, y, size, 1) }

// lantern is a lamp hanging from the ceiling. It gives no light at 0, and all of it at 1.
func (a *ui) lantern(p pen, x, y, size, light float64) {
	far := size * a.flicker()
	p.glow(x, y, 640*far, 640*far, ember, .42*light)
	p.glow(x, y, 250*far, 250*far, pale, .55*light)
	swing := p.shaded(.8*(1-light)).to(x, y-420*size)
	swing = swing.turned(a.dawdle(1.1, 1300))
	swing.box(-4*size, -1000, 8*size, 1004, ink) // more cord, for a tall window
	swing.sized(size).picture(a.kit.picture("stops/lamp"), -60, 0, 120, 500)
}

// flicker is how far a flame's light reaches now, next to how far it usually does.
func (a *ui) flicker() float64 {
	return 1 + a.dawdle(.05, 190) + a.dawdle(.03, 71)
}

// endsOfTheLine is the ground where they can reach you, and where they can shoot you from.
func (a *combatScene) endsOfTheLine(p pen) {
	front, back := sim.Rank(a.view.FrontRanks), sim.Rank(a.view.Ranks-a.view.BackRanks)
	const half = ranksApart / 2
	stretch(p, red, rankX(0)-half, rankX(front-1)+half)
	stretch(p, blue, rankX(back)-half, rankX(sim.Rank(a.view.Ranks-1))+half)
}

// stretch is a strip of the floor, with its far edge lit.
func stretch(p pen, c color.RGBA, from, to float64) {
	p.shape(faint(c, .13), from, 676, to, 676, to+22, 776, from-22, 776)
	p.shape(faint(c, .6), from, 676, to, 676, to+1, 681, from-1, 681)
}

// rungs is where the lines are on a screen with no spare room: this turn's, and then the ones after it.
var rungs = []float64{324, 264, 210, 160}

// lines is the turns to come. Only this turn's is red.
func (a *combatScene) lines(p pen) {
	var later [3]float64
	for i := range later {
		later[i] = a.rung(i + 1)
	}
	p.drawGuides(later[:])
	for i, y := range later {
		for d := range i + 1 {
			p.diamond(150-float64(d)*20, y, 7, aqua)
		}
	}
	p.box(170, rungs[0]-2, 1710, 4, faint(blood, .85))
	p.symbol(sim.SignEnding, 146, rungs[0], 30, red)
}

// totals is how hard they'll all hit on each turn. While you're choosing a card, it's what would be left, with
// what it is now crossed out.
func (a *combatScene) totals(p pen) {
	now, then := a.view.Coming, a.view.Coming
	forecast := a.aftermath()
	if forecast.Turn != nil {
		then = forecast.Turn.Coming
	}
	for i := range rungs {
		if i == 0 && a.unsure(forecast) {
			p.carved(44, youAt, a.rung(i), 4, cream, ink, "?")
			continue
		}
		n, was, y := incoming(then, i), incoming(now, i), a.rung(i)
		w := a.total(p, i, n, y)
		if was != n {
			p.crossed(youAt-w/2-16, y, pick(i == 0, 34.0, 28), fmt.Sprint(was))
		}
	}
}

// unsure is whether this turn depends on a hidden draw or roll, or on a rule that's broken.
func (a *combatScene) unsure(then sim.Aftermath) bool {
	if then.Turn == nil {
		return then.Uncertain || a.view.Unknown
	}
	return then.Uncertain || then.Turn.Uncertain
}

// A resolved turn can end the fight, leaving no later attacks to show.
func incoming(all []int, i int) int {
	if i < len(all) {
		return all[i]
	}
	return 0
}

// total says how wide it was.
func (a *combatScene) total(p pen, i, n int, y float64) float64 {
	line := sim.Signs{{Means: sim.SignDamaging, N: n}}
	switch {
	case i == 0 && n == 0:
		return p.unhurt(youAt, y, 52)
	case i == 0:
		return p.flag(line, youAt, y, 52, blood, onlyIn(cream))
	case n > 0:
		return p.signs(line, youAt, y, 34, middle, onlyIn(rose))
	}
	return 40
}

// crossed is a number that isn't true any more. x is its right edge.
func (p pen) crossed(x, y, size float64, s string) {
	w := p.kit.width(bold, size, s)
	p.write(bold, size, x, y, fog, right, s)
	p.box(x-w-5, y-1.5, w+10, 3, fog)
}

// flag is for whatever happens this turn. It says how wide it was.
func (p pen) flag(line sim.Signs, x, y, size float64, c color.RGBA, on ground) float64 {
	w := p.banner(x, y, p.kit.signsWidth(line, size), size, c)
	p.signs(line, x, y, size, middle, on)
	return w
}

// banner is a flag with nothing on it yet, for something this wide.
func (p pen) banner(x, y, w, size float64, c color.RGBA) float64 {
	k, half := size/54, w/2+size*.32
	cloth := func(in float64, c color.RGBA) {
		p.shape(c, x-half+in, y-38*k+in, x+half-in, y-38*k+in, x+half-in, y+26*k-in*.7, x, y+50*k-in*1.3, x-half+in, y+26*k-in*.7)
	}
	cloth(0, ink)
	cloth(6*k, c)
	return 2 * half
}

// unhurt is a knife that won't do anything to you. A sign never says 0, so it's put together
// here.
func (p pen) unhurt(x, y, size float64) float64 {
	const zero = "0"
	n := p.kit.width(bold, size*.92, zero) + size*.05
	w := n + size
	across := p.banner(x, y, w, size, dull)
	p.write(bold, size*.92, x-w/2, y, dullWords, left, zero)
	p.symbol(sim.SignDamaging, x-w/2+n+size/2, y, size, dullWords)
	return across
}

// aftermath is what whatever you're holding or pointing at would mean for you.
func (a *combatScene) aftermath() sim.Aftermath {
	if t := a.selectedTarget(); t != nil {
		return t.Then
	}
	if c := a.considering(); c != nil && !c.Targeted && c.Playable {
		return c.Then
	}
	return sim.Aftermath{}
}

// wouldLose is the health you'd lose, if you did that and then ended your turn. It can end it by itself.
func (a *combatScene) wouldLose() (lose int, dies bool) {
	then := a.aftermath()
	if a.unsure(then) {
		return 0, false
	}
	if then.Turn != nil {
		return then.Turn.Loses, then.Turn.Dies
	}
	return a.view.Loses, a.view.Dies
}

// aimedAt is the enemy or place you're aiming something at, or -1.
func (a *combatScene) aimedAt() sim.Rank {
	if t := a.selectedTarget(); t != nil {
		return t.At
	}
	return -1
}

func rankID(at sim.Rank) string { return fmt.Sprintf("rank%d", at) }

func (a *combatScene) drawYou(p pen) {
	v := a.view
	you := a.you()
	a.ailing(p, you, youTall)
	p = a.camera.beside(p)
	lose, dies := a.wouldLose()
	p.health(youAt, floor+8, 250, v.Health, v.MaxHealth, lose, green)
	if v.Block > 0 {
		p.symbol(sim.SignBlocking, youAt-146, floor+22, 62, blue)
		p.carved(27, youAt-146, floor+19, 3, cream, ink, fmt.Sprint(v.Block))
		a.keptBlock(p)
	}
	if dies && !a.busy() {
		p.symbol(sim.SignDying, youAt, floor-youTall*.55, 110, ink)
		p.symbol(sim.SignDying, youAt, floor-youTall*.55, 96, red)
	}
	a.coins(p, v.Auras, youAt, 30, 250, 0)
	a.zone(zone{id: "you", x: youAt - 110, y: floor - youTall, w: 220, h: youTall + coinsEnd - floor, drop: a.dropped, tip: a.aboutYou, between: a.clearOfPlans(), spread: tipSpread})
}

// keptBlock is how much of your block stays, under the rest of it.
func (a *combatScene) keptBlock(p pen) {
	if n := a.view.KeptBlock; n > 0 {
		p.symbol(sim.SignBlocking, youAt-146, floor+70, 40, lamp)
		p.carved(20, youAt-146, floor+68, 3, cream, ink, fmt.Sprint(n))
	}
}

func (a *runUI) aboutYou() *tip {
	v := a.view
	t := says(v.Adventurer.Name, v.Adventurer.Passive)
	t.line(v.KeptBlock > 0, "Permanent block. It stays until damage uses it up, or the fight ends", sim.Sign{Means: sim.SignBlocking, N: v.KeptBlock})
	t.line(v.Loses > 0, pick(v.Dies, "Health you lose when your turn ends. This kills you", "Health you lose when your turn ends"), sim.Sign{Means: sim.SignHurting, N: v.Loses})
	t.line(v.Dodges.Damage > 0, fmt.Sprintf("Damage you dodge. This uses %d exertion", v.Dodges.Cost), sim.Sign{Means: sim.SignDodged, N: v.Dodges.Damage})
	t.rows = append(t.rows, a.aurasInWords(a.affecting(v.Auras))...)
	return t
}

func (a *runUI) aurasInWords(auras []player.Aura) []tipRow {
	var rows []tipRow
	for _, each := range auras {
		rows = append(rows, tipRow{signs: a.auraSign(each), name: each.Name, lasts: each.Lasts, text: sentence(each.Text)})
	}
	return rows
}

func (a *runUI) auraSign(each player.Aura) sim.Signs {
	s := each.Sign
	s.Turns, s.N = each.Left, cmp.Or(each.Stacks, s.N)
	return sim.Signs{s}
}

// affecting is whatever's true about someone for now. Your class's effects aren't, unless they've
// something to count, because they're always true and have a screen of their own.
func (a *runUI) affecting(auras []player.Aura) []player.Aura {
	return slices.DeleteFunc(slices.Clone(auras), func(each player.Aura) bool {
		return each.Passive && each.Stacks == 0 && a.kit.picture("coins/"+string(each.ID)) == nil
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
func (a *runUI) coins(p pen, auras []player.Aura, x, size, room, gap float64) {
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
	p.box(x-in/2, y+4, in, tall-8, healthLost)
	p.box(x-in/2, y+4, part(now), tall-8, c)
	if lose = min(lose, now); lose > 0 {
		from, wide := x-in/2+part(now-lose), part(now)-part(now-lose)
		p.box(from, y+4, wide, tall-8, rose)
		for s := 0.0; s+5 < wide; s += 11 {
			p.shape(cream, from+s+5, y+4, from+min(wide, s+10), y+4, from+s+5, y+tall-4, from+s, y+tall-4)
		}
	}
	p.carved(26, x, y+tall/2, 3.4, cream, ink, fmt.Sprint(max(0, now)))
	if lose > 0 {
		p.carved(28, x+w/2+30, y+tall/2, 3.4, losing, ink, fmt.Sprintf("−%d", lose))
	}
}

func foeHeight(e player.Enemy) float64 {
	switch {
	case e.MaxHealth >= 60:
		return foeTall * .96
	case e.MaxHealth >= 34:
		return foeTall * .92
	}
	return foeTall
}

func (a *combatScene) enemy(p pen, e player.Enemy) {
	who := a.people[e.Num]
	if who == nil || who.gone {
		return
	}
	t, aimed := a.aimingAt(e.At)
	if !aimed {
		t.Dies = t.Loses > 0 && t.Loses >= e.Health
	}
	if at := a.targetAt(e.At); at != nil {
		p.glow(who.x, floor-170, 160, 230, pick(at.Super, p.kit.colour(sim.SignBonusCard, onDark), pale), pick(aimed, .55, .2))
	}
	a.ailing(p.shaded(pick(a.spared(e, t), .5, 0)), who, foeHeight(e))
	if who.died == 0 {
		a.aboutThem(a.camera.beside(p), e, who, t)
	}
}

// spared is whether you can't aim at this one, or you're aiming at somebody else and it wouldn't
// hurt them.
func (a *combatScene) spared(e player.Enemy, t player.Target) bool {
	return a.outOfReach(e.At) || a.taken(a.aimedAt()) && a.aimedAt() != e.At && t.Loses == 0
}

// outOfReach is whether the card you're aiming can't be used on whoever's in a rank.
func (a *combatScene) outOfReach(at sim.Rank) bool {
	return a.aimingCard() && a.targetAt(at) == nil
}

// pointingTooFar is whether the mouse is on somebody it can't be used on.
func (a *combatScene) pointingTooFar() bool {
	return slices.ContainsFunc(a.view.Enemies, func(e player.Enemy) bool { return a.hot(rankID(e.At)) && a.outOfReach(e.At) })
}

// Secondary targets preview area damage but cannot be selected directly.
func (a *combatScene) aimingAt(at sim.Rank) (player.Target, bool) {
	if t := a.selectedTarget(); t != nil {
		if t.At == at {
			return *t, true
		}
		return player.Target{Loses: t.Others[at]}, false
	}
	if c := a.considering(); c != nil {
		return player.Target{Loses: c.Losses[at]}, false
	}
	return player.Target{}, false
}

// aboutThem is everything around an enemy: their health, and what they're about to do.
func (a *combatScene) aboutThem(p pen, e player.Enemy, who *actor, t player.Target) {
	wide := pick(e.MaxHealth >= 34, 186.0, 138)
	p.health(who.x, floor+8, wide, e.Health, e.MaxHealth, t.Loses, healthFoe)
	if e.Shelter.Percent > 0 {
		p.sheltered(who.x-wide/2-4, floor+22)
	}
	a.coins(p, e.Auras, who.x, 27, 206, dotRoom)
	a.plan(p, e, who.x, t)
	if t.Dies {
		p.symbol(sim.SignDying, who.x, floor-foeTall*.55, 120, ink)
		p.symbol(sim.SignDying, who.x, floor-foeTall*.55, 104, red)
	}
	aim := a.aimAt(e.At)
	a.zone(zone{id: rankID(e.At), x: who.x - 105, y: a.ceiling() + 70, w: 210, h: coinsEnd - a.ceiling() - 70, do: aim, drop: aim, tip: func() *tip { return a.aboutEnemy(e) }, between: a.clearOfPlans(), spread: 2})
}

// sheltered is the shield on the end of someone's health bar, while hits hardly hurt them.
func (p pen) sheltered(x, y float64) {
	p.symbol(sim.SignBlocking, x, y, 58, ink)
	p.box(x, y-15, 13, 24, ink) // half of it is hollow, and the bar would show through
	p.symbol(sim.SignBlocking, x, y, 46, blue)
}

func (a *combatScene) aimAt(at sim.Rank) func() {
	return func() {
		switch {
		case a.targetAt(at) != nil:
			a.use(at, "", nil)
		case a.from == "die":
			a.letGo()
		}
	}
}

func sentence(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (a *combatScene) aboutEnemy(e player.Enemy) *tip {
	t := noting(e.Name, e.Plan, unsaid(e))
	if e.Breaks > 0 {
		t.rows = slices.Insert(t.rows, 1, tipRow{signs: sim.Signs{{Means: sim.SignBreaking, N: e.Breaks}}, text: "Damage you need to break this move"})
	}
	shelter := e.Shelter.Describe()
	t.line(shelter != "", shelter, sim.Sign{Means: sim.SignBlocking})
	t.line(e.FromBack, "It must be in the back ranks to do this", sim.Sign{Means: sim.SignRetreats})
	t.rows = append(t.rows, a.aurasInWords(e.Auras)...)
	t.line(e.Leaves != "", "If you defeat it, "+e.Leaves, sim.Sign{Means: sim.SignDying})
	return t
}

// Omit an aura already explained on this enemy. Names may be shared
// across IDs, and a different stack or target can change the explanation.
func unsaid(e player.Enemy) []sim.Note {
	return slices.DeleteFunc(slices.Clone(e.Notes), func(n sim.Note) bool {
		return slices.ContainsFunc(e.Auras, func(on player.Aura) bool {
			return n.Sign.Coin && on.ID == sim.AuraID(n.Sign.Means) && on.Text == n.Text
		})
	})
}

// plan is what someone's about to do, on a cord over their head. The lower it is, the sooner.
func (a *combatScene) plan(p pen, e player.Enemy, x float64, t player.Target) {
	if at := a.snapped[e.Num]; at > 0 && a.now-at < 620 {
		t := (a.now - at) / 620
		p.faded(1-t).to(x, a.signsAt[e.Num]+140*t*t).turned(40*t).symbol(sim.SignBreaking, 0, 0, 110-20*t, lamp)
	}
	if len(e.Signs) == 0 {
		return
	}
	y := a.signsAt[e.Num]
	top := a.ceiling() + 70
	p.box(x-1, top, 2, max(0, y-26-top), faint(bone, .3))
	stopped := t.Breaks || t.Dies
	a.hangs(p.faded(pick(stopped, .3, 1)), e, x, y)
	if a.breaking(e) && !stopped {
		p.toBreak(e, t, x, y-pick(e.Lands == 1, 62.0, 42))
	}
	if t.Breaks {
		p.symbol(sim.SignBreaking, x, y, 100, ink)
		p.symbol(sim.SignBreaking, x, y, 88, lamp)
	}
}

// hangs is what they're doing. Only what happens this turn is on a flag, and it's only red if it'd hurt you.
func (a *combatScene) hangs(p pen, e player.Enemy, x, y float64) {
	now, line := e.Lands == 1, uncounted(e.Signs[0])
	size := a.kit.planSize(e)
	switch {
	case now:
		p.flag(line, x, y, size, pick(e.Hits > 0, blood, dull), pick(e.Hits > 0, onlyIn(cream), onDark))
	default:
		p.glow(x, y, a.kit.signsWidth(line, size)*.75, 40, ink, .8) // or the line behind it goes through it
		p.signs(line, x, y, size, middle, pick(e.Hits > 0, onlyIn(bone), onDark))
	}
	a.more(p, e, x, y+underPlan(e, size)+16)
}

// planSize is how big the first line of what they're doing is, so that it fits over their rank.
func (k *kit) planSize(e player.Enemy) float64 {
	size, _ := k.planDimensions(e)
	return size
}

// Measure the plan once so its symbols and the markers beside it agree
// about the space left after a long line has been shrunk to fit.
func (k *kit) planDimensions(e player.Enemy) (size, width float64) {
	size = pick(e.Lands == 1, 50.0, 40)
	width = k.signsWidth(uncounted(e.Signs[0]), size)
	return min(size, size*170/width), min(width, 170)
}

// underPlan is how far a plan's first line goes below its middle. A flag has a point.
func underPlan(e player.Enemy, size float64) float64 { return size * pick(e.Lands == 1, .93, .5) }

// planEnds is the bottom of everything that's hanging over someone.
func (a *combatScene) planEnds(e player.Enemy) float64 {
	return a.rungY(e.Lands) + planDepth(e, a.kit.planSize(e))
}

// The moving sign and its destination share the same flag and extra rows.
func planDepth(e player.Enemy, size float64) float64 {
	return underPlan(e, size) + planRow*float64(max(0, len(e.Signs)-1))
}

// clearOfPlans is just below everyone's plans and your total, and just above everyone's health. A tip there
// doesn't cover any of it.
func (a *combatScene) clearOfPlans() [2]float64 {
	end := rungs[0] + 50
	for _, e := range a.view.Enemies {
		if len(e.Signs) > 0 {
			end = max(end, a.planEnds(e))
		}
	}
	return [2]float64{end + 12, floor - 8}
}

// toBreak is how much more damage would break a plan, just over it. While you're aiming at them, it's how
// close you'd get.
func (p pen) toBreak(e player.Enemy, t player.Target, x, y float64) {
	const size = 26.0
	s := fmt.Sprint(e.Breaks)
	if t.Loses > 0 && t.Loses < e.Breaks {
		s = fmt.Sprintf("%d/%d", t.Loses, e.Breaks)
	}
	w := size + 5 + p.kit.width(bold, size, s)
	p.box(x-w/2-8, y-17, w+16, 34, ink)
	p.symbol(sim.SignBreaking, x-w/2+size/2, y, size, lamp)
	p.write(bold, size, x+w/2, y, lamp, right, s)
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
func (a *combatScene) breaking(e player.Enemy) bool {
	return e.Breaks > 0 && (a.hot(rankID(e.At)) || harms(a.considering()))
}

func harms(c *player.Card) bool {
	return c != nil && slices.ContainsFunc(slices.Concat(c.Signs...), func(s sim.Sign) bool {
		return s.Means == sim.SignDamaging || s.Means == sim.SignSweeping
	})
}

const planRow = 34.0 // for each line under the first

// more is whatever else there is to say about a plan, under it.
func (a *combatScene) more(p pen, e player.Enemy, x, y float64) {
	for _, line := range e.Signs[1:] {
		line = uncounted(line)
		w := min(200, a.kit.signsWidth(line, 25)+24)
		p.box(x-w/2, y-17, w, 33, ink)
		p.fittedSigns(line, x, y, 25, w-20, middle, pick(e.Lands > 1 && e.Hits > 0, onlyIn(bone), onDark))
		y += planRow
	}
}

// strike is lightning.
func (a *combatScene) strike(p pen) {
	since := a.now - a.struckAt
	if a.struckAt == 0 || since > 320 {
		return
	}
	x, q := rankX(a.struck), p.faded(1-since/320)
	q.glow(x, 420, 260, 460, flash, .8)
	q = q.to(0, 690).stretched(1, (690-a.ceiling())/690).to(0, -690) // from the very top
	q.shape(white, x+34, 0, x-46, 330, x-4, 322, x-38, 690, x+58, 262, x+12, 272, x+70, 0)
}

// waiting is who's behind them, and who'll be getting back up.
func (a *combatScene) waiting(p pen) {
	if n := len(a.view.Waiting); n > 0 {
		p.plaque(sim.Signs{{Means: "them", N: n, Plus: true}}, 1846, 96, 28, ink, onDark)
		a.zone(zone{id: "waiting", x: 1791, y: 74, w: 110, h: 44, tip: saying("Waiting for room", a.view.Waiting...)})
	}
	if n := len(a.view.GettingUp); n > 0 {
		p.plaque(sim.Signs{{Means: sim.SignDying, N: n}, {Means: sim.SignThen}, {Means: sim.SignGrowing}}, 1832, 142, 28, ink, onDark)
		a.zone(zone{id: "rising", x: 1762, y: 120, w: 140, h: 44, tip: saying("Getting back up next turn, unless you defeat the others first", a.view.GettingUp...)})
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

func (a *combatScene) spots() []spot {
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
func (a *combatScene) underfoot(p pen) {
	for _, s := range slices.Backward(a.spots()) {
		switch {
		case a.from == "placed" && a.which == s.i:
			p.glow(s.x, floor-40, 180, 160, lamp, .85)
		case a.hot(s.id()):
			p.glow(s.x, floor-40, 170, 150, pale, .4)
		}
		a.standing(p, s)
	}
}

// standing is one of them, or its card if nobody's drawn it.
func (a *combatScene) standing(p pen, s spot) {
	const size, feet = 190.0 * bigger, 200.0 / 240 // how far down the picture the floor is
	if img := a.kit.picture(placedArt(s.ID)); img != nil {
		p.picture(img, s.x-size/2, floor-size*feet, size, size)
		return
	}
	p.to(s.x-84, floor-86).turned(-3).sized(.28).card(faceOf(s.ID, s.Name, s.Face))
}

func placedArt(id sim.CardID) string { return "placed/" + string(id) }

// placed is what you can do with what's in the line, and the empty places you could put more.
func (a *combatScene) placed(p pen) {
	for _, s := range a.spots() {
		if s.Left > 0 {
			p.signs(sim.Signs{{Means: sim.SignLater, N: s.Left}}, s.x-92-s.along, floor-100-s.along*1.2, 26, middle, onDark)
		}
		a.placedZone(s)
	}
	a.emptyRanks(p)
}

// placedZone is where you point at one. If someone's standing there, it's only the edge of it, so
// you can still point at them.
func (a *combatScene) placedZone(s spot) {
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
func (a *combatScene) taken(at sim.Rank) bool {
	return slices.ContainsFunc(a.view.Enemies, func(e player.Enemy) bool { return e.At == at })
}

func (a *combatScene) emptyRanks(p pen) {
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
		a.zone(zone{id: rankID(t.At), x: x - 105, y: a.ceiling() + 70, w: 210, h: 720 - a.ceiling(), do: a.aimAt(t.At), drop: a.aimAt(t.At)})
	}
}

// chains is any you've started, and what finishing would earn.
func (a *combatScene) chains(p pen) {
	for i, c := range a.view.Chains {
		n := len(c.Done)
		each := 330 / float64(max(2, len(a.view.Chains)))
		x, y := endAt+(float64(i)-float64(len(a.view.Chains)-1)/2)*each, 798.0
		q := p.to(x, y).sized(min(.8, each/206)).to(-x, -y)
		q.arrowed(x-100, y-20, 200, 40, 9, pale)
		q.symbol(sim.SignChaining, x-70, y, 27, ink)
		q.write(bold, 25, x-48, y, ink, left, fmt.Sprintf("%d/%d", n, n+len(c.Left)))
		q.symbol(sim.SignThen, x+18, y, 15, ink)
		q.symbol(sim.SignBonusCard, x+52, y, 30, p.kit.colour(sim.SignBonusCard, onPaper))
		a.zone(zone{id: fmt.Sprintf("chain%d", i), x: x - each/2, y: y - 20, w: each, h: 40, tip: saying(c.Earns, "You've played "+strings.Join(c.Done, ", then "), "Next: "+strings.Join(c.Left, ", then "))})
	}
}

// arrow goes from the card you're holding to where you're pointing.
func (a *combatScene) arrow(p pen) {
	c := a.held()
	if c == nil || len(c.Targets) == 0 {
		return
	}
	x, y := a.heldAt()
	u, v, way := a.in.x, a.in.y, 1.0
	if at := a.aimedAt(); at >= 0 {
		way = pick(x > rankX(at), -1.0, 1) // from the side the card's on
		u, v = rankX(at)-80*way, floor-128+a.lowered()
	}
	if math.Hypot(u-x, v-y) < 60 || v > 780+a.spare() {
		return
	}
	bend, colour := (u-x)*.1, pick(a.pointingTooFar(), fog, lamp)
	for _, each := range []struct {
		thick float64
		c     color.RGBA
	}{{20, ink}, {10, colour}} {
		p.bow(x, y, u, v, bend, each.thick, each.c)
	}
	p.shape(ink, u-14*way, v-38, u+48*way, v, u-14*way, v+38)
	p.shape(colour, u-6*way, v-26, u+37*way, v, u-6*way, v+26)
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

// heldAt is the top of the card you're holding.
func (a *combatScene) heldAt() (x, y float64) {
	if a.from == "ability" {
		return a.abilityX() + gearSize/2, gearY + a.spare()
	}
	if a.from == "hand" && a.which < len(a.sprites) {
		s := a.sprites[a.which]
		return s.x, s.y - cardHigh*s.k
	}
	if a.from == "placed" && a.which < len(a.view.Placed) {
		return rankX(a.view.Placed[a.which].At), floor - 110 + a.lowered()
	}
	n := len(a.view.Equipped)
	return gearX(a.which, n) + gearStep(n)/2, gearY + a.spare()
}
