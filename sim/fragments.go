package sim

import (
	"cmp"
	"errors"
	"maps"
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

func (id FragmentID) Kind() Fragment { return lookup(loaded.fragments, id, "fragment") }

func (id FragmentID) Known() bool { _, ok := loaded.fragments[id]; return ok }

// Fragments is every one that a class has, in order. The ones that are only for tests come up only for
// classes that are too.
func (id ClassID) Fragments() []FragmentID { return loaded.fragmentsOf(id) }

func (c content) fragmentsOf(id ClassID) []FragmentID {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(c.fragments)), func(f FragmentID) bool { return c.fragments[f].Class != id })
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
	a := Aura{ID: AuraID(d.id), Name: f.Name, MaxStacks: 1, hidden: true}
	in.readParts(d, &a)
	if f.helps = a.parts != nil; f.helps {
		if _, taken := in.auras[a.ID]; taken {
			d.fail("there's already an aura with this ID")
		}
		checkUsable(d, a)
		a.Text = a.words(1, youHave)
		in.auras[a.ID] = a
	}
	f.Text = f.describe(a)
	if f.Text == "" {
		d.fail("does nothing")
	}
	return f
}

// describe is what it does to a card, in words.
func (f Fragment) describe(a Aura) string {
	var s sentences
	s.say(f.helps, "%s", a.Text)
	for _, w := range f.Keywords {
		s.say(true, "this card has %s: %s", w.Name(), w.Explain())
	}
	return s.text()
}

// Signs is what it does, without words.
func (f Fragment) Signs() []Signs {
	var all []Signs
	if f.helps {
		all = AuraID(f.ID).Kind().signs(loaded, 1, youHave)
	}
	for _, w := range f.Keywords {
		all = append(all, keywordSigns[w])
	}
	return all
}

// fitsOn is whether it would do anything for a card.
func (f Fragment) fitsOn(card Card) bool {
	k := card.Kind()
	if !k.yours() {
		return false
	}
	return f.Fits == nil || (rewording{who: f.Fits}).covers(card.ID, k)
}

// checkFragments makes sure that each belongs to a class, and fits something.
func (in *interpreter) checkFragments() error {
	for _, id := range slices.Sorted(maps.Keys(in.fragments)) {
		f := in.fragments[id]
		if _, ok := in.class(f.Class); !ok {
			return in.wrong("fragment", string(id), ": there's no class called %q", f.Class)
		}
		if who, stray := find(f.Fits, func(who string) bool { return !in.isSort(who) }); stray {
			return in.wrong("fragment", string(id), ": there's no card or sort of card called %q", who)
		}
	}
	return nil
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
	case !id.Kind().fitsOn(p.Cards[i]):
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
func (r *Run) imbue(c Command) {
	takeOut(&r.Fragments, slices.Index(r.Fragments, c.Fragment))
	i := slices.IndexFunc(r.Cards, func(card Card) bool { return card.Num == c.Num })
	r.Cards = slices.Clone(r.Cards) // the last fight's copies share it
	r.Cards[i].Fragment = c.Fragment
	e := cardEvent(CardImbued, r.Cards[i])
	e.Text = c.Fragment.Kind().Name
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
func EveryFragment() []Fragment {
	var all []Fragment
	for _, f := range loaded.fragments {
		if !f.debug {
			all = append(all, f)
		}
	}
	slices.SortFunc(all, func(a, b Fragment) int { return cmp.Or(cmp.Compare(a.Class, b.Class), cmp.Compare(a.ID, b.ID)) })
	return all
}
