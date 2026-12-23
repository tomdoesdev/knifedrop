package player

import (
	"strings"

	"knifedrop/sim"
)

// Place is the floor you're exploring, and only as much of it as you know.
type Place struct {
	Name   string            `json:"name"`
	Depth  int               `json:"depth"` // from 1
	Floors int               `json:"floors"`
	Map    sim.Map           `json:"map"`   // what you remember
	Seen   []string          `json:"seen"`  // the same shape, with a 1 for what you can see right now
	Light  int               `json:"light"` // how far yours reaches
	At     sim.Point         `json:"at"`
	Items  []Lying           `json:"items"`
	Packs  []Pack            `json:"packs"` // in sight, or remembered
	Keeper *Keeper           `json:"keeper"`
	Tiles  map[string]string `json:"tiles"` // what each one on the map is called
}

type Lying struct {
	At   sim.Point `json:"at"`
	ID   string    `json:"id"`
	Name string    `json:"name"`
	Text string    `json:"text"`
}

type Pack struct {
	Mood    sim.Mood `json:"mood"`
	Notices int      `json:"notices"` // how close you can get
	Who     []Person `json:"who"`
	Memory  bool     `json:"memory"` // it's out of sight, but this is where you saw it asleep
}

type Person struct {
	At   sim.Point   `json:"at"`
	ID   sim.EnemyID `json:"id"`
	Name string      `json:"name"`
}

type Keeper struct {
	At     sim.Point `json:"at"`
	Behind int       `json:"behind"` // turns until he's on this floor, or 0 if he's here
	Steps  int       `json:"steps"`  // until he reaches you, if you stay where you are
	Rounds int       `json:"rounds"` // the same, if you're fighting
}

func placeOf(r *sim.Run) *Place {
	if r.Dungeon == nil {
		return nil
	}
	d, f := r.Dungeon, r.Dungeon.Floor()
	p := &Place{Name: f.Name, Depth: d.Depth + 1, Floors: len(d.Floors), Map: f.Known, Light: sim.LightRadius, At: d.At,
		Items: []Lying{}, Packs: []Pack{}, Tiles: map[string]string{}}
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
			p.Items = append(p.Items, Lying{l.At, l.Gear.ID, l.Name(), strings.Join(list(l.Gear.Cards, func(c sim.Card) string { return c.Kind().Name }), ", ")})
		default:
			p.Items = append(p.Items, Lying{l.At, string(l.Card.ID), l.Name(), l.Card.Kind().Text})
		}
	}
	for _, pack := range f.Packs {
		v := Pack{Mood: pack.Mood, Notices: r.NoticeRange(pack.Mood)}
		for i, at := range pack.At {
			if r.CanSee(at) {
				e := r.PackEnemies(pack)[i]
				v.Who = append(v.Who, Person{at, e.ID, e.Name()})
			}
		}
		if v.Who == nil {
			v.Memory, v.Mood, v.Notices = true, sim.Asleep, r.NoticeRange(sim.Asleep)
			for i, at := range pack.Last {
				e := r.PackEnemies(pack)[i]
				v.Who = append(v.Who, Person{at, e.ID, e.Name()})
			}
		}
		if v.Who != nil {
			p.Packs = append(p.Packs, v)
		}
	}
	if k := d.Keeper; k != nil {
		p.Keeper = &Keeper{k.At, k.Behind, r.KeeperSteps(), (r.KeeperSteps() + sim.KeeperPace - 1) / sim.KeeperPace}
	}
	return p
}

func pips(weight int) int { return min(sim.PipsFor(weight), sim.MaxBlocked) }
