package main

import (
	"fmt"
	"slices"
)

// Field help, card conditions and dice use the same right edge. Dice
// require a full-width row of face tiles above their description.
type detailKind int

const (
	textDetail detailKind = iota
	dieDetail
)

const (
	panelRight   = wide - 32
	panelWidth   = 544.
	compactWidth = panelWidth + 120
	smallDetail  = 19
)

// A room is a free vertical interval, measured in stage units. All
// placements keep the same right margin, even when the hand rises.
type detailRoom struct {
	width, top, bottom float64
	compact            bool
}

type detailLayout struct {
	x, y, w, h           float64
	heading, first, step float64
	rows                 int
}

// Reserve the actor columns, including the damage number beside each bar.
// A fallen enemy leaves an empty column until a new occupant arrives.
func (a *screens) detailRooms() (side, below, middleBand detailRoom) {
	bottom := a.abilityY() - 8
	if a.fan.top != 0 {
		bottom = raisedY + a.extra - 16
	}
	side = detailRoom{panelWidth, 70, bottom, false}
	below = detailRoom{compactWidth, 548 + a.fieldDrop() + 8, bottom, true}
	middleBand = detailRoom{compactWidth, a.countdownRows()[0] + 48, foeBarY + a.fieldDrop() - 50, true}
	foes := a.view.Combat.Foes
	for i, e := range foes {
		if e.HP <= 0 {
			continue
		}
		side.width = min(side.width, panelRight-spot(i)-144)
		if spot(i)+100 > panelRight-below.width {
			below.top = max(below.top, a.statusBottom(e)+8)
		}
	}
	return
}

// Measure actual wrapped text at the proposed width. When reporting a
// partial fit reserve the header on every page so its meaning stays clear.
func (k *kit) fitDetails(room detailRoom, kind detailKind, lines []detail) (detailLayout, []detail) {
	b := detailLayout{x: panelRight - room.width, w: room.width, heading: 43, first: 88, step: 33}
	if room.compact {
		b.heading, b.first, b.step = 30, 64, 27
	}
	if kind == dieDetail {
		b.first = 176
	}
	wrapped := k.wrapDetails(lines, b.w-54)
	b.rows = max(0, int((room.bottom-room.top-b.first-1)/b.step))
	b.h = b.first + b.step*float64(min(b.rows, len(wrapped))) + 1
	b.y = room.bottom - b.h
	return b, wrapped
}

// Keep the formation visible whenever a page fits beside or below it.
// Only when even one row cannot fit there, use the band between the
// timeline and shields. It always fits a header and at least one line.
func (a *screens) detailLayout(kind detailKind, lines []detail) (detailLayout, []detail) {
	side, below, band := a.detailRooms()
	minWidth := pick(kind == dieDetail, panelWidth, 380.)
	if side.width >= minWidth {
		b, wrapped := a.kit.fitDetails(side, kind, lines)
		b.y = min(b.y, 299+a.clockDrop())
		return b, wrapped
	}
	b, wrapped := a.kit.fitDetails(below, kind, lines)
	if b.y >= below.top && (b.rows > 0 || len(wrapped) == 0) {
		return b, wrapped
	}
	return a.kit.fitDetails(band, kind, lines)
}

// Keep the pointer on the inspected actor while reading a long explanation.
// A new subject, a changed outcome or a resize starts at the first page.
type detailPages struct {
	subject    zone
	title      string
	lines      []detail
	rows, page int
}

func (d *detailPages) show(z zone, title string, lines []detail, rows int) ([]detail, string) {
	if rows <= 0 || len(lines) <= rows {
		*d = detailPages{}
		return lines, ""
	}
	if !d.subject.same(z) || d.title != title || d.rows != rows || !slices.Equal(d.lines, lines) {
		*d = detailPages{subject: z, title: title, lines: slices.Clone(lines), rows: rows}
	}
	first := d.page * rows
	pages := (len(lines) + rows - 1) / rows
	return lines[first:min(first+rows, len(lines))], fmt.Sprintf("Scroll · %d/%d", d.page+1, pages)
}

// Consume wheel input once per update, independently of the draw rate.
func (d *detailPages) scroll(delta float64) {
	if d.rows == 0 || delta == 0 {
		return
	}
	d.page = min((len(d.lines)-1)/d.rows, max(0, d.page+pick(delta < 0, 1, -1)))
}
