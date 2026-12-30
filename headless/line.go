package headless

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"knifedrop/sim"
)

// Line is one line of a file: a setup or run, a command, or a check on its own.
// Any of them can also carry an Expect, which is checked afterwards.
type Line struct {
	Stack    int            `json:"stack,omitempty"`  // play a top card, or aim the named tool at this pile
	Pass     int            `json:"pass,omitempty"`   // discard this pile's top service
	Source   int            `json:"source,omitempty"` // recorded top copy, inferred for typed commands
	Tool     string         `json:"tool,omitempty"`
	Leave    bool           `json:"leave,omitempty"`
	Keeper   bool           `json:"keeper,omitempty"`
	Select   int            `json:"select,omitempty"`
	Swap     CardRef        `json:"swap,omitempty"`
	Force    CardRef        `json:"force,omitempty"`
	Undo     bool           `json:"undo,omitempty"`
	Commit   bool           `json:"commit,omitempty"`
	Note     string         `json:"note,omitempty"`
	Setup    *Setup         `json:"setup,omitempty"`  // one fight, set up exactly
	Run      *RunSetup      `json:"run,omitempty"`    // a whole run, set up exactly
	Start    *StartSetup    `json:"start,omitempty"`  // a real run, by name
	Load     *sim.Save      `json:"load,omitempty"`   // a run that was already going
	Reload   bool           `json:"reload,omitempty"` // save the run, stop, and carry on from the save
	Play     CardRef        `json:"play,omitempty"`   // with its number, if there's another that isn't quite the same
	At       *sim.Rank      `json:"at,omitempty"`     // can be left out if there's only one enemy
	Clear    CardRef        `json:"clear,omitempty"`
	Charge   CardRef        `json:"charge,omitempty"`  // with "dice"
	Dice     []sim.DieRef   `json:"dice,omitempty"`    // the ones you're using, by what they show. If you leave them out, a card takes the lowest that work
	To       int            `json:"to,omitempty"`      // with "ability", what to raise a die to. With "borrow", which of your own dice, from 1
	Side     int            `json:"side,omitempty"`    // which side to turn a die to, if a few have that number, or which to enchant
	OwnDie   int            `json:"own_die,omitempty"` // for what a stop offers you, which of your dice it's for, from 1
	Die      *sim.DieRef    `json:"die,omitempty"`     // the one to enchant, if something lets you choose. If you leave it out, it's the lowest you aren't using
	Borrow   bool           `json:"borrow,omitempty"`  // a die from your next turn
	Discard  []CardRef      `json:"discard,omitempty"` // the cards given up to clear one
	Redraw   []CardRef      `json:"redraw,omitempty"`  // from your hand, once a fight
	End      bool           `json:"end,omitempty"`
	Activate CardRef        `json:"activate,omitempty"` // an item, with its number if there are two the same
	Ability  bool           `json:"ability,omitempty"`
	Choose   sim.Way        `json:"choose,omitempty"` // for a card that gives you a choice
	Find     []CardRef      `json:"find,omitempty"`   // which cards to find with it
	Take     string         `json:"take,omitempty"`   // what a stop offers you, by name
	On       CardRef        `json:"on,omitempty"`     // which of your cards that's for
	Copy     sim.FragmentID `json:"copy,omitempty"`   // or which memory fragment
	Reroll   bool           `json:"reroll,omitempty"` // the memory fragments you're choosing from
	Move     CardRef        `json:"move,omitempty"`   // something you've put in the line, with "at" for where to. It needs its number if there are two the same
	In       int            `json:"in,omitempty"`     // a place on the board, from 1
	Equip    CardRef        `json:"equip,omitempty"`
	Unequip  CardRef        `json:"unequip,omitempty"`
	Merge    CardRef        `json:"merge,omitempty"` // spares into a piece of equipment
	Give     []sim.CardID   `json:"give,omitempty"`  // with "take", spares to swap for it instead of paying
	Pick     CardRef        `json:"pick,omitempty"`  // a card or memory fragment you've been offered, or "none"
	Walk     bool           `json:"walk,omitempty"`  // to the next card on the board
	Imbue    sim.FragmentID `json:"imbue,omitempty"` // a memory fragment, with "into"
	Into     CardRef        `json:"into,omitempty"`  // one of your own cards
	Cheat    *Cheat         `json:"cheat,omitempty"` // for testing, and never part of a real game
	Fails    string         `json:"fails,omitempty"` // the command must be refused, for this reason
	Expect   *Expect        `json:"expect,omitempty"`
}

