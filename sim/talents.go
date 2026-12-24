package sim

import (
	"errors"
	"fmt"
	"slices"
)

// You grow by remembering who you were. You start by choosing a keystone, which is who
// you are, and everything after that builds on it. Exploring brings back memories, which
// you spend on majors and minors. A keepsake is something from your old life, and each
// one opens another tree.
//
// A talent puts cards in your deck, gives you an aura in every fight, or both. So a
// fight never knows what a talent is: like everything else, it asks if you have an
// effect. talent_rules.go is what those effects do.

type (
	TalentID string
	TreeID   string
)

// Tier is how big a part of you a talent is.
type Tier string

const (
	Keystone Tier = "keystone" // who you are
	Major    Tier = "major"    // a big change, and what you're offered depends on what you have
	Minor    Tier = "minor"    // a small one, that anyone in the tree can have
)

// Tiers is each of them, from the biggest.
var Tiers = []Tier{Keystone, Major, Minor}

// Price is what one costs, in memories. Opening a tree takes one keepsake.
func (t Tier) Price() int { return map[Tier]int{Major: 3, Minor: 1}[t] }

// Room is how many you can have. You get a keystone for each tree you open, but only
// the first is who you are.
func (t Tier) Room() int {
	return map[Tier]int{Keystone: len(loaded.trees), Major: majorRoom, Minor: 3}[t]
}

const majorRoom = 3 // so it's also how many steps a keystone's paths have

// Talent is something you can remember how to do.
type Talent struct {
	ID    TalentID
	Name  string
	Text  string
	Cards []CardID

	Tree TreeID // nothing, if everyone starts with it
	Tier Tier

	// Only a keystone has these.
	Swaps  []Swap
	Loses  []CardID                // every copy you start with is gone
	Majors []TalentID              // the first ones it offers you
	Paths  map[TalentID][]TalentID // what each major leads to

	helps bool // it gives you an aura, which has the same ID
}

// Swap is every copy of one card you start with becoming another.
type Swap struct{ From, To CardID }

// Tree is one way of fighting, with a few kinds of person who fight that way.
type Tree struct {
	ID        TreeID
	Name      string
	Text      string
	Keystones []TalentID
	Minors    []TalentID
}

// Steps is every major a keystone could lead to, by which one it would be for you.
func (t Talent) Steps() [][]TalentID {
	if t.Tier != Keystone {
		return nil
	}
	steps := [][]TalentID{t.Majors}
	for len(steps) < majorRoom {
		var next []TalentID
		for _, id := range steps[len(steps)-1] {
			next = union(next, t.Paths[id])
		}
		steps = append(steps, next)
	}
	return steps
}

// union adds whatever isn't already there.
func union[T comparable](all, more []T) []T {
	for _, each := range more {
		if !slices.Contains(all, each) {
			all = append(all, each)
		}
	}
	return all
}

// Talents is everything in a tree, once each.
func (t Tree) Talents() []TalentID {
	all := slices.Clone(t.Keystones)
	for _, id := range t.Keystones {
		all = union(all, slices.Concat(id.Kind().Steps()...))
	}
	return append(all, t.Minors...)
}

// BareHands is what everyone can do before they remember anything.
const BareHands TalentID = "bare_hands"

const (
	StartingHealth = 50

	memoryChance   = 20 // in percent, for each level of a monster you beat, and each one merged with it
	keepsakeChance = 10 // in percent, for each round. An event has its own
)

var (
	ErrKnown    = errors.New("you've already remembered that")
	ErrTreeShut = errors.New("you haven't opened that tree")
	ErrTreeOpen = errors.New("that tree is already open")
	ErrOnlyOne  = errors.New("you already know who you were")
	ErrWho      = errors.New("choose who you were first")
	ErrFull     = errors.New("you don't have room for any more of those")
	ErrNotLed   = errors.New("nothing you've remembered leads to that")
	ErrMemories = errors.New("you don't have enough memories")
	ErrKeepsake = errors.New("you need a keepsake")
)

// Trees is every tree there is, whether or not you've opened it.
func Trees() []Tree { return loaded.trees }

func (id TalentID) Kind() Talent { return lookup(loaded.talents, id, "talent") }

func (id TalentID) Known() bool { _, ok := loaded.talents[id]; return ok }

// name is empty for a card that no talent gave you.
func (id TalentID) name() string { return loaded.talents[id].Name }

func (id TreeID) Kind() Tree {
	t, _ := find(loaded.trees, func(t Tree) bool { return t.ID == id })
	return t
}

func (id TreeID) Known() bool { return id != "" && id.Kind().ID == id }

// find is the first thing in a list that matches.
func find[T any](all []T, matches func(T) bool) (found T, ok bool) {
	if i := slices.IndexFunc(all, matches); i >= 0 {
		return all[i], true
	}
	return found, false
}

// StartingDeck is what you fight with before you remember anything.
func StartingDeck() []CardID { return BareHands.Kind().Cards }

// open adds a tree to the ones you can take talents from.
func (p *Person) open(id TreeID) {
	if id != "" && !slices.Contains(p.Trees, id) {
		p.Trees = append(p.Trees, id)
	}
}

// recall adds a talent, and its cards. The tree it's from has to be open.
func (p *Person) recall(id TalentID) {
	t, cards := id.Kind(), id.Kind().Cards
	p.open(t.Tree)
	if t.Tier == Keystone && p.Keystone() == "" {
		p.become(t)
	} else {
		cards = slices.Concat(cards, t.swappedIn())
	}
	p.Talents = append(p.Talents, id)
	for _, card := range p.newCards(cards) {
		card.Talent = id
		p.Cards = append(p.Cards, card)
	}
}

