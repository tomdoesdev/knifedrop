package sim

import (
	"fmt"
	"slices"
)

// Dungeons is everywhere you can explore.
func Dungeons() []DungeonKind { return loaded.dungeons }

func readDungeon(d *definition) DungeonKind {
	k := DungeonKind{ID: d.id, Name: d.text("name"), Start: RoomID(d.text("start"))}
	d.need("start", "rooms")
	for _, room := range d.tables("rooms", "room") {
		k.Rooms = append(k.Rooms, readRoom(room))
		room.finish()
	}
	for _, door := range d.tables("doors", "door") {
		door.need("from", "to")
		k.Doors = append(k.Doors, Door{
			From: RoomID(door.text("from")), To: RoomID(door.text("to")),
			Needs: EffectID(door.text("needs")), Hidden: door.flag("hidden"),
		})
		door.finish()
	}
	if err := k.Check(); err != nil {
		d.fail("%v", err)
	}
	return k
}

func readRoom(d *definition) RoomKind {
	r := RoomKind{ID: RoomID(d.text("id")), Name: d.text("name"), Text: d.text("text"), Hint: d.text("hint"), At: d.square("at"), Exit: d.flag("exit")}
	d.need("id", "name", "text", "hint")
	for _, id := range d.list("items") {
		r.Items = append(r.Items, CardID(id))
	}
	for _, enemy := range d.tables("enemies", "enemy") {
		enemy.need("id")
		e := Enemy{ID: EnemyID(enemy.text("id")), At: enemy.square("at")}
		if slices.ContainsFunc(r.Enemies, func(o Enemy) bool { return o.At == e.At }) {
			enemy.fail("there's already someone at %s", e.At)
		}
		r.Enemies = append(r.Enemies, e)
		enemy.finish()
	}
	return r
}

func (d *definition) square(field string) Square {
	var s Square
	d.need(field)
	if text := d.text(field); text != "" {
		if err := s.UnmarshalText([]byte(text)); err != nil {
			d.fail("%s: %v", field, err)
		}
	}
	return s
}

// checkDungeon makes sure everything in it exists.
func (c content) checkDungeon(k DungeonKind) error {
	for _, r := range k.Rooms {
		for _, id := range r.Items {
			if !c.cards[id].Item() {
				return fmt.Errorf("%s: there's no item called %q", r.ID, id)
			}
		}
		for _, e := range r.Enemies {
			if _, ok := c.enemies[e.ID]; !ok {
				return fmt.Errorf("%s: there's no enemy called %q", r.ID, e.ID)
			}
		}
	}
	for i, d := range k.Doors {
		if d.Needs != "" && !slices.ContainsFunc(c.effects, func(e Effect) bool { return e.ID == d.Needs }) {
			return fmt.Errorf("door %d: there's no effect called %q", i+1, d.Needs)
		}
	}
	return nil
}
