package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// How big a card is, and how much further than its edge things stick out.
const (
	cardWide, cardHigh = 220.0, 312.0
	cardRim            = 24.0
	cardFine           = 1.9 // how many dots there are to each step. With 2, a card takes a texture twice as big
)

// face is everything that's on a card. It's put together from layers, and none of them know
// about the others: a frame, a picture, a name, and whatever the rules say it does.
type face struct {
	Frame    string
	Art      string        // which picture, or nothing
	Who      []sim.EnemyID // drawn instead of a picture
	Name     string
	Lines    []sim.Signs
	Words    sim.Description
	Tags     []sim.Keyword
	Critical sim.Description
	Aim      int        // selected position, counting from 1 so zero means no selection
	Range    []sim.Rank // where it's super effective
	Calls    bool       // it's on everyone
	Cost     string
	Dice     sim.DiceCost // what it costs instead, if you roll dice
	Quick    bool         // you use it instead of playing it
	Loud     bool
	Bonus    bool
	Up       int // extra damage, right now
	Uses     int
	Hold     int // threat for holding it
	Level    int

	Stars, MostStars int
	Imbued           bool // with a memory fragment
}

func faceOf(id sim.CardID, name string, f player.Face) face {
	return face{Frame: string(f.Shape), Art: "cards/" + string(id), Name: name, Tags: f.Keywords, Words: f.Words, Critical: f.Critical, Lines: f.Signs, Range: f.Range, Calls: f.Calls, Loud: f.Loud, Stars: f.Stars, MostStars: f.MostStars, Imbued: f.Fragment != nil}
}

func handFace(c player.Card) face {
	f := faceOf(c.ID, c.Name, c.Face)
	f.Cost, f.Quick, f.Bonus, f.Up = costOf(c.Cost, c.Quick, c.Negative && !c.Playable), c.Quick, c.BonusCard, pick(len(c.Words) == 0, c.Bonus, 0)
	f.Dice = c.Dice
	if c.CostVaries {
		f.Cost += "+" // it depends on who you aim it at
	}
	if c.Quick {
		f.Uses = c.Uses
	}
	f.fallback(c.Text)
	return f
}

func deckFace(c player.DeckCard) face {
	f := faceOf(c.ID, c.Name, c.Face)
	f.fallback(c.Text)
	f.Cost, f.Dice, f.Quick = costOf(c.Cost, false, c.Negative && c.Cost == 0), c.Dice, false
	return f
}

// fallback keeps scripted and older cards readable without a custom template.
func (f *face) fallback(text string) {
	if len(f.Words) == 0 && text != "" {
		f.Words = sim.Description{{Text: sentence(text)}}
	}
}

func costOf(cost int, quick, stuck bool) string {
	if quick || stuck {
		return ""
	}
	return fmt.Sprint(cost)
}

// card draws one with its top middle at 0, 0.
func (p pen) card(f face) {
	img := p.kit.cardImage(f, p.grain()/cardFine)
	p.picture(img, -cardWide/2-cardRim, -cardRim, cardWide+2*cardRim, cardHigh+2*cardRim)
}

// How a card looks when you can't use it. 1 is as it was.
const (
	drainedColour = .22
	drainedLight  = .52
)

// drained is a card you can't use. The colour goes out of all of it, along with anything that sticks out past its edge.
func (p pen) drained(f face) {
	img := p.kit.cardImage(f, p.grain()/cardFine)
	size := img.Bounds().Size()
	var m ebiten.GeoM
	m.Scale((cardWide+2*cardRim)/float64(size.X), (cardHigh+2*cardRim)/float64(size.Y))
	m.Translate(-cardWide/2-cardRim, -cardRim)
	m.Concat(p.m)
	drawDrained(p.on, img, m, p.alpha)
}

// warmCards queues a single offscreen pixel with the real card shader.
// Metal builds the pipeline on first draw, which would otherwise interrupt
// the opening deal the first time a card can't be played.
func (k *kit) warmCards() {
	pixel := ebiten.NewImage(1, 1)
	drawDrained(pixel, k.dot, ebiten.GeoM{}, 1)
	pixel.Deallocate()
}

