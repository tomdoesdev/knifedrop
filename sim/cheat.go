package sim

import (
	"errors"
	"fmt"
	"slices"
)

// A cheat changes your run however you like, so you can test something without playing up to it. It's a
// command like any other, so it's in the recording, and in the save. Nothing in a real game offers one.

// CheatKind is what a cheat changes.
type CheatKind string

const (
	CheatCard       CheatKind = "card"     // gives you a card or equipment. It goes in your hand if you're in a fight
	CheatRemove     CheatKind = "remove"   // takes one of your cards
	CheatStars      CheatKind = "stars"    // sets how many one of your cards has
	CheatImbue      CheatKind = "imbue"    // puts a memory fragment in one of your cards, or takes it out
	CheatFragment   CheatKind = "fragment" // gives you one to carry
	CheatAura       CheatKind = "aura"     // gives you some of an aura, or takes away all of it
	CheatDeck       CheatKind = "deck"     // swaps your cards for the ones a class starts with, or for nothing
	CheatDie        CheatKind = "die"      // turns one of your dice into any kind, or gives you another. Without a kind, you lose it
	CheatEnchant    CheatKind = "enchant"  // puts an enchantment on one of your dice, or takes off all that you've added
	CheatClass      CheatKind = "class"
	CheatAdventurer CheatKind = "adventurer"

	CheatHealth     CheatKind = "health"
	CheatMaxHealth  CheatKind = "max_health"
	CheatMemories   CheatKind = "memories"
	CheatThreat     CheatKind = "threat"
	CheatSlots      CheatKind = "slots"
	CheatImbueSlots CheatKind = "imbue_slots"

	CheatMeet    CheatKind = "meet"    // walks you straight into a card on the board, such as a stop or an elite
	CheatGrid    CheatKind = "grid"    // deals one of this level's grids
	CheatRefresh CheatKind = "refresh" // gives back your exertion, ability and charges
	CheatWin     CheatKind = "win"     // ends the fight
)

// Cheat is one change. What it needs depends on what it does.
type Cheat struct {
	Do  CheatKind `json:"do"`
	ID  string    `json:"id,omitempty"`  // of what it gives you
	Num int       `json:"num,omitempty"` // which of your own cards or dice it's for
	To  int       `json:"to,omitempty"`  // how many you'll have, a grid on this level, or a side of a die
}

const mostCheated = 999 // of anything you can count

var (
	errOnlyInFight = errors.New("you can only do that in a fight")
	errNotInFight  = errors.New("you can't do that during a fight")
	errTooStarry   = errors.New("that card can't have that many stars")
	errNoGrid      = errors.New("there's no grid with that number on this level")
	errCannotMeet  = errors.New("you can't walk into that card")
)

type cheating = operation[Run, Cheat]

// Each cheat validates arguments in order. Later checks can safely
// look up the IDs accepted by earlier ones.
func checks(all ...func(*Run, Cheat) error) func(*Run, Cheat) error {
	return func(r *Run, c Cheat) error {
		return checkEach(all, func(check func(*Run, Cheat) error) error { return check(r, c) })
	}
}

func numberCheat(set func(*Run, int)) cheating {
	return cheating{checkCount, func(r *Run, c Cheat) { set(r, c.To) }}
}

var cheats = map[CheatKind]cheating{
	CheatCard:       {checks(exists[CardID]("card"), checkCheatCard), (*Run).cheatCard},
	CheatRemove:     {checks(notFighting, checkOwnCard), (*Run).cheatRemove},
	CheatStars:      {checks(notFighting, checkCheatStars), func(r *Run, c Cheat) { r.change(c.Num, func(card *Card) { card.Upgrades = c.To - 1 }) }},
	CheatImbue:      {checks(notFighting, checkCheatImbue), (*Run).cheatImbue},
	CheatFragment:   {exists[FragmentID]("memory fragment"), func(r *Run, c Cheat) { r.Fragments = append(slices.Clone(r.Fragments), FragmentID(c.ID)) }},
	CheatAura:       {checks(exists[AuraID]("aura"), checkCount), (*Run).cheatAura},
	CheatDeck:       {checks(notFighting, checkCheatDeck), (*Run).cheatDeck},
	CheatDie:        {checks(notFighting, checkCheatDie), (*Run).cheatDie},
	CheatEnchant:    {checks(notFighting, checkCheatEnchant), (*Run).cheatEnchant},
	CheatClass:      {checks(notFighting, exists[ClassID]("class")), func(r *Run, c Cheat) { r.Class = ClassID(c.ID); r.keepHealth() }},
	CheatAdventurer: {checks(notFighting, exists[AdventurerID]("adventurer")), (*Run).cheatAdventurer},

	CheatHealth:     numberCheat(func(r *Run, n int) { r.Health = n; r.keepHealth() }),
	CheatMaxHealth:  numberCheat(func(r *Run, n int) { r.Toughness = max(1, n); r.keepHealth() }),
	CheatMemories:   numberCheat(func(r *Run, n int) { r.Memories = n }),
	CheatThreat:     numberCheat((*Run).cheatThreat),
	CheatSlots:      numberCheat(func(r *Run, n int) { r.Slots = n; r.Worn = slices.Clone(r.Worn[:min(n, len(r.Worn))]) }),
	CheatImbueSlots: numberCheat(func(r *Run, n int) { r.ImbueSlots = n }),

	CheatMeet: {checks(notFighting, exists[DelveCardID]("board card"), checkCheatMeet), (*Run).cheatMeet},
	CheatGrid: {checks(notFighting, checkCheatGrid), func(r *Run, c Cheat) {
		r.delve(func(v *delver) { v.leaveStair(); v.Delve.Round = c.To - 1; v.nextGrid() })
	}},
	CheatRefresh: {fighting, func(r *Run, _ Cheat) { r.Fight.refresh() }},
	CheatWin:     {fighting, func(r *Run, _ Cheat) { r.Fight.Enemies, r.Fight.fallen = nil, nil }},
}

