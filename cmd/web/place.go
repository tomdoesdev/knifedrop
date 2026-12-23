package main

import (
	"fmt"
	"strings"

	"knifedrop/sim"
)

// placeView is the floor you're exploring, and only as much of it as you know.
type placeView struct {
	Name   string            `json:"name"`
	Depth  int               `json:"depth"` // from 1
	Floors int               `json:"floors"`
	Map    sim.Map           `json:"map"`   // what you remember
	Seen   []string          `json:"seen"`  // the same shape, with a 1 for what you can see right now
	Light  int               `json:"light"` // how far yours reaches
	At     sim.Point         `json:"at"`
	Items  []lyingView       `json:"items"`
	Packs  []packView        `json:"packs"` // in sight, or remembered
	Keeper *keeperView       `json:"keeper"`
	Tiles  map[string]string `json:"tiles"` // what each one on the map is called
}

type lyingView struct {
	At   sim.Point `json:"at"`
	ID   string    `json:"id"`
	Name string    `json:"name"`
	Text string    `json:"text"`
}

type packView struct {
	Mood    sim.Mood     `json:"mood"`
	Notices int          `json:"notices"` // how close you can get
	Who     []personView `json:"who"`
	Memory  bool         `json:"memory"` // it's out of sight, but this is where you saw it asleep
}

type personView struct {
	At   sim.Point   `json:"at"`
	ID   sim.EnemyID `json:"id"`
	Name string      `json:"name"`
}

type keeperView struct {
	At     sim.Point `json:"at"`
	Behind int       `json:"behind"` // turns until he's on this floor, or 0 if he's here
	Steps  int       `json:"steps"`  // until he reaches you, if you stay where you are
	Rounds int       `json:"rounds"` // the same, if you're fighting
}

func placeOf(r *sim.Run) *placeView {
	if r.Dungeon == nil {
		return nil
	}
	d, f := r.Dungeon, r.Dungeon.Floor()
	p := &placeView{Name: f.Name, Depth: d.Depth + 1, Floors: len(d.Floors), Map: f.Known, Light: sim.LightRadius, At: d.At,
		Items: []lyingView{}, Packs: []packView{}, Tiles: map[string]string{}}
	for y, row := range f.Known {
		seen := []byte(strings.Repeat("0", len(row)))
		for x := range row {
			p.Tiles[row[x:x+1]] = sim.TileName(row[x])
			if r.CanSee(sim.Point{X: x, Y: y}) {
				seen[x] = '1'
			}
		}
		p.Seen = append(p.Seen, string(seen))
	}
	for _, l := range f.Items {
		switch {
		case !l.Seen:
		case l.Gear != nil:
			p.Items = append(p.Items, lyingView{l.At, l.Gear.ID, l.Name(), strings.Join(list(l.Gear.Cards, func(c sim.Card) string { return c.Kind().Name }), ", ")})
		default:
			p.Items = append(p.Items, lyingView{l.At, string(l.Card.ID), l.Name(), l.Card.Kind().Text})
		}
	}
	for _, pack := range f.Packs {
		v := packView{Mood: pack.Mood, Notices: r.NoticeRange(pack.Mood)}
		for i, at := range pack.At {
			if r.CanSee(at) {
				e := r.PackEnemies(pack)[i]
				v.Who = append(v.Who, personView{at, e.ID, e.Name()})
			}
		}
		if v.Who == nil {
			v.Memory, v.Mood, v.Notices = true, sim.Asleep, r.NoticeRange(sim.Asleep)
			for i, at := range pack.Last {
				e := r.PackEnemies(pack)[i]
				v.Who = append(v.Who, personView{at, e.ID, e.Name()})
			}
		}
		if v.Who != nil {
			p.Packs = append(p.Packs, v)
		}
	}
	if k := d.Keeper; k != nil {
		p.Keeper = &keeperView{k.At, k.Behind, r.KeeperSteps(), (r.KeeperSteps() + sim.KeeperPace - 1) / sim.KeeperPace}
	}
	return p
}

