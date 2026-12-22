package main

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/headless"
	"knifedrop/sim"
)

// placeView is the room you're exploring, and as much of the map as you know.
type placeView struct {
	Name  string     `json:"name"`
	Text  string     `json:"text"`
	Rooms []roomView `json:"rooms"`
}

type roomView struct {
	At     sim.Square     `json:"at"`
	Name   string         `json:"name"` // empty until you've been inside
	Note   string         `json:"note"`
	Here   bool           `json:"here"`
	Locked bool           `json:"locked"`
	Line   *headless.Line `json:"line"` // goes there, if you can from here
}

// placeOf only has the rooms on your map.
func placeOf(r *sim.Run) *placeView {
	if r.Dungeon == nil {
		return nil
	}
	here := r.Dungeon.Room()
	p := &placeView{Name: here.Name, Text: here.Text}
	ways := r.Ways()
	for _, room := range r.Dungeon.Rooms {
		i := slices.IndexFunc(ways, func(w sim.Way) bool { return w.Room.ID == room.ID })
		if !room.Known {
			continue
		}
		v := roomView{At: room.At, Here: room.ID == here.ID}
		if room.Seen {
			v.Name = room.Name
		} else {
			v.Note = room.Hint
		}
		if i >= 0 {
			if ways[i].Hidden && !room.Seen {
				v.Note = "through a wall that isn't really there: " + room.Hint
			}
			v.Locked = ways[i].Locked
			if c := (sim.Command{Kind: sim.GoTo, Room: room.ID}); r.Check(c) == nil {
				line := headless.Record(r.Fight, c)
				v.Line = &line
			}
		}
		p.Rooms = append(p.Rooms, v)
	}
	return p
}

// exploreChoice describes something you can do in a room.
func exploreChoice(r *sim.Run, c sim.Command) (name, note string) {
	switch c.Kind {
	case sim.BashDoor:
		i := slices.IndexFunc(r.Dungeon.Rooms, func(room sim.Room) bool { return room.ID == c.Room })
		name = "Bash down the door to the " + direction(r.Dungeon.Room().At, r.Dungeon.Rooms[i].At)
		note = fmt.Sprintf("It's locked, and you have nothing that opens it. Adds %d attention", sim.BashNoise)
	case sim.PickUp:
		item := c.Item.Kind()
		name, note = "Take the "+item.Name, strings.ToUpper(item.Text[:1])+item.Text[1:]+fmt.Sprintf(". Weighs %d", item.Weight)
		if now, then := pips(r.Weight()), pips(r.Weight()+item.Weight); then > now {
			note += fmt.Sprintf(", so %d of your exertion bar would be blocked", then)
		}
	case sim.Leave:
		name, note = "Leave the dungeon", "Ends the run, with everything you're carrying"
	}
	return name, note
}

func pips(weight int) int { return min(sim.PipsFor(weight), sim.MaxBlocked) }

// direction is which way to go on the map, where the top is north.
func direction(from, to sim.Square) string {
	switch {
	case to.Row > from.Row:
		return "north"
	case to.Row < from.Row:
		return "south"
	case to.Col > from.Col:
		return "east"
	}
	return "west"
}
