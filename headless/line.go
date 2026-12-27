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
	Discard  []CardRef      `json:"discard,omitempty"` // the cards given up to clear one
	End      bool           `json:"end,omitempty"`
	Activate CardRef        `json:"activate,omitempty"` // an item, with its number if there are two the same
	Ability  bool           `json:"ability,omitempty"`
	Choose   sim.Way        `json:"choose,omitempty"` // for a card that gives you a choice
	Find     []sim.CardID   `json:"find,omitempty"`   // which cards to find with it
	Rest     bool           `json:"rest,omitempty"`
	Prepare  bool           `json:"prepare,omitempty"` // your equipment, at a camp
	Replace  CardRef        `json:"replace,omitempty"` // outgoing permanent card for a talent
	Talent   sim.TalentID   `json:"remember,omitempty"`
	Tree     sim.TreeID     `json:"open_tree,omitempty"`
	Move     CardRef        `json:"move,omitempty"` // something you've put in the line, with "at" for where to. It needs its number if there are two the same
	Put      CardRef        `json:"put,omitempty"`  // one of the board's cards, with "in"
	In       int            `json:"in,omitempty"`   // a place on the board, from 1
	Back     CardRef        `json:"back,omitempty"` // take one back from the board
	Equip    CardRef        `json:"equip,omitempty"`
	Unequip  CardRef        `json:"unequip,omitempty"`
	Reset    bool           `json:"reset,omitempty"` // put every card back where it was before you moved any
	Pick     CardRef        `json:"pick,omitempty"`  // a card from an unknown memory, or "none"
	Walk     bool           `json:"walk,omitempty"`  // to the next card on the board
	Go       int            `json:"go,omitempty"`    // to another stop on the map, counting from the way in, which is 0
	Open     bool           `json:"open,omitempty"`  // what's at the stop you've reached
	Imbue    sim.FragmentID `json:"imbue,omitempty"` // a memory fragment, with "into"
	Into     CardRef        `json:"into,omitempty"`  // one of your own cards
	Fails    string         `json:"fails,omitempty"` // the command must be refused, for this reason
	Expect   *Expect        `json:"expect,omitempty"`
}

// Parse reads one line of a file.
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
	return l.checkArguments()
}

// checkArguments rejects modifiers that would otherwise be silently ignored.
func (l Line) checkArguments() error {
	switch {
	case l.Choose != "" && l.Play == "" && l.Activate == "":
		return errors.New(`"choose" needs "play" or "activate"`)
	case l.Find != nil && l.Choose != sim.Find:
		return errors.New(`"find" needs "choose":"find"`)
	case l.Replace != "" && l.Talent == "":
		return errors.New("replace needs a talent to remember")
	case l.At != nil && l.Play == "" && l.Activate == "" && l.Move == "":
		return errors.New(`"at" only goes with "play", "activate", and "move"`)
	case l.Move != "" && l.At == nil:
		return errors.New(`"move" needs "at"`)
	case (count(l.Put != "", l.Swap != "", l.Force != "") == 0) != (l.In == 0):
		return errors.New(`"put" and "in" go together`)
	case (l.Imbue == "") != (l.Into == ""):
		return errors.New(`"imbue" and "into" go together`)
	case l.Discard != nil && l.Clear == "":
		return errors.New(`"discard" only goes with "clear"`)
	}
	return nil
}

func (l Line) starts() int { return count(l.Setup != nil, l.Run != nil, l.Start != nil, l.Load != nil) }

func (l Line) IsCommand() bool { return l.commands() > 0 }

