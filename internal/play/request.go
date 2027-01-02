package play

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"

	"knifedrop/engine"
)

// A request keeps the identities the player named. Names can have several
// interchangeable matches. A nil payment is omitted, an empty one explicitly
// spends nothing. Refusal tests read the same fields as moves.
type request struct {
	action         string
	source, modify reference
	target         engine.ID
	dice           payment
	items          []engine.ID // copies to combine or redraw
	branch         int         // reward, upgrade or die face
	place          engine.Place
}

// Resolve references before consulting legal combinations. An impossible
// combination can still name real objects, which matters for refusal tests.
func (a *ask) request() (request, error) {
	x := request{action: a.verb}
	for _, read := range []func(*request) error{a.subject, a.payment, a.target, a.modify, a.branch, a.destination} {
		if err := read(&x); err != nil {
			return request{}, err
		}
	}
	return x, nil
}

// Subject is the value written alongside the verb itself.
func (a *ask) subject(x *request) (err error) {
	value, spec := a.words[a.verb], verbs[a.verb]
	switch spec.subject {
	case bareSubject:
		return a.bare()
	case rollSubject:
		ref, err := rolls(a.v.Combat).roll(value)
		x.dice = payment{ref}
		return err
	case rewardSubject:
		n, ok := whole(value)
		if !ok {
			return errors.New("write which card to take, or 0 for none, such as {\"claim\":0}")
		}
		x.branch = n
	case pairSubject:
		x.items, err = gear(a.v).several(value)
	case redrawSubject:
		x.items, err = cards("hand", a.v.Combat.Hand).several(value)
	default:
		x.source, err = a.source(value)
	}
	return err
}

// A name can skip a held die, but a place or an ID must always point
// to the original copy. Let the engine decide which loans are available.
func (a *ask) source(value any) (reference, error) {
	ref, err := a.from().references(value)
	if err != nil || len(ref) < 2 {
		return ref, err
	}
	if a.verb == "borrow" {
		ref = a.loans(ref)
	}
	return ref, interchangeable(fmt.Sprint(value), ref)
}

// Borrowing takes away the option to hold the current roll. Differences
// between ordinary rolls don't matter because both stay in the tray.
func (a *ask) loans(ref reference) reference {
	var legal reference
	for _, c := range a.candidates() {
		i := slices.IndexFunc(ref, func(x thing) bool { return x.id == c.Source })
		if i < 0 {
			continue
		}
		x := ref[i]
		tray := a.v.Combat.Rolls
		j := slices.IndexFunc(tray, func(r engine.Roll) bool { return r.Die == x.id && r.CanHold })
		if j >= 0 {
			x.die.roll = tray[j]
		}
		legal = append(legal, x)
	}
	if len(legal) == 0 {
		return ref // a refusal can still name a real die
	}
	return legal
}

// From is where the move's first thing is.
func (a *ask) from() list {
	switch a.verb {
	case "enter", "pass":
		return stacks(a.v)
	case "peek", "swap":
		return belt(a.v)
	case "play", "charge":
		return cards("hand", a.v.Combat.Hand)
	case "borrow", "carve", "bind":
		return dice(a.v)
	case "keep":
		return cards("offers", a.v.Offers)
	case "forget", "upgrade":
		return cards("deck", a.v.Deck)
	}
	return gear(a.v)
}

func (a *ask) payment(x *request) (err error) {
	if a.has("dice") {
		x.dice, err = rolls(a.v.Combat).payment(a.words["dice"])
	}
	return err
}

func (a *ask) target(x *request) (err error) {
	if !a.has("on") {
		return nil
	}
	if a.v.Combat == nil {
		x.target, err = stacks(a.v).find(a.words["on"])
	} else {
		x.target, err = foes(a.v.Combat).find(a.words["on"])
	}
	return err
}

func (a *ask) modify(x *request) (err error) {
	if a.has("modify") {
		x.modify, err = rolls(a.v.Combat).roll(a.words["modify"])
	}
	return err
}

// Numbered choices have no default, even when only one is possible.
func (a *ask) branch(x *request) error {
	spec := verbs[a.verb]
	if spec.number == "" {
		return nil
	}
	n, ok := whole(a.words[spec.number])
	if !ok {
		return fmt.Errorf("say which %s, such as %q:1", spec.number, spec.number)
	}
	x.branch = n
	return nil
}

// A spot is where an item goes, counting from one. A slot only has a name.
type spot struct {
	In     string `json:"in"`
	Column int    `json:"column,omitzero"`
	Row    int    `json:"row,omitzero"`
	Turn   int    `json:"turn,omitzero"`
}

func (a *ask) destination(x *request) error {
	if !verbs[a.verb].takes("place") {
		return nil
	}
	var s spot
	text, err := json.Marshal(a.words["place"])
	if err == nil {
		err = json.Unmarshal(text, &s, json.RejectUnknownMembers(true))
	}
	if err != nil || s.In == "" {
		return errors.New(`say where, such as "place":{"in":"bag","column":1,"row":2,"turn":1}`)
	}
	i := slices.IndexFunc(a.v.Containers, func(b engine.Container) bool { return s.In == b.Key })
	if i < 0 {
		return fmt.Errorf("there’s no %q to put it in. You have %s", s.In, boxes(a.v))
	}
	x.place = s.place(a.v.Containers[i])
	return nil
}

func (s spot) place(box engine.Container) engine.Place {
	if box.Slot && s.Column == 0 && s.Row == 0 {
		s.Column, s.Row = 1, 1
	}
	return engine.Place{Container: box.Key, X: s.Column - 1, Y: s.Row - 1, Turn: s.Turn}
}

func boxes(v engine.View) string {
	var out []string
	for _, b := range v.Containers {
		out = append(out, b.Key)
	}
	return strings.Join(out, ", ")
}