// Keep the filter and colour transform identical for warmup and play.
func drawDrained(on, img *ebiten.Image, m ebiten.GeoM, alpha float64) {
	var c colorm.ColorM
	c.ChangeHSV(0, drainedColour, drainedLight)
	c.Scale(1, 1, 1, alpha)
	colorm.DrawImage(on, img, c, &colorm.DrawImageOptions{GeoM: m, Filter: ebiten.FilterLinear})
}

// silhouette is a card's shape in one colour, to go behind it. It's bigger than the card by a
// little on every side.
func (p pen) silhouette(f face, by float64, c color.RGBA) {
	w, h := cardWide+2*by, cardHigh+2*by
	p.tinted(p.kit.picture("frames/"+f.Frame+"-shadow"), -w/2, -by, w, h, c)
}

// costsDice is for a run with someone else. Every card you've seen has the wrong cost on it now.
func (k *kit) costsDice(dice bool) {
	if k.dice != dice {
		k.dice = dice
		k.cards.clear()
	}
}

// A deck grid may show dozens of faces. Render them with the same full
// detail and filtering as a hand card, but share the full-size work surface.
// A later close-up makes its own large copy only if it needs one.
func (k *kit) cardImage(f face, scale float64) *ebiten.Image {
	k.key = f.key(k.key[:0])
	p := k.cards.pages[string(k.key)]
	if p == nil {
		p = &page{}
		k.cards.pages[string(k.key)] = p
	}
	p.used = k.cards.drawn
	if p.sizes[0] == nil {
		switch {
		case scale >= .5:
			p.sizes[0] = k.compose(f, nil)
		case p.sizes[1] == nil:
			k.sheet = k.compose(f, k.sheet)
			p.sizes[1] = halfOf(k.sheet)
		}
	}
	return p.sized(scale)
}

func (k *kit) compose(f face, img *ebiten.Image) *ebiten.Image {
	if img == nil {
		img = ownTexture((cardWide+2*cardRim)*cardFine, (cardHigh+2*cardRim)*cardFine)
	} else {
		img.Clear()
	}
	pen{on: img, alpha: 1, kit: k}.sized(cardFine).to(cardRim, cardRim).layers(f)
	return img
}

// ownTexture is a picture that the engine doesn't put in with others. When it did, each one that
// was drawn on moved to another texture later, and often kept the old one from being let go.
func ownTexture(w, h float64) *ebiten.Image {
	return ebiten.NewImageWithOptions(image.Rect(0, 0, int(w), int(h)), &ebiten.NewImageOptions{Unmanaged: true})
}

// sized is the best copy of a card at this scale. The engine doesn't make smaller ones of a picture
// with its own texture, so this does, the first time it's drawn that small.
func (p *page) sized(scale float64) *ebiten.Image {
	i := 0
	for ; scale < .5 && i+1 < len(p.sizes); i++ {
		scale *= 2
		if p.sizes[i+1] == nil {
			p.sizes[i+1] = halfOf(p.sizes[i])
		}
	}
	return p.sizes[i]
}

func halfOf(img *ebiten.Image) *ebiten.Image {
	size := img.Bounds().Size()
	w, h := float64(size.X/2), float64(size.Y/2)
	half := ownTexture(w, h)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(w/float64(size.X), h/float64(size.Y))
	half.DrawImage(img, op)
	return half
}

// key is everything on a card, so that two only share a picture if they look the same.
func (f face) key(b []byte) []byte {
	b = keyed(b, []string{f.Frame, f.Art, f.Name, f.Cost}, []int{f.Up, f.Uses, f.Hold, f.Level, len(f.Range), len(f.Who), len(f.Tags), len(f.Words), len(f.Critical), f.Aim, f.Stars, f.MostStars}, []bool{f.Quick, f.Loud, f.Bonus, f.Calls, f.Imbued})
	for _, at := range f.Range {
		b = append(b, byte(at))
	}
	b = keyed(b, nil, []int{len(f.Dice.Sockets), f.Dice.Charge, f.Dice.Held}, nil)
	for _, s := range f.Dice.Sockets {
		b = keyed(b, []string{string(s.Parity), string(s.With)}, []int{s.From, s.To}, nil)
	}
	for _, id := range f.Who {
		b = append(append(b, id...), 0)
	}
	for _, w := range f.Tags {
		b = append(append(b, w...), 0)
	}
	b = captionKey(b, f.Words)
	b = captionKey(b, f.Critical)
	for _, line := range f.Lines {
		for _, s := range line {
			b = keyed(b, []string{s.Means, string(s.Until), string(s.On)}, []int{s.N, s.Times, s.Turns}, []bool{s.Plus, s.Coin, s.Good})
		}
		b = append(b, 1) // or two lines would be the same as one long one
	}
	return b
}

