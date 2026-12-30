package sim

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// Something in a fight can enchant your dice for a while. It never touches the ones you have for the run. It's kept
// beside them, and ends by itself.

// fleetingEnchantment is an enchantment that ends. It's on one of your own dice, so you still have it when you next roll that
// die, or on one that you only have for now.
type fleetingEnchantment struct {
	Enchanted
	own   int // which of yours, from 1
	num   int // or, if that's 0, the number of the die itself
	until int // the last round it works, or 0 for the rest of the fight
}

func (p fleetingEnchantment) over(round int) bool { return p.until > 0 && p.until < round }

// Which dice an effect enchants.
const (
	chosenDie   = "choose"
	paidDice    = "paid"
	lowestDie   = "lowest"
	highestDie  = "highest"
	everyDie    = "all"
	forTheFight = "until the fight ends"
)

var dicePicks = map[string]string{
	chosenDie: "a die you choose", paidDice: "the dice you pay with", lowestDie: "your lowest die", highestDie: "your highest die", everyDie: "all your dice",
}

// DicePicks is every way an effect can say which dice it enchants, for the card editor.
func DicePicks() []string { return []string{chosenDie, paidDice, lowestDie, highestDie, everyDie} }

// yours is your own dice, with everything that's on them now.
func (f *Fight) yours() []OwnDie { return f.yoursIn(f.Round) }

// yoursIn is the same, but in a round that hasn't come yet.
func (f *Fight) yoursIn(round int) []OwnDie {
	own := cloneDice(f.OwnDice)
	for _, p := range f.passing {
		if p.own > 0 && !p.over(round) {
			own[p.own-1].Enchantments = append(own[p.own-1].Enchantments, p.Enchanted)
		}
	}
	return own
}

// enchantDie puts one on a die, whether or not you've rolled it. It's 0 turns for the rest of the fight. This turn
// is the first.
func (f *Fight) enchantDie(d Die, e Enchanted, turns int) {
	p := fleetingEnchantment{Enchanted: e, own: d.own, num: d.Num}
	if turns > 0 {
		p.until = f.Round + turns - 1
	}
	f.passing = append(slices.Clip(f.passing), p)
}

// remade is a die with everything that's on it now, with the same side up.
func (f *Fight) remade(d Die) Die {
	now := OwnDie{Kind: d.Kind}
	if d.own > 0 {
		now = f.yours()[d.own-1]
	}
	again := now.die(f.Catalog)
	again.Num, again.own = d.Num, d.own
	for _, p := range f.passing {
		if p.num == d.Num && p.own == 0 {
			again.enchant(f.Catalog, p.Enchanted)
		}
	}
	again.turn(d.up)
	return again
}

func (f *Fight) remakeDice() {
	f.Dice, f.Kept = project(f.Dice, f.remade), project(f.Kept, f.remade)
}

// wearOff ends whatever was only for the turns before this one.
func (f *Fight) wearOff() {
	f.passing = slices.DeleteFunc(slices.Clone(f.passing), func(p fleetingEnchantment) bool { return p.over(f.Round) })
	f.remakeDice()
}

// pickedDie is the one you chose for something to enchant.
type pickedDie struct{ Die, Side int }

// canEnchant checks the die you chose, which is none if this doesn't ask for one. You can't choose one you're paying
// with. If you have no others, it does nothing, but you can still use it.
func (f *Fight) canEnchant(k CardKind, c pickedDie, paid []int) error {
	if k.enchants == nil || !f.RollsDice() {
		return errorIf(c != pickedDie{}, errArguments)
	}
	if c.Die == 0 {
		return cmp.Or(errorIf(c.Side != 0, errArguments), errorIf(len(f.unpaid(paid)) > 0, ErrChooseDie))
	}
	if !slices.ContainsFunc(f.unpaid(paid), func(d Die) bool { return d.Num == c.Die }) {
		return ErrNoDie
	}
	return errorIf(c.Side < 0 || c.Side > dieSides || c.Side > 0 && !k.enchants.onSide(f.Catalog), ErrNoSide)
}

