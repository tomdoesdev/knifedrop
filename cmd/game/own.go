package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// own is who you are, the fragments you've found, and each of your cards. It's where you put a
// fragment in a card.
func (a *app) own(p pen) {
	v := a.view
	a.dusk(p, 300, 420)
	a.zone(zone{id: "away", w: wide, h: high, do: a.putFragmentBack})
	p.puppet(a.you().puppet, a.you().pose, 486, 400, 270)
	y := a.whoYouWere(p, v.Class, 100)
	if len(v.Others) > 0 {
		y = a.othersYouWere(p, v.Others, max(y+22, 330))
	}
	y = a.imbueSlots(p, max(y+34, 440))
	a.carried(p, y)
	held := a.heldFragment()
	cards := make([]gridOne, len(v.Own))
	for i, c := range v.Own {
		cards[i] = gridOne{num: c.Num, card: c.DeckCard, can: held == nil || slices.Contains(held.Into, c.Num), look: held == nil}
	}
	a.grid(p, gridBox{640, 100, 1240, pick(held == nil, 940.0, 820)}, cards)
	if held != nil {
		a.imbuing(p, held)
	}
	a.topBar(p)
}

// putFragmentBack is clicking on nothing. It only closes the screen if you haven't chosen a fragment.
func (a *app) putFragmentBack() {
	if a.heldFragment() == nil {
		a.back()
	}
	a.which, a.into = 0, 0
}

// whoYouWere is the class you started as. It says how far down it went.
func (a *app) whoYouWere(p pen, c player.Class, y float64) float64 {
	p.write(label, 22, 44, y+12, fog, left, "Your class")
	p.fitted(bold, 46, 44, y+52, 340, lamp, left, c.Name)
	return y + 84 + p.paragraph(plain, 23, 44, y+84, 350, bone, left, sentence(cmp.Or(c.Always, c.Text)))
}

// othersYouWere names every other class you have a fragment from. There can be any number, so it's only
// their names.
func (a *app) othersYouWere(p pen, all []player.Class, y float64) float64 {
	p.write(label, 22, 44, y+12, fog, left, "You also have fragments from")
	return y + 30 + p.paragraph(bold, 32, 44, y+30, 350, lamp, left, strings.Join(namesOf(all), ", "))
}

func namesOf(all []player.Class) []string {
	var names []string
	for _, c := range all {
		names = append(names, c.Name)
	}
	return names
}

// imbueSlots is one for each fragment you could have in a card.
func (a *app) imbueSlots(p pen, y float64) float64 {
	v := a.view
	p.write(bold, 32, 44, y, bone, left, fmt.Sprintf("Imbue slots: %d of %d used", v.Imbued, v.ImbueSlots))
	for i := range v.ImbueSlots {
		x, at := 64+float64(i%10)*52, y+52+float64(i/10)*50
		p.symbol(sim.SignImbuing, x, at, 40, pick(i < v.Imbued, hex("#86e0e6"), slate))
	}
	if v.ImbueSlots == 0 {
		return y + 28 + p.paragraph(plain, 23, 44, y+28, 540, fog, left, "Beat an elite to get your first slot. You can also buy them from merchants.")
	}
	return y + 90 + float64((v.ImbueSlots-1)/10)*50
}

// carried is each fragment you haven't used yet.
func (a *app) carried(p pen, y float64) {
	all := a.view.Fragments
	if len(all) == 0 {
		return
	}
	p.write(bold, 32, 44, y+18, bone, left, "Memory fragments")
	gap := min(128, (1040-y-50)/float64(len(all)))
	for i, f := range all {
		a.shard(p.sized(1), fmt.Sprintf("fragment%d", i), f.Fragment, 40, y+50+float64(i)*gap, 560, a.which == i+1, func() {
			a.which, a.into = pick(a.which == i+1, 0, i+1), 0
		})
	}
}

// shard is one fragment on a list.
func (a *app) shard(p pen, id string, f player.Fragment, x, y, w float64, chosen bool, do func()) {
	const h = 116.0
	p.notched(x, y, w, h, 14, pick(chosen, lamp, pick(a.hot(id), pale, slate)))
	p.notched(x+4, y+4, w-8, h-8, 12, ink)
	p.symbol(sim.SignFragment, x+52, y+h/2, 58, hex("#bfe9f2"))
	p.fitted(bold, 29, x+98, y+28, w-230, bone, left, f.Name)
	p.fitted(label, 21, x+w-18, y+28, 120, lamp, right, f.Class)
	p.fittedParagraphLeft(22, x+98, y+48, w-118, 62, pale, sentence(f.Text))
	a.zone(zone{id: id, x: x, y: y, w: w, h: h, do: do})
}