// become changes the cards you started with. It's only for your first keystone, because
// a second one adds to who you are.
func (p *Person) become(t Talent) {
	p.Cards = slices.DeleteFunc(p.Cards, func(c Card) bool { return c.Talent == BareHands && slices.Contains(t.Loses, c.ID) })
	for i := range p.Cards {
		card := &p.Cards[i]
		if swap, ok := find(t.Swaps, func(s Swap) bool { return s.From == card.ID }); ok && card.Talent == BareHands {
			card.ID, card.Talent = swap.To, t.ID
		}
	}
}

// replaces is every card you start with that a keystone changes or takes away.
func (t Talent) replaces() []CardID {
	all := slices.Clone(t.Loses)
	for _, swap := range t.Swaps {
		all = append(all, swap.From)
	}
	return all
}

// swappedIn is one of each card a keystone would have given you by changing others.
func (t Talent) swappedIn() []CardID {
	var all []CardID
	for _, swap := range t.Swaps {
		all = union(all, []CardID{swap.To})
	}
	return all
}

// Teaches is every card a talent puts in your deck, or did.
func (p *Person) Teaches(id TalentID) []CardID {
	t := id.Kind()
	if first := p.Keystone(); first != "" && first != id {
		return slices.Concat(t.swappedIn(), t.Cards)
	}
	var all []CardID
	for _, card := range StartingDeck() {
		if swap, ok := find(t.Swaps, func(s Swap) bool { return s.From == card }); ok {
			all = append(all, swap.To)
		}
	}
	return append(all, t.Cards...)
}

// Keystone is who you are, or nothing if you haven't chosen yet.
func (p *Person) Keystone() TalentID {
	id, _ := find(p.Talents, func(id TalentID) bool { return id.Kind().Tier == Keystone })
	return id
}

// Undecided is having a tree, and not having chosen anything from it yet.
func (p *Person) Undecided() bool {
	return len(p.Trees) > 0 && !slices.ContainsFunc(p.Talents, func(id TalentID) bool { return id.Kind().Tree != "" })
}

// Taken is how many of a tier you have, from any tree.
func (p *Person) Taken(tier Tier) int {
	return countWhere(p.Talents, func(id TalentID) bool { return id.Kind().Tier == tier })
}

// from is what you've taken from a tree, in order.
func (p *Person) from(tree TreeID, tier Tier) []TalentID {
	return slices.DeleteFunc(slices.Clone(p.Talents), func(id TalentID) bool { return id.Kind().Tree != tree || id.Kind().Tier != tier })
}

// leadsTo is the majors a tree offers you now.
func (p *Person) leadsTo(tree TreeID) []TalentID {
	who, majors := p.from(tree, Keystone), p.from(tree, Major)
	switch {
	case len(who) == 0:
		return nil
	case len(majors) == 0:
		return who[0].Kind().Majors
	}
	return who[0].Kind().Paths[majors[len(majors)-1]]
}

// CanRemember says why you can't take a talent, or returns nil if you can.
func (p *Person) CanRemember(id TalentID) error {
	if !id.Known() || id.Kind().Tree == "" {
		return fmt.Errorf("there's no talent called %q", id)
	}
	t := id.Kind()
	switch {
	case slices.Contains(p.Talents, id):
		return ErrKnown
	case !slices.Contains(p.Trees, t.Tree):
		return ErrTreeShut
	}
	if err := p.fits(t); err != nil {
		return err
	}
	if p.Memories < t.Tier.Price() {
		return ErrMemories
	}
	return nil
}

// fits is whether a talent suits what you've already remembered.
func (p *Person) fits(t Talent) error {
	chosen := len(p.from(t.Tree, Keystone)) > 0
	switch {
	case t.Tier == Keystone && chosen:
		return ErrOnlyOne
	case t.Tier == Keystone:
		return nil
	case !chosen:
		return ErrWho
	case p.Taken(t.Tier) >= t.Tier.Room():
		return ErrFull
	case t.Tier == Major && !slices.Contains(p.leadsTo(t.Tree), t.ID):
		return ErrNotLed
	}
	return nil
}

// CanOpen says why you can't open a tree, or returns nil if you can.
func (p *Person) CanOpen(id TreeID) error {
	switch {
	case !id.Known():
		return fmt.Errorf("there's no tree called %q", id)
	case slices.Contains(p.Trees, id):
		return ErrTreeOpen
	case p.Keepsakes == 0:
		return ErrKeepsake
	}
	return nil
}

// canUseKeepsake is whether there'll still be a shut tree once you've used the keepsakes
// you have.
func (p *Person) canUseKeepsake() bool { return len(p.Trees)+p.Keepsakes < len(Trees()) }

func (r *Run) remember(id TalentID) {
	r.Memories -= id.Kind().Tier.Price()
	r.recall(id)
	r.emit(Event{Kind: TalentRemembered, Name: id.Kind().Name, Text: id.Kind().Text})
}

func (r *Run) openTree(id TreeID) {
	r.Keepsakes--
	r.open(id)
	r.emit(Event{Kind: TreeOpened, Name: id.Kind().Name})
}

// waysToGrow is every tree and talent there is. Most of them won't be allowed.
func waysToGrow() []Command {
	var all []Command
	for _, tree := range Trees() {
		all = append(all, Command{Kind: OpenTree, Tree: tree.ID})
		for _, id := range tree.Talents() {
			all = append(all, Command{Kind: Remember, Talent: id})
		}
	}
	return all
}