func (l Line) commands() int {
	return count(l.Imbue != "", l.Equip != "", l.Unequip != "", l.Play != "", l.Clear != "", l.Activate != "",
		l.Ability, l.End, l.Rest, l.Prepare, l.Talent != "", l.Tree != "", l.Move != "", l.Reload,
		l.Put != "", l.Back != "", l.Pick != "", l.Walk, l.Go != 0, l.Open, l.Reset, l.Select != 0, l.Swap != "", l.Force != "", l.Undo, l.Commit)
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
	case l.Equip != "", l.Unequip != "":
		return l.loadout(r)
	case l.Select != 0, l.Swap != "", l.Force != "", l.Undo, l.Commit, l.Put != "", l.Back != "", l.Pick != "", l.Walk, l.Go != 0, l.Open, l.Reset:
		return l.delve(r)
	case l.Imbue != "":
		return l.imbue(r)
	case l.Talent != "":
		return l.memory(r)
	case l.Tree != "":
		return sim.Command{Kind: sim.OpenTree, Tree: l.Tree}, nil
	case l.Move != "":
		return l.shift(f)
	case l.Rest:
		return sim.Command{Kind: sim.Rest}, nil
	case l.Prepare:
		return sim.Command{Kind: sim.PrepareGear}, nil
	case l.Ability:
		return sim.Command{Kind: sim.UseAbility}, nil
	case l.End:
		return sim.Command{Kind: sim.EndTurn}, nil
	case l.Clear != "":
		return l.clear(f)
	case l.Activate != "":
		return l.activate(r)
	}
	at, err := l.Play.in("hand", f.Hand)
	if err != nil {
		return sim.Command{}, err
	}
	return l.aim(f, sim.PlayCard, at, f.Hand[at])
}

// nameInHand adds a card's number, unless its name alone would find it. Two copies can look
// alike now and not later, if one of them's a bonus card by then. So replaying a recording has
// to play the same copy.
func nameInHand(hand []sim.Card, i int, used []int) CardRef {
	card := hand[i]
	if another(hand, card.ID, used) == i {
		return CardRef(card.ID)
	}
	return numbered(card.ID, card.Num)
}

func (l Line) activate(r *sim.Run) (sim.Command, error) {
	if r.Between() {
		return sim.Command{}, errors.New(`equipment can only be activated in combat`)
	}
	at, err := l.Activate.in("equipment", r.Fight.Equipped)
	if err != nil {
		return sim.Command{}, err
	}
	return l.aim(r.Fight, sim.Activate, at, r.Fight.Equipped[at])
}

func (l Line) clear(f *sim.Fight) (sim.Command, error) {
	at, err := l.Clear.in("hand", f.Hand)
	if err != nil {
		return sim.Command{}, err
	}
	discard, err := toGiveUp(f.Hand, []int{at}, l.Discard)
	return sim.Command{Kind: sim.ClearCard, Index: at, Discard: discard}, err
}

// toGiveUp finds cards to discard, leaving out some you're already using. If there are two
// copies and only one can be discarded, it's that one.
func toGiveUp(hand []sim.Card, used []int, cards []CardRef) ([]int, error) {
	spoken := slices.Concat(used, notSpare(hand))
	var found []int
	for _, ref := range cards {
		at, err := ref.notIn(slices.Concat(spoken, found), hand)
		if at < 0 && err == nil { // the rules say why, if you're holding one
			at, err = ref.notIn(found, hand)
		}
		switch {
		case err != nil:
			return nil, err
		case at < 0:
			return nil, fmt.Errorf("%s isn't in your hand: %v", ref, hand)
		}
		found = append(found, at)
	}
	return found, nil
}

func notSpare(hand []sim.Card) []int {
	var all []int
	for i, card := range hand {
		if !card.Spare() {
			all = append(all, i)
		}
	}
	return all
}

