package sim

import (
	"maps"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// An unknown memory is one that isn't quite yours. You choose a card from it, and it's in
// your deck for the rest of the run. Which cards you're offered is luck, but it leans
// towards ones that suit you. Each says how well in its own "suits" hook.

// UnknownMemory is where the deck says those cards came from.
const UnknownMemory = "An unknown memory"

// Found is one reward offer, either equipment or an unknown memory.
type Found struct {
	Cards []CardID `json:"cards"`
	Picks int      `json:"picks"`
}

// weighted is a card, and how likely you are to be offered it.
type weighted struct {
	id     CardID
	weight int
}

// suited is every card you could find, by how well each suits you.
func (p *Person) suited() []weighted {
	var all []weighted
	for _, id := range slices.Sorted(maps.Keys(loaded.cards)) {
		suits := loaded.cards[id].suits
		if suits == nil {
			continue
		}
		n, _ := suits(p).(lua.LNumber)
		if n >= 1 {
			all = append(all, weighted{id, int(n)})
		}
	}
	return all
}

// best is only the ones that suit you better than most, or all of them if they're the same.
func best(all []weighted) []weighted {
	total := 0
	for _, w := range all {
		total += w.weight
	}
	above := slices.DeleteFunc(slices.Clone(all), func(w weighted) bool { return w.weight*len(all) <= total })
	if len(above) == 0 {
		return all
	}
	return above
}

// pickWeighted takes one out, and the ones with more weight are likelier.
func (v *delver) pickWeighted(from []weighted) CardID {
	total := 0
	for _, w := range from {
		total += w.weight
	}
	roll := v.luck().IntN(total)
	i := slices.IndexFunc(from, func(w weighted) bool {
		roll -= w.weight
		return roll < 0
	})
	return from[i].id
}

// findMemories offers you some cards. The first is always one that suits you, and then
// they're shuffled, so you can't tell which it was.
func (v *delver) findMemories(choices, picks int) {
	left := v.suited()
	from := best(left)
	var cards []CardID
	for range min(choices, len(left)) {
		id := v.pickWeighted(from)
		cards = append(cards, id)
		left = slices.DeleteFunc(left, func(w weighted) bool { return w.id == id })
		from = left
	}
	if len(cards) == 0 {
		return
	}
	shuffled(v.luck(), cards)
	v.Delve.Found = append(v.Delve.Found, Found{cards, min(picks, len(cards))})
}

func (d *Delve) canPick(num int) error {
	switch {
	case d.Phase != Choosing:
		return ErrNotNow
	case num < 0 || num > len(d.Found[0].Cards):
		return ErrNoSuchCard
	}
	return nil
}

// pickCard takes one of the cards you've found, counting from 1. With 0, you leave the rest.
func (v *delver) pickCard(num int) {
	d := v.Delve
	found := &d.Found[0]
	if num > 0 {
		id := found.Cards[num-1]
		found.Cards = slices.Delete(slices.Clone(found.Cards), num-1, num)
		card := v.newCard(id)
		card.Found = true
		v.Cards = append(v.Cards, card)
		v.emit(Event{Kind: CardChosen, Name: id.Kind().Name})
		found.Picks--
	}
	if num == 0 || found.Picks == 0 {
		d.Found = d.Found[1:]
	}
	v.lookInside()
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
	v.emit(Event{Kind: CardsOffered, Amount: d.Found[0].Picks})
}

// ExperienceFor is how much brings back a memory.
const ExperienceFor = 5

// learn gives you experience, and a memory each time there's enough of it.
func (v *delver) learn(n int) {
	if n <= 0 {
		return
	}
	v.Experience += n
	v.emit(Event{Kind: ExperienceGained, Amount: n, Blocked: v.Experience % ExperienceFor})
	v.recallSome(v.Experience / ExperienceFor)
	v.Experience %= ExperienceFor
}
