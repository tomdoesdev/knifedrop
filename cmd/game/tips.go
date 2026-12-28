package main

import (
	"image/color"

	"knifedrop/player"
	"knifedrop/sim"
)

// tip is what something means, in words. You see it by pointing at something and waiting.
type tip struct {
	body  sim.Description
	title string
	rows  []tipRow
}

// tipRow is one thing in a tip. An aura or a keyword has a name, and an aura says how long it's
// for.
type tipRow struct {
	signs             sim.Signs
	name, lasts, text string
}

// line adds one optional fact and keeps its icons with the explanation.
func (t *tip) line(show bool, text string, signs ...sim.Sign) {
	if show {
		t.rows = append(t.rows, tipRow{text: text, signs: signs})
	}
}

func (t *tip) prose(lines ...string) {
	for _, line := range lines {
		t.line(line != "", line)
	}
}

func says(title string, lines ...string) *tip {
	t := &tip{title: title}
	t.prose(lines...)
	return t
}

// noting is what a card does, and then what anything it names means.
func noting(name, words string, notes []sim.Note, more ...string) *tip {
	t := says(name, sentence(words))
	for _, n := range notes {
		row := tipRow{name: n.Name, lasts: n.Lasts, text: sentence(n.Text)}
		if n.Sign.Means != "" { // a keyword has no picture
			row.signs = sim.Signs{n.Sign}
		}
		t.rows = append(t.rows, row)
	}
	t.prose(more...)
	return t
}

// describing keeps the same words and values on the face and in the larger tip.
func describing(name, fallback string, words sim.Description, notes []sim.Note, more ...string) *tip {
	if len(words) == 0 {
		return noting(name, fallback, notes, more...)
	}
	t := noting(name, "", notes, more...)
	t.body = words
	return t
}

// Build the full description only when the pointer rests on a card.
func deckTip(c player.DeckCard, more ...string) func() *tip {
	return func() *tip {
		return describing(c.Name, c.Text, c.Words, c.Notes, append([]string{c.Super}, more...)...)
	}
}

func about(c player.DeckCard) func() *tip { return deckTip(c, "From: "+c.From) }

// saying is a tip that's only words.
func saying(title string, lines ...string) func() *tip {
	return func() *tip { return says(title, lines...) }
}

// explain says what you're pointing at in words, if you wait a moment.
func (a *app) explain(p pen) {
	const wait = 330
	z := a.ptr.pointedAt() // from this frame, because the last one's could be about something that's gone
	if z == nil || z.tip == nil || a.now-a.ptr.since < wait || a.ptr.dragging || a.ptr.quiet || a.next != nil || a.fade != nil {
		return
	}
	l := a.kit.layTip(z.tip())
	x, y := l.beside(*z)
	p.faded((a.now-a.ptr.since-wait)/110).to(x, y).sized(l.size).tip(l)
}

// How a tip's laid out. It gets more columns when there's too much for one, so nothing's ever off
// the screen.
const (
	tipColumn = 382.0
	tipPad    = 24.0
	tipGap    = 32.0 // between columns
	tipMost   = 4    // columns, which is all there's room for
	tipHead   = 66.0
	tipTop    = 84.0 // under the bar at the top
	tipRoom   = high - 20 - tipTop

	tipSigns = 128.0
	tipSign  = 88.0 // for only one
	tipName  = 26.0
	tipSize  = 24.0
	tipSmall = 21.0

	lineHigh = 1.24 // the same as a paragraph
)

// laidTip is where everything in a tip goes.
type laidTip struct {
	title      string
	body       descriptionLines
	columns    [][]laidRow
	top        float64 // where the columns start
	wide, tall float64
	size       float64 // smaller than 1 if even every column isn't enough
}

type laidRow struct {
	tipRow
	indent float64
	lines  []string
	under  []string // how long it's for, if there isn't room beside its name
	tall   float64
}

func (k *kit) layTip(t *tip) laidTip {
	rows := make([]laidRow, len(t.rows))
	for i, r := range t.rows {
		rows[i] = k.layRow(r)
	}
	for n := 1; ; n++ {
		l := laidTip{title: t.title, columns: inColumns(rows, n)}
		across := float64(max(1, len(l.columns)))
		l.wide = 2*tipPad + across*tipColumn + (across-1)*tipGap
		l.body = k.descriptionLayout(t.body, tipSize, l.wide-2*tipPad)
		l.top = tipHead + l.body.height() + pick(len(t.body) > 0 && len(rows) > 0, 12.0, 0)
		l.tall = l.top + tallest(l.columns) + 8
		if l.tall <= tipRoom || n >= min(tipMost, len(rows)) {
			l.size = min(1, tipRoom/l.tall)
			return l
		}
	}
}

