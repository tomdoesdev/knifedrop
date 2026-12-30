package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/look"
	"knifedrop/sim"
)

// Choosing who to be. Everyone's chained up in the dark. The lamp comes on over whoever you point
// at, and they stay where they are. Whoever you choose gets up.

const (
	cellFloor = 742.0
	cellTall  = 500.0
	gateX     = 935.0 // the middle of the gate, in halls/cell
)

// prisoner is someone you could be.
type prisoner struct {
	*actor
	id    sim.AdventurerID
	awake bool    // they're on their feet
	lit   bool    // their lamp's on
	light float64 // how bright it is. 1 is all the way
}

// The cell owns both the selection and its escape animation. Skipping
// the escape discards the entire timeline when the doors appear.
type cellScene struct {
	*ui
	choice      *headless.Choice
	back, doors func()
	prisoners   []*prisoner
	escape      escape
	timeline
}

// lockUp puts everyone in the cell, asleep. If you've chosen someone already, they'll get up.
func (game *app) lockUp() *cellScene {
	a := &cellScene{ui: &game.ui, choice: &game.choice, back: game.toTitle, doors: game.toDoors}
	everyone := a.catalog.Adventurers()
	a.prisoners = make([]*prisoner, len(everyone))
	for i, one := range everyone {
		who := a.newActor(string(one.ID), cellAt(i, len(everyone)), i)
		who.puppet = a.kit.adventurer(string(one.ID))
		who.usual = "dozing"
		who.pose = who.puppet.Pose("sit")
		who.from = who.pose
		a.prisoners[i] = &prisoner{actor: who, id: one.ID}
	}
	return a
}

// cellAt is where someone sits. The first half are on the left of the gate, and the rest are on
// the right.
func cellAt(i, n int) float64 {
	half := (n + 1) / 2
	if i < half {
		return share(170, 770, i, half)
	}
	return share(1100, 1700, i-half, n-half)
}

// share is the middle of one part of a space that's split evenly.
func share(from, to float64, i, n int) float64 {
	return from + (to-from)*(float64(i)+.5)/float64(n)
}

func (w *prisoner) zone() string { return "who" + string(w.id) }

// The lamp follows the pointer. The chosen prisoner stays lit through the escape.
func (a *cellScene) tick() {
	for _, who := range a.prisoners {
		chosen := who.id == a.choice.Adventurer
		if chosen != who.awake {
			who.wake(chosen, a.now, a.prefs.Still)
			a.hearIf(chosen, "chain")
		}
		if lit := chosen || !a.escaping() && a.hot(who.zone()); lit != who.lit {
			who.lit = lit
			a.hearIf(lit, "lantern")
		}
		who.move(a.now, a.dt, a.prefs.Still)
		who.shine(a.dt, a.prefs.Still)
	}
	a.moveEscape()
}

// wake gets someone up, or lets them slump back down. They start from however they are now, so
// you can change your mind halfway.
func (w *prisoner) wake(up bool, now float64, still bool) {
	w.awake = up
	w.settle(pick(up, "idle", "dozing"), now)
	if !still {
		w.play(pick(up, "wake", "slump"), now)
	}
}

// shine turns their lamp up or down.
func (w *prisoner) shine(dt float64, still bool) {
	goal := pick(w.lit, 1.0, 0)
	if still {
		w.light = goal
		return
	}
	w.light += (goal - w.light) * min(1, dt/130)
}

// shown is who the words are about: whoever you're pointing at, or else whoever you've chosen. It's
// nobody if you haven't done either.
func (a *cellScene) shown() sim.AdventurerID {
	for _, who := range a.prisoners {
		if a.hot(who.zone()) {
			return who.id
		}
	}
	return a.choice.Adventurer
}

// The arrow keys select the next prisoner. Enter confirms the current choice.
func (a *cellScene) keys() {
	if a.onEnter("go") {
		return
	}
	n := len(a.prisoners)
	at := slices.IndexFunc(a.prisoners, func(w *prisoner) bool { return w.id == a.choice.Adventurer })
	switch {
	case a.pressed(ebiten.KeyArrowRight):
		at++
	case a.pressed(ebiten.KeyArrowLeft):
		at = max(at, 0) - 1
	default:
		return
	}
	a.press1(a.prisoners[(at+n)%n].zone())
}

func (a *cellScene) draw(p pen) {
	a.passage(p)
	a.backdrop(p, "halls/cell", 0)
	a.gate(p)
	for _, who := range a.prisoners {
		p.glow(who.x, 400, 700*a.flicker(), 700*a.flicker(), ember, .22*who.light)
		p.glow(who.x, 420, 400*a.flicker(), 440*a.flicker(), candle, .42*who.light)
	}
	for _, who := range a.prisoners {
		a.prisoner(p, who)
	}
	if a.escaping() {
		a.atBottom(p.faded(1-(a.now-a.escape.since)/220), func(q pen) { a.aboutWho(q, a.choice.Adventurer) })
		return
	}
	a.atBottom(p, a.whoToBe)
	a.goBack(p, a.back)
}

