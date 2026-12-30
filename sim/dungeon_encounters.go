package sim

import (
	"errors"
	"fmt"
	"slices"
)

// Some fights are hidden. As soon as you see one, it turns into one of the monsters that the dungeon says
// you could meet. The first few fights of a run have a list of their own, so a dungeon can start gently,
// and so do elites. To make a monster more likely, list it more than once.

// EarlyFights is who you meet in the first few fights.
type EarlyFights struct {
	Fights int
	Meets  []DelveCardID
}

// early is whether the next ordinary fight is one of the first.
func (d *Delve) early() bool { return d.Fought < d.plan().Early.Fights }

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

// checkEncounters makes sure that everyone a hidden fight could be exists, and is the right kind.
func (c content) checkEncounters(p DelvePlan) error {
	all, leaders := slices.Clone(p.Early.Meets), []DelveCardID{}
	for _, level := range p.Levels {
		all, leaders = append(all, level.Meets...), append(leaders, level.LedBy...)
	}
	if err := c.haveDelveCards(slices.Concat(all, leaders)...); err != nil {
		return err
	}
	if id, wrong := find(leaders, func(id DelveCardID) bool { return len(c.delveCards[id].Classes) == 0 }); wrong {
		return fmt.Errorf("%q needs classes to be an elite", id)
	}
	return checkEach(all, c.checkStranger)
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
