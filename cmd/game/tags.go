package main

import "knifedrop/sim"

// A card's keywords are labels along the bottom of its picture. They're whole words, and each one
// says what it means when you point at it.
const (
	tagSize = 18.0
	tagHigh = 26.0
	tagPad  = 9.0
	tagGap  = 6.0
	tagRow  = 134.0 // the middle of the lowest row
	tagRoom = 200.0
)

// tagBox is where one of them goes on a card. x is its left edge, and y is its middle.
type tagBox struct {
	word    sim.Keyword
	x, y, w float64
}

// tagBoxes puts them in rows, with the last row at the bottom.
func (k *kit) tagBoxes(words []sim.Keyword) []tagBox {
	var rows [][]tagBox
	room := 0.0
	for _, word := range words {
		w := k.width(label, tagSize, word.Name()) + 2*tagPad
		if len(rows) == 0 || room < tagGap+w {
			rows, room = append(rows, nil), tagRoom+tagGap
		}
		last := len(rows) - 1
		rows[last] = append(rows[last], tagBox{word: word, x: tagRoom + tagGap - room, w: w})
		room -= w + tagGap
	}
	var all []tagBox
	for i, row := range rows {
		end := row[len(row)-1]
		for _, box := range row {
			box.x += (cardWide - end.x - end.w) / 2
			box.y = tagRow - float64(len(rows)-1-i)*(tagHigh+4)
			all = append(all, box)
		}
	}
	return all
}

// tags draws them on a card with its top left at 0, 0. The one you're pointing at lights up.
func (p pen) tags(f face, at sim.Keyword) {
	for _, box := range p.kit.tagBoxes(f.Tags) {
		p.notched(box.x-3, box.y-tagHigh/2-3, box.w+6, tagHigh+6, 7, ink)
		p.notched(box.x, box.y-tagHigh/2, box.w, tagHigh, 5, pick(box.word == at, lamp, bone))
		p.write(label, tagSize, box.x+box.w/2, box.y, ink, middle, box.word.Name())
	}
}

// tagZones lets you point at the keywords of a card with its top middle at x, y. Each one is part of
// the card's own zone, so you can still press or drag the card there.
func (a *app) tagZones(card zone, words []sim.Keyword, x, y, k float64) {
	for _, box := range a.kit.tagBoxes(words) {
		z := card
		z.tag = box.word
		z.clear[0], z.clear[1] = card.edges()
		z.x, z.y = x+(box.x-cardWide/2)*k, y+(box.y-tagHigh/2)*k
		z.w, z.h = box.w*k, tagHigh*k
		z.tip = saying(box.word.Name(), sentence(box.word.Explain()))
		a.zone(z)
	}
}
