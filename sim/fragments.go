package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// FragmentID names a memory fragment.
type FragmentID string

// Fragment is a piece of a memory that you can imbue one card with, for the rest of the run. What it
// does is an aura with the same ID, which you only have while you're using that card. So anything an
// aura can do, it can do to one card.
type Fragment struct {
	ID       FragmentID
	Class    ClassID
	Name     string
	Text     string
	Keywords []Keyword
	Fits     []string // which cards it can go on, or nothing if that's any of yours

	helps bool // it has an aura
	debug bool
}

var (
	ErrNoFragment  = errors.New("you don't have that memory fragment")
	ErrNoImbueSlot = errors.New("you need a free imbue slot")
	ErrImbued      = errors.New("that card already has a memory fragment")
	ErrWontFit     = errors.New("that memory fragment doesn't work on that card")
	ErrNotYours    = errors.New("that isn't a card in your deck")
)

func (id FragmentID) kind(cat *Catalog) Fragment { return lookup(cat.fragments, id, "fragment") }

func (id FragmentID) Known(cat *Catalog) bool { _, ok := cat.fragments[id]; return ok }

// Fragments is every one that a class has, in order. The ones that are only for tests come up only for
// classes that are too.
func (id ClassID) Fragments(cat *Catalog) []FragmentID { return cat.fragmentsOf(id) }

func (c content) fragmentsOf(id ClassID) []FragmentID {
	class, _ := c.class(id)
	return slices.DeleteFunc(every(c.fragments), func(f FragmentID) bool {
		k := c.fragments[f]
		return k.Class != id || k.debug && !class.debug
	})
}

// readFragment reads a memory fragment. It's written like an aura, but only for moments that can come
// up while you're using a card.
func (in *interpreter) readFragment(d *definition) Fragment {
	d.need("class")
	f := Fragment{ID: FragmentID(d.id), Class: ClassID(d.text("class")), Name: d.text("name"), Keywords: readKeywords(d), debug: d.debug}
	if d.has("fits") {
		f.Fits = d.oneOrMore("fits", d.fields.RawGetString("fits"))
		d.read["fits"] = d.fields.RawGetString("fits").Type()
	}
	a := in.passive(d, d, f.Name)
	f.helps = a.parts != nil
	checkUsable(d, a)
	f.Text = f.describe(a)
	d.reject(!f.helps && f.Text == "", "does nothing")
	return f
}

// describe is what it does to a card, in words.
func (f Fragment) describe(a Aura) string {
	var s sentences
	s.say(a.Text != "", "%s", a.Text)
	for _, w := range f.Keywords {
		s.say(true, "this card has %s: %s", w.Name(), w.Explain())
	}
	return s.text()
}

// Signs is what it does, without words.
func (f Fragment) Signs(cat *Catalog) []Signs {
	var all []Signs
	if f.helps {
		all = AuraID(f.ID).Kind(cat).signs(&cat.content, 1, youHave)
	}
	for _, w := range f.Keywords {
		all = append(all, slices.Clone(keywordSigns[w]))
	}
	return all
}

// fitsOn is whether it would do anything for a card.
func (f Fragment) fitsOn(cat *Catalog, card Card) bool {
	k := card.kind(cat)
	return k.yours() && (f.Fits == nil || (rewording{who: f.Fits}).covers(card.ID, k))
}

// checkFragment makes sure that the fragment belongs to a class, and fits something.
func (in *interpreter) checkFragment(f Fragment) error {
	if _, ok := in.class(f.Class); !ok {
		return fmt.Errorf("there's no class called %q", f.Class)
	}
	who, stray := lacking(f.Fits, in.isSort)
	return invalidIf(stray, "there's no card or sort of card called %q", who)
}

// CanImbue says why you can't put a fragment you're carrying into one of your cards, or returns nil if
// you can.
func (p *Person) CanImbue(id FragmentID, num int) error {
	i := slices.IndexFunc(p.Cards, func(c Card) bool { return c.Num == num })
	switch {
	case !slices.Contains(p.Fragments, id):
		return ErrNoFragment
	case i < 0:
		return ErrNotYours
	case p.Cards[i].Fragment != "":
		return ErrImbued
	case p.FreeImbueSlots() <= 0:
		return ErrNoImbueSlot
	case !id.kind(p.Catalog).fitsOn(p.Catalog, p.Cards[i]):
		return ErrWontFit
	}
	return nil
}

// Imbued is how many of your cards have a fragment.
func (p *Person) Imbued() int {
	return countWhere(p.Cards, func(c Card) bool { return c.Fragment != "" })
}

// FreeImbueSlots is how many more fragments you could use.
func (p *Person) FreeImbueSlots() int { return p.ImbueSlots - p.Imbued() }

// imbue takes a fragment you're carrying, and puts it in a card until the run ends.
func (r *Run) imbue(c imbueInput) {
	takeOut(&r.Fragments, slices.Index(r.Fragments, c.Fragment))
	i := r.ownCard(c.Num)
	r.Cards = slices.Clone(r.Cards) // the last fight's copies share it
	r.Cards[i].Fragment = c.Fragment
	e := cardEvent(r.Catalog, CardImbued, r.Cards[i])
	e.Text = c.Fragment.kind(r.Catalog).Name
	r.emit(e)
}

// waysToImbue is every fragment you're carrying, in every card you have.
func (p *Person) waysToImbue() []Command {
	var all []Command
	for _, id := range slices.Compact(slices.Sorted(slices.Values(p.Fragments))) {
		for _, c := range p.Cards {
			all = append(all, Command{Kind: Imbue, Fragment: id, Num: c.Num})
		}
	}
	return all
}

// EveryFragment is all of them, in order of class. That leaves out the ones that are only for tests.
func (cat *Catalog) EveryFragment() []Fragment {
	var all []Fragment
	for _, f := range cat.fragments {
		if !f.debug {
			all = append(all, f.copy())
		}
	}
	slices.SortFunc(all, func(a, b Fragment) int { return cmp.Or(cmp.Compare(a.Class, b.Class), cmp.Compare(a.ID, b.ID)) })
	return all
}