func (f *Fight) unpaid(paid []int) []Die {
	return slices.DeleteFunc(plainestFirst(f.Dice), func(d Die) bool { return slices.Contains(paid, d.Num) })
}

// onSide is whether it goes on one side of a die.
func (d Deed) onSide(cat *Catalog) bool { return d.OneSide || !d.Enchantment.kind(cat).onDie() }

// Enchanting is what something would put on the die you choose, and whether you choose a side too.
type Enchanting struct {
	Name    string `json:"name"`
	OneSide bool   `json:"oneSide,omitempty"`
}

// Enchants is what a command would put on a die you choose, or nil if there's nothing to choose.
func (f *Fight) Enchants(c Command) *Enchanting {
	k := f.kindFor(c)
	if k.enchants == nil || len(f.Dice) == 0 {
		return nil
	}
	return &Enchanting{k.enchants.Enchantment.kind(f.Catalog).Name, k.enchants.onSide(f.Catalog)}
}

// waysToPick is every different die you could choose, and every side of it if that matters.
func (f *Fight) waysToPick(k CardKind, c Command) []Command {
	if k.enchants == nil || !f.RollsDice() {
		return []Command{c}
	}
	dice := f.unpaid(c.Dice)
	if len(dice) == 0 {
		return []Command{c}
	}
	sides := []int{0}
	if k.enchants.onSide(f.Catalog) {
		sides = []int{1, 2, 3, 4, 5, 6}
	}
	var ways []Command
	for i, d := range dice {
		if !slices.ContainsFunc(dice[:i], d.like) {
			c.Die = d.Num
			ways = append(ways, project(sides, func(side int) Command { c.Side = side; return c })...)
		}
	}
	return ways
}

// suggestDie picks the lowest die you aren't paying with, if something needs one and you haven't chosen.
func (f *Fight) suggestDie(k CardKind, c Command) Command {
	if k.enchants != nil && c.Die == 0 && c.Way != Absorb && f.RollsDice() {
		if dice := f.unpaid(c.Dice); len(dice) > 0 {
			c.Die = slices.MinFunc(dice, func(a, b Die) int { return a.Shows - b.Shows }).Num
		}
	}
	return c
}

// kindFor is the card, item or ability that a command is for.
func (f *Fight) kindFor(c Command) CardKind {
	switch c.Kind {
	case UseAbility:
		return f.who().Active
	case Activate:
		if i := cardIndex(f.Equipped, c.Num); i >= 0 {
			return f.Equipped[i].kind(f.Catalog).Gear.Active
		}
	case PlayCard:
		if i := cardIndex(f.Hand, c.Num); i >= 0 {
			return f.kind(f.Hand[i])
		}
	}
	return CardKind{}
}

// enchants is the effect that needs you to choose a die, if there is one.
func (u use) enchants() *Deed {
	d, ok := find(slices.Concat(u.deeds, u.near.deeds), func(d Deed) bool { return d.Dice == chosenDie })
	if !ok {
		return nil
	}
	return &d
}

// enchanting is what enchant does. Until you've rolled this turn, it waits. There's nothing to pick from
// until then.
func enchanting(f *Fight, _ Subject, _ moment, d Deed, _ int) {
	switch {
	case !f.RollsDice():
	case f.away || f.unrolled:
		f.awaiting = append(slices.Clip(f.awaiting), d)
	default:
		f.enchantNow(d)
	}
}

// rollIsReady is for whatever was waiting for you to roll.
func (f *Fight) rollIsReady() {
	waiting := f.awaiting
	f.awaiting = nil
	for _, d := range waiting {
		f.enchantNow(d)
	}
}

func (f *Fight) enchantNow(d Deed) {
	dice := f.diceFor(d.Dice)
	if len(dice) == 0 {
		return
	}
	for _, die := range dice {
		side, ok := f.sideFor(d, die)
		if ok {
			f.enchantDie(die, Enchanted{d.Enchantment, side}, d.Term.Turns)
		}
	}
	f.remakeDice()
	changed := collect(f.Dice, func(now Die) (Die, bool) {
		return now, slices.ContainsFunc(dice, func(was Die) bool { return was.Num == now.Num })
	})
	f.emit(Event{Kind: DiceEnchanted, Name: d.Enchantment.kind(f.Catalog).Name, Text: dicePicks[d.Dice], Dice: changed, Amount: d.Term.Turns})
}

