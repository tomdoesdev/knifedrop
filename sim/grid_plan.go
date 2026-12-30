package sim

import (
	"errors"
	"fmt"
	"slices"
)

// A level is a few grids in a row. You cross one, and the next is dealt. Something can come after a
// grid, whichever way you went, such as a camp. A dungeon says in Lua how many grids there are.

// GridPlan is how to lay out one level.
type GridPlan struct {
	Count  int           // how many grids there are
	Starts int           // how many squares you can choose from on the first row
	Paths  int           // how many paths go up from those. More of them leave fewer empty squares
	LedBy  []DelveCardID // who a hidden elite could be
	End    DelveCardID   // what comes last of all, before the way down
}

// Grid is what you know about one of them before you get there.
type Grid struct {
	Ends []DelveCardID `json:"ends,omitempty"` // what's after it, in order
}

// Travel is where you are on a level. Delve.Round says which grid you're on, from 1.
type Travel struct {
	Grids []Grid `json:"grids"`
	Visit *Visit `json:"visit,omitempty"` // what the stop you're at has for you
}

// Grid is the one you're on.
func (d *Delve) Grid() Grid { return d.Grids[d.Round-1] }

// layOut plans every grid on this level.
func (d *Delve) layOut() {
	p := d.plan().Levels[d.Level-1].Grids
	d.Travel = Travel{Grids: make([]Grid, p.Count)}
	d.Grids[p.Count-1].Ends = unlessNone([]DelveCardID{p.End})
}

// nextGrid deals the next one, or leaves the level if that was the last.
func (v *delver) nextGrid() {
	d := v.Delve
	if d.Round < len(d.Grids) {
		v.dealStair()
		return
	}
	if d.LastLevel() {
		v.stairKeeper()
		return
	}
	v.emit(Event{Kind: LevelDone, Amount: d.Level})
	v.descend()
}

func (d *Delve) LastLevel() bool { return d.Level == len(d.plan().Levels) }

// guardLevel is how strong an elite or a guard is. They're always a level above the dungeon's other
// monsters, and rise as you go down.
func guardLevel(level int) int { return min(TopLevel, level+1) }

// anchor makes a card that stays where the dungeon puts it.
func (v *delver) anchor(id DelveCardID) *DelveCard {
	c := v.Delve.newCard(id, 1)
	if c.kind(v.Catalog).fights() {
		c.Level = guardLevel(v.Delve.Level)
	}
	v.stairTeam(c)
	c.Fixed = true
	return c
}

// Coming is what a grid on this level would end with, if you got there now. The first is 0.
func (d *Delve) Coming(grid int) []*DelveCard {
	v := newDelver(&Person{Catalog: d.Catalog}, d.clone(), 0)
	v.Delve.Alert = d.Seen
	return project(d.Grids[grid].Ends, v.anchor)
}

func readGridPlan(d *definition) GridPlan {
	d.need("count", "starts", "paths")
	return GridPlan{Count: d.number("count", 1), Starts: d.number("starts", 1), Paths: d.number("paths", 1), LedBy: ids[DelveCardID](d.list("led_by")), End: DelveCardID(d.text("ends"))}
}

// checkGrids makes sure that everything on a level exists.
func (c content) checkGrids(p GridPlan) error {
	if err := c.haveDelveCards(append(slices.Clone(p.LedBy), unlessNone([]DelveCardID{p.End})...)...); err != nil {
		return err
	}
	id, wrong := find(p.LedBy, func(id DelveCardID) bool { return len(c.delveCards[id].Classes) == 0 })
	if wrong {
		return fmt.Errorf("%q needs classes to be an elite", id)
	}
	return invalidIf(p.End != "" && !c.delveCards[p.End].CanEnd(), "%q can't be at the end of a grid", p.End)
}

// CanEnd is whether it could come after the last row, for everyone.
func (k DelveCardKind) CanEnd() bool { return k.Kind == Stopping || k.Kind == Monsters }

// checkSaved makes sure that a save's level makes sense.
func (t Travel) checkSaved(cat *Catalog, round int) error {
	if round < 1 || round > len(t.Grids) {
		return errors.New("this save has a broken level")
	}
	for _, g := range t.Grids {
		if err := needs(cat, "a card", g.Ends); err != nil {
			return err
		}
		if slices.ContainsFunc(g.Ends, func(id DelveCardID) bool { return !id.kind(cat).CanEnd() }) {
			return errors.New("this save has a broken level")
		}
	}
	return nil
}
