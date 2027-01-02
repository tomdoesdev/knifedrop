package play

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"knifedrop/engine"
)

// Facts are what a test can check, by name. They're only what a player can
// see, so a test can't rely on anything hidden. The exception is what the last
// move skipped because of a mistake.
type facts map[string]any

// Each adds one thing in a list, by its place and by its #.
func (f facts) each(list string, place int, id engine.ID, of map[string]any) {
	for name, x := range of {
		f[fmt.Sprintf("%s.%d.%s", list, place, name)] = x
		if id > 0 {
			f[fmt.Sprintf("%s.#%d.%s", list, id, name)] = x
		}
	}
}

func (t *Table) facts() facts {
	v := t.run.View()
	f := facts{
		"decision": string(v.Decision), "number": v.Number, "phase": v.Phase, "health": v.HP, "maxhealth": v.MaxHP, "coins": v.Coins,
		"upgrades": v.Upgrades, "threat": v.Threat, "wins": v.Wins,
		"stacks.count": len(v.Stacks), "deck.count": len(v.Deck), "offers.count": len(v.Offers), "gear.count": len(v.Gear), "owned.count": len(v.Dice),
	}
	for i, r := range v.Stacks {
		f.each("stacks", i+1, r.ID, map[string]any{"name": r.Name, "kind": r.Kind, "price": r.Price, "mark": r.Carving.Mark, "enchant": r.Carving.Enchant, "binding": r.Carving.Binding})
	}
	for i, c := range v.Deck {
		f.each("deck", i+1, c.ID, map[string]any{"name": c.Name})
	}
	for i, c := range v.Offers {
		f.each("offers", i+1, c.ID, map[string]any{"name": c.Name})
	}
	for i, x := range v.Gear {
		f.each("gear", i+1, x.ID, map[string]any{"name": x.Name, "in": x.Place.Container})
	}
	f.owned(v.Dice)
	offers := t.offers(v)
	if v.Combat != nil {
		f.fight(v.Combat, offers)
	}
	f.can(v, offers)
	f.skipped(t.run.Skipped())
	return f
}

// Owned are your dice, whatever they show now. A roll is under "dice".
func (f facts) owned(all []engine.Die) {
	for i, d := range all {
		f.each("owned", i+1, d.ID, map[string]any{"name": d.Name, "binding": d.Binding})
		for j, r := range d.Faces {
			of := map[string]any{"value": r.Value, "mark": r.Mark, "enchant": r.Enchant}
			f.each(fmt.Sprintf("owned.%d.faces", i+1), j+1, 0, of)
			f.each(fmt.Sprintf("owned.#%d.faces", d.ID), j+1, 0, of)
		}
	}
}

func (f facts) skipped(all []engine.Skip) {
	f["skipped.count"] = len(all)
	for i, s := range all {
		f.each("skipped", i+1, 0, map[string]any{"effect": s.Effect, "when": s.When, "why": s.Why})
	}
}

func (f facts) fight(b *engine.Combat, offers []engine.Command) {
	maps.Copy(f, facts{
		"turn": b.Turn, "block": b.Block, "lasting": b.Lasting, "draw": b.Draw, "discard": b.Discard, "gone": b.Gone,
		"ability": b.Ability.Remaining, "hand.count": len(b.Hand), "foes.count": len(b.Foes),
	})
	for i, c := range b.Hand {
		plays := slices.ContainsFunc(offers, func(o engine.Command) bool { return o.Action == "play" && o.Source == c.ID })
		f.each("hand", i+1, c.ID, map[string]any{"name": c.Name, "charged": c.Charged, "playable": plays})
	}
	f.tray("dice", b.Rolls)
	f.auras("auras", b.Auras)
	for i, e := range b.Foes {
		f.each("foes", i+1, e.ID, map[string]any{"name": e.Name, "rank": i + 1, "health": e.HP, "maxhealth": e.MaxHP})
		if e.HP == 0 {
			continue // it has no move any more
		}
		f.each("foes", i+1, e.ID, map[string]any{
			"block": e.Block, "lasting": e.Lasting,
			"move": e.Intent, "turns": e.Due, "stopped": e.Stopped, "damage": e.Damage, "break": e.Break,
			"plans": strings.Join(e.Plans, " · "),
		})
		f.auras(fmt.Sprintf("foes.%d.auras", i+1), e.Auras)
		f.auras(fmt.Sprintf("foes.#%d.auras", e.ID), e.Auras)
	}
}

func (f facts) tray(where string, all []engine.Roll) {
	f[where+".count"] = len(all)
	for i, r := range all {
		f.each(where, i+1, r.ID, map[string]any{"value": r.Value, "mark": r.Mark, "enchant": r.Enchant, "held": r.Held, "growth": r.Growth})
	}
}

func (f facts) auras(where string, all []engine.Condition) {
	f[where+".count"] = len(all)
	for _, c := range all {
		before, _ := f[where+"."+c.Name].(int) // some auras keep each gain apart
		f[where+"."+c.Name] = before + c.Stacks
	}
}

// Report a missing move as false only in places where it could be offered.
func (f facts) can(v engine.View, offers []engine.Command) {
	for move, spec := range verbs {
		if spec.here(place(v)) {
			f["can."+move] = slices.ContainsFunc(offers, func(c engine.Command) bool { return c.Action == move })
		}
	}
}

// Place is where the player is, by the kind of room if that decides it.
func place(v engine.View) string {
	if v.Decision == engine.Visit {
		return v.Active.Kind
	}
	return string(v.Decision)
}

// Did are the steps of one move, in order. They still say who was hit after a
// fight is over and its enemies are gone.
func did(v engine.View, steps []engine.Step) facts {
	f := facts{"did.count": len(steps)}
	before := visible(v)
	for i, s := range steps {
		after := visible(s.Then)
		f.each("did", i+1, 0, map[string]any{
			"kind": s.Kind, "amount": s.Amount, "name": s.Name, "from": before.among(s.Source, after), "to": before.reached(s, after),
		})
		before = after
	}
	return f
}

// Foreseen leaves out whatever the forecast doesn't know. Zero would look
// like a promise.
func foreseen(v engine.View, c engine.Command, x engine.Forecast) facts {
	if v.Combat == nil {
		return facts{"forecast.health": x.HP, "forecast.maxhealth": x.MaxHP, "forecast.coins": x.Coins, "forecast.threat": x.Threat}
	}
	f := facts{"forecast.certain": !x.Uncertain, "forecast.open": x.Open}
	if !x.Uncertain {
		f["forecast.incoming"], f["forecast.lethal"] = x.Incoming, x.Lethal
		f.tray("forecast.next", x.Kept())
	}
	if x.UnknownTarget {
		return f
	}
	for i, e := range v.Combat.Foes {
		o := x.Foe(e.ID)
		of := map[string]any{"loses": o.Loss, "dies": o.Kill, "breaks": o.Break, "interrupted": o.Interrupted, "delay": o.Delay, "waits": o.Waits, "moves": o.Moves, "stays": o.Stays}
		if !x.Uncertain {
			of["later"], of["falls"], of["ends"] = o.Later, o.Falls, o.Ends
		}
		f.each("forecast.foes", i+1, e.ID, of)
	}
	return f
}
