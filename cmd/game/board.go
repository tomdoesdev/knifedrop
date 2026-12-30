package main

import (
	"fmt"
	"image/color"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// Native room paintings and puppet poses share this coordinate space.
// The layout scales the paintings into the available slot rectangles.
const roomWide, roomHigh = 400., 206.

// inside is what's there. Monsters are really there, and never quite still.
func (a *runUI) inside(p pen, c player.RowCard) {
	if len(c.Who) > 0 {
		p.crowd(c.Who, func(i int) look.Turns { return a.breathing(string(c.Who[i]), c.Num*7+i) })
		return
	}
	if c.Hidden {
		p.symbol(rowSign(c), roomWide/2, roomHigh/2-8, 118, pick(c.Elite, lamp, rose))
		return
	}
	if c.Kind == sim.Stopping {
		a.stopInside(p, c.ID)
		return
	}
	p.picture(a.kit.picture("board/"+string(c.ID)), 0, 0, roomWide, roomHigh)
}

// stopInside is the picture of a stop, standing on the floor of the room. One that nobody's drawn has its symbol.
func (a *runUI) stopInside(p pen, id sim.DelveCardID) {
	const tall, floor = 160.0, roomHigh - 22
	img := a.kit.picture("stops/" + string(id))
	if img == nil {
		p.symbol(cardSign(id, sim.Stopping), roomWide/2, roomHigh/2-8, 118, pale)
		return
	}
	size := img.Bounds().Size()
	w := tall * float64(size.X) / float64(size.Y)
	p.picture(img, (roomWide-w)/2, floor-tall, w, tall)
}

// roomOf is which room a kind of card is in. Stops share one with events.
func roomOf(k sim.DelveKind) string { return string(pick(k == sim.Stopping, sim.Happening, k)) }

// breathing is someone standing about. Everyone's at a different moment.
func (a *ui) breathing(id string, n int) look.Turns {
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

// cardsOn lists everything you can see from here, to warm before a journey.
func cardsOn(r *player.Row) []*player.RowCard {
	var all []*player.RowCard
	for i := range r.Hand {
		all = append(all, &r.Hand[i])
	}
	for _, s := range r.Places {
		all = append(all, s.Card)
	}
	for _, g := range r.Grids {
		for i := range g.Ends {
			all = append(all, &g.Ends[i])
		}
	}
	return all
}

func (p pen) frame(x, y, w, h, thick float64, c color.RGBA) {
	p.box(x, y, w, thick, c)
	p.box(x, y+h-thick, w, thick, c)
	p.box(x, y, thick, h, c)
	p.box(x+w-thick, y, thick, h, c)
}

// Inspection distinguishes a card's encounter from its cost in hand.
func (a *runUI) aboutRowCard(c player.RowCard) *tip {
	t := says(c.Name, c.Text)
	t.line(c.Grows != "", "Gains a level each "+c.Grows+" you keep it")
	t.line(c.Holding > 0, "Added if you still have this when you start", sim.Sign{Means: sim.SignThreat, N: c.Holding, Plus: true})
	return t
}
func rowZone(num int) string { return fmt.Sprintf("row%d", num) }

// cardSigns is the symbol for each stop, and anything else that has its own.
var cardSigns = map[sim.DelveCardID]string{
	"camp": sim.SignCamping, "vault": "vault", "merchant": "merchant", "strange_merchant": "merchant",
	"event": "unknown", "echo": sim.SignFragment, "bandolier": "bag", "bone_carver": sim.SignRolling, "last_game": sim.SignRolling, "elite": "elite",
}

// rowSign keeps showing that someone's an elite once you know who they are.
func rowSign(c player.RowCard) string {
	if c.Elite {
		return "elite"
	}
	return cardSign(c.ID, c.Kind)
}

func stopSign(id sim.StopID) string { return cardSign(sim.DelveCardID(id), sim.Stopping) }

func cardSign(id sim.DelveCardID, k sim.DelveKind) string {
	if own, ok := cardSigns[id]; ok {
		return own
	}
	switch k {
	case sim.Monsters, sim.KeeperCard:
		return "fang"
	case sim.Happening:
		return "event"
	case sim.Stopping:
		return "door"
	}
	return "chest"
}