// captionKey includes only the visible parts of each span. The lengths of
// both sections in the face key distinguish text above and below the dots.
func captionKey(b []byte, words sim.Description) []byte {
	b = keyed(b, nil, nil, []bool{words.Custom()})
	for _, span := range words {
		b = keyed(b, []string{span.Text, span.Icon, span.Image}, nil, []bool{span.Boosted})
	}
	return b
}

func keyed(b []byte, words []string, numbers []int, flags []bool) []byte {
	for _, s := range words {
		b = append(append(b, s...), 0)
	}
	for _, n := range numbers {
		b = append(strconv.AppendInt(b, int64(n), 10), 0)
	}
	for _, yes := range flags {
		b = strconv.AppendBool(b, yes)
	}
	return b
}

func (p pen) layers(f face) {
	p.picture(p.kit.picture("frames/"+f.Frame), 0, 0, cardWide, cardHigh)
	p.picture(p.kit.pictured(f), 0, 0, cardWide, cardHigh)
	p.fitted(label, 19, cardWide/2, 164, 176, bone, middle, f.Name)
	if len(f.Critical) > 0 {
		p.criticalCard(f)
	} else {
		p.does(f)
		p.ranks(f)
	}
	p.cost(f)
	p.badges(f)
	p.grown(f)
	p.tags(f, "")
}

// pictured is only the picture, cut to the shape of the frame.
func (k *kit) pictured(f face) *ebiten.Image {
	if k.bench == nil {
		k.bench = ownTexture(cardWide*cardFine, math.Ceil(cardHigh*cardFine))
	}
	k.bench.Clear()
	at := func(n float64) int { return int(math.Round(n * cardFine)) }
	clip := k.bench.SubImage(image.Rect(at(7), at(7), at(213), at(149))).(*ebiten.Image)
	p := pen{on: clip, alpha: 1, kit: k}.sized(cardFine).to(7, 7)
	p.art(f)
	whole := pen{on: k.bench, alpha: 1, kit: k}.sized(cardFine)
	whole.pasted(k.picture("frames/"+f.Frame+"-window"), 0, 0, cardWide, cardHigh, white, ebiten.BlendDestinationIn)
	return k.bench
}

// illustration is the picture on a card, or the one that says nobody's drawn it yet.
func (k *kit) illustration(f face) *ebiten.Image {
	if img := k.picture(f.Art); img != nil || !strings.HasPrefix(f.Art, "cards/") {
		return img
	}
	return k.picture(look.NoPicture)
}

// art fills 206 by 142.
func (p pen) art(f face) {
	const crop = 142.0 / 202
	img := p.kit.illustration(f)
	room := p.sized(crop).to(-56, 2)
	switch {
	case len(f.Who) > 0:
		room.crowd(f.Who, func(int) look.Turns { return look.Turns{} })
	case img == nil && len(f.Lines) > 0 && len(f.Lines[0]) > 0:
		p.sign(sim.Sign{Means: f.Lines[0][0].Means}, 58, 71, 90, onlyIn(bone)) // nobody's drawn it yet
	case img != nil && img.Bounds().Dx() == 800: // it's a whole room
		room.picture(img, 0, 0, 400, 206)
	default:
		p.picture(img, 0, 0, 206, 142)
	}
}

// crowd is everyone in a room, which is 400 by 206.
func (p pen) crowd(who []sim.EnemyID, how func(i int) look.Turns) {
	who = who[:min(len(who), 7)]
	n := float64(len(who))
	tall := []float64{0, 176, 158, 146, 128, 112, 100, 90}[len(who)]
	for i := range slices.Backward(who) {
		x := 200 + (float64(i)-(n-1)/2)*330/(n+.6)
		one := p.kit.puppet(string(who[i]))
		p.puppet(one, how(i), x, 184, min(tall, 176*look.Tall/one.High())) // or a Keeper's crown would be in the room above
	}
}