// heldFragment is the one you've chosen from the ones you're carrying.
func (a *app) heldFragment() *player.Carried {
	if a.over != "own" || a.which < 1 || a.which > len(a.view.Fragments) {
		return nil
	}
	return &a.view.Fragments[a.which-1]
}

// imbuing asks you to be sure, because a fragment stays in its card until the run ends.
func (a *app) imbuing(p pen, f *player.Carried) {
	const x, y = 1260.0, 994.0
	i := slices.IndexFunc(a.view.Own, func(c player.Own) bool { return c.Num == a.into })
	switch {
	case len(f.Into) == 0:
		p.write(plain, 30, x, y, rose, middle, pick(a.view.Between, "You need a free imbue slot to use this", "You can only use this between fights"))
	case i < 0 || !slices.Contains(f.Into, a.into):
		p.write(plain, 30, x, y, pale, middle, "Choose a card for "+f.Name+". It stays there until the run ends.")
	default:
		c := sim.Command{Kind: sim.Imbue, Fragment: f.ID, Num: a.into}
		a.bigButton(p, "imbue", x, y, sim.SignFragment, fmt.Sprintf("Put %s in %s", f.Name, a.view.Own[i].Name), true, func() {
			a.which, a.into = 0, 0
			a.do(c)
		})
	}
}

// canImbue is whether you have a fragment that you could put in a card right now.
func canImbue(v player.View) bool {
	return slices.ContainsFunc(v.Fragments, func(f player.Carried) bool { return len(f.Into) > 0 })
}

// offerImbue opens your cards as soon as you've found a fragment that you could use, or a slot for one.
func (a *app) offerImbue(old player.View) {
	v := a.view
	last := len(v.Fragments) - 1
	more := len(v.Fragments) > len(old.Fragments) || v.ImbueSlots > old.ImbueSlots
	if a.over == "test" || !more || !canImbue(v) || !v.Between || len(v.Row.FoundFragments) > 0 {
		return
	}
	a.opens("own")()
	a.which, a.into = last+1, 0
}

// gridOne is one card in a grid that you're choosing from.
type gridOne struct {
	num  int
	card player.DeckCard
	can  bool
	look bool // there's nothing to choose
}

type gridBox struct{ x, y, w, h float64 }

// grid is as many cards as it takes, as big as they can be.
func (a *app) grid(p pen, box gridBox, cards []gridOne) {
	across, k := gridFit(box, len(cards))
	step := box.w / float64(across)
	for i, c := range cards {
		x, y := box.x+step*(float64(i%across)+.5), box.y+float64(i/across)*(cardHigh*k+22)
		if c.num == a.into && !c.look {
			p.notched(x-cardWide*k/2-7, y-7, cardWide*k+14, cardHigh*k+14, 16, lamp)
		}
		var do func()
		if c.can && !c.look {
			do = func() { a.into = c.num }
		}
		d := c.card
		a.gridCard(p.faded(pick(c.can, 1, .32)), fmt.Sprintf("own%d", c.num), deckFace(d), x, y, k, 1, func() *tip { return describing(d.Name, d.Text, d.Words, d.Notes, d.Super, "From: "+d.From) }, do)
	}
}

func gridFit(box gridBox, n int) (across int, k float64) {
	for across = 4; ; across++ {
		k = min(1, (box.w/float64(across)-18)/cardWide)
		if math.Ceil(float64(n)/float64(across))*(cardHigh*k+22) <= box.h {
			return across, k
		}
	}
}

// dusk is the stone behind anything that isn't in the dungeon, with a light on it.
func (a *app) dusk(p pen, x, y float64) {
	p.box(0, 0, wide, high, dusk)
	p.picture(a.kit.picture("halls/rays"), x-2560, y-1440, 5120, 2880)
	p.glow(x, y, 900, 760, hex("#ff9c4a"), .28+a.dawdle(.03, 700))
}

// bigButton has words on it, with its middle at x, y.
func (a *app) bigButton(p pen, id string, x, y float64, means, words string, main bool, do func()) {
	const size, tall = 50.0, 96.0
	w := a.kit.width(bold, size, words) + 190
	c, on := pick(a.hot(id), slate, ink), bone
	if main {
		c, on = pick(a.hot(id), pale, lamp), ink
	} else {
		p.arrowed(x-w/2-6, y-tall/2-6, w+12, tall+12, 24, hex("#4a4278"))
	}
	p.arrowed(x-w/2, y-tall/2, w, tall, 21, c)
	p.symbol(means, x-w/2+66, y, 48, on)
	p.write(bold, size, x-w/2+112, y-1, on, left, words)
	a.zone(zone{id: id, x: x - w/2, y: y - tall/2, w: w, h: tall, do: do})
}

func (a *app) choosingKeys() {
	if a.pressed(ebiten.KeyEnter) {
		a.press1("confirm")
		a.press1("imbue")
	}
}