// Parse checks the syntax of one line. Resolving its IDs waits until we know the run.
func Parse(b []byte) (Line, error) {
	var l Line
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields() // so a misspelled check can't pass quietly
	if err := d.Decode(&l); err != nil {
		return l, err
	}
	if _, err := d.Token(); err != io.EOF {
		return l, errors.New("there should be one JSON object on each line")
	}
	return l, l.check()
}

// check makes sure that everything on the line goes together.
func (l Line) check() error {
	switch {
	case l.starts()+l.commands() > 1:
		return errors.New("a line can only have one setup or command")
	case l.Fails != "" && !l.IsCommand():
		return errors.New(`"fails" only goes with a command`)
	}
	if err := l.checkArguments(); err != nil {
		return err
	}
	if err := l.checkStack(); err != nil {
		return err
	}
	if l.Expect != nil {
		return l.Expect.validate()
	}
	return nil
}

// checkArguments rejects modifiers that would otherwise be silently ignored.
func (l Line) checkArguments() error {
	switch {
	case l.Choose != "" && l.Play == "" && l.Activate == "":
		return errors.New(`"choose" needs "play" or "activate"`)
	case l.Find != nil && l.Choose != sim.Find:
		return errors.New(`"find" needs "choose":"find"`)
	case l.At != nil && l.Play == "" && l.Activate == "" && l.Move == "" && !l.Ability:
		return errors.New(`"at" only goes with "play", "activate", "move" or "ability"`)
	case l.Move != "" && l.At == nil:
		return errors.New(`"move" needs "at"`)
	case (count(l.Swap != "", l.Force != "") == 0) != (l.In == 0):
		return errors.New(`"swap" or "force" and "in" go together`)
	case (l.Imbue == "") != (l.Into == ""):
		return errors.New(`"imbue" and "into" go together`)
	case count(l.On != "", l.Copy != "", l.Give != nil) > 0 && l.Take == "":
		return errors.New(`"on", "copy" and "give" only go with "take"`)
	case l.Discard != nil && l.Clear == "":
		return errors.New(`"discard" only goes with "clear"`)
	}
	return l.checkDice()
}

func (l Line) checkDice() error {
	switch {
	case l.Dice != nil && l.Play == "" && l.Charge == "" && !l.Ability:
		return errors.New(`"dice" only goes with "play", "charge" or "ability"`)
	case l.To != 0 && !l.Ability && !l.Borrow:
		return errors.New(`"to" only goes with "ability" or "borrow"`)
	case l.OwnDie != 0 && l.Take == "":
		return errors.New(`"own_die" only goes with "take"`)
	case l.Side != 0 && l.OwnDie == 0 && !l.usesOne():
		return errors.New(`"side" only goes with "play", "activate", "ability" or "own_die"`)
	case l.Die != nil && !l.usesOne():
		return errors.New(`"die" only goes with "play", "activate" or "ability"`)
	}
	return nil
}

func (l Line) usesOne() bool { return l.Ability || l.Play != "" || l.Activate != "" }

func (l Line) starts() int { return count(l.Setup != nil, l.Run != nil, l.Start != nil, l.Load != nil) }

func (l Line) IsCommand() bool { return l.commands() > 0 }

func (l Line) commands() int {
	return count(l.Imbue != "", l.Equip != "", l.Unequip != "", l.Merge != "", l.Play != "", l.Clear != "", l.Activate != "",
		l.Stack != 0, l.Pass != 0, l.Leave, l.Keeper,
		l.Charge != "", l.Borrow, l.Ability, l.End, len(l.Redraw) > 0, l.Take != "", l.Reroll, l.Move != "", l.Reload,
		l.Pick != "", l.Walk, l.Select != 0, l.Swap != "", l.Force != "", l.Undo, l.Commit, l.Cheat != nil)
}

