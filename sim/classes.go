package sim

import (
	"maps"
	"slices"
)

// ClassID names a class, such as "pugilist".
type ClassID string

// Class is who you were. It's the cards you can be offered, the fragments you can find, and something
// that's always true of you. You start a run as one, and pick up pieces of others on the way.
type Class struct {
	ID   ClassID
	Name string
	Text string
	Deck []CardID // what you start a run with, or nothing if you can only find its fragments

	Always string // what it does in every fight, if anything. It's an aura with the same ID

	helps bool
	debug bool
}

// Classes is every class, in the order they're written. That leaves out the ones that are only for
// tests.
func Classes() []Class {
	return slices.DeleteFunc(slices.Clone(loaded.classes), func(c Class) bool { return c.debug })
}

func (id ClassID) Kind() Class {
	c, _ := loaded.class(id)
	return c
}

func (id ClassID) Known() bool { _, ok := loaded.class(id); return ok }

func (c content) class(id ClassID) (Class, bool) {
	return find(c.classes, func(each Class) bool { return each.ID == id })
}

// Cards is every card that a class can offer you, in order. Without a class, there aren't any. The ones
// that are only for tests come up only for classes that are too.
func (id ClassID) Cards() []CardID {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(loaded.cards)), func(card CardID) bool { return id == "" || loaded.cards[card].Class != id })
}

// Signs is what it always does, without words.
func (c Class) Signs() []Signs {
	if !c.helps {
		return nil
	}
	return AuraID(c.ID).Kind().signs(loaded, 1, youHave)
}

// readClass reads who you could be. What's always true of you is an aura with the same ID, so it can do
// anything that an aura can.
func (in *interpreter) readClass(d *definition) Class {
	d.need("text")
	c := Class{ID: ClassID(d.id), Name: d.text("name"), Text: d.text("text"), Deck: ids[CardID](d.list("deck")), debug: d.debug}
	for _, always := range d.tables("always", "always") {
		a := Aura{ID: AuraID(d.id), Name: c.Name, MaxStacks: 1, hidden: true}
		in.readParts(always, &a)
		always.finish()
		if a.parts == nil {
			d.fail("always does nothing")
		}
		if _, taken := in.auras[a.ID]; taken {
			d.fail("there's already an aura with this ID")
		}
		a.Text = sentences(a.phrases(1, youHave)).text()
		in.auras[a.ID], c.Always, c.helps = a, a.Text, true
	}
	return c
}

// checkClasses makes sure that every class starts with real cards, and that no card is for a class that
// isn't real.
func (in *interpreter) checkClasses() error {
	for _, c := range in.classes {
		if id, stray := find(c.Deck, func(id CardID) bool { return !in.startsWith(id) }); stray {
			return in.wrong("class", string(c.ID), ": there's no card called %q that could be yours", id)
		}
	}
	for id, k := range in.cards {
		if _, ok := in.class(k.Class); k.Class != "" && !ok {
			return in.wrong("card", string(id), ": there's no class called %q", k.Class)
		}
	}
	return nil
}

// startsWith marks a card as one that you can get, if it could be yours.
func (in *interpreter) startsWith(id CardID) bool {
	k, ok := in.cards[id]
	if !ok || !k.yours() {
		return false
	}
	k.taught = true
	in.cards[id] = k
	return true
}

// Classes is who you started as, and then every other class you have a fragment from. Those are in the
// order they're written, so finding another one never moves the rest.
func (p *Person) Classes() []ClassID {
	all, held := unlessNone([]ClassID{p.Class}), p.OwnFragments()
	for _, c := range loaded.classes {
		if c.ID != p.Class && slices.ContainsFunc(held, func(id FragmentID) bool { return id.Kind().Class == c.ID }) {
			all = append(all, c.ID)
		}
	}
	return all
}

// Has says whether it's one of your classes.
func (p *Person) Has(id ClassID) bool { return slices.Contains(p.Classes(), id) }