func fighting(r *Run, _ Cheat) error    { return errorIf(r.Between(), errOnlyInFight) }
func notFighting(r *Run, _ Cheat) error { return errorIf(!r.Between(), errNotInFight) }

func (r *Run) canCheat(c *Cheat) error {
	if c == nil {
		return errors.New("that cheat doesn't do anything")
	}
	how, ok := cheats[c.Do]
	if !ok {
		return fmt.Errorf("there's no cheat called %q", c.Do)
	}
	return how.check(r, *c)
}

func checkCount(_ *Run, c Cheat) error {
	return invalidIf(c.To < 0 || c.To > mostCheated, "use a number from 0 to %d", mostCheated)
}

// exists makes sure there's something with that ID.
func exists[ID contentID](what string) func(*Run, Cheat) error {
	return func(r *Run, c Cheat) error {
		return invalidIf(!ID(c.ID).Known(r.Catalog), "there's no %s called %q", what, c.ID)
	}
}

func checkCheatCard(r *Run, c Cheat) error {
	return checkStarsOf(r.Catalog, CardID(c.ID), max(1, c.To))
}

func checkStarsOf(cat *Catalog, id CardID, stars int) error {
	return errorIf(stars < 1 || stars > id.kind(cat).MostStars(), errTooStarry)
}

func checkOwnCard(r *Run, c Cheat) error {
	return errorIf(r.ownCard(c.Num) < 0 && indexOfNum(r.Added, c.Num) < 0, ErrNotYours)
}

func indexOfNum(cards []Card, num int) int {
	return slices.IndexFunc(cards, func(c Card) bool { return c.Num == num })
}

func checkCheatStars(r *Run, c Cheat) error {
	i := r.ownCard(c.Num)
	if i < 0 {
		return ErrNotYours
	}
	return checkStarsOf(r.Catalog, r.Cards[i].ID, c.To)
}

func checkCheatImbue(r *Run, c Cheat) error {
	i, id := r.ownCard(c.Num), FragmentID(c.ID)
	switch {
	case i < 0:
		return ErrNotYours
	case id == "":
		return nil
	case !id.Known(r.Catalog):
		return ErrNoFragment
	case !id.kind(r.Catalog).fitsOn(r.Catalog, r.Cards[i]):
		return ErrWontFit
	}
	return nil
}

func checkCheatDeck(r *Run, c Cheat) error {
	if c.ID == "" {
		return nil
	}
	return exists[ClassID]("class")(r, c)
}

func checkCheatGrid(r *Run, c Cheat) error {
	return errorIf(r.Delve == nil || c.To < 1 || c.To > len(r.Delve.Grids), errNoGrid)
}

func checkCheatMeet(r *Run, c Cheat) error {
	if d := r.Delve; d != nil && d.Stacks != nil {
		if d.Phase != Browsing || !r.Catalog.canRevealStack(d.plan(), d.Level, DelveCardID(c.ID)) {
			return errCannotMeet
		}
	}
	return errorIf(r.Delve == nil || !DelveCardID(c.ID).kind(r.Catalog).CanEnd(), errCannotMeet)
}

// cheatMeet runs the regular encounter rules for the current layout.
func (r *Run) cheatMeet(c Cheat) {
	r.delve(func(v *delver) {
		if v.Delve.Stacks != nil {
			v.testStackRoom(DelveCardID(c.ID))
			return
		}
		v.leaveStair()
		d := v.Delve
		d.Row, d.Stair.Steps, d.Phase = []*DelveCard{v.anchor(DelveCardID(c.ID))}, []StairStep{{Span: 1}}, Walking
		v.walkStair()
	})
}

