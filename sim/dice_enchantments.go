package sim

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// EnchantmentID names an enchantment.
type EnchantmentID string

// Enchantment is something that's been added to a die. What it does is an aura with the same ID, which you only have
// while you use a card with that die, or while something's happening to the die itself.
type Enchantment struct {
	ID     EnchantmentID
	Name   string
	Text   string // what the aura does
	Bad    bool
	Symbol string                  // the sign that marks it on a die, or nothing for its first letter
	GoesOn string                  // the whole die, one side, or either
	Shows  int                     // what the side it's on shows now, or 0 to leave it alone
	Sides  [dieSides]EnchantmentID // others that it puts on each side

	helps bool // it has an aura
	debug bool
}

// Where an enchantment can go.
const (
	onWholeDie = "die"
	onOneSide  = "side"
	onEither   = "either"
)

func (id EnchantmentID) kind(cat *Catalog) Enchantment {
	return lookup(cat.enchantments, id, "enchantment")
}

// Known says whether there's an enchantment with this ID.
func (id EnchantmentID) Known(cat *Catalog) bool { _, ok := cat.enchantments[id]; return ok }

func (e Enchantment) onDie() bool  { return e.GoesOn != onOneSide }
func (e Enchantment) onSide() bool { return e.GoesOn != onWholeDie }

// Enchantment is what one is.
func (cat *Catalog) Enchantment(id EnchantmentID) Enchantment { return id.kind(cat) }

// Enchantments is every one, in order. Those for testing are only for debug.
func (cat *Catalog) Enchantments(debug bool) []Enchantment {
	return collect(every(cat.enchantments), func(id EnchantmentID) (Enchantment, bool) {
		e := cat.enchantments[id]
		return e, e.debug == debug
	})
}

// Words is what it does, including how it changes the sides themselves.
func (e Enchantment) Words(cat *Catalog) string {
	var does []string
	if e.Shows > 0 {
		does = append(does, fmt.Sprintf("this side shows %d", e.Shows))
	}
	for i, id := range e.Sides {
		if id != "" && !slices.Contains(e.Sides[:i], id) {
			does = append(does, id.kind(cat).Name+" goes on "+e.sidesWith(id))
		}
	}
	if e.Text != "" {
		does = append(does, e.Text)
	}
	return strings.Join(does, ", and ")
}

func (e Enchantment) sidesWith(id EnchantmentID) string {
	var on []string
	for i, other := range e.Sides {
		if other == id {
			on = append(on, strconv.Itoa(i+1))
		}
	}
	return pick(len(on) == 1, "side ", "sides ") + strings.Join(on, " and ")
}

// spreads is whether all it does is put others on the sides, so it isn't worth a mention of its own.
func (e Enchantment) spreads() bool { return !e.helps && e.Sides != [dieSides]EnchantmentID{} }

// Check makes sure it can go there.
func (e Enchanted) Check(cat *Catalog) error { return e.check(cat) }

func (e Enchanted) check(cat *Catalog) error {
	if !e.ID.Known(cat) {
		return fmt.Errorf("there's no enchantment called %q", e.ID)
	}
	k := e.ID.kind(cat)
	switch {
	case e.Side < 0 || e.Side > dieSides:
		return fmt.Errorf("a die has sides from 1 to %d, not %d", dieSides, e.Side)
	case e.Side == 0 && !k.onDie():
		return fmt.Errorf("%s only goes on one side", e.ID)
	}
	return invalidIf(e.Side > 0 && !k.onSide(), "%s only goes on the whole die", e.ID)
}

// readEnchantment reads one the way a memory fragment is read, but some of its moments are about the die.
func (in *interpreter) readEnchantment(d *definition) Enchantment {
	e := Enchantment{ID: EnchantmentID(d.id), Name: d.text("name"), Bad: d.flag("bad"), Symbol: d.text("symbol"), debug: d.debug, GoesOn: d.text("goes_on"), Shows: d.number("shows", 1)}
	if !d.has("goes_on") {
		e.GoesOn = onWholeDie
	}
	d.reject(!slices.Contains([]string{onWholeDie, onOneSide, onEither}, e.GoesOn), "goes_on should be \"die\", \"side\" or \"either\"")
	d.reject(e.Symbol != "" && !slices.Contains(meanings, e.Symbol), "there's no sign called %q for its symbol", e.Symbol)
	d.reject(e.Shows > dieSides, "shows should be from 1 to %d", dieSides)
	d.reject(e.Shows > 0 && e.GoesOn != onOneSide, "shows changes one side, so it needs goes_on = \"side\"")
	d.reject(slices.Contains(costWords, d.id), "%q already means something in a cost", d.id)
	in.readSpread(d, &e)

	a := in.passive(d, d, e.Name)
	if e.helps = a.parts != nil; e.helps {
		checkUsable(d, a, dieMoments...)
		d.reject(slices.ContainsFunc(a.parts, func(p part) bool { return p.cheaper != 0 || p.asks[beforeCost] != nil }), "can't change what a card costs, because the cost decides which dice you can use")
		a.die, a.MaxStacks = true, 99 // like equipment, each one counts by itself
		in.auras[a.ID] = a
	}
	e.Text = a.Text
	return e
}