func count(set ...bool) int {
	n := 0
	for _, s := range set {
		if s {
			n++
		}
	}
	return n
}

// Command finds what a line means right now. It doesn't check if it's allowed.
// Terminal input constructs Lines directly, bypassing the JSON decoder.
func (l Line) Command(r *sim.Run) (sim.Command, error) {
	if err := l.check(); err != nil {
		return sim.Command{}, err
	}
	if !l.IsCommand() || l.Reload {
		return sim.Command{}, errors.New("that isn't something you can do")
	}
	return l.resolve(r)
}

// resolve translates validated references while the cards are still in place.
func (l Line) resolve(r *sim.Run) (sim.Command, error) {
	f := r.Fight
	switch {
	case l.Stack != 0, l.Pass != 0, l.Leave, l.Keeper:
		return l.stackMove(r)
	case l.Cheat != nil:
		return l.cheat(r)
	case l.Equip != "", l.Unequip != "", l.Merge != "":
		return l.loadout(r)
	case l.Select != 0, l.Swap != "", l.Force != "", l.Undo, l.Commit, l.Pick != "", l.Walk:
		return l.delve(r)
	case l.Imbue != "":
		return l.imbue(r)
	case l.Move != "":
		return l.shift(f)
	case l.Take != "":
		return l.take(r)
	case l.Reroll:
		return sim.Command{Kind: sim.Reroll}, nil
	case l.Ability:
		return l.ability(f)
	case l.Borrow:
		return sim.Command{Kind: sim.Borrow, To: l.To}, nil
	case l.Charge != "":
		return l.charge(f)
	case l.End:
		return sim.Command{Kind: sim.EndTurn}, nil
	case len(l.Redraw) > 0:
		nums, err := toGiveUp(f, nil, l.Redraw)
		return sim.Command{Kind: sim.Redraw, Discard: nums}, err
	case l.Clear != "":
		return l.clear(f)
	case l.Activate != "":
		return l.activate(r)
	}
	at, err := l.Play.in(f.Catalog, "hand", f.Hand)
	if err != nil {
		return sim.Command{}, err
	}
	c, err := l.aim(f, sim.PlayCard, f.Hand[at])
	if err != nil {
		return c, err
	}
	if c.Dice, err = f.FindDice(l.Dice); err != nil {
		return c, err
	}
	return l.enchanting(f, c)
}

// enchanting finds the die you chose. It can't be one that you're paying with, so a card's payment comes first.
func (l Line) enchanting(f *sim.Fight, c sim.Command) (sim.Command, error) {
	c.Side = l.Side
	if l.Die == nil {
		return f.Suggest(c), nil
	}
	c = f.SuggestPayment(c)
	var err error
	c.Die, err = f.FindUnpaid(c.Dice, *l.Die)
	return c, err
}

func (l Line) charge(f *sim.Fight) (sim.Command, error) {
	at, err := l.Charge.in(f.Catalog, "hand", f.Hand)
	if err != nil {
		return sim.Command{}, err
	}
	dice, err := f.FindDice(l.Dice)
	return sim.Command{Kind: sim.Charge, Num: f.Hand[at].Num, Dice: dice}, err
}

// Use a short name only when it uniquely identifies this copy.
func nameInHand(f *sim.Fight, card sim.Card) CardRef {
	if slices.ContainsFunc(f.Hand, func(c sim.Card) bool { return c.ID == card.ID && c.Num != card.Num }) {
		return numbered(card.ID, card.Num)
	}
	return CardRef(card.ID)
}

func (l Line) activate(r *sim.Run) (sim.Command, error) {
	if r.Between() {
		return sim.Command{}, errors.New(`equipment can only be activated in combat`)
	}
	at, err := l.Activate.in(r.Catalog, "equipment", r.Fight.Equipped)
	if err != nil {
		return sim.Command{}, err
	}
	c, err := l.aim(r.Fight, sim.Activate, r.Fight.Equipped[at])
	if err != nil {
		return c, err
	}
	return l.enchanting(r.Fight, c)
}