// does draws the short description, with signs as a fallback for a missing caption.
func (p pen) does(f face) {
	if len(f.Words) > 0 {
		p.caption(f)
		return
	}
	n := len(f.Lines)
	if n == 0 {
		return
	}
	mid := 229.0
	if f.Frame == string(sim.Defend) || len(f.Range) > 0 || f.Calls || f.Hold > 0 {
		mid = pick(n > 2, 228.0, 224)
	}
	size := []float64{0, 50, 36, 26, 20, 17}[min(n, 5)]
	step := size * 1.27
	for i, line := range f.Lines {
		p.fittedSigns(line, cardWide/2, mid+(float64(i)-float64(n-1)/2)*step, size, 186, middle, onDark)
	}
}

// ranks is a dot for each rank, with the ones it's super effective in filled. A bar is everyone.
func (p pen) ranks(f face) {
	y := 293.0
	if f.Frame == string(sim.Defend) {
		y = 264
	}
	if f.Calls {
		p.notched(cardWide/2-60, y-5, 120, 10, 4, red)
	}
	if len(f.Range) == 0 {
		return
	}
	for i := range sim.Ranks {
		x := cardWide/2 + (float64(i)-2.5)*19
		p.dot(x, y, 6.5, cardRing)
		if slices.Contains(f.Range, sim.Rank(i)) {
			p.dot(x, y, 6.5, red)
			continue
		}
		p.dot(x, y, 4.2, cardFace)
	}
}

func (p pen) cost(f face) {
	switch {
	case f.Cost == "" && !f.Quick:
		return
	case p.kit.dice && !f.Quick:
		p.diceCost(f.Dice)
		return
	}
	p.diamond(18, 18, 34, ink)
	p.diamond(18, 18, 26, amber)
	if f.Quick {
		p.symbol(sim.SignQuickly, 18, 18, 25, ink)
		return
	}
	p.write(bold, 30, 18, 17, ink, middle, f.Cost)
}

// grown is a star for each it could have, and a shard if there's a memory in it.
func (p pen) grown(f face) {
	if f.MostStars > 1 {
		p.arrowed(cardWide/2-float64(f.MostStars)*13-9, -10, float64(f.MostStars)*26+18, 32, 9, ink)
		for i := range f.MostStars {
			p.symbol(sim.SignStar, cardWide/2+(float64(i)-float64(f.MostStars-1)/2)*26, 5, 23, pick(i < f.Stars, starLit, starUnlit))
		}
	}
	if f.Imbued {
		p.dot(26, 148, 25, ink)
		p.dot(26, 148, 21, shardDeep)
		p.symbol(sim.SignFragment, 26, 148, 32, shardBright)
	}
}

func (p pen) badges(f face) {
	if f.Loud {
		p.dot(196, 34, 22, ink)
		p.symbol("loud", 196, 34, 26, violet)
	}
	if f.Bonus {
		p.dot(196, 34, 22, ink)
		p.symbol(sim.SignBonusCard, 196, 34, 30, p.kit.colour(sim.SignBonusCard, onDark))
	}
	if f.Up > 0 {
		p.plaque(sim.Signs{{Means: sim.SignDamaging, N: f.Up, Plus: true}}, cardWide/2, 128, 25, ink, onlyIn(p.kit.colour(sim.SignBonusCard, onDark)))
	}
	if f.Uses > 0 {
		p.tag(196, 292, 24, bone, times(f.Uses))
	}
	if f.Hold > 0 {
		p.signs(sim.Signs{{Means: sim.SignThreat, N: f.Hold, Plus: true}}, cardWide/2, 290, 22, middle, onDark)
	}
	for i := range f.Level {
		p.pennant(14+float64(i)*17, 14)
	}
}

// pennant is one level.
func (p pen) pennant(x, y float64) {
	p.shape(ink, x-3, y-3, x+16, y-3, x+16, y+18, x+6.5, y+28, x-3, y+18)
	p.shape(lamp, x, y, x+13, y, x+13, y+15, x+6.5, y+22, x, y+15)
}

// plaque is signs on a dark board, with its middle at x, y.
func (p pen) plaque(line sim.Signs, x, y, size float64, c color.RGBA, on ground) {
	w := p.kit.signsWidth(line, size) + size*.86
	h := size * 1.36
	p.arrowed(x-w/2, y-h/2, w, h, size*.27, c)
	p.signs(line, x, y, size, middle, on)
}