const leaving = "Leave the dungeon"

// exploreChoice describes something you can do where you are.
func exploreChoice(r *sim.Run, c sim.Command) (name, note string) {
	switch c.Kind {
	case sim.BashDoor:
		name = "Bash down the iron door"
		note = fmt.Sprintf("Adds %d attention, and brings whoever's near", sim.BashNoise)
	case sim.PickUp:
		item := c.Item.Kind()
		name, note = "Take the "+item.Name, strings.ToUpper(item.Text[:1])+item.Text[1:]+fmt.Sprintf(". Weighs %d", item.Weight)
		if now, then := pips(r.Weight()), pips(r.Weight()+item.Weight); then > now {
			note += fmt.Sprintf(", so %d of your exertion bar would be blocked", then)
		}
	case sim.Pray:
		name, note = "Pray at the shrine", fmt.Sprintf("Takes away %d attention, once", min(sim.ShrineQuiet, r.Attention))
	case sim.Wait:
		name, note = "Wait", "Lets a turn go by"
	case sim.UseStairs:
		d := r.Dungeon
		switch up := d.Floor().Map.At(d.At) == sim.StairsUp; {
		case up && d.Depth == 0:
			name, note = leaving, "Ends the run, with everything you're carrying"
		case up:
			name, note = "Climb the stairs", "Back up to the "+strings.ToLower(d.Floors[d.Depth-1].Name)
		default:
			name, note = "Go down the stairs", fmt.Sprintf("To floor %d of %d", d.Depth+2, len(d.Floors))
		}
	}
	return name, note
}

func pips(weight int) int { return min(sim.PipsFor(weight), sim.MaxBlocked) }

// hitView is something to show happening to someone, over their head.
type hitView struct {
	At   string `json:"at"` // a square, or "you"
	Text string `json:"text"`
	Good bool   `json:"good"`
}

func hitsFrom(f *sim.Fight, events []sim.Event) []hitView {
	hits := []hitView{}
	for _, e := range events {
		switch e.Kind {
		case sim.EnemyHurt:
			hits = append(hits, hitView{At: e.Target.String(), Text: fmt.Sprintf("-%d", e.Amount)})
		case sim.AuraHurt:
			if e.Name == "" {
				hits = append(hits, hitView{At: "you", Text: fmt.Sprintf("-%d", e.Amount)})
			}
			for _, enemy := range f.Enemies {
				if enemy.Subject() == e.Who {
					hits = append(hits, hitView{At: enemy.At.String(), Text: fmt.Sprintf("-%d", e.Amount)})
				}
			}
		case sim.EnemyDied:
			hits = append(hits, hitView{At: e.Target.String(), Text: "dies"})
		case sim.PlayerAttacked:
			text := fmt.Sprintf("-%d", e.Amount)
			if e.Amount == 0 {
				text = "blocked"
			}
			hits = append(hits, hitView{At: "you", Text: text, Good: e.Amount == 0})
		case sim.BlockGained:
			hits = append(hits, hitView{At: "you", Text: fmt.Sprintf("+%d block", e.Amount), Good: true})
		case sim.HealthPaid:
			hits = append(hits, hitView{At: "you", Text: fmt.Sprintf("-%d", e.Amount)})
		case sim.Healed:
			hits = append(hits, hitView{At: "you", Text: fmt.Sprintf("+%d", e.Amount), Good: true})
		}
	}
	return hits
}

// choiceKeys are the keys that do each thing, so the page can show them.
var choiceKeys = map[sim.CommandKind]string{
	sim.BashDoor: "b", sim.PickUp: "g", sim.Pray: "p", sim.UseStairs: "Enter", sim.Wait: ".",
	sim.Rest: "r", sim.Eat: "f", sim.TakeIdol: "g", sim.NextFight: "Enter",
}