func (l Line) clear(f *sim.Fight) (sim.Command, error) {
	at, err := l.Clear.in(f.Catalog, "hand", f.Hand)
	if err != nil {
		return sim.Command{}, err
	}
	discard, err := toGiveUp(f, []int{at}, l.Discard)
	return sim.Command{Kind: sim.ClearCard, Num: f.Hand[at].Num, Discard: discard}, err
}

// toGiveUp finds the numbers of cards to discard or redraw, leaving out some you're already using. If there are
// two copies and only one can be discarded, it's that one.
func toGiveUp(f *sim.Fight, used []int, cards []CardRef) ([]int, error) {
	hand := f.Hand
	spoken := slices.Concat(used, notSpare(f))
	var found, nums []int
	for _, ref := range cards {
		at, err := ref.notIn(f.Catalog, slices.Concat(spoken, found), hand)
		if at < 0 && err == nil { // the rules say why, if you're holding one
			at, err = ref.notIn(f.Catalog, found, hand)
		}
		switch {
		case err != nil:
			return nil, err
		case at < 0:
			return nil, fmt.Errorf("%s isn't in your hand: %v", ref, hand)
		}
		found, nums = append(found, at), append(nums, hand[at].Num)
	}
	return nums, nil
}

func notSpare(f *sim.Fight) []int {
	var all []int
	for i, card := range f.Hand {
		if !card.Spare(f.Catalog) {
			all = append(all, i)
		}
	}
	return all
}

// notIn finds a copy in a pile, excluding cards already in use, or returns -1.
func (ref CardRef) notIn(cat *sim.Catalog, used []int, hand []sim.Card) (int, error) {
	name, num, exact, err := ref.parts()
	switch {
	case err != nil:
		return -1, err
	case !sim.CardID(name).Known(cat):
		return -1, fmt.Errorf("there's no card called %q", name)
	case !exact:
		return another(cat, hand, sim.CardID(name), used), nil
	}
	i := slices.IndexFunc(hand, func(c sim.Card) bool { return string(c.ID) == name && c.Num == num })
	if slices.Contains(used, i) {
		return -1, nil
	}
	return i, nil
}

// shift finds what you're moving in the line.
func (l Line) shift(f *sim.Fight) (sim.Command, error) {
	name, num, exact, err := l.Move.parts()
	if err != nil {
		return sim.Command{}, err
	}
	i := slices.IndexFunc(f.Placed, func(p sim.Placed) bool { return string(p.Card) == name && (!exact || p.Num == num) })
	if i < 0 {
		return sim.Command{}, fmt.Errorf("you haven't put %s in the line", l.Move)
	}
	return sim.Command{Kind: sim.Shift, Num: f.Placed[i].Num, Target: *l.At}, nil
}

// Like cards, a targeted ability may omit its rank only with one enemy.
func (l Line) ability(f *sim.Fight) (sim.Command, error) {
	c := sim.Command{Kind: sim.UseAbility, To: l.To, Side: l.Side}
	if l.At != nil {
		c.Target = *l.At
	}
	if f == nil {
		return c, nil
	}
	if l.At == nil && f.Who().Active.Targeted {
		if len(f.Enemies) != 1 {
			return c, errors.New("ability needs a target")
		}
		c.Target = f.Enemies[0].At
	}
	var err error
	if c.Dice, err = f.FindDice(l.Dice); err != nil {
		return c, err
	}
	return l.enchanting(f, c)
}

// aim is for a card or item that's used. If there's only one enemy to aim at, the line
// doesn't need to say so.
func (l Line) aim(f *sim.Fight, kind sim.CommandKind, card sim.Card) (sim.Command, error) {
	c := sim.Command{Kind: kind, Num: card.Num, Way: l.Choose}
	if len(l.Find) > 0 {
		var err error
		c.Find, err = l.findCards(f)
		if err != nil {
			return c, err
		}
	}
	switch {
	case l.At != nil:
		c.Target = *l.At
	case targeted(f, card, kind) && c.Way != sim.Absorb && len(f.Enemies) > 1:
		return c, fmt.Errorf(`%s needs a target, such as "at":"r1"`, card.ID)
	case len(f.Enemies) == 1 && targeted(f, card, kind) && c.Way != sim.Absorb:
		c.Target = f.Enemies[0].At
	}
	return c, nil
}

