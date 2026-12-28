package headless

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"knifedrop/sim"
)

// A stop on the map can have things to offer you. "take" names one by the name of the offer, or by the
// card it sells. "on" is which of your cards it's for, and "copy" is which memory fragment. "give" is
// spares to swap for some equipment.

// offerNames is what each offer here is called on a line, in order.
func offerNames(d *sim.Delve) []string {
	var names []string
	if d == nil || d.Visit == nil {
		return names
	}
	for i, w := range d.Visit.Wares {
		if w.Card != "" {
			names = append(names, string(w.Card))
			continue
		}
		names = append(names, asOneWord(d.Visit.Kind(i).Name))
	}
	return names
}

func asOneWord(name string) string { return strings.ReplaceAll(strings.ToLower(name), " ", "_") }

func (l Line) take(r *sim.Run) (sim.Command, error) {
	c := sim.Command{Kind: sim.TakeOffer, Fragment: l.Copy, Give: l.Give}
	if r.Delve == nil {
		return c, errNoRow
	}
	if !r.Between() {
		return c, sim.ErrInFight
	}
	names := offerNames(r.Delve)
	if c.Index = slices.Index(names, l.Take); c.Index < 0 {
		return c, fmt.Errorf("nobody's offering %s here: %v", l.Take, names)
	}
	if l.On == "" {
		return c, nil
	}
	var err error
	c.Num, err = l.On.yours(r)
	return c, err
}

func recordTake(r *sim.Run, c sim.Command) Line {
	l := Line{Take: offerNames(r.Delve)[c.Index], Copy: c.Fragment, Give: c.Give}
	if c.Num != 0 {
		l.On = yourCard(r, c.Num)
	}
	return l
}

func (l Line) checkTake() error {
	switch {
	case (l.On != "" || l.Copy != "" || l.Give != nil) && l.Take == "":
		return errors.New(`"on", "copy" and "give" only go with "take"`)
	case l.Copy != "" && !l.Copy.Known():
		return fmt.Errorf("there's no memory fragment called %q", l.Copy)
	}
	return nil
}

// ExpectVisit checks what the stop you've reached has for you.
type ExpectVisit struct {
	Offers    []string          `json:"offers,omitempty"`  // everything that's out, in order
	Can       []string          `json:"can,omitempty"`     // the ones you could take now, for one of your cards at least
	Fragments *[]sim.FragmentID `json:"offered,omitempty"` // the memory fragments you're choosing between, in any order
	Rerolls   *int              `json:"rerolls,omitempty"` // how many more times you can ask for others
	Decline   *int              `json:"decline,omitempty"` // memories you'd get for taking nothing
	Elites    []sim.DelveCardID `json:"elites,omitempty"`  // who leads the fights you could go to next
	Price     map[string]int    `json:"price,omitempty"`   // of an offer. Add "@" and a card if it depends on that
}

func (want ExpectVisit) check(m *mismatches, r *sim.Run) {
	if want.Offers != nil {
		sameList(m, "offers", append([]string{}, offerNames(r.Delve)...), want.Offers)
	}
	if want.Can != nil {
		sameList(m, "offers you can take", canTake(r), want.Can)
	}
	found := sim.Found{}
	if len(r.Delve.Found) > 0 {
		found = r.Delve.Found[0]
	}
	if want.Fragments != nil {
		sameList(m, "fragments offered", inOrder(found.Fragments), inOrder(*want.Fragments))
	}
	same(m, "re-rolls", found.Again, want.Rerolls)
	same(m, "memories for taking nothing", found.Decline, want.Decline)
	sameList(m, "elites ahead", elitesAhead(r.Delve), want.Elites)
	want.prices(m, r)
}

func canTake(r *sim.Run) []string {
	names, can := offerNames(r.Delve), []string{}
	for i, name := range names {
		if slices.ContainsFunc(r.Legal(), func(c sim.Command) bool { return c.Kind == sim.TakeOffer && c.Index == i }) {
			can = append(can, name)
		}
	}
	return can
}

func elitesAhead(d *sim.Delve) []sim.DelveCardID {
	var all []sim.DelveCardID
	for _, to := range d.Stops[d.From].Paths {
		if led := d.Stops[to].Guard; led != "" {
			all = append(all, led)
		}
	}
	return all
}

func (want ExpectVisit) prices(m *mismatches, r *sim.Run) {
	got := map[string]int{}
	for name := range want.Price {
		offer, card, _ := strings.Cut(name, "@")
		i, num := slices.Index(offerNames(r.Delve), offer), 0
		if card != "" {
			num, _ = CardRef(card).yours(r)
		}
		if i >= 0 {
			got[name] = r.Price(i, num)
		}
	}
	sameMap(m, "prices", got, want.Price)
}
