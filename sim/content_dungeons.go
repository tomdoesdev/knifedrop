package sim

import (
	"errors"
	"fmt"
	"slices"
)

// Dungeons is everywhere you can explore.
func Dungeons() []DungeonPlan { return loaded.dungeons }

func readDungeon(d *definition) DungeonPlan {
	p := DungeonPlan{ID: d.id, Name: d.text("name")}
	d.need("name", "floors")
	for _, floor := range d.tables("floors", "floor") {
		p.Floors = append(p.Floors, readFloor(floor))
		floor.finish()
	}
	return p
}

func readFloor(d *definition) FloorPlan {
	d.need("name")
	f := FloorPlan{Name: d.text("name"), Packs: d.number("packs", 1), Loot: d.number("loot", 1), Shrine: d.flag("shrine"),
		Items: ids[CardID](d.list("items")), Always: ids[CardID](d.list("always")),
		Locked: ids[CardID](d.list("locked")), Hidden: ids[CardID](d.list("hidden")), Guards: ids[EnemyID](d.list("guards")), Gear: d.list("gear")}
	for _, pack := range d.lists("enemies") {
		f.Enemies = append(f.Enemies, ids[EnemyID](pack))
	}
	return f
}

func ids[ID ~string](names []string) []ID {
	var all []ID
	for _, name := range names {
		all = append(all, ID(name))
	}
	return all
}

// checkDungeon makes sure everything in it exists, and it doesn't ask for more
// than a floor can hold.
func (c content) checkDungeon(p DungeonPlan) error {
	for i, f := range p.Floors {
		if err := c.checkFloor(f); err != nil {
			return fmt.Errorf("floor %d: %w", i+1, err)
		}
	}
	return nil
}

func (c content) checkFloor(f FloorPlan) error {
	for _, id := range slices.Concat(f.Items, f.Always, f.Locked, f.Hidden) {
		if !c.cards[id].Item() {
			return fmt.Errorf("there's no item called %q", id)
		}
	}
	for _, id := range f.Gear {
		if !slices.ContainsFunc(c.gear, func(g GearKind) bool { return g.ID == id }) {
			return fmt.Errorf("there's no gear called %q", id)
		}
	}
	for _, id := range slices.Concat(append(f.Enemies, f.Guards)...) {
		if _, ok := c.enemies[id]; !ok {
			return fmt.Errorf("there's no enemy called %q", id)
		}
	}
	for _, pack := range append(f.Enemies, f.Guards) {
		if len(pack) > 5 {
			return fmt.Errorf("a pack can have up to 5 enemies, not %d", len(pack)) // which leaves room for ambushes
		}
	}
	switch {
	case (f.Packs > 0) != (len(f.Enemies) > 0):
		return errors.New("packs is how many to choose from enemies, so it needs both")
	case (f.Loot > 0) != (len(f.Items) > 0):
		return errors.New("loot is how many to choose from items, so it needs both")
	case len(f.Guards) > 0 && len(f.Locked) == 0:
		return errors.New("guards are for what's locked, and nothing is")
	case f.Packs > 8 || f.Loot+len(f.Always) > 20 || len(f.Locked) > 4 || len(f.Hidden) > 4:
		return errors.New("a floor can have up to 8 packs, 20 items lying around, and 4 locked and 4 hidden")
	}
	return nil
}
