package main

import (
	"math"
	"slices"
	"strings"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

// Where the knives hang on the first screen, and how big they are.
var hanging = [][3]float64{{620, 250, 1.5}, {800, 170, 1.05}, {975, 330, 2.1}, {1150, 210, 1.25}, {1320, 280, 1.7}, {1480, 150, .95}, {1640, 235, 1.35}, {1780, 170, 1}}

const ground850 = 856.0 // where the floor is on these screens

func (a *ui) cell(p pen, dark float64) {
	a.backdrop(p, "halls/title", 8)
	a.lamplight(p, 96, 262, 1)
	a.veil(p, faint(ink, dark))
}

// posed is anyone standing about on a screen that isn't part of a run.
func (a *ui) posed(p pen, id string, x, floor, tall float64) {
	p.puppet(a.kit.puppet(id), a.breathing(id, len(id)), x, floor, tall)
}

// The title and door screens can request transitions but never run
// simulation commands. These callbacks belong to the application.
type titleScene struct {
	*ui
	saved                   bool
	resume, start, settings func()
}

func (a *app) title() *titleScene {
	return &titleScene{&a.ui, session.CanContinue(a.dir), a.carryOn, a.toCell, a.openSettings}
}

func (a *app) toCell() {
	a.turn(func() { a.wakeAt(a.lockUp()) })
}

func (a *app) toDoors() {
	a.turn(func() {
		doors := &doorScene{ui: &a.ui, back: a.toCell, choose: a.chooseDungeon}
		for _, d := range a.catalog.Delves() {
			doors.choices = append(doors.choices, a.preview(d))
		}
		a.wakeAt(doors)
	})
}

func (a *app) toTitle() {
	a.turn(func() { a.wakeAt(a.title()) })
}

func (a *titleScene) draw(p pen) {
	a.cell(p, .15)
	for i, k := range hanging {
		x, y, s := k[0], k[1], k[2]
		q := p.to(x, 0)
		if !a.prefs.Still {
			q = q.turned(1.4 * math.Sin(a.now/1100+float64(i)*1.7))
		}
		q.box(-2, -a.spare()-10, 4, y-26*s+a.spare()+10, faint(bone, .45))
		q.symbol(sim.SignDamaging, 0, y+22*s, 104*s, pick(s > 1.4, red, steel))
	}
	a.posed(p, "marta", 330, ground850, 400)
	p.write(bold, 236, 560, 640, ink, left, "Knifedrop")
	p.write(bold, 236, 560, 626, bone, left, "Knifedrop")
	x := 820.0
	if a.saved {
		a.bigButton(p, "go", 800, 856, sim.SignThen, "Continue", true, a.resume)
		x = 1230
	}
	a.bigButton(p, pick(x > 1000, "new", "go"), x, 856, sim.SignThen, "Wake up", x < 1000, a.start)
	p.arrowed(x+230, 808, 130, 96, 21, pick(a.hot("menu"), slate, ink))
	p.symbol("menu", x+295, 856, 46, bone)
	a.zone(zone{id: "menu", x: x + 230, y: 808, w: 130, h: 96, do: a.settings, tip: saying("Settings")})
}

// Dungeon previews are fixed while the keepers move and the doors light up.
type entrance struct {
	sim.DelvePlan
	rooms []sim.DelveCardID
}

type doorScene struct {
	*ui
	choices []entrance
	back    func()
	choose  func(sim.DelvePlan)
}

func (a *ui) goBack(p pen, back func()) {
	y := 960 + a.spare()
	p.arrowed(34, y, 130, 86, 19, pick(a.hot("back"), slate, ink))
	p.to(99, y+43).turned(180).symbol(sim.SignThen, 0, 0, 44, bone)
	a.zone(zone{id: "back", x: 34, y: y, w: 130, h: 86, do: back})
}

func (a *doorScene) draw(p pen) {
	a.backdrop(p, "halls/stone", 8)
	all := a.choices
	step := min(580, (wide-100)/float64(len(all)))
	for i, d := range all {
		a.door(p, d, wide/2+(float64(i)-float64(len(all)-1)/2)*step)
	}
	a.goBack(p, a.back)
}

func (a *doorScene) door(p pen, d entrance, x float64) {
	id := "door" + d.ID
	lit := a.hot(id)
	if lit {
		p.glow(x, 420, 400, 420, lamp, .35)
		p.picture(a.kit.picture("doors/lit"), x-280, 52, 560, 620)
	}
	p.picture(a.kit.picture("doors/"+d.ID), x-280, 52, 560, 620)
	keeper := string(d.Keeper)
	a.posed(p, keeper, x, 638, 250)
	p.notched(x-250, 682, 500, 290, 18, pick(lit, lamp, shadow))
	p.notched(x-244, 688, 488, 278, 15, ink)
	p.fitted(bold, 36, x, 728, 450, bone, middle, d.Keeper.Kind(a.catalog).Name)
	p.paragraph(plain, 23, x, 762, 440, faint(bone, .8), middle, d.Text)
	if d.Stacks != nil {
		a.stackPreview(p, x, d.Stacks)
	}
	for i, room := range d.rooms {
		a.room(p.to(x+(float64(i)-1)*146-66, 868), room, .33)
	}
	a.zone(zone{id: id, x: x - 260, y: 60, w: 520, h: 910, do: func() { a.choose(d.DelvePlan) }, tip: saying(d.Name, d.Text)})
}

// Preview the three wings without promising a specific card. Their
// labels and symbols match the table the player is about to see.
func (a *doorScene) stackPreview(p pen, x float64, plan *sim.StackPlan) {
	for i, pile := range plan.Piles {
		at := x + float64(i-1)*148
		if img := a.kit.picture("stacks/piles/" + pile.Art); img != nil {
			p.tinted(img, at-24, 862, 48, 48, candle)
		}
		p.fitted(label, 24, at, 935, 139, pale, middle, pile.Name)
	}
}

// Use the door fade to decode the first table's symbols.
func (a *app) chooseDungeon(d sim.DelvePlan) {
	a.choice.Delve = d.ID
	a.turn(a.begin)
	if d.Stacks != nil {
		a.kit.prepare("stacks/table")
	}
	for _, name := range cardSigns {
		a.kit.prepare("symbols/" + name)
	}
	a.kit.prepare("symbols/heart", "symbols/"+sim.SignLearning, "symbols/"+sim.SignAnyCard, "symbols/"+sim.SignImbuing)
}

// room is a small picture of a place.
func (a *ui) room(p pen, id sim.DelveCardID, k float64) {
	q := p.sized(k)
	q.picture(p.kit.picture("rooms/"+string(id.Kind(a.catalog).Kind)), 0, 0, roomWide, roomHigh)
	q.picture(p.kit.picture("board/"+string(id)), 0, 0, roomWide, roomHigh)
}

// Only legacy dungeons preview their deck. A stack table keeps its
// actual cards hidden until the player enters.
func (a *ui) preview(d sim.DelvePlan) entrance {
	door := entrance{DelvePlan: d}
	if d.Stacks == nil {
		door.rooms = a.findsIn(d)
	}
	return door
}

// findsIn previews the visible prizes and rests in this dungeon.
func (a *ui) findsIn(d sim.DelvePlan) []sim.DelveCardID {
	const most = 3
	var all []sim.DelveCardID
	seen := map[sim.DelveCardID]bool{}
	for _, level := range d.Levels {
		for _, id := range level.Deck {
			if a.isFind(id) && !seen[id] && len(all) < most {
				seen[id] = true
				all = append(all, id)
			}
		}
	}
	return all
}

func (a *ui) isFind(id sim.DelveCardID) bool {
	k := id.Kind(a.catalog)
	return k.Kind == sim.Prize || k.Kind == sim.Happening
}

type endingScene struct {
	roomScene
	retry    func()
	flying   func() bool
	released bool
}

// The last cards can still be flying over the ending. Releasing their
// faces early would rebuild the deck on the first frame of the scene.
func (a *endingScene) tick() {
	if !a.released && !a.flying() {
		a.kit.retire(true)
		a.released = true
	}
}

// ending is how it all turned out.
func (a *endingScene) draw(p pen) {
	if a.view.Won {
		a.gotOut(p)
		return
	}
	a.theEnd(p)
}

func (a *endingScene) gotOut(p pen) {
	a.backdrop(p, "halls/won", 8)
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

func (a *endingScene) theEnd(p pen) {
	a.cell(p, .5)
	p.glow(1010, 570, 450, 450, blood, .45)
	if len(a.view.Enemies) > 0 {
		e := a.view.Enemies[0]
		a.posed(p, string(e.ID), 940, 862, 560)
	}
	who := a.you().puppet
	p.faded(.85).to(370, 846).turned(-86).puppet(who, who.Pose("hurt"), 0, 110, 330)
	a.outcome(p, 1230, "That’s\nthe end")
}

// outcome is what the run came to.
func (a *endingScene) outcome(p pen, x float64, words string) {
	v := a.view
	p.paragraph(bold, 112, x, 130, 700, bone, left, words)
	p.paragraph(plain, 26, x, 424, 600, faint(bone, .85), left, v.Ending)
	p.notched(x, 500, 600, 200, 14, faint(ink, .9))
	line := sim.Signs{{Means: "heart", N: max(0, v.Health)}, {Means: sim.SignThreat, N: v.Threat}, {Means: sim.SignAnyCard, N: countCards(v.Deck)}}
	if v.Row != nil {
		line = append(line, sim.Sign{Means: sim.SignGoingDown, N: v.Row.Level}, sim.Sign{Means: sim.SignCollar, N: v.Row.Collars})
	}
	line = slices.DeleteFunc(line, func(s sim.Sign) bool { return s.N == 0 })
	for i, s := range line {
		p.signs(sim.Signs{s}, x+110+float64(i%3)*190, 552+float64(i/3)*92, 44, middle, onDark)
	}
	if name, rest := remembered(v); name != "" {
		p.notched(x, 722, 600, 110, 14, faint(ink, .9))
		p.symbol(sim.SignYou, x+56, 777, 46, lamp)
		p.fitted(bold, 34, x+100, 760, 470, bone, left, name)
		p.fitted(plain, 24, x+100, 800, 470, faint(bone, .85), left, rest)
	}
	a.bigButton(p, "go", x+280, 930, sim.SignThen, "Wake up again", true, a.retry)
}

func countCards(deck []player.DeckCard) int {
	n := 0
	for _, c := range deck {
		n += c.Count
	}
	return n
}

// remembered is who you turned out to be, and the fragments you put in your cards.
func remembered(v player.View) (name, rest string) {
	name = strings.Join(append([]string{v.Class.Name}, namesOf(v.Others)...), ", ")
	for _, c := range v.Own {
		if c.Fragment != nil {
			rest += pick(rest == "", "", ", ") + c.Fragment.Name
		}
	}
	return name, rest
}