func (k *kit) layRow(r tipRow) laidRow {
	l := laidRow{tipRow: r}
	switch len(r.signs) {
	case 0:
	case 1:
		l.indent = tipSign
	default:
		l.indent = tipSigns
	}
	room := tipColumn - l.indent
	if r.lasts != "" && k.width(bold, tipName, r.name)+k.width(plain, tipSmall, r.lasts)+16 > room {
		l.under, l.lasts = k.wrap(plain, tipSmall, room, sentence(r.lasts)), ""
	}
	if r.text != "" {
		l.lines = k.wrap(plain, tipSize, room, r.text)
	}
	l.tall = max(pick(l.indent > 0, 44.0, 0), l.words()) + 14
	return l
}

// words is how much room they take up, without the gap after them.
func (r laidRow) words() float64 {
	return pick(r.name != "", tipName*lineHigh, 0) + float64(len(r.lines))*tipSize*lineHigh + float64(len(r.under))*tipSmall*lineHigh
}

func height(rows []laidRow) float64 {
	n := 0.0
	for _, r := range rows {
		n += r.tall
	}
	return n
}

func tallest(columns [][]laidRow) float64 {
	most := 0.0
	for _, rows := range columns {
		most = max(most, height(rows))
	}
	return most
}

// inColumns keeps the rows in order, and makes the columns as even as it can.
func inColumns(rows []laidRow, most int) [][]laidRow {
	for limit := height(rows) / float64(most); ; limit += 6 {
		if columns := filled(rows, limit); len(columns) <= most {
			return columns
		}
	}
}

// filled starts a new column whenever the next row would make one too tall.
func filled(rows []laidRow, limit float64) [][]laidRow {
	var columns [][]laidRow
	used := 0.0
	for _, r := range rows {
		if used += r.tall; len(columns) == 0 || used > limit {
			columns, used = append(columns, nil), r.tall
		}
		columns[len(columns)-1] = append(columns[len(columns)-1], r)
	}
	return columns
}

// beside is where to put it, so that it's next to what it's about, or as near as there's room.
func (l laidTip) beside(z zone) (x, y float64) {
	w, h := l.wide*l.size, l.tall*l.size
	from, to := z.edges()
	x = to + 18
	if x+w > wide-16 {
		x = from - w - 18
	}
	y = z.y + z.h/2 - h/2
	if z.seen > 0 {
		y = max(y, z.y)
		if above := z.seen - 18 - h; y+h > high-20 && above >= tipTop {
			x, y = z.x+z.w/2-w/2, above
		}
	}
	return max(16, min(wide-16-w, x)), max(tipTop, min(high-20-h, y))
}

func (p pen) tip(l laidTip) {
	p.notched(-6, -6, l.wide+12, l.tall+12, 14, ink)
	p.notched(0, 0, l.wide, l.tall, 11, bone)
	p.fitted(bold, 31, tipPad, 38, l.wide-2*tipPad, ink, left, l.title)
	p.description(l.body, tipPad, tipHead, left)
	x := tipPad
	for i, rows := range l.columns {
		if i > 0 {
			p.box(x-tipGap/2-1, l.top+4, 2, l.tall-l.top-24, hex("#d9c9ab"))
		}
		y := l.top
		for _, r := range rows {
			p.to(x, y).tipRow(r)
			y += r.tall
		}
		x += tipColumn + tipGap
	}
}

func (p pen) tipRow(r laidRow) {
	dark, quiet := hex("#2a2140"), hex("#6d5f80")
	if r.indent > 0 {
		p.fittedSigns(r.signs, 0, 22, 34, r.indent-12, left, onPaper)
	}
	y := pick(r.indent > 0, max(0, 22-r.words()/2), 0)
	if r.name != "" {
		mid := y + tipName*lineHigh/2
		p.fitted(bold, tipName, r.indent, mid, tipColumn-r.indent, ink, left, r.name)
		p.write(plain, tipSmall, tipColumn, mid, quiet, right, r.lasts)
		y += tipName * lineHigh
	}
	y = p.lines(r.lines, tipSize, r.indent, y, dark)
	p.lines(r.under, tipSmall, r.indent, y, quiet)
}

// lines writes some that have been wrapped already, and says where the next one would go.
func (p pen) lines(all []string, size, x, y float64, c color.RGBA) float64 {
	for _, line := range all {
		p.write(plain, size, x, y+size*lineHigh/2, c, left, line)
		y += size * lineHigh
	}
	return y
}