// readSpread reads which others it puts on the sides. They can be written later, so check looks for them.
func (in *interpreter) readSpread(d *definition, e *Enchantment) {
	names := d.sides("sides")
	if names == nil {
		return
	}
	d.reject(len(names) != dieSides, "sides should be a list of %d enchantments, with one for each side. Use false for a side with nothing", dieSides)
	d.reject(e.GoesOn != onWholeDie, "sides needs it to go on the whole die")
	for i, v := range names {
		id, named := v.(lua.LString)
		d.reject(!named && v != lua.LFalse, "sides should be the IDs of enchantments, or false")
		e.Sides[i] = EnchantmentID(id)
	}
}

// checkEnchantment makes sure that what it puts on a side can go there, and doesn't put out any more.
func (in *interpreter) checkEnchantment(e Enchantment) error {
	return checkEach(unlessNone(e.Sides[:]), func(id EnchantmentID) error {
		other, known := in.enchantments[id]
		if !known {
			return fmt.Errorf("there's no enchantment called %q", id)
		}
		return invalidIf(!other.onSide(), "sides: %s only goes on the whole die", id)
	})
}

// enchant adds one to a die, and any that it brings with it. The last one to change a side's number wins.
func (d *Die) enchant(cat *Catalog, e Enchanted) {
	k := e.ID.kind(cat)
	if len(d.On) == mostOnDie {
		return // nothing could need more, and each has to have a number of its own
	}
	d.On = append(slices.Clip(d.On), e)
	if k.Shows > 0 {
		d.numbers[e.Side-1] = k.Shows
	}
	for i, id := range k.Sides {
		if id != "" {
			d.enchant(cat, Enchanted{id, i + 1})
		}
	}
	d.Shows = d.number(d.up)
}

// working is whether an enchantment does anything now. One on a side only does while that side's up.
func (d Die) working(e Enchanted) bool { return e.Side == 0 || e.Side == d.up }

// Working is every enchantment that does something now.
func (d Die) Working() []EnchantmentID {
	return collect(d.On, func(e Enchanted) (EnchantmentID, bool) { return e.ID, d.working(e) })
}

// Names is what to call everything that's working. It leaves out any that are only there to put others on the sides.
func (d Die) Names(cat *Catalog) []string {
	return collect(d.Working(), func(id EnchantmentID) (string, bool) {
		k := id.kind(cat)
		return k.Name, !k.spreads()
	})
}

// Notes is every enchantment on your dice that does something, whichever side is up.
func (f *Fight) Notes() []EnchantmentNote {
	var notes []EnchantmentNote
	for _, o := range slices.Concat(project(f.yours(), func(o OwnDie) Die { return o.die(f.Catalog) }), f.Dice, f.Kept) {
		for _, e := range o.On {
			k := e.ID.kind(f.Catalog)
			n := EnchantmentNote{k.ID, k.Name, k.Words(f.Catalog)}
			if n.Text != "" && !k.spreads() && !slices.Contains(notes, n) {
				notes = append(notes, n)
			}
		}
	}
	return notes
}

// EnchantmentNote says what one does.
type EnchantmentNote struct {
	ID   EnchantmentID `json:"id"`
	Name string        `json:"name"`
	Text string        `json:"text"`
}

// says is what it shows, and what's working on it.
func (d Die) says(cat *Catalog) string { return Face{Shows: d.Shows}.with(d.Names(cat)) }

func (f Face) with(names []string) string {
	if len(names) == 0 {
		return fmt.Sprint(f.Shows)
	}
	return fmt.Sprintf("%d (%s)", f.Shows, strings.Join(names, ", "))
}

// mostOnDie keeps the copies on different dice apart, when they're numbered.
const mostOnDie = 100

// grants is what a die gives you while you use a card with it, or while something happens to it. Each has a number of
// its own, in the same way as something you're wearing. It's below 0, so it can't be a piece of equipment.
func (d Die) grants(cat *Catalog, using int) []grant {
	var all []grant
	for i, e := range d.On {
		if d.working(e) && e.ID.kind(cat).helps {
			from := source{name: string(e.ID), using: using, worn: -(d.Num*mostOnDie + i)}
			all = append(all, grant{on: You, aura: AuraID(e.ID), from: from, stacks: 1})
		}
	}
	return all
}

