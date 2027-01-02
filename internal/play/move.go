package play

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"knifedrop/engine"
)

// An ask is one line about one decision. It narrows what the engine offers
// down to a single choice, and never makes up a choice of its own.
type ask struct {
	line
	v   engine.View
	all []engine.Command
}

// Offers enumerates moves against the view already taken for this line.
// Equipment moves come last, item by item.
func (t *Table) offers(v engine.View) []engine.Command {
	out := t.run.Choices()
	for _, x := range v.Gear {
		out = append(out, t.run.Moves(x.ID)...)
	}
	return out
}

// Use one decision for reading the line and describing its outcome.
func (t *Table) question(v engine.View, l line) *ask {
	return &ask{line: l, v: v, all: t.offers(v)}
}

func (a *ask) choice() (engine.Command, error) {
	if err := a.now(); err != nil {
		return engine.Command{}, err
	}
	left := a.candidates()
	if len(left) == 0 {
		return engine.Command{}, fmt.Errorf("you can’t %s now. You can: %s", a.verb, actions(a.all))
	}
	x, err := a.request()
	if err != nil {
		return engine.Command{}, err
	}
	return x.choose(a.v, left)
}

// Now refuses a line that was written for another decision, such as one that
// was sent twice.
func (a *ask) now() error {
	if !a.has("at") {
		return nil
	}
	if n, ok := whole(a.words["at"]); !ok || n != a.v.Number {
		return fmt.Errorf("this line is for decision %v, and this is decision %d", a.words["at"], a.v.Number)
	}
	return nil
}

func actions(all []engine.Command) string {
	var out []string
	for _, c := range all {
		if !slices.Contains(out, c.Action) {
			out = append(out, c.Action)
		}
	}
	if len(out) == 0 {
		return "nothing, because the run is over"
	}
	return strings.Join(out, ", ")
}

// Choose filters by every explicit field first. In particular, a cheap die
// the player asked to modify must still be in the tray after paying.
func (x request) choose(v engine.View, left candidates) (engine.Command, error) {
	if err := left.subject(x); err != nil {
		return engine.Command{}, err
	}
	if err := left.explicit(x); err != nil {
		return engine.Command{}, err
	}
	if verbs[x.action].takes("dice") && x.dice == nil {
		if err := left.autoPay(v.Combat); err != nil {
			return engine.Command{}, err
		}
	}
	if err := x.dice.distinguish(v.Combat, left); err != nil {
		return engine.Command{}, err
	}
	return left.only(x)
}

// Candidates are local to one selection. Ambiguity checks run only after
// applying the defaults, so no earlier field preempts a later choice.
type candidates []engine.Command

func (a *ask) candidates() candidates {
	return a.matching(func(c engine.Command) bool { return c.Action == a.verb })
}

// Keep the engine's order in a private slice so later filters can
// discard choices without changing the original decision.
func (a *ask) matching(fits func(engine.Command) bool) candidates {
	return slices.DeleteFunc(slices.Clone(a.all), func(c engine.Command) bool { return !fits(c) })
}

// Interchangeable sources and rolls can leave several legal commands.
// In that case the engine's tray order breaks the tie. An omitted target or
// modification still needs an answer if the remaining commands differ.
func (left candidates) only(x request) (engine.Command, error) {
	first := x.withoutCopies(left[0])
	for _, c := range left[1:] {
		other := x.withoutCopies(c)
		switch {
		case other.Target != first.Target:
			return engine.Command{}, errors.New("say \"on\" too, because there’s more than one choice")
		case other.Modify != first.Modify:
			return engine.Command{}, errors.New("say \"modify\" too, because there’s more than one choice")
		case other != first:
			return engine.Command{}, fmt.Errorf("this fits %d choices. Copy one from {\"look\":\"choices\"}", len(left))
		}
	}
	return left[0], nil
}

// Ignore the physical IDs already matched to interchangeable copies.
// Keep the original command intact for play and recording.
func (x request) withoutCopies(c engine.Command) engine.Command {
	if len(x.source) > 1 {
		c.Source = 0
	}
	if x.dice != nil {
		c.Roll, c.Extra = 0, [2]engine.ID{}
	}
	if x.modify != nil {
		c.Modify = 0
	}
	return c
}

// Keep preserves the engine's order, including its tie-break for payments.
func (left *candidates) keep(why string, fits func(engine.Command) bool) error {
	*left = slices.DeleteFunc(*left, func(c engine.Command) bool { return !fits(c) })
	if len(*left) == 0 {
		return errors.New(why)
	}
	return nil
}

// Subject matches only the object(s) named by the verb. A "fails: now"
// check can stop here because it rules out every way to use that subject.
func (left *candidates) subject(x request) error {
	spec := verbs[x.action]
	switch spec.subject {
	case bareSubject:
		return nil // the engine supplies the current room's identity
	case rollSubject:
		return left.keep(spec.refusal, x.dice.paid)
	case rewardSubject:
		return left.keep(fmt.Sprintf("there’s no card %d to take", x.branch), func(c engine.Command) bool { return c.Branch == x.branch })
	case pairSubject:
		return left.keep("those don’t combine", func(c engine.Command) bool { return same([]engine.ID{c.Source, c.Target}, x.items) })
	case redrawSubject:
		return left.keep("you can’t redraw those", func(c engine.Command) bool { return same(c.Redraw[:], x.items) })
	}
	return left.keep(fmt.Sprintf("you can’t %s that now", x.action), func(c engine.Command) bool { return x.source.matches(c.Source) })
}

// Explicit restrictions have no defaults and may only remove choices.
func (left *candidates) explicit(x request) error {
	spec := verbs[x.action]
	if spec.number != "" {
		return left.keep(fmt.Sprintf(spec.refusal, x.branch), func(c engine.Command) bool { return c.Branch == x.branch })
	}
	if spec.takes("place") {
		return left.keep("it can’t go there", func(c engine.Command) bool { return c.Place == x.place })
	}
	if x.dice != nil && spec.takes("dice") {
		if err := left.keep("those dice can’t pay for it", x.dice.paid); err != nil {
			return err
		}
	}
	return left.aim(x)
}

// A named enemy or die constrains which payments can work. Missing names
// are left open until the cheapest payment has been selected.
func (left *candidates) aim(x request) error {
	if x.target != 0 {
		if err := left.keep("the game doesn’t allow that \"on\" for this move", func(c engine.Command) bool { return c.Target == x.target }); err != nil {
			return err
		}
	}
	if x.modify != nil {
		return left.keep("the game doesn’t allow that \"modify\" for this move", func(c engine.Command) bool { return x.modify.matches(c.Modify) })
	}
	return nil
}

// AutoPay ranks only remaining legal payments. A charge always needs
// an explicit die because each installment is spent for good.
func (left *candidates) autoPay(b *engine.Combat) error {
	id := (*left)[0].Source
	i := slices.IndexFunc(b.Hand, func(c engine.Card) bool { return c.ID == id })
	if slots := engine.Sockets(b.Hand[i]); len(slots) == 1 && slots[0].Charge {
		return errors.New("say which die to add, such as \"dice\":[6]")
	}
	best := engine.Cheapest(b.Rolls, *left).Payment()
	*left = slices.DeleteFunc(*left, func(c engine.Command) bool { return c.Payment() != best })
	return nil
}

// Same compares two sets. Zero is an empty place.
func same(places, ids []engine.ID) bool {
	n := 0
	for _, id := range places {
		if id == 0 {
			continue
		}
		if !slices.Contains(ids, id) {
			return false
		}
		n++
	}
	return n == len(ids)
}
