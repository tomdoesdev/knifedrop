package main

import (
	"fmt"
	"image/color"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// intermission is everything that's only about the time between fights.
type intermission struct {
	stair    stairInput
	trade    player.Talent // only active in the exchange overlay
	outgoing int           // exact permanent card selected, or zero until chosen
	since    float64
	carrying int  // the card you're holding, by its number, or 0
	left     bool // you've walked away from what's at this stop
	was      int  // your keystone, while you're choosing
	tree     int  // which one you're looking at
}

// Native room paintings and puppet poses share this coordinate space.
// The layout scales the paintings into the available slot rectangles.
const roomWide, roomHigh = 400., 206.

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

// cardsOn lists the visible assets to warm before a journey.
func cardsOn(r *player.Row) []*player.RowCard {
	var all []*player.RowCard
	for i := range r.Hand {
		all = append(all, &r.Hand[i])
	}
	for _, s := range r.Places {
		all = append(all, s.Card)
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
func (a *app) aboutRowCard(c player.RowCard) *tip {
	t := says(c.Name, c.Text)
	if c.Grows != "" {
		t.rows = append(t.rows, tipRow{text: "Gains a level each " + c.Grows + " you keep it"})
	}
	if c.Holding > 0 {
		t.rows = append(t.rows, tipRow{sim.Signs{{Means: sim.SignThreat, N: c.Holding, Plus: true}}, "Added if you still have this when you start"})
	}
	return t
}
func rowZone(num int) string { return fmt.Sprintf("row%d", num) }

func kindSign(k sim.DelveKind) string {
	switch k {
	case sim.Monsters, sim.KeeperCard:
		return "fang"
	case sim.Terrain:
		return "hill"
	case sim.Happening:
		return "event"
	}
	return "chest"
}