// aboutAnother is whether a moment is to do with a die, but not the one that this enchantment is on.
func (s reactionStep) aboutAnother(m moment) bool {
	return s.aura.die && m.die != 0 && m.die != -s.worn/mostOnDie
}

// dieDoes is something happening to one die. Its enchantments can react, and so can anything else you have.
func (f *Fight) dieDoes(when When, d Die) {
	f.lending(d.grants(f.Catalog, 0), func() { f.happens(You, when, moment{die: d.Num, size: d.Shows}) })
}

func (f *Fight) diceDo(when When, dice []Die) {
	for _, d := range dice {
		f.dieDoes(when, d)
	}
}

// onDice is whether an enchantment can use it. The cost of a card decides which dice you can use, so none can change that.
func (w When) onDice(whileUsed bool) bool {
	return whileUsed && w != beforeCost || slices.Contains(dieMoments, w)
}

// foreseeRoll is what you can know about your next roll. A die can do the same whichever side comes up, such as hurt you.
// If it would matter which one does, nobody can say how the turn goes from there.
func (f *Fight) foreseeRoll() {
	if !f.rollMatters() {
		return
	}
	var first *Fight
	for side := 1; side <= dieSides; side++ {
		g := f.prediction()
		g.enter(StartingTurn)
		g.rollAll(side)
		if first == nil {
			first = g
		} else if !first.wentLike(g) {
			f.uncertain = true
			return
		}
	}
	f.rollAll(1)
}

// rollAll rolls the same side of every die, to see what comes of it.
func (f *Fight) rollAll(side int) {
	f.supposed = side
	f.rollDice()
	f.supposed = 0
	f.settle()
}

// rollMatters is whether anything could happen because of what you roll next, whichever sides come up.
func (f *Fight) rollMatters() bool {
	if !f.RollsDice() {
		return false
	}
	listeners := f.Catalog.listeners[onDieRolled]
	if len(listeners) == 0 {
		return false
	}
	reacts := func(id AuraID) bool { return len(listeners[id]) > 0 }
	if len(f.awaiting) > 0 || slices.ContainsFunc(f.activeAuras(You), reacts) {
		return true
	}
	return slices.ContainsFunc(f.upcoming(f.yours(), diceBetween(f.coming+f.later), f.Dice), func(d upcomingDie) bool {
		return slices.ContainsFunc(d.die(f.Catalog).On, func(e Enchanted) bool { return reacts(AuraID(e.ID)) })
	})
}

// wentLike is whether two copies of a fight have come to the same thing, for everyone in it.
func (f *Fight) wentLike(g *Fight) bool {
	return f.Outcome == g.Outcome && f.vitals() == g.vitals() && f.Threat == g.Threat &&
		slices.EqualFunc(f.Enemies, g.Enemies, func(a, b Enemy) bool { return a.num == b.num && a.Health == b.Health && a.At == b.At })
}

// rolled is for dice you've just rolled. A preview made up what they show, so it can't say what would come of that,
// unless it's supposing that they show something.
func (f *Fight) rolled(dice []Die) {
	if !f.forecasting || f.supposed > 0 {
		f.diceDo(onDieRolled, dice)
		return
	}
	for _, d := range dice {
		f.lending(d.grants(f.Catalog, 0), func() { f.uncertain = f.uncertain || len(f.reactions(You, onDieRolled)) > 0 })
	}
}

// paidWith is the dice on the card you're using, and any you charged it with before.
func (f *Fight) paidWith() []Die { return f.onCards[f.paying] }

// DieShows is what those add up to.
func (f *Fight) DieShows() int { return sumOf(f.paidWith(), func(d Die) int { return d.Shows }) }

// PaidWith is whether an enchantment is working on any of them.
func (f *Fight) PaidWith(id EnchantmentID) bool {
	return slices.ContainsFunc(f.paidWith(), func(d Die) bool { return slices.Contains(d.Working(), id) })
}

// PayingWith is a copy of the fight where some dice are on a card already, to see what the card says.
func (f *Fight) PayingWith(card int, nums []int) *Fight {
	g := f.prediction()
	g.putOn(card, nums)
	return g
}

// putOn moves some dice from your tray to a card, which keeps them until you've played it.
func (f *Fight) putOn(card int, nums []int) []Die {
	dice, _ := f.chosenDice(nums)
	f.spendDice(nums)
	if len(dice) > 0 {
		if f.onCards == nil {
			f.onCards = map[int][]Die{}
		}
		f.onCards[card] = slices.Concat(f.onCards[card], dice)
	}
	return dice
}