// cheatCard gives you a card. A second copy of some equipment is a spare, as usual. A card that could
// never be in your own deck, such as Strain, is only there until you deal with it.
func (r *Run) cheatCard(c Cheat) {
	id := CardID(c.ID)
	if id.kind(r.Catalog).Item() && r.piece(id) >= 0 {
		r.Spares = append(slices.Clone(r.Spares), id)
		return
	}
	card := r.newCard(id)
	card.Found, card.Upgrades = true, max(1, c.To)-1
	switch {
	case id.kind(r.Catalog).Item() || id.kind(r.Catalog).yours():
		r.Cards = append(slices.Clone(r.Cards), card)
	case r.Between():
		r.Added = append(slices.Clone(r.Added), card)
	}
	if !r.Between() {
		r.Fight.Hand = append(r.Fight.Hand, card)
	}
}

// cheatRemove also gets rid of any spares, or you'd have some of a piece you don't own.
func (r *Run) cheatRemove(c Cheat) {
	r.Worn = slices.DeleteFunc(slices.Clone(r.Worn), func(num int) bool { return num == c.Num })
	if i := indexOfNum(r.Added, c.Num); i >= 0 {
		r.Added = slices.Delete(slices.Clone(r.Added), i, i+1)
		return
	}
	i := r.ownCard(c.Num)
	id := r.Cards[i].ID
	r.Cards = slices.Delete(slices.Clone(r.Cards), i, i+1)
	r.Spares = slices.DeleteFunc(slices.Clone(r.Spares), func(spare CardID) bool { return spare == id })
}

// change does something to one of your own cards.
func (r *Run) change(num int, do func(*Card)) {
	r.Cards = slices.Clone(r.Cards) // the last fight's copies share it
	do(&r.Cards[r.ownCard(num)])
}

// cheatImbue makes room for the fragment, so you don't need to find a slot first.
func (r *Run) cheatImbue(c Cheat) {
	r.change(c.Num, func(card *Card) { card.Fragment = FragmentID(c.ID) })
	r.ImbueSlots = max(r.ImbueSlots, r.Imbued())
}

// cheatAura lasts for the rest of the run if you get it between fights. With 0, it takes it all away.
func (r *Run) cheatAura(c Cheat) {
	id := AuraID(c.ID)
	switch {
	case !r.Between() && c.To == 0:
		r.Fight.takeGrants(func(g grant) bool { return g.on == You && g.aura == id })
	case !r.Between():
		r.Fight.as(source{name: c.ID}, func() { r.Fight.giveAura(You, id, c.To, Term{}) })
	default:
		r.Lasting = slices.DeleteFunc(slices.Clone(r.Lasting), func(l Lasting) bool { return c.To == 0 && l.Aura == id })
		if c.To > 0 {
			more := ForTheRun(id)
			more.Stacks = c.To
			r.Lasting = append(r.Lasting, more)
		}
	}
	r.keepHealth()
}

// cheatDeck leaves your equipment alone.
func (r *Run) cheatDeck(c Cheat) {
	r.Cards = slices.DeleteFunc(slices.Clone(r.Cards), func(card Card) bool { return !card.kind(r.Catalog).Item() })
	r.Cards = append(r.Cards, r.newCards(ClassID(c.ID).Kind(r.Catalog).Deck)...)
	r.stow()
}

func (r *Run) cheatAdventurer(c Cheat) {
	r.Adventurer = AdventurerID(c.ID)
	r.Slots = max(r.Slots, r.Adventurer.startingSlots(r.Catalog))
	r.keepHealth()
}

// keepHealth stops you having more than you can, or none at all.
func (r *Run) keepHealth() { r.Health = max(1, min(r.Health, r.MaxHealth())) }

// cheatThreat can lower it, which nothing else does. Filling it as you plan a stair only brings the Keeper
// once you set off, the same as in a real game.
func (r *Run) cheatThreat(n int) {
	r.Threat = min(n, FullThreat)
	if r.Delve == nil {
		return
	}
	r.Delve.Seen = min(r.Delve.Seen, r.Threat/ThreatLevel)
	if !r.Between() {
		return // it's noticed as soon as this is done
	}
	r.delve(func(v *delver) {
		v.heedThreat()
		if v.Delve.Phase != Placing {
			v.settle()
		}
	})
}

// leaveStair forgets everything you were in the middle of. You keep the cards you were holding.
func (v *delver) leaveStair() {
	d := v.Delve
	d.Stair = &Stair{Shape: d.Stair.Shape, Echoes: d.Stair.Echoes}
	d.Row, d.Victories, d.Found, d.Visit = nil, nil, nil, nil
	d.At, d.Resume, d.Door = -1, "", false
}

// refresh is as if you hadn't done anything tiring yet.
func (f *Fight) refresh() {
	f.Exertion, f.Locked, f.Winded, f.tooFar = 0, 0, false, false
	f.abilitySpent, f.AbilityUsed, f.UsedAbility, f.UsedItem = 0, false, false, false
	f.Equipped = slices.Clone(f.Equipped)
	for i := range f.Equipped {
		f.Equipped[i].Spent = 0
	}
}
