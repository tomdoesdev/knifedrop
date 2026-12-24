package sim

import (
	"errors"
	"fmt"
	"slices"
)

// You grow by remembering who you were. Exploring brings back memories, which you spend
// on talents. A keepsake is something from your old life, and each one opens another
// tree to take them from.
//
// A talent puts cards in your deck, gives you an aura in every fight, or both. So a
// fight never knows what a talent is: like everything else, it asks if you have an
// effect. talent_rules.go is what those effects do.

type (
	TalentID string
	TreeID   string
)

// Talent is something you can remember how to do.
type Talent struct {
	ID    TalentID
	Name  string
	Text  string
	Cards []CardID

	Tree TreeID // nothing, if everyone starts with it
	Step int    // from 0

	helps bool // it gives you an aura, which has the same ID
}

// Tree is one way of fighting: a few steps, with one talent to choose at each.
type Tree struct {
	ID    TreeID
	Name  string
	Text  string
	Steps [][]TalentID
}

// BareHands is what everyone can do before they remember anything.
const BareHands TalentID = "bare_hands"

const (
	StartingHealth = 50

	TalentPrice      = 3 // in memories. Opening a tree takes one keepsake
	StartingMemories = TalentPrice

	memoryChance   = 20 // in percent, for each level of a monster you beat, and each one merged with it
	keepsakeChance = 10 // in percent, for each round. An event has its own
)

var (
	ErrKnown     = errors.New("you've already remembered that")
	ErrTreeShut  = errors.New("you haven't opened that tree")
	ErrTreeOpen  = errors.New("that tree is already open")
	ErrStepTaken = errors.New("you chose something else at that step")
	ErrStepFirst = errors.New("you have to choose something at the step before it first")
	ErrMemories  = errors.New("you don't have enough memories")
	ErrKeepsake  = errors.New("you need a keepsake")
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
	t := id.Kind()
	p.open(t.Tree)
	p.Talents = append(p.Talents, id)
	for _, card := range p.newCards(t.Cards) {
		card.Talent = id
		p.Cards = append(p.Cards, card)
	}
}

// taken is what you chose at a step of a tree, or nothing.
func (p *Person) taken(tree TreeID, step int) TalentID {
	id, _ := find(p.Talents, func(id TalentID) bool { return id.Kind().Tree == tree && id.Kind().Step == step })
	return id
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
	case p.taken(t.Tree, t.Step) != "":
		return ErrStepTaken
	case t.Step > 0 && p.taken(t.Tree, t.Step-1) == "":
		return ErrStepFirst
	case p.Memories < TalentPrice:
		return ErrMemories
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
	r.Memories -= TalentPrice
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
		for _, id := range slices.Concat(tree.Steps...) {
			all = append(all, Command{Kind: Remember, Talent: id})
		}
	}
	return all
}
