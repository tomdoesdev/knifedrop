package sim

import (
	"fmt"
	"iter"
)

// A rowDeed is one thing that can happen on the board, such as hurt(4). Like the deeds in a
// fight, a card has lists of them, for when you reach it or get past it. Its text is
// written from the same lists. content_delve_deeds.go reads them.
//
// Some have the same name as a deed in a fight. They mean the same to the player, but the
// board never sees a fight, so what they do is written here.
//
// To add one, put it in the list called rowDeeds.

// rowAction describes a Lua operation once. Each use stores just its
// arguments, so game text, signs and execution all see the same levels.
type rowAction struct {
	then       Signs            // additional icons after the amount
	unit, sign string           // a unit means the operation accepts a number per level
	say, found func(int) string // what happens to you and what a map stop offers
	here       string
	costly     bool
	on         holder // a grant uses the Aura's own words, duration and icon
	leader     bool
	needs      string
	allowed    func(*Delve, *Person, purchase) error
	apply      func(*delver, int)
	choose     func(*delver, passing)
}

type rowDeed struct {
	*rowAction
	name string
	n    Levels
	term Term
	aura AuraID
}

// passing is what a deed gets to know about what you're walking past.
type passing struct {
	from string     // its name
	card *DelveCard // nil for a stop on the map

	chose purchase // for an offer
}

// The rules look for these, to know which stop goes down, which offer gives a card a star, and when
// a card on the board grows.
const (
	goesDown = "go_down"
	starring = "add_star"
	growing  = "grow"
)

// rowDeeds is all of them, by what they're called in Lua.
var rowDeeds = map[string]*rowAction{
	"hurt":         {unit: "health", say: counting("lose %d health"), sign: SignHurting, apply: (*delver).wound},
	"threat":       {unit: "threat", say: counting("gain %d threat"), found: counting("gain %d threat"), costly: true, sign: SignThreat, apply: (*delver).addThreat},
	"gain":         {on: youHave},
	"apply":        {on: theyHave},
	"apply_one":    {on: theyHave, leader: true},
	"strain":       {unit: "Strain", say: counting("add %d Strain to your deck"), sign: SignBadCard, apply: (*delver).strain},
	"clear_strain": {unit: "Strain", say: counting("clear %d Strain"), then: means(SignThen, SignClearing), sign: SignBadCard, apply: (*delver).ease},
	"heal":         {unit: "health", say: counting("heal %d health"), sign: SignHealing, apply: (*delver).recover},
	"catch_breath": {say: wordsOnly("you start the next fight rested"), sign: SignResting, apply: func(v *delver, _ int) { v.catchBreath() }},
	"memories":     {unit: "memories", say: counting("gain %d memories"), sign: SignLearning, apply: (*delver).recallSome},
	"offer_memory": {unit: "cards to choose from", say: counting("choose 1 of %d cards to add to your deck"), sign: SignFinding, apply: func(v *delver, n int) { v.findMemories(n, 1) }},
	"items":        {unit: "items", say: func(n int) string { return "find " + plural("item")(n) }, found: plural("item"), sign: SignItems, apply: (*delver).findItems},
	growing:        {sign: SignGrowing, choose: func(v *delver, m passing) { v.grow(m.card) }},

	// Map stops can use the same action as a reward or a price.
	"rest":            {say: wordsOnly("sleep, which ends anything that lasts until you rest"), sign: SignResting, apply: func(v *delver, _ int) { v.sleep() }},
	"heal_part":       {unit: "a percentage", say: counting("heal %d%% of your maximum health"), sign: SignHealing, apply: (*delver).healPart},
	"heal_lost":       {unit: "a percentage", say: counting("heal %d%% of the health you've lost on this stair"), sign: SignHealing, apply: (*delver).healLost},
	"equipment_slot":  {unit: "equipment slots", say: counting("gain %d equipment slot"), found: counting("%d more equipment slot"), sign: SignSlot, allowed: canHoldMore, apply: (*delver).gainSlots},
	"imbue_slot":      {unit: "imbue slots", say: counting("gain %d imbue slot, so you can use another memory fragment"), found: counting("%d more imbue slot"), sign: SignImbuing, apply: (*delver).gainImbueSlots},
	"offer_fragments": {unit: "fragments to choose from", say: counting("1 of %d memory fragments"), found: counting("1 of %d memory fragments"), sign: SignFragment, apply: (*delver).findFragments},
	starring:          {say: wordsOnly("add a star to 1 of your cards"), sign: SignStar, needs: needsCard, allowed: canStar, choose: (*delver).addStar},
	"forget_card":     {say: wordsOnly("forget 1 of your cards, which takes it out of your deck"), sign: SignForgetting, needs: needsCard, allowed: canForget, choose: (*delver).forgetCard},
	"copy_fragment":   {say: wordsOnly("copy a memory fragment that you already have"), sign: SignFragment, needs: needsFragment, allowed: canCopy, choose: (*delver).copyFragment},
	goesDown:          {here: "the way down", sign: SignGoingDown}, // the map handles the descent
}

