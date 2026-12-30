package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// Between fights, you can build your own dice. An offer on the board can put an enchantment on one for the rest of
// the run, or turn it into another kind.

const (
	needsDie = "die"
	opposite = "opposite" // the side that's under the one you choose
)

var (
	ErrWhichDie  = errors.New("choose one of your dice for it")
	ErrDieFull   = errors.New("that die can't have another enchantment")
	ErrNoChange  = errors.New("that wouldn't change this die")
	ErrWhichSide = errors.New("choose a side from 1 to 6 for it")

	errLastDie  = errors.New("you need at least 1 die")
	errMostDice = errors.New("you can't have any more dice")
)

// diePart is one of the changes that an offer makes to a die.
type diePart struct {
	puts    EnchantmentID
	oneSide bool
	below   bool      // on the side opposite the one you choose
	turns   DieKindID // into this kind instead
}

// chosenPart is one of your dice, from 1, and a side of it if that matters.
type chosenPart struct{ Own, Side int }

// holds is how many enchantments you can add. Kinds that don't say are the same as a plain one.
func (cat *Catalog) holds(id DieKindID) int {
	return cmp.Or(id.kind(cat).Holds, PlainDie.kind(cat).Holds)
}

// Room is how many more enchantments you could add.
func (o OwnDie) Room(cat *Catalog) int { return max(0, cat.holds(o.Kind)-len(o.Enchantments)) }

// changed is the die afterwards. side is the one you chose.
func (w diePart) changed(cat *Catalog, o OwnDie, side int) (OwnDie, error) {
	o = o.clone()
	if w.turns != "" {
		same := o.Kind == w.turns
		o.Kind = w.turns
		return o, cmp.Or(errorIf(same, ErrNoChange), errorIf(len(o.Enchantments) > cat.holds(o.Kind), ErrDieFull))
	}
	e := Enchanted{ID: w.puts}
	if w.oneSide {
		e.Side = pick(w.below, dieSides+1-side, side)
	}
	err := cmp.Or(errorIf(o.Room(cat) == 0, ErrDieFull), errorIf(!o.gains(cat, e), ErrNoChange))
	o.Enchantments = append(o.Enchantments, e)
	return o, err
}

// gains is whether an enchantment would change anything. One that does something always adds up, but one that's only
// there for cards to ask for doesn't.
func (o OwnDie) gains(cat *Catalog, e Enchanted) bool {
	k := e.ID.kind(cat)
	if k.helps {
		return true
	}
	before, after := o.die(cat), o.die(cat)
	after.enchant(cat, e)
	for side := 1; side <= dieSides; side++ {
		before.turn(side)
		after.turn(side)
		more := slices.ContainsFunc(after.Working(), func(id EnchantmentID) bool { return !slices.Contains(before.Working(), id) })
		if after.Shows != before.Shows || more && k.Shows == 0 {
			return true
		}
	}
	return false
}

// oneSide is whether you have to choose a side as well as a die.
func (o Offer) oneSide() bool {
	return slices.ContainsFunc(o.does, func(r rowDeed) bool { return r.die.oneSide })
}

// Sides is every side you could choose, or only 0 if it's for the whole die.
func (o Offer) Sides() []int {
	if o.oneSide() {
		return []int{1, 2, 3, 4, 5, 6}
	}
	return []int{0}
}

// Changes is what an offer would do to one of your dice. Everything in it has to work, or none of it can.
func (o Offer) Changes(cat *Catalog, own []OwnDie, c Command) (OwnDie, error) {
	return o.changes(cat, own, chosenPart{c.Die, c.Side})
}

func (o Offer) changes(cat *Catalog, own []OwnDie, c chosenPart) (OwnDie, error) {
	switch {
	case c.Own < 1 || c.Own > len(own):
		return OwnDie{}, ErrWhichDie
	case o.oneSide() && (c.Side < 1 || c.Side > dieSides):
		return OwnDie{}, ErrWhichSide
	case !o.oneSide() && c.Side != 0:
		return OwnDie{}, errArguments
	}
	die := own[c.Own-1]
	err := checkEach(o.does, func(r rowDeed) (err error) {
		if r.needs == needsDie {
			die, err = r.die.changed(cat, die, c.Side)
		}
		return err
	})
	return die, err
}

// suitsDie checks the die you chose, which is none if this isn't for one.
func (o Offer) suitsDie(p *Person, c chosenPart) error {
	if o.Needs() != needsDie {
		return errorIf(c != chosenPart{}, errArguments)
	}
	_, err := o.changes(p.Catalog, p.OwnDice, c)
	return err
}

func (v *delver) buildDie(m passing) {
	at := m.chose.Die.Own - 1
	was := v.OwnDice[at]
	now, err := m.die.changed(v.Catalog, was, m.chose.Die.Side)
	if err != nil {
		return // it was checked before you paid
	}
	v.OwnDice = cloneDice(v.OwnDice) // the last fight's copies share it
	v.OwnDice[at] = now
	e := Event{Kind: DieImproved, Name: was.Kind.kind(v.Catalog).Name}
	if m.die.turns != "" {
		e.Kind, e.Text = DieSwapped, now.Kind.kind(v.Catalog).Name
	} else {
		e.Text = m.die.puts.kind(v.Catalog).Name
	}
	v.emit(e)
}