// sideFor is 0 for the whole die. If it needs a side, a die that you haven't rolled doesn't have one up.
func (f *Fight) sideFor(d Deed, die Die) (side int, ok bool) {
	if !d.onSide(f.Catalog) {
		return 0, true
	}
	side = pick(d.Dice == chosenDie && f.picked.Side > 0, f.picked.Side, die.up)
	return side, side > 0
}

// diceFor finds the dice an effect means.
func (f *Fight) diceFor(which string) []Die {
	switch which {
	case chosenDie:
		return slices.DeleteFunc(slices.Clone(f.Dice), func(d Die) bool { return d.Num != f.picked.Die })
	case paidDice:
		return f.paidWith()
	case everyDie:
		return f.everyDie()
	}
	dice := plainestFirst(f.Dice)
	if len(dice) == 0 {
		return nil
	}
	by := func(a, b Die) int { return a.Shows - b.Shows }
	if which == highestDie {
		by = func(a, b Die) int { return b.Shows - a.Shows }
	}
	return []Die{slices.MinFunc(dice, by)}
}

// everyDie is each one of yours once, even if you've used it or haven't rolled it, and any others you have for now.
func (f *Fight) everyDie() []Die {
	all := slices.DeleteFunc(slices.Concat(f.Dice, f.Kept), func(d Die) bool { return d.own > 0 })
	for i := range f.OwnDice {
		d, rolled := find(f.Dice, func(d Die) bool { return d.own == i+1 })
		if !rolled {
			d = Die{own: i + 1}
		}
		all = append(all, d)
	}
	return all
}

// readEnchanting reads the settings: which dice, how long for, and whether it's on one side.
func (g *given) readEnchanting(d *Deed) {
	o := g.options
	if o == nil {
		o = &definition{L: g.L, fields: g.L.NewTable(), read: map[string]lua.LValueType{}, what: g.name, where: g.where}
	}
	d.Dice, d.Term.Turns, d.OneSide = cmp.Or(o.text("dice"), chosenDie), o.number("turns", 1), o.flag("side")
	g.reject(dicePicks[d.Dice] == "", "%s can't pick dice by %q. Use one of %v", g.name, d.Dice, DicePicks())
	g.reject(d.Term.Turns > 99, "%s can last at most 99 turns", g.name)
}

// fitsDice looks for a way to pick dice that can't work then.
func (d Deed) fitsDice(of owner) error {
	return cmp.Or(
		invalidIf(d.Dice == chosenDie && of != aUse, "%s has to say which dice, because you can't choose one then", d.Do),
		invalidIf(d.Dice == paidDice && of == aMove, "%s can't use the dice you pay with, because you aren't paying for anything then", d.Do))
}

// checkEnchanting makes sure it can go where this puts it.
func checkEnchanting(c *content, d Deed) error {
	k := c.enchantments[d.Enchantment]
	return invalidIf(d.OneSide && !k.onSide(), "%s only goes on the whole die", d.Enchantment)
}

func sayEnchanting(c *content, d Deed) string {
	name := c.enchantments[d.Enchantment].Name
	where := dicePicks[d.Dice]
	if d.OneSide || !c.enchantments[d.Enchantment].onDie() {
		where = pick(d.Dice == chosenDie, "one side of ", "the side that's up on ") + where
	}
	return fmt.Sprintf("put %s on %s%s", name, where, forTurns(d.Term.Turns))
}

func showEnchanting(_ signing, d Deed) []Signs {
	return []Signs{{{Means: SignImbuing}, {Means: SignRolling, Puts: d.Enchantment, Turns: d.Term.Turns}}}
}

// enchantsYou is how an enemy's plan says it.
func enchantsYou(c *content, d Deed) string {
	return "puts" + strings.TrimPrefix(sayEnchanting(c, d), "put")
}

func forTurns(n int) string {
	switch n {
	case 0:
		return " " + forTheFight
	case 1:
		return " this turn"
	}
	return fmt.Sprintf(" for %d turns", n)
}