// whoToBe is about whoever you're pointing at, and going on as whoever you've chosen.
func (a *cellScene) whoToBe(p pen) {
	a.aboutWho(p, a.shown())
	if a.choice.Adventurer != "" {
		a.bigButton(p, "go", 1706, 918, sim.SignThen, "Go on", true, a.breakOut)
	}
	p.arrowed(28, 954, 142, 98, 21, ridge) // or you can't see its edge on the dark floor
}

func (a *cellScene) prisoner(p pen, who *prisoner) {
	a.lantern(p, who.x, 172, .8, who.light)
	q := p.shaded(.6 * (1 - who.light))
	q.chain(look.Point{who.x - 200, cellFloor - 200}, a.chainEnd(who))
	a.body(q, who, false)
	room := min(500, 600/math.Ceil(float64(len(a.prisoners))/2))
	a.zone(zone{id: who.zone(), x: who.x - room/2, y: 130, w: room, h: 650, do: func() { a.choice.Adventurer = who.id }})
}

// ankle is where their chain's fastened, on the screen.
func (w *prisoner) ankle() look.Point {
	at, k := w.puppet.Stand(w.pose)["shin_a"].Move(look.Point{114, 330}), cellTall/look.Tall
	return look.Point{w.x + (at[0]-look.Feet[0])*k, cellFloor + (at[1]-look.Feet[1])*k}
}

// chain hangs from a ring in the wall. It's always as long, so when it's slack it lies on the
// floor.
func (p pen) chain(from, to look.Point) {
	const links, long = 19, 400.0
	p.picture(p.kit.picture("cell/ring"), from[0]-26, from[1]-44, 52, 58)
	far := math.Hypot(to[0]-from[0], to[1]-from[1])
	sag := math.Sqrt(3 * far * max(0, long-far) / 8)
	l := make(line, links)
	for i := range l {
		t := float64(i) / (links - 1)
		l[i] = look.Point{from[0] + (to[0]-from[0])*t, min(from[1]+(to[1]-from[1])*t+sag*4*t*(1-t), max(cellFloor, to[1]))}
	}
	for i, at := range l {
		way := l.along(i)
		q := p.to(at[0], at[1]).turned(math.Atan2(way[1], way[0]) * 180 / math.Pi)
		if i%2 == 1 {
			q = q.stretched(1, .4) // it's edge on
		}
		q.picture(p.kit.picture("cell/link"), -15, -9, 30, 18)
	}
}

// Where the words are, and how big.
const (
	aboutX, aboutY       = 190.0, 800.0
	aboutWide, aboutHigh = 1330.0, 236.0
	aboutSize            = 25.0
	aboutTall            = 156.0 // for what's under each title
)

// aboutRoom is how wide each column is. The last is about a whole class, so there's more to say.
var aboutRoom = []float64{260, 240, 410}

// aboutWho says what someone can do, along the bottom.
func (a *cellScene) aboutWho(p pen, id sim.AdventurerID) {
	p.notched(aboutX, aboutY, aboutWide, aboutHigh, 18, pick(id == "", shadow, lamp))
	p.notched(aboutX+5, aboutY+5, aboutWide-10, aboutHigh-10, 16, ink)
	if id == "" {
		p.write(bold, 44, aboutX+aboutWide/2, aboutY+aboutHigh/2, faint(bone, .7), middle, "Who do you wake up as?")
		return
	}
	one := id.Kind(a.catalog)
	class := one.Class.Kind(a.catalog)
	x := aboutX + 38
	p.fitted(bold, 58, x, aboutY+56, 270, bone, left, one.Name)
	p.fitted(bold, 28, x, aboutY+110, 270, lamp, left, class.Name)
	// Say what the two base stats are. A new player hasn't learned the symbols yet.
	p.fitted(plain, 21, x, aboutY+166, 270, bone, left, fmt.Sprintf("Recovers %d exertion each turn", one.Recovery))
	p.fitted(plain, 21, x, aboutY+194, 270, bone, left, fmt.Sprintf("Equipment slots: %d", one.Slots))
	x += 306
	for i, each := range abilities(one, class) {
		p.fitted(label, 24, x, aboutY+44, aboutRoom[i], pale, left, each.title)
		p.fittedParagraphLeft(aboutSize, x, aboutY+62, aboutRoom[i], aboutTall, bone, each.text)
		x += aboutRoom[i] + 30
	}
}

type ability struct{ title, text string }

// abilities is everything that's special about someone.
func abilities(one sim.Adventurer, class sim.Class) []ability {
	all := []ability{
		{"Passive", one.Passive},
		{one.AbilityName, "Once each fight. " + one.Ability},
		{"Every " + class.Name, class.Always},
	}
	if class.Always == "" {
		all[2] = ability{"How you fight", class.Text}
	}
	return slices.DeleteFunc(all, func(each ability) bool { return each.text == "" })
}