func wordsOnly(text string) func(int) string { return func(int) string { return text } }

func counting(format string) func(int) string {
	return func(n int) string { return fmt.Sprintf(format, n) }
}

func plural(one string) func(int) string {
	return func(n int) string {
		if n == 1 {
			return "1 " + one
		}
		return fmt.Sprintf("%d %ss", n, one)
	}
}

// show uses the same holder as the effect so enemy gifts keep the
// right description even when they also work on the player.
func (r rowDeed) show(cat *Catalog, n int) Signs {
	if r.on != "" {
		coin := r.aura.Kind(cat).Sign(n, r.term)
		coin.On = r.on
		return Signs{coin}
	}
	line := Signs{{Means: r.sign, N: countIf(r.unit != "", n)}}
	return append(line, r.then...)
}

func (r rowDeed) gives(n int, from string) AuraStack {
	return AuraStack{Aura: r.aura, Stacks: n, From: from, Term: r.term}
}

// A grant between fights must survive until a rest, descent or run end.
func (r rowDeed) do(v *delver, n int, m passing) {
	switch {
	case r.on == youHave:
		v.last(r.aura, n, r.term.or(r.aura.Kind(v.Catalog).usual).Until, m.from)
	case r.apply != nil:
		r.apply(v, n)
	case r.choose != nil:
		r.choose(v, m)
	}
}

func (v *delver) happen(all []rowDeed, level int, m passing) {
	for r, n := range atLevel(all, level) {
		if v.outcome != Ongoing {
			return
		}
		r.do(v, n, m)
	}
}

// meaning uses the Aura’s own wording for the recipient and duration.
func (r rowDeed) meaning(cat *Catalog, n int) string {
	a := r.aura.Kind(cat)
	return fmt.Sprintf("%s: %s", a.named(n, r.term), a.explained(n, r.on, Term{Until: r.term.or(a.usual).Until}))
}

// shownAtLevel is the presentation subset of atLevel. Gameplay and the
// opening setup still use the complete list, including hidden grants.
func (cat *Catalog) shownAtLevel(all []rowDeed, level int) iter.Seq2[rowDeed, int] {
	return func(yield func(rowDeed, int) bool) {
		for r, n := range atLevel(all, level) {
			if (r.aura == "" || !r.aura.Kind(cat).Hidden) && !yield(r, n) {
				return
			}
		}
	}
}

// atLevel skips zero entries in a Lua list for play, icons and descriptions.
// Yield in declaration order so a fatal effect can stop the list immediately.
func atLevel(all []rowDeed, level int) iter.Seq2[rowDeed, int] {
	return func(yield func(rowDeed, int) bool) {
		for _, r := range all {
			if n := r.n.At(level); n > 0 && !yield(r, n) {
				return
			}
		}
	}
}