// waysToBuild is every different die it could be for, with each side if you choose one.
func (p *Person) waysToBuild(c Command, o Offer) []Command {
	var all []Command
	for i, own := range p.OwnDice {
		if !slices.ContainsFunc(p.OwnDice[:i], own.same) {
			c.Die = i + 1
			all = append(all, project(o.Sides(), func(side int) Command { c.Side = side; return c })...)
		}
	}
	return all
}

// says is what happens to the die, in the middle of a sentence.
func (w diePart) says(cat *Catalog) string {
	if w.turns != "" {
		k := w.turns.kind(cat)
		return fmt.Sprintf("turn a die you choose into %s, which has %s. It keeps the enchantments you added", article(k.Name), k.numbers())
	}
	e := w.puts.kind(cat)
	where := pick(w.below, "the opposite side", pick(w.oneSide, "a side you choose", "a die you choose"))
	text := fmt.Sprintf("put %s on %s", e.Name, where)
	if does := e.Words(cat); does != "" {
		text += " (" + does + ")"
	}
	return text
}

func (w diePart) signs(cat *Catalog) Signs {
	if w.turns != "" {
		return Signs{{Means: SignSwapping}, {Means: SignRolling}}
	}
	return Signs{{Means: cmp.Or(w.puts.kind(cat).Symbol, SignImbuing)}, {Means: SignRolling, Puts: w.puts}}
}

// numbers is what's on its sides, from the lowest, such as "3 sides that show 1 and 3 that show 6".
func (k DieKind) numbers() string {
	var parts []string
	for n := 1; n <= dieSides; n++ {
		count := 0
		for _, each := range k.Numbers {
			count += pick(each == n, 1, 0)
		}
		if count > 0 {
			parts = append(parts, fmt.Sprintf("%d on %s", n, plural("side")(count)))
		}
	}
	return together(parts)
}

// diePart reads enchant("weighted", { side = true }), and swap_die("loaded_die").
func (g *given) diePart(swaps bool) diePart {
	if swaps {
		return diePart{turns: DieKindID(g.id("a kind of die"))}
	}
	w := diePart{puts: EnchantmentID(g.id("an enchantment"))}
	if !g.more() {
		return w
	}
	t, ok := g.next().(*lua.LTable)
	g.reject(!ok, "%s takes its settings in a list, such as { side = true }", g.name)
	t.ForEach(func(k, v lua.LValue) {
		on, isFlag := v.(lua.LBool)
		g.reject(!isFlag || k.String() != "side" && k.String() != opposite, "on the board, %s can only have side = true or opposite = true", g.name)
		w.below = w.below || k.String() == opposite && bool(on)
		w.oneSide = w.oneSide || bool(on)
	})
	return w
}

// checkDiePart makes sure that what it names is there, and can go where it says.
func (in *interpreter) checkDiePart(d *definition, r *rowDeed) {
	if r.needs != needsDie {
		return
	}
	if r.die.turns != "" {
		_, ok := in.dieKinds[r.die.turns]
		d.reject(!ok, "there's no die called %q", r.die.turns)
		return
	}
	e, ok := in.enchantments[r.die.puts]
	d.reject(!ok, "there's no enchantment called %q", r.die.puts)
	r.die.oneSide = r.die.oneSide || !e.onDie()
	d.reject(r.die.oneSide && !e.onSide(), "%s only goes on the whole die", e.ID)
}

// These are for the test menu, which doesn't mind how many are on a die already.

func (r *Run) checkOwnDie(num int) error { return errorIf(num < 1 || num > len(r.OwnDice), ErrNoDie) }

func checkCheatDie(r *Run, c Cheat) error {
	switch {
	case c.ID == "":
		return cmp.Or(r.checkOwnDie(c.Num), errorIf(len(r.OwnDice) == 1, errLastDie))
	case c.Num == 0:
		return cmp.Or(exists[DieKindID]("die")(r, c), errorIf(len(r.OwnDice) >= mostDice, errMostDice))
	}
	return cmp.Or(exists[DieKindID]("die")(r, c), r.checkOwnDie(c.Num))
}

func (r *Run) cheatDie(c Cheat) {
	r.OwnDice = cloneDice(r.OwnDice) // the last fight's copies share it
	switch {
	case c.ID == "":
		r.OwnDice = slices.Delete(r.OwnDice, c.Num-1, c.Num)
	case c.Num == 0:
		r.OwnDice = append(r.OwnDice, OwnDie{Kind: DieKindID(c.ID)})
	default:
		r.OwnDice[c.Num-1].Kind = DieKindID(c.ID)
	}
}

func checkCheatEnchant(r *Run, c Cheat) error {
	if err := r.checkOwnDie(c.Num); err != nil || c.ID == "" {
		return err
	}
	return Enchanted{EnchantmentID(c.ID), c.To}.check(r.Catalog)
}

func (r *Run) cheatEnchant(c Cheat) {
	r.OwnDice = cloneDice(r.OwnDice) // the last fight's copies share it
	d := &r.OwnDice[c.Num-1]
	if c.ID == "" {
		d.Enchantments = nil
		return
	}
	d.Enchantments = append(d.Enchantments, Enchanted{EnchantmentID(c.ID), c.To})
}