// notIn is where a card is in your hand, leaving out some you're already using, or -1.
func (ref CardRef) notIn(used []int, hand []sim.Card) (int, error) {
	name, num, exact, err := ref.parts()
	switch {
	case err != nil:
		return -1, err
	case !sim.CardID(name).Known():
		return -1, fmt.Errorf("there's no card called %q", name)
	case !exact:
		return another(hand, sim.CardID(name), used), nil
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
	return sim.Command{Kind: sim.Shift, Index: f.Placed[i].Num, Target: *l.At}, nil
}

// aim is for a card or item that's used. If there's only one enemy to aim at, the line
// doesn't need to say so.
func (l Line) aim(f *sim.Fight, kind sim.CommandKind, at int, card sim.Card) (sim.Command, error) {
	c := sim.Command{Kind: kind, Index: at, Way: l.Choose, Find: l.Find}
	switch {
	case l.At != nil:
		c.Target = *l.At
	case targeted(f, card, kind) && c.Way != sim.Absorb && len(f.Enemies) > 1:
		return c, fmt.Errorf(`%s needs a target, such as "at":"r1"`, card.ID)
	case len(f.Enemies) == 1:
		c.Target = f.Enemies[0].At
	}
	return c, nil
}

// find says where each card is in a pile, using a different copy each time.
func find(where string, pile []sim.Card, cards ...sim.CardID) ([]int, error) {
	var found []int
	for _, id := range cards {
		if !id.Known() {
			return nil, fmt.Errorf("there's no card called %q", id)
		}
		at := another(pile, id, found)
		if at < 0 {
			return nil, fmt.Errorf("%s isn't in your %s: %v", id, where, pile)
		}
		found = append(found, at)
	}
	return found, nil
}

// another is where the first copy of a card is that isn't already used, or -1. It's only a bonus
// card if you've none of your own, wherever they are in your hand.
func another(pile []sim.Card, id sim.CardID, used []int) int {
	bonus := -1
	for i, held := range pile {
		switch {
		case held.ID != id || slices.Contains(used, i):
		case !held.Bonus():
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
	if c.Kind >= sim.PlaceCard {
		return recordDelve(r, c)
	}
	var f *sim.Fight
	if r != nil {
		f = r.Fight
	}
	switch c.Kind {
	case sim.Equip, sim.Unequip:
		return recordGear(r, c)
	case sim.Remember:
		line := Line{Talent: c.Talent}
		if c.Num != 0 {
			i := slices.IndexFunc(r.Cards, func(card sim.Card) bool { return card.Num == c.Num })
			line.Replace = numbered(r.Cards[i].ID, c.Num)
		}
		return line
	case sim.OpenTree:
		return Line{Tree: c.Tree}
	case sim.Imbue:
		return Line{Imbue: c.Fragment, Into: yourCard(r, c.Num)}
	case sim.Shift:
		return recordShift(f, c)
	case sim.Rest:
		return Line{Rest: true}
	case sim.PrepareGear:
		return Line{Prepare: true}
	case sim.UseAbility:
		return Line{Ability: true}
	case sim.EndTurn:
		return Line{End: true}
	case sim.ClearCard:
		return Line{Clear: nameInHand(f.Hand, c.Index, nil), Discard: held(f, []int{c.Index}, c.Discard)}
	}
	return recordUse(f, c)
}

// held names the cards you're giving up, which toGiveUp finds again.
func held(f *sim.Fight, used, cards []int) []CardRef {
	used = slices.Concat(used, notSpare(f.Hand))
	var refs []CardRef
	for _, i := range cards {
		refs = append(refs, nameInHand(f.Hand, i, used))
		used = append(used, i)
	}
	return refs
}

func recordShift(f *sim.Fight, c sim.Command) Line {
	i := slices.IndexFunc(f.Placed, func(p sim.Placed) bool { return p.Num == c.Index })
	return Line{Move: numbered(f.Placed[i].Card, c.Index), At: &c.Target}
}

// recordUse is for playing a card, or activating equipment.
func recordUse(f *sim.Fight, c sim.Command) Line {
	l, card := Line{Choose: c.Way, Find: c.Find}, sim.Card{}
	if c.Kind == sim.Activate {
		card = f.Equipped[c.Index]
		l.Activate = numbered(card.ID, card.Num)
	} else {
		card = f.Hand[c.Index]
		l.Play = nameInHand(f.Hand, c.Index, nil)
	}
	if targeted(f, card, c.Kind) && c.Way != sim.Absorb {
		l.At = &c.Target
	}
	return l
}

// memory resolves a deck reference before a talent changes the selected card.
func (l Line) memory(r *sim.Run) (sim.Command, error) {
	c := sim.Command{Kind: sim.Remember, Talent: l.Talent}
	if l.Replace == "" {
		return c, nil
	}
	i, err := l.Replace.in("deck", r.Cards)
	if err != nil {
		return sim.Command{}, err
	}
	c.Num = r.Cards[i].Num
	return c, nil
}
