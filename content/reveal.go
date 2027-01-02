package content

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// A Reveal is a mystery in an opening, and the room that it becomes.
type Reveal struct{ Card, Room string }

// Reveals finds rooms for the mysteries in an opening that keep it within its
// limits, if there are any. Mix can change the order of a mystery's outcomes.
// The first cards and outcomes that fit are the ones you get.
func (p *Pack) Reveals(ph Phase, cards []string, mix func(outcomes []string)) ([]Reveal, bool) {
	o := opening{p, maps.Clone(ph.Limits)}
	mysteries := 0
	for _, kind := range ph.Opening {
		if kind == "mystery" {
			mysteries++
		} else if !o.take(kind) {
			return nil, false
		}
	}
	var hidden []unknown
	for _, card := range cards {
		if r := p.Rooms[card]; r.Kind == "mystery" {
			rooms := slices.Clone(r.Outcomes)
			mix(rooms)
			hidden = append(hidden, unknown{card, rooms})
		}
	}
	return o.fill(mysteries, hidden)
}

// An unknown is a mystery, and all the rooms that it can become.
type unknown struct {
	card  string
	rooms []string
}

// An opening knows how many more of each kind its limits allow.
type opening struct {
	p    *Pack
	left map[string]int
}

func (o opening) take(kind string) bool {
	left, limited := o.left[kind]
	if limited && left <= 0 {
		return false
	}
	if limited {
		o.left[kind]--
	}
	return true
}

func (o opening) putBack(kind string) {
	if _, limited := o.left[kind]; limited {
		o.left[kind]++
	}
}

func (o opening) fill(places int, cards []unknown) ([]Reveal, bool) {
	if places == 0 {
		return nil, true
	}
	for i, c := range cards {
		if all, ok := o.turn(c, places, cards[i+1:]); ok {
			return all, true
		}
	}
	return nil, false
}

// Turn tries each kind of room for one mystery, and then fills the other
// places. Another room of the same kind can't change whether that works.
func (o opening) turn(c unknown, places int, rest []unknown) ([]Reveal, bool) {
	tried := map[string]bool{}
	for _, room := range c.rooms {
		kind := o.p.Rooms[room].Kind
		if tried[kind] || !o.take(kind) {
			continue
		}
		tried[kind] = true
		if all, ok := o.fill(places-1, rest); ok {
			return append(all, Reveal{c.card, room}), true
		}
		o.putBack(kind)
	}
	return nil, false
}

// Dealt checks that at least one deal keeps the limits. Without one, a portal
// to this phase would never open.
func (p *Pack) dealt(v *checks, id string, ph Phase) {
	if !slices.Contains(ph.Opening, "mystery") || len(ph.Limits) == 0 {
		return
	}
	_, ok := p.Reveals(ph, ph.Cards, func([]string) {})
	var limits []string
	for _, kind := range slices.Sorted(maps.Keys(ph.Limits)) {
		limits = append(limits, fmt.Sprintf("%s = %d", kind, ph.Limits[kind]))
	}
	v.want(ok, id, "no mystery can become a room that keeps the opening within its limits: "+strings.Join(limits, ", "))
}