// Match an unnumbered name in public copy order. Looking up the first
// card in the real draw pile would leak its order and pick arbitrary upgrades.
func (l Line) findCards(f *sim.Fight) ([]int, error) {
	cards := slices.Clone(f.Draw)
	slices.SortFunc(cards, func(a, b sim.Card) int { return a.Num - b.Num })
	var nums []int
	for _, ref := range l.Find {
		i, err := ref.notIn(f.Catalog, nil, cards)
		if err != nil {
			return nil, err
		}
		if i < 0 {
			return nil, sim.ErrNotInDraw
		}
		nums = append(nums, cards[i].Num)
		cards = slices.Delete(cards, i, i+1)
	}
	return nums, nil
}

// another is where the first copy of a card is that isn't already used, or -1. It's only a bonus
// card if you've none of your own, wherever they are in your hand.
func another(cat *sim.Catalog, pile []sim.Card, id sim.CardID, used []int) int {
	bonus := -1
	for i, held := range pile {
		switch {
		case held.ID != id || slices.Contains(used, i):
		case !held.Bonus(cat):
			return i
		case bonus < 0:
			bonus = i
		}
	}
	return bonus
}

// Record turns a command into a line. Call it before applying the command,
// while the card is still in your hand. Only commands that name a card need the
// run.
func Record(r *sim.Run, c sim.Command) Line {
	if c.Kind == sim.Cheating {
		return recordCheat(r, *c.Cheat)
	}
	var f *sim.Fight
	if r != nil {
		f = r.Fight
	}
	switch c.Kind {
	case sim.Equip, sim.Unequip, sim.Merge:
		return recordGear(r, c)
	case sim.Imbue:
		return Line{Imbue: c.Fragment, Into: yourCard(r, c.Num)}
	case sim.Shift:
		return recordShift(f, c)
	case sim.UseAbility:
		return recordAbility(f, c)
	case sim.Borrow:
		return Line{Borrow: true, To: c.To}
	case sim.Charge:
		return Line{Charge: nameInHand(f, sim.CardByNumber(f.Hand, c.Num)), Dice: f.NameDice(c.Dice)}
	case sim.EndTurn:
		return Line{End: true}
	case sim.Redraw:
		return Line{Redraw: references(f.Hand, c.Discard)}
	case sim.ClearCard:
		return Line{Clear: nameInHand(f, sim.CardByNumber(f.Hand, c.Num)), Discard: references(f.Hand, c.Discard)}
	case sim.PlayCard, sim.Activate:
		return recordUse(f, c)
	}
	return recordDelve(r, c)
}

func recordAbility(f *sim.Fight, c sim.Command) Line {
	l := Line{Ability: true, To: c.To, Side: c.Side}
	if f == nil {
		return l
	}
	l.Dice, l.Die = f.NameDice(c.Dice), f.NameUnpaid(c)
	if f.Who().Active.Targeted {
		l.At = &c.Target
	}
	return l
}

// Record the copy numbers of all consumed cards before any pile changes.
func references(pile []sim.Card, nums []int) []CardRef {
	var refs []CardRef
	for _, num := range nums {
		refs = append(refs, numbered(sim.CardByNumber(pile, num).ID, num))
	}
	return refs
}

func recordShift(f *sim.Fight, c sim.Command) Line {
	i := slices.IndexFunc(f.Placed, func(p sim.Placed) bool { return p.Num == c.Num })
	return Line{Move: numbered(f.Placed[i].Card, c.Num), At: &c.Target}
}

// recordUse is for playing a card, or activating equipment.
func recordUse(f *sim.Fight, c sim.Command) Line {
	l, card := Line{Choose: c.Way, Find: references(f.Draw, c.Find), Die: f.NameUnpaid(c), Side: c.Side}, sim.Card{}
	if c.Kind == sim.Activate {
		card = sim.CardByNumber(f.Equipped, c.Num)
		l.Activate = numbered(card.ID, card.Num)
	} else {
		card = sim.CardByNumber(f.Hand, c.Num)
		l.Play, l.Dice = nameInHand(f, card), f.NameDice(c.Dice)
	}
	if targeted(f, card, c.Kind) && c.Way != sim.Absorb {
		l.At = &c.Target
	}
	return l
}
