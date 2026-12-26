package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// logbook is what you're looking at in the combat log. It has two tabs, and starts at whatever
// happened last.
type logbook struct {
	did    bool // you're looking at what you did, and not at what happened to you
	turned int  // how many lines back from the end you've turned
}

// Where the log is, and how it's laid out.
const (
	logX, logY, logWide, logHigh = 1010.0, 84.0, 880.0, 940.0

	logSize  = 25.0
	logStep  = 33.0
	logTop   = logY + 128 // the first line
	logRows  = 24         // that fit
	logPage  = logRows - 2
	logWheel = 3 // lines for each notch
)

// logButton takes the place of your memories, which you can't spend in a fight.
func (a *app) logButton(p pen) {
	p.symbol("scroll", 1690, 31, 34, faint(bone, pick(a.hot("log"), 1, .75)))
	a.zone(zone{id: "log", x: 1660, y: 6, w: 60, h: 54, do: a.openLog, tip: saying("Combat log", "What's happened to you, and what you've done to them", "Or press L")})
}

func (a *app) openLog() {
	a.turned = 0
	a.opens("log")()
}

// showTab goes to the end of one of the tabs.
func (a *app) showTab(did bool) func() {
	return func() { a.logbook = logbook{did: did} }
}

// logRow is one line on the screen. A long one takes several.
type logRow struct {
	text  string
	round bool // it says which round it is
	more  bool // it carries on from the one above
}

func (a *app) logRounds() []player.LogRound {
	return pick(a.did, a.view.Log.ByYou, a.view.Log.ToYou)
}

// logRows is all of the tab you're on, cut to fit.
func (a *app) logRows() []logRow {
	var rows []logRow
	for _, r := range a.logRounds() {
		rows = append(rows, logRow{text: fmt.Sprintf("Round %d", r.Round), round: true})
		for _, line := range r.Lines {
			for i, part := range a.kit.wrap(plain, logSize, logWide-110, line) {
				rows = append(rows, logRow{text: part, more: i > 0})
			}
		}
	}
	return rows
}

// turnLog is the mouse wheel.
func (a *app) turnLog() {
	if a.over == "log" && a.in.scroll != 0 {
		a.lookBack(int(math.Copysign(math.Ceil(math.Abs(a.in.scroll)*logWheel), a.in.scroll)))
	}
}

// lookBack turns back some lines, or forward again.
func (a *app) lookBack(by int) {
	a.turned = max(0, min(len(a.logRows())-logRows, a.turned+by))
}

func (a *app) logKeys() {
	for key, do := range map[ebiten.Key]func(){
		ebiten.KeyL: a.openLog, ebiten.KeyTab: a.showTab(!a.did),
		ebiten.KeyArrowUp: func() { a.lookBack(1) }, ebiten.KeyArrowDown: func() { a.lookBack(-1) },
		ebiten.KeyPageUp: func() { a.lookBack(logPage) }, ebiten.KeyPageDown: func() { a.lookBack(-logPage) },
	} {
		if a.pressed(key) {
			do()
			return
		}
	}
}

// log is what's happened in this fight. Click anywhere else to put it away.
func (a *app) log(p pen) {
	p.box(0, 0, wide, high, faint(ink, .5))
	a.zone(zone{id: "away", w: wide, h: high, do: a.openLog})
	p.notched(logX-6, logY-6, logWide+12, logHigh+12, 20, hex("#2a2140"))
	p.notched(logX, logY, logWide, logHigh, 17, ink)
	a.zone(zone{id: "panel", x: logX, y: logY, w: logWide, h: logHigh})
	a.logTab(p, 0, sim.SignHurting, "What happened to you", false)
	a.logTab(p, 1, sim.SignDamaging, "What you did", true)
	rows := a.logRows()
	if len(rows) == 0 {
		p.write(plain, logSize, logX+logWide/2, logY+logHigh/2, fog, middle, "Nothing yet")
		return
	}
	first := max(0, len(rows)-logRows-a.turned)
	for i, row := range rows[first:min(len(rows), first+logRows)] {
		p.logRow(row, logTop+float64(i)*logStep)
	}
	a.logBar(p, first, len(rows))
}

func (a *app) logTab(p pen, i int, means, name string, did bool) {
	const w, h = 408.0, 60.0
	x, y, id := logX+24+float64(i)*(w+16), logY+24, fmt.Sprintf("logtab%d", i)
	on := a.did == did
	p.arrowed(x, y, w, h, 14, pick(on, lamp, pick(a.hot(id), slate, stone)))
	p.symbol(means, x+44, y+h/2, 32, pick(on, ink, a.kit.colour(means, onDark)))
	p.fitted(label, 27, x+72, y+h/2, w-100, pick(on, ink, bone), left, name)
	a.zone(zone{id: id, x: x, y: y, w: w, h: h, do: a.showTab(did)})
}

func (p pen) logRow(row logRow, y float64) {
	const x = logX + 40
	switch {
	case row.round:
		p.write(bold, logSize, x, y, lamp, left, row.text)
		at := x + p.kit.width(bold, logSize, row.text) + 18
		p.box(at, y-1, logX+logWide-44-at, 2, stone)
	case row.more:
		p.write(plain, logSize, x+30, y, bone, left, row.text)
	default:
		p.diamond(x+7, y, 4, fog)
		p.write(plain, logSize, x+24, y, bone, left, row.text)
	}
}

// logBar is how much of it you can see, and where you are.
func (a *app) logBar(p pen, first, rows int) {
	if rows <= logRows {
		return
	}
	const x, y, tall = logX + logWide - 22, logTop - logStep/2, logRows * logStep
	each := tall / float64(rows)
	p.box(x, y, 6, tall, stone)
	p.box(x, y+each*float64(first), 6, each*logRows, fog)
}
