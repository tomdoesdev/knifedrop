package main

import (
	"fmt"
	"image/color"
	"slices"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// intermission is everything that's only about the time between fights.
type intermission struct {
	trade    player.Talent // only active in the exchange overlay
	outgoing int           // exact permanent card selected, or zero until chosen
	since    float64
	carrying int // the card you're holding, by its number, or 0
	cards    map[int]*sprite
	left     bool // you've walked away from what's at this stop
	was      int  // your keystone, while you're choosing
	tree     int  // which one you're looking at
}

// Where the board is. It's a slice through the dungeon, and each place is a room.
const (
	boardX, boardY     = 272.0, 86.0
	roomWide, roomHigh = 400.0, 206.0
)

func (a *app) placeAt(i int) (x, y float64) {
	across := a.view.Row.Wide
	return boardX + roomWide*float64(i%across), boardY + roomHigh*float64(i/across)
}

// board is setting out your fights.
func (a *app) board(p pen) {
	r := a.view.Row
	p.picture(a.kit.picture("halls/stone"), -8, -8, wide+16, high+16)
	a.zone(zone{id: "stone", w: wide, h: high, do: a.letGo, drop: a.takeBack})
	x, y := boardX-14, boardY-14
	p.box(x, y, roomWide*float64(r.Wide)+28, roomHigh*float64(r.Floors)+28, ink)
	for i := range r.Places {
		a.roomAt(p, i)
	}
	for i := range r.Places {
		a.wallBefore(p, i)
	}
	a.trail(p)
	for i := range r.Places {
		a.placeZone(p, i)
	}
	a.forecasts(p)
	for i, ask := range r.Asks {
		a.ask(p, i, ask)
	}
	a.summary(p)
	p.symbol("bag", 48, 926, 30, bone)
	a.carriedBelt(p)
	a.boardHand(p)
	a.walkButton(p)
	a.resetButton(p)
	a.topBar(p)
	a.dragCard(p)
}

// roomAt is one place, and what's in it.
func (a *app) roomAt(p pen, i int) {
	x, y := a.placeAt(i)
	c, q := a.view.Row.Places[i].Card, p.to(x, y)
	kind := "empty"
	if c != nil {
		kind = string(c.Kind)
	}
	q.picture(a.kit.picture("rooms/"+kind), 0, 0, roomWide, roomHigh)
	if c == nil {
		return
	}
	if c.Num == a.carrying {
		q = q.faded(.35)
	}
	a.inside(q, *c)
	a.pinned(q, c)
}

// pinned is everything else about a card that's in a room.
func (a *app) pinned(q pen, c *player.RowCard) {
	for n := range c.Level {
		q.pennant(20+float64(n)*18, 18)
	}
	if c.Forced || c.Fixed {
		q.symbol(sim.SignLocking, 372, 30, 34, rose)
	}
	if n := len(c.Pile); n > 0 {
		q.tag(334, 30, 22, bone, times(n+1))
	}
	a.pinnedTools(q, c.Tools)
	if c.Given != nil {
		q.to(352, 62).turned(6).sized(.3).card(rowFace(*c.Given))
	}
}

func (a *app) pinnedTools(q pen, tools []player.RowCard) {
	for n, tool := range tools {
		if a.dragging(tool.Num) {
			continue
		}
		q.slot(14+float64(n)*52, 62, pick(a.hot(rowZone(tool.Num)), slate, faint(ink, .8)))
		q.itemPicture(string(tool.ID), 58+float64(n)*52, 106, 52)
	}
}

// inside is what's there. Monsters are really there, and never quite still.
func (a *app) inside(p pen, c player.RowCard) {
	if len(c.Who) > 0 {
		p.crowd(c.Who, func(i int) look.Turns { return a.breathing(string(c.Who[i]), c.Num*7+i) })
		return
	}
	p.picture(a.kit.picture("board/"+string(c.ID)), 0, 0, roomWide, roomHigh)
}

// breathing is someone standing about. Everyone's at a different moment.
func (a *app) breathing(id string, n int) look.Turns {
	who := a.kit.puppet(id)
	clip := who.Moves.Clips["idle"]
	if len(clip) == 0 {
		return look.Turns{}
	}
	end := who.Pose(clip[len(clip)-1].Pose)
	if a.prefs.Still {
		return end
	}
	return who.At(clip, end, modulo(a.now+float64(n)*433, clip.Takes()))
}

// wallBefore is between a place and the one before it. It's broken through if they're one
// fight.
func (a *app) wallBefore(p pen, i int) {
	r := a.view.Row
	x, y := a.placeAt(i)
	spot := r.Places[i]
	if i >= r.Wide {
		p.box(x, y-6, roomWide, 11, ink)
	}
	switch {
	case i%r.Wide == 0:
	case spot.Link == "fight":
		p.picture(a.kit.picture("rooms/broken"), x-30, y, 60, roomHigh)
	default:
		p.picture(a.kit.picture("rooms/wall"), x-30, y, 60, roomHigh)
		if spot.Link != "" {
			a.spill(p, x, y+138, 90)
		}
	}
	if spot.Above == "fight" {
		p.box(x+140, y-8, 120, 15, hex("#54304b"))
	} else if spot.Above != "" {
		a.spill(p, x+roomWide/2, y, 0)
	}
}

// spill shows that one room does something to the next.
func (a *app) spill(p pen, x, y, turn float64) {
	q := p.to(x, y).turned(turn)
	c := hex("#a9e4ee")
	q.shape(c, -22, -9, 22, -9, 0, -27)
	q.shape(c, -22, 9, 22, 9, 0, 27)
}

// trail is the way you'll walk.
func (a *app) trail(p pen) {
	r := a.view.Row
	end := boardX + roomWide*float64(r.Wide)
	for f := range r.Floors {
		y := boardY + float64(f)*roomHigh + 191
		p.dots(boardX+14, end-14, 18, y, 5, faint(lamp, .85))
		if f < r.Floors-1 {
			p.shape(lamp, end-20, y-10, end, y, end-20, y+10)
		}
	}
}

// Picking cards up, and putting them down.

func (a *app) carried() *player.RowCard {
	if a.carrying == 0 {
		return nil
	}
	all := cardsOn(a.view.Row)
	i := slices.IndexFunc(all, func(c *player.RowCard) bool { return c != nil && c.Num == a.carrying })
	if i < 0 {
		return nil
	}
	return all[i]
}

// cardsOn is every card you can see, wherever it is, and then whatever's on top of them.
// There's nothing for an empty place.
func cardsOn(r *player.Row) []*player.RowCard {
	all := slices.Clone(r.Belt)
	for i := range r.Hand {
		all = append(all, &r.Hand[i])
	}
	for _, s := range r.Places {
		all = append(all, s.Card)
	}
	for _, s := range r.Places {
		all = append(all, onTop(s.Card)...)
	}
	return all
}

// onTop is everything on a card in a room: its tools, whoever's merged with it, and what it's
// looking after.
func onTop(c *player.RowCard) []*player.RowCard {
	if c == nil {
		return nil
	}
	var all []*player.RowCard
	for i := range c.Tools {
		all = append(all, &c.Tools[i])
	}
	for i := range c.Pile {
		all = append(all, &c.Pile[i])
	}
	if c.Given != nil {
		all = append(all, c.Given)
	}
	return all
}

// attached is whether a card's on top of another one.
func (a *app) attached(num int) bool {
	return slices.ContainsFunc(a.view.Row.Places, func(s player.Spot) bool {
		return slices.ContainsFunc(onTop(s.Card), func(c *player.RowCard) bool { return c.Num == num })
	})
}

func (a *app) carry(num int) {
	if a.carrying == num {
		a.letGo()
		return
	}
	a.letGo()
	a.carrying = num
}

// takeBack is letting go of a card where there's no room for it, which puts it back in your
// hand.
func (a *app) takeBack() {
	if c := a.carried(); c != nil && c.CanBack {
		a.do(sim.Command{Kind: sim.TakeBack, Num: c.Num})
		return
	}
	a.letGo()
}

func (a *app) putIn(place int) {
	c := a.carried()
	if c == nil || !slices.Contains(c.Fits, place+1) {
		a.letGo()
		return
	}
	a.do(sim.Command{Kind: sim.PlaceCard, Num: c.Num, Place: place + 1})
}

// placeZone is somewhere you can put a card, or take one from.
func (a *app) placeZone(p pen, i int) {
	x, y := a.placeAt(i)
	id := fmt.Sprintf("place%d", i)
	z := zone{id: id, x: x, y: y, w: roomWide, h: roomHigh, tip: func() *tip { return a.aboutPlace(i) }}
	z.drop = func() { a.putIn(i) }
	here, held := a.view.Row.Places[i].Card, a.carried()
	switch {
	case held != nil && slices.Contains(held.Fits, i+1):
		z.do = z.drop
		a.outline(p, x, y, roomWide, roomHigh, pick(a.hot(id), 7.0, 4), pick(a.hot(id), pale, lamp))
	case here != nil && here.CanBack:
		z.do = func() { a.carry(here.Num) }
		z.lift = func() { a.letGo(); a.carrying = here.Num }
	default:
		z.do = a.letGo
	}
	a.reached(p, i, x, y)
	a.zone(z)
	if here != nil && held == nil {
		a.attachments(x, y, here)
	}
}

// attachments are what you can take off a card without moving it, where pinned draws them. Its
// room might be the only thing that can't move. Only the last to join a group is listed, because
// they're all drawn as one number.
func (a *app) attachments(x, y float64, c *player.RowCard) {
	for n, tool := range c.Tools {
		a.attachment(tool, x+14+float64(n)*52, y+62, 88, 88)
	}
	if n := len(c.Pile); n > 0 {
		a.attachment(c.Pile[n-1], x+304, y+12, 60, 36)
	}
	if c.Given != nil {
		a.attachment(*c.Given, x+352-cardWide*.15, y+62, cardWide*.3, cardHigh*.3)
	}
}

// attachment is one of them. You click it to take it back, or drag it off.
func (a *app) attachment(c player.RowCard, x, y, w, h float64) {
	if !c.CanBack {
		return
	}
	a.zone(zone{
		id: rowZone(c.Num), x: x, y: y, w: w, h: h,
		do:   func() { a.do(sim.Command{Kind: sim.TakeBack, Num: c.Num}) },
		lift: func() { a.letGo(); a.carrying = c.Num },
		tip: func() *tip {
			t := a.aboutRowCard(c)
			t.rows = append(t.rows, tipRow{text: "Click to take it back"})
			return t
		},
	})
}

func (a *app) outline(p pen, x, y, w, h, thick float64, c color.RGBA) {
	p.frame(x+4, y+4, w-8, h-8, thick, c)
}

// frame is only the edges of a box.
func (p pen) frame(x, y, w, h, thick float64, c color.RGBA) {
	p.box(x, y, w, thick, c)
	p.box(x, y+h-thick, w, thick, c)
	p.box(x, y, thick, h, c)
	p.box(x+w-thick, y, thick, h, c)
}

// reached marks every room that a card would have something to do with from here.
func (a *app) reached(p pen, i int, x, y float64) {
	var c *player.RowCard
	from := -1
	for n, s := range a.view.Row.Places {
		if a.hot(fmt.Sprintf("place%d", n)) {
			from, c = n, s.Card
		}
	}
	if held := a.carried(); held != nil {
		c = held
	}
	if c == nil || from < 0 || from >= len(c.Reaches) || !slices.Contains(c.Reaches[from], i+1) {
		return
	}
	a.spillMark(p, x+roomWide-34, y+roomHigh-42)
}

func (a *app) spillMark(p pen, x, y float64) {
	p.dot(x, y, 17, ink)
	p.symbol(sim.SignNeighbours, x, y, 24, hex("#a9e4ee"))
}

func (a *app) aboutPlace(i int) *tip {
	r := a.view.Row
	c := r.Places[i].Card
	t := says("Empty", r.Places[i].Rest)
	if c != nil {
		t = a.aboutRowCard(*c)
	}
	if n := slices.IndexFunc(r.Ahead.Fights, func(f player.Clash) bool { return i+1 >= f.From && i+1 <= f.Last }); n >= 0 {
		f := r.Ahead.Fights[n]
		t.rows = append(t.rows, tipRow{sim.Signs{{Means: sim.SignDanger, N: f.Danger}}, f.Who})
		t.rows = append(t.rows, says("", append(slices.Clone(f.Why), f.Gap)...).rows...)
	}
	for _, j := range r.Ahead.Judged {
		if j.Place == i+1 {
			t.rows = append(t.rows, tipRow{sim.Signs{{Means: sim.SignDanger, N: j.Fights}}, j.Text})
		}
	}
	return t
}

func (a *app) aboutRowCard(c player.RowCard) *tip {
	t := says(c.Name, c.Text)
	for _, extra := range []struct {
		yes  bool
		text string
	}{
		{c.Forced, "The dungeon put it here, so you can't leave it out"},
		{c.Floor > 0, fmt.Sprintf("It can only go on floor %d", c.Floor)},
		{c.Grows != "", "It grows each " + c.Grows + " that you hold it"},
		{c.InFight, "You can use it in a fight, if it's on your belt"},
		{c.Given != nil, "It's looking after a card for you"},
	} {
		if extra.yes {
			t.rows = append(t.rows, tipRow{text: extra.text})
		}
	}
	if c.Holding > 0 {
		t.rows = append(t.rows, tipRow{sim.Signs{{Means: sim.SignThreat, N: c.Holding, Plus: true}}, "If you still have it when the round ends"})
	}
	for _, tool := range c.Tools {
		t.rows = append(t.rows, tipRow{text: tool.Name + ". " + tool.Text})
	}
	return t
}

// forecasts is what each room would come to if you set off now.
func (a *app) forecasts(p pen) {
	r := a.view.Row
	for i, s := range r.Places {
		if s.Rest != "" {
			a.note(p, i, i, roomHigh/2, sim.Signs{{Means: sim.SignResting}, {Means: sim.SignThen}, {Means: sim.SignDrawing}}, false)
		}
	}
	for _, f := range r.Ahead.Fights {
		a.note(p, f.From-1, f.Last-1, 184, clashSigns(f), true)
	}
	for _, z := range r.Ahead.Prizes {
		a.note(p, z.Place-1, z.Place-1, 184, prizeSigns(z, r.Places[z.Place-1].Card), false)
	}
	for _, o := range r.Ahead.Odds {
		a.note(p, o.Place-1, o.Place-1, 184, sim.Signs{{Means: sim.SignClearing, N: o.Good}, {Means: sim.SignOr}, {Means: sim.SignDanger, N: o.Marks - o.Good}}, false)
	}
}

func clashSigns(f player.Clash) sim.Signs {
	line := sim.Signs{{Means: sim.SignDanger, N: f.Danger}}
	if f.Rested {
		line = append(line, sim.Sign{Means: "caught_breath", Coin: true, Good: true})
	}
	if f.Tired {
		line = append(line, sim.Sign{Means: "arriving_tired", Coin: true})
	}
	return line
}

func prizeSigns(z player.Prize, c *player.RowCard) sim.Signs {
	line := sim.Signs{{Means: sim.SignDanger, N: z.Danger}}
	if c != nil && z.Danger > 0 {
		line = append(line, sim.Sign{Means: sim.SignThen}, sim.Sign{Means: lastMeaning(c.Signs)})
	}
	return line
}

func lastMeaning(lines []sim.Signs) string {
	if len(lines) == 0 || len(lines[0]) == 0 {
		return sim.SignItems
	}
	return lines[0][len(lines[0])-1].Means
}

// note is signs across the bottom of a room, or of a few.
func (a *app) note(p pen, from, last int, down float64, line sim.Signs, fight bool) {
	if from/a.view.Row.Wide != last/a.view.Row.Wide {
		from = last // it's down the stairs, so it's shown where it ends
	}
	x, y := a.placeAt(from)
	u, _ := a.placeAt(last)
	c, on := ink, onDark
	if fight {
		c, on = blood, onlyIn(cream)
	}
	p.plaque(line, (x+u+roomWide)/2, y+down, 34, c, on)
}

// What each floor asks for, as tiles. One can be anywhere on the floor, and three are the
// floor itself, in order.
var askTiles = map[sim.AskID][]string{
	"full": {"any", "any", "any"}, "gap": {"gap"}, "company": {"fang+", "fang+"}, "one": {"fang"},
	"terrain": {"hill"}, "prize": {"chest"}, "first": {"fang", "blank", "blank"}, "mixed": {"fang", "hill", "chest"},
}

func (a *app) ask(p pen, floor int, ask player.Ask) {
	x, y := 34.0, boardY+float64(floor)*roomHigh+14
	p.shape(faint(ink, .8), x, y, x+198, y, x+214, y+88, x+198, y+176, x, y+176)
	tiles := askTiles[ask.ID]
	if tiles == nil {
		p.paragraph(label, 20, x+16, y+14, 180, bone, left, ask.Text)
	}
	for i, t := range tiles {
		p.tile(x+16+float64(i)*pick(t == "fang+", 48.0, 54), y+16, t)
	}
	if ask.ID == "one" {
		p.write(bold, 32, x+76, y+40, bone, left, times(1))
	}
	q := p
	if !ask.Met {
		q = p.faded(.45)
	}
	p.symbol(pick(ask.Met, sim.SignClearing, sim.SignNo), x+38, y+122, 40, pick(ask.Met, green, hex("#7f7cb3")))
	q.fittedSigns(ask.Signs, x+68, y+122, 34, 132, left, onDark)
	a.zone(zone{id: fmt.Sprintf("ask%d", floor), x: x, y: y, w: 214, h: 176, tip: saying(ask.Text, pick(ask.Met, "You'll have done this. ", "You won't have done this. ")+ask.Then)})
}

func (p pen) tile(x, y float64, t string) {
	const s = 48.0
	c, means := map[string]string{"fang": "#8a2a35", "fang+": "#8a2a35", "hill": "#4a4579", "chest": "#8a6a3a", "any": "#4a4579", "blank": "#2f2850"}[t], t
	if t == "gap" {
		for i := range 5 {
			d := float64(i) * 10
			for _, at := range [][4]float64{{d, 0, 6, 3}, {d, s - 3, 6, 3}, {0, d, 3, 6}, {s - 3, d, 3, 6}} {
				p.box(x+at[0], y+at[1], at[2], at[3], hex("#86e0e6"))
			}
		}
		return
	}
	p.box(x, y, s, s, hex(c))
	switch t {
	case "blank":
		return
	case "any":
		means = sim.SignAnyCard
	case "fang+":
		means = "fang"
	}
	p.symbol(means, x+s/2, y+s/2, 32, bone)
}

// summary is what walking it would come to, apart from what the fights cost you.
func (a *app) summary(p pen) {
	const x, y, w, h = 1524.0, 86.0, 362.0, 618.0
	r, s := a.view.Row, a.view.Row.Ahead
	p.shape(faint(ink, .8), x+16, y, x+w, y, x+w, y+h, x+16, y+h, x, y+h/2)
	a.zone(zone{id: "summary", x: x, y: y, w: w, h: h, tip: saying("If you walked it now", "What you'd have at the end, apart from what the fights cost you", pick(s.Keeper, "Threat would fill up, and the Keeper would come", ""), pick(s.Left > 0, fmt.Sprintf("You'd have no room for %d of the items", s.Left), ""))})
	if to := r.Map.To; to < len(r.Map.Stops) {
		stop := r.Map.Stops[to]
		p.symbol(stopSign(stop.ID), x+78, y+58, 62, lamp)
		if len(stop.Signs) > 0 {
			p.fittedSigns(stop.Signs[0], x+124, y+58, 38, 218, left, onDark)
		}
		a.zone(zone{id: "ahead", x: x + 30, y: y + 14, w: w - 40, h: 90, tip: saying(stop.Name, stop.Text)})
	}
	var lines []sim.Signs
	for _, each := range []sim.Sign{
		{Means: sim.SignHealing, N: max(0, s.Health), Plus: true}, {Means: sim.SignHurting, N: min(0, s.Health)},
		{Means: sim.SignLearning, N: s.Experience, Plus: true}, {Means: "memory", N: s.Memories, Plus: true}, {Means: sim.SignItems, N: s.Items, Plus: true},
		{Means: sim.SignThreat, N: s.Threat, Plus: true}, {Means: sim.SignBadCard, N: s.Strain, Plus: true},
	} {
		if each.N != 0 {
			lines = append(lines, sim.Signs{each})
		}
	}
	size := min(50, 330/float64(max(1, len(lines)))/1.25)
	for i, line := range lines {
		p.signs(line, x+48, y+312+(float64(i)-float64(len(lines)-1)/2)*size*1.25, size, left, onDark)
	}
	a.dangers(p, x+48, y+h-52, w-70)
}

// dangers is how bad each fight would be, in order.
func (a *app) dangers(p pen, x, y, room float64) {
	s := a.view.Row.Ahead
	line := sim.Signs{}
	for i, f := range s.Fights {
		if i > 0 {
			line = append(line, sim.Sign{Means: sim.SignThen})
		}
		line = append(line, sim.Sign{Means: sim.SignDanger, N: f.Danger})
	}
	if s.Keeper {
		line = append(line, sim.Sign{Means: sim.SignThen}, sim.Sign{Means: sim.SignThreat})
	}
	if len(s.Fights) == 0 && s.Keeper {
		line = line[1:] // there's nothing for it to come after
	}
	if len(line) > 0 {
		p.fittedSigns(line, x, y, 40, room, left, onDark)
	}
}

// boardHand is the cards you could put in the dungeon.
func (a *app) boardHand(p pen) {
	r := a.view.Row
	var up []player.RowCard // drawn last, so nothing's in front of it
	for i, c := range r.Hand {
		a.boardZone(i, c)
		if a.hot(rowZone(c.Num)) || a.carrying == c.Num {
			up = append(up, c)
		}
	}
	for _, c := range append(slices.Clone(r.Hand), up...) {
		if !a.dragging(c.Num) {
			a.drawBoardCard(p, c)
		}
	}
}

func rowZone(num int) string { return fmt.Sprintf("row%d", num) }

func (a *app) dragging(num int) bool { return a.ptr.dragging && a.carrying == num }

// onBoard is where a card in your hand goes, and how far it is to the next.
func (a *app) onBoard(i int) (x, y, turn, gap float64) {
	n := float64(len(a.view.Row.Hand))
	o := float64(i) - (n-1)/2
	gap = min(202, 1180/n)
	return 1010 + o*gap, 1070 + o*o*2.5, o * 1.6, gap
}

func (a *app) boardZone(i int, c player.RowCard) {
	x, y, _, gap := a.onBoard(i)
	top := y - cardHigh*.82
	a.zone(zone{id: rowZone(c.Num), x: x - gap/2, y: top, w: gap, h: high - top, do: func() { a.carry(c.Num) }, lift: func() { a.letGo(); a.carrying = c.Num }, drop: a.takeBack, tip: func() *tip { return a.aboutRowCard(c) }})
}

// moveBoardCard moves a card in your hand towards where it should be.
func (a *app) moveBoardCard(i int, c player.RowCard) {
	if a.cards == nil {
		a.cards = map[int]*sprite{}
	}
	s := a.cards[c.Num]
	if s == nil {
		s = &sprite{x: 960, y: high + 380, k: .6}
		a.cards[c.Num] = s
	}
	s.face = rowFace(c)
	x, y, turn, _ := a.onBoard(i)
	switch {
	case a.dragging(c.Num):
		s.toward(a.in.x, a.in.y+110, 0, .7, a.dt)
	case a.carrying == c.Num || a.carrying == 0 && a.hot(rowZone(c.Num)):
		s.toward(x, 1074, 0, 1.1, a.dt)
	default:
		s.toward(x, y, turn, .82, a.dt)
	}
}

func (a *app) drawBoardCard(p pen, c player.RowCard) {
	s := a.cards[c.Num]
	q := p.to(s.x, s.y).turned(s.turn).sized(s.k).to(0, -cardHigh)
	q.faded(.4).to(0, 10).silhouette(s.face, 0, ink)
	if a.carrying == c.Num {
		q.silhouette(s.face, 10, lamp)
	}
	q.card(s.face)
	if len(c.Fits) == 0 && !c.CanStrap {
		q.silhouette(s.face, 0, faint(ink, .5))
	}
}

// dragCard is a card on its way between places, on top of everything.
func (a *app) dragCard(p pen) {
	c := a.carried()
	if c == nil || !a.ptr.dragging {
		return
	}
	if s := a.cards[c.Num]; s != nil && slices.ContainsFunc(a.view.Row.Hand, func(h player.RowCard) bool { return h.Num == c.Num }) {
		a.drawBoardCard(p, *c)
		return
	}
	p.to(a.in.x, a.in.y-90).sized(.6).card(rowFace(*c))
}

// carriedBelt is the tools you've got with you.
func (a *app) carriedBelt(p pen) {
	for i, c := range a.view.Row.Belt {
		x := beltX(i)
		z := zone{id: fmt.Sprintf("slot%d", i), x: x, y: 964, w: 88, h: 88}
		if held := a.carried(); held != nil {
			a.offerSlot(p, *held, c == nil, &z)
		}
		p.slot(x, 964, pick(c != nil && c.Num == a.carrying, slate, faint(ink, pick(c == nil, .5, .85))))
		if c != nil {
			a.strapped(p, *c, x, &z)
		}
		a.zone(z)
	}
}

// offerSlot is what a place on your belt would do with the card you're holding.
func (a *app) offerSlot(p pen, held player.RowCard, empty bool, z *zone) {
	switch {
	case held.CanStrap && empty:
		p.slot(z.x-4, z.y-4, lamp)
		z.do = func() { a.do(sim.Command{Kind: sim.Buckle, Num: held.Num}) }
		z.drop = z.do
	case a.attached(held.Num):
		z.drop = a.takeBack
	}
}

func (a *app) strapped(p pen, c player.RowCard, x float64, z *zone) {
	p.itemPicture(string(c.ID), x+44, 1008, 60)
	if c.Uses > 0 {
		p.tag(x+70, 1040, 19, bone, times(c.Uses))
	}
	z.tip = func() *tip { return a.aboutRowCard(c) }
	if len(c.Fits) > 0 || c.CanBack {
		z.do = func() { a.carry(c.Num) }
		z.lift = func() { a.letGo(); a.carrying = c.Num }
	}
}

// walkButton sets off.
func (a *app) walkButton(p pen) {
	r := a.view.Row
	can := a.offers(sim.WalkOn) != nil
	means := sim.SignStarting
	if i := slices.IndexFunc(r.Places, func(s player.Spot) bool { return s.Card != nil }); i >= 0 {
		means = kindSign(r.Places[i].Card.Kind)
	}
	t := saying("Set off", "You can't change it after this, apart from using your belt")
	if !can {
		t = saying("Not yet", r.NoWalk)
	}
	q := a.goButton(p, "go", can, func() { a.do(sim.Command{Kind: sim.WalkOn}) }, t)
	line := sim.Signs{{Means: means}, {Means: sim.SignThen}}
	if r.Ahead.Dies {
		line = append(line, sim.Sign{Means: sim.SignDying})
	}
	q.fittedSigns(line, 1770, 994, 52, 180, middle, onlyIn(pick(can, ink, fog)))
}

// resetButton puts everything back where it was. It goes dim when there's nothing to put back.
func (a *app) resetButton(p pen) {
	const x, y, w, h = 1682.0, 862.0, 176.0, 62.0
	can := a.offers(sim.ResetBoard) != nil
	z := zone{id: "reset", x: x, y: y, w: w, h: h, tip: saying("Nothing to reset", "You haven't moved any cards")}
	if can {
		z.do = func() { a.do(sim.Command{Kind: sim.ResetBoard}) }
		z.tip = saying("Reset the board", "Puts every card back where it was before you moved any", "Or press R")
	}
	p.arrowed(x, y, w, h, 14, pick(can && a.hot(z.id), slate, ink))
	p.write(bold, 32, x+w/2, y+h/2-1, faint(bone, pick(can, 1, .35)), middle, "Reset")
	a.zone(z)
}

func kindSign(k sim.DelveKind) string {
	switch k {
	case sim.Monsters, sim.KeeperCard:
		return "fang"
	case sim.Terrain:
		return "hill"
	case sim.Happening:
		return "event"
	case sim.Tool:
		return sim.SignItems
	}
	return "chest"
}
