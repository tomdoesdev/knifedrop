package sim

import (
	"errors"
	"slices"
)

// A reward is some cards or memory fragments to choose from, in the middle of a journey. A dungeon
// says in Lua what each fight and each stop gives you.

// Found is one reward to choose from.
type Found struct {
	Cards     []CardID     `json:"cards,omitempty"`
	Fragments []FragmentID `json:"fragments,omitempty"` // instead of cards
	Picks     int          `json:"picks"`
	Decline   int          `json:"decline,omitempty"` // memories you get for taking nothing
	Again     int          `json:"again,omitempty"`   // how many more times you can ask for others
	Of        []ClassID    `json:"of,omitempty"`      // the classes they're from
}

// ErrNoMoreRolls is for asking for others too many times.
var ErrNoMoreRolls = errors.New("you can't ask for others again")

// size is how many you're choosing between.
func (f Found) size() int { return len(f.Cards) + len(f.Fragments) }

func (f Found) clone() Found {
	f.Cards, f.Fragments, f.Of = slices.Clone(f.Cards), slices.Clone(f.Fragments), slices.Clone(f.Of)
	return f
}

// someOf is a few different things in a random order. It leaves out what you've been shown, unless
// there aren't enough others.
func someOf[ID comparable](v *delver, from, shown []ID, n int) []ID {
	fresh := slices.DeleteFunc(slices.Clone(from), func(id ID) bool { return slices.Contains(shown, id) })
	stale := slices.DeleteFunc(slices.Clone(from), func(id ID) bool { return slices.Contains(fresh, id) })
	shuffled(v.luck(), fresh)
	shuffled(v.luck(), stale)
	all := append(fresh, stale...)
	return all[:min(n, len(all))]
}

// findClassCards offers cards from your first class, or memories instead.
func (v *delver) findClassCards(n, decline int) {
	cards := someOf(v, v.Class.Cards(), nil, n)
	if len(cards) == 0 {
		return
	}
	v.Delve.Found = append(v.Delve.Found, Found{Cards: cards, Picks: 1, Decline: decline, Of: []ClassID{v.Class}})
}

// rerolls is how many times you can ask for other fragments.
const rerolls = 1

// findFragments offers memory fragments from whoever you've beaten. You can only learn from your own
// classes, once you have two. If there was nobody to beat, the fragments are from the classes you have.
func (v *delver) findFragments(n int) {
	d := v.Delve
	of := unlessNone([]ClassID{v.Class, v.Second})
	if led := d.Stops[d.From].Guard; led != "" {
		of = v.learnsFrom(led.Kind().Classes)
	}
	found := Found{Picks: 1, Again: rerolls, Of: of}
	if found.Fragments = someOf(v, fragmentsFrom(of), v.OwnFragments(), n); len(found.Fragments) > 0 {
		d.Found = append(d.Found, found)
	}
}

// learnsFrom is which of some classes could teach you anything. Anyone can, until you have a second.
func (p *Person) learnsFrom(classes []ClassID) []ClassID {
	return slices.DeleteFunc(slices.Clone(classes), func(id ClassID) bool { return p.Second != "" && !p.Has(id) })
}

// CanLearnFrom is whether someone with these classes would have any fragments for you.
func (p *Person) CanLearnFrom(classes []ClassID) bool { return len(p.learnsFrom(classes)) > 0 }

func fragmentsFrom(classes []ClassID) []FragmentID {
	var all []FragmentID
	for _, id := range classes {
		all = append(all, id.Fragments()...)
	}
	return all
}

// OwnFragments is every fragment you have, whether or not you've used it.
func (p *Person) OwnFragments() []FragmentID {
	all := slices.Clone(p.Fragments)
	for _, c := range p.Cards {
		if c.Fragment != "" {
			all = append(all, c.Fragment)
		}
	}
	return slices.Compact(slices.Sorted(slices.Values(all)))
}

func (d *Delve) canPick(num int) error {
	switch {
	case d.Phase != Choosing:
		return ErrNotNow
	case num < 0 || num > d.Found[0].size():
		return ErrNoSuchCard
	}
	return nil
}

func (d *Delve) canReroll() error {
	switch {
	case d.Phase != Choosing:
		return ErrNotNow
	case d.Found[0].Again <= 0:
		return ErrNoMoreRolls
	}
	return nil
}

// reroll swaps everything you're choosing from for others from the same classes.
func (v *delver) reroll() {
	found := &v.Delve.Found[0]
	found.Again--
	seen := slices.Concat(v.OwnFragments(), found.Fragments)
	found.Fragments = someOf(v, fragmentsFrom(found.Of), seen, len(found.Fragments))
	v.emit(Event{Kind: RolledAgain})
}

// pick takes one of the things you've found, counting from 1. With 0, you leave the rest.
func (v *delver) pick(num int) {
	d := v.Delve
	found := &d.Found[0]
	switch {
	case num == 0:
		v.recallSome(found.Decline)
	case len(found.Fragments) > 0:
		v.learn(found.Fragments[num-1])
		found.Fragments = slices.Delete(slices.Clone(found.Fragments), num-1, num)
		found.Picks--
	default:
		v.keep(found.Cards[num-1])
		found.Cards = slices.Delete(slices.Clone(found.Cards), num-1, num)
		found.Picks--
	}
	if num == 0 || found.Picks == 0 {
		d.Found = d.Found[1:]
	}
	v.lookInside()
}

// keep adds a card to your own deck.
func (v *delver) keep(id CardID) {
	card := v.newCard(id)
	card.Found = true
	v.Cards = append(slices.Clone(v.Cards), card)
	v.emit(Event{Kind: CardChosen, Name: id.Kind().Name})
}

// learn gives you a fragment to carry. The first one from another class is how you find out who else
// you were.
func (v *delver) learn(id FragmentID) {
	k := id.Kind()
	v.Fragments = append(slices.Clone(v.Fragments), id)
	v.emit(Event{Kind: FragmentFound, Name: k.Name, Text: k.Class.Kind().Name})
	if v.Second == "" && k.Class != v.Class {
		v.Second = k.Class
		v.emit(Event{Kind: SecondClass, Name: k.Class.Kind().Name})
	}
}

// offerLoot pauses travel without paying out the board a second time.
func (v *delver) offerLoot() bool {
	d := v.Delve
	if len(d.Found) == 0 {
		return false
	}
	d.Resume = d.Phase
	v.lookInside()
	return true
}

// lookInside advances the queue before resuming travel or paying held threat.
func (v *delver) lookInside() {
	d := v.Delve
	if len(d.Found) == 0 {
		if d.Resume != "" {
			d.Phase, d.Resume = d.Resume, ""
			v.settle()
		} else {
			v.finishRound()
		}
		return
	}
	d.Phase = Choosing
	if len(d.Found[0].Fragments) > 0 {
		v.emit(Event{Kind: FragmentsOffered, Amount: d.Found[0].Picks})
		return
	}
	v.emit(Event{Kind: CardsOffered, Amount: d.Found[0].Picks})
}

func (f Found) check() error {
	if f.Picks < 1 || f.Picks > f.size() || len(f.Cards) > 0 && len(f.Fragments) > 0 || f.Decline < 0 || f.Again < 0 || f.Again > rerolls {
		return errors.New("this save has an invalid reward")
	}
	if err := needs("a card", f.Cards); err != nil {
		return err
	}
	if err := needs("a memory fragment", f.Fragments); err != nil {
		return err
	}
	return needs("a class", f.Of)
}
