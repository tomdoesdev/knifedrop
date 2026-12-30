package sim

import (
	"errors"
	"fmt"
	"slices"
)

// Some fights are hidden. The board only says that there's one, and how dangerous it is. When you get
// there, it turns into one of the monsters that the dungeon says you could meet. The first few fights of
// a run have a list of their own, so a dungeon can start gently, and so do elites. To make a monster more
// likely, list it more than once.

// EarlyFights is who you meet in the first few fights.
type EarlyFights struct {
	Fights int
	Meets  []DelveCardID
}

// early is whether the next ordinary fight is one of the first.
func (d *Delve) early() bool { return d.Fought < d.plan().Early.Fights }

// strangers is who a hidden card could be now. checkMeets makes sure there's always someone.
func (d *Delve) strangers(k DelveCardKind) []DelveCardID {
	plan := d.plan()
	level := plan.Levels[d.Level-1]
	from := level.Meets
	switch {
	case k.elite():
		return level.Grids.LedBy
	case d.early():
		from = plan.Early.Meets
	}
	return slices.DeleteFunc(slices.Clone(from), func(id DelveCardID) bool { return !id.kind(d.Catalog).Appears(d.Alert) })
}

// reveal turns every hidden fight at a step into someone, now that you're there. The Keeper brings
// whoever you were holding too.
func (v *delver) reveal(from int) {
	d := v.Delve
	var cards []*DelveCard
	for i := from; i < from+d.Stair.Steps[from].Span; i++ {
		cards = append(append(cards, d.Row[i]), d.Stair.Steps[i].Extra...)
	}
	if d.Door {
		cards = append(cards, d.waiting()...)
	}
	met := slices.Clone(d.Led) // so you meet everyone who could lead a fight before anyone comes back
	for _, c := range cards {
		if k := c.kind(v.Catalog); k.Hidden {
			c.Was, c.ID = c.ID, someOf(v, d.strangers(k), met, 1)[0]
			v.stairTeam(c)
		}
		met = append(met, c.ID)
		if c.kind(v.Catalog).elite() {
			d.Led = append(d.Led, c.ID)
		}
	}
}

// checkMeets makes sure there's always someone for a hidden fight to be.
func (c content) checkMeets(what string, meets []DelveCardID) error {
	if len(meets) == 0 {
		return fmt.Errorf("a hidden fight needs %s, to say who it could be", what)
	}
	for alert := 0; alert <= mostSeen; alert++ {
		if !slices.ContainsFunc(meets, func(id DelveCardID) bool { return c.delveCards[id].Appears(alert) }) {
			return fmt.Errorf("%s has nobody to meet at alert %d", what, alert)
		}
	}
	return nil
}

func (c content) checkStranger(id DelveCardID) error {
	k := c.delveCards[id]
	return errorIf(k.Kind != Monsters || k.Hidden || k.elite(), errStranger)
}

var errStranger = errors.New("meets is for monsters that aren't hidden or an elite")

// checkEncounters is only for dungeons that hide some fights.
func (c content) checkEncounters(p DelvePlan) error {
	all := slices.Clone(p.Early.Meets)
	for _, level := range p.Levels {
		all = append(all, level.Meets...)
	}
	if err := c.haveDelveCards(all...); err != nil {
		return err
	}
	return checkEach(all, c.checkStranger)
}

// hides is whether a level deals any hidden fights, or any hidden elites.
func (c content) hides(level DelveLevel, elite bool) bool {
	return slices.ContainsFunc(append(slices.Clone(level.Deck), level.Grids.End), func(id DelveCardID) bool {
		k := c.delveCards[id]
		return k.Hidden && k.elite() == elite
	})
}

// checkAllMeet runs once Lua's ready, because it asks when each monster appears.
func (c content) checkAllMeet(p DelvePlan) error {
	for i, level := range p.Levels {
		if c.hides(level, true) && len(level.Grids.LedBy) == 0 {
			return fmt.Errorf("a hidden elite on level %d needs led_by, to say who it could be", i+1)
		}
	}
	if !slices.ContainsFunc(p.Levels, func(l DelveLevel) bool { return c.hides(l, false) }) {
		return nil
	}
	return c.checkEveryoneMet(p)
}

func (c content) checkEveryoneMet(p DelvePlan) error {
	if p.Early.Fights > 0 {
		if err := c.checkMeets("early", p.Early.Meets); err != nil {
			return err
		}
	}
	for i, level := range p.Levels {
		if err := c.checkMeets(fmt.Sprintf("meets on level %d", i+1), level.Meets); err != nil {
			return err
		}
	}
	return nil
}

func readEarly(d *definition) EarlyFights {
	var e EarlyFights
	if t := d.record("early"); t != nil {
		t.need("fights", "meets")
		e = EarlyFights{Fights: t.number("fights", 1), Meets: ids[DelveCardID](t.list("meets"))}
		t.finish()
	}
	return e
}
