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
	Note    string       `json:"note,omitempty"`
	Setup   *Setup       `json:"setup,omitempty"`  // one fight, set up exactly
	Run     *RunSetup    `json:"run,omitempty"`    // a whole run, set up exactly
	Start   *StartSetup  `json:"start,omitempty"`  // a real run, by name
	Load    *sim.Save    `json:"load,omitempty"`   // a run that was already going
	Reload  bool         `json:"reload,omitempty"` // save the run, stop, and carry on from the save
	Play    sim.CardID   `json:"play,omitempty"`
	At      *sim.Rank    `json:"at,omitempty"` // can be left out if there's only one enemy
	Clear   sim.CardID   `json:"clear,omitempty"`
	Discard []sim.CardID `json:"discard,omitempty"` // the cards given up to clear one
	Drop    []sim.CardID `json:"drop,omitempty"`    // the cards to discard when your hand is too full
	End     bool         `json:"end,omitempty"`
	Belt    CardRef      `json:"belt,omitempty"` // an item, with its number if there are two the same
	Ability bool         `json:"ability,omitempty"`
	Choose  sim.Way      `json:"choose,omitempty"` // for a card that gives you a choice
	Find    []sim.CardID `json:"find,omitempty"`   // which cards to find with it
	Rest    bool         `json:"rest,omitempty"`
	Eat     sim.CardID   `json:"eat,omitempty"` // what to eat while you rest
	Talent  sim.TalentID `json:"remember,omitempty"`
	Tree    sim.TreeID   `json:"open_tree,omitempty"`
	Move    CardRef      `json:"move,omitempty"`    // something you've put in the line, with "at" for where to. It needs its number if there are two the same
	Put     CardRef      `json:"put,omitempty"`     // one of the row's cards, with "in"
	In      int          `json:"in,omitempty"`      // a place in the row, from 1
	Back    CardRef      `json:"back,omitempty"`    // take one back from the row
	GiveUp  CardRef      `json:"give_up,omitempty"` // turn one face down, for the Keeper
	Buckle  CardRef      `json:"buckle,omitempty"`  // move a tool to the row's belt
	Pick    CardRef      `json:"pick,omitempty"`    // a card for the row's deck, or "none"
	Walk    bool         `json:"walk,omitempty"`    // to the next card in the row
	Go      int          `json:"go,omitempty"`      // to another stop on the map, counting from the way in, which is 0
	Open    bool         `json:"open,omitempty"`    // what's at the stop you've reached
	Fails   string       `json:"fails,omitempty"`   // the command must be refused, for this reason
	Expect  *Expect      `json:"expect,omitempty"`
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
	case l.At != nil && l.Play == "" && l.Belt == "" && l.Move == "":
		return errors.New(`"at" only goes with "play", "belt", and "move"`)
	case l.Move != "" && l.At == nil:
		return errors.New(`"move" needs "at"`)
	case (l.Put == "") != (l.In == 0):
		return errors.New(`"put" and "in" go together`)
	case l.Discard != nil && l.Clear == "":
		return errors.New(`"discard" only goes with "clear"`)
	case l.Fails != "" && !l.IsCommand():
		return errors.New(`"fails" only goes with a command`)
	}
	return nil
}

func (l Line) starts() int { return count(l.Setup != nil, l.Run != nil, l.Start != nil, l.Load != nil) }

func (l Line) IsCommand() bool { return l.commands() > 0 }

func (l Line) commands() int {
	return count(l.Play != "", l.Clear != "", l.Drop != nil, l.Belt != "",
		l.Ability, l.End, l.Rest, l.Eat != "", l.Talent != "", l.Tree != "", l.Move != "", l.Reload,
		l.Put != "", l.Back != "", l.GiveUp != "", l.Buckle != "", l.Pick != "", l.Walk, l.Go != 0, l.Open)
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
func (l Line) Command(r *sim.Run) (sim.Command, error) {
	f := r.Fight
	if l.Eat != "" && !l.Eat.Known() {
		return sim.Command{}, fmt.Errorf("there's nothing called %q", l.Eat)
	}
	switch {
	case l.Put != "", l.Back != "", l.GiveUp != "", l.Buckle != "", l.Pick != "", l.Walk, l.Go != 0, l.Open:
		return l.delve(r)
	case l.Talent != "":
		return sim.Command{Kind: sim.Remember, Talent: l.Talent}, nil
	case l.Tree != "":
		return sim.Command{Kind: sim.OpenTree, Tree: l.Tree}, nil
	case l.Move != "":
		return l.shift(f)
	case l.Rest:
		return sim.Command{Kind: sim.Rest}, nil
	case l.Eat != "":
		return sim.Command{Kind: sim.Eat, Item: l.Eat}, nil
	case l.Ability:
		return sim.Command{Kind: sim.UseAbility}, nil
	case l.End:
		return sim.Command{Kind: sim.EndTurn}, nil
	case l.Clear != "":
		return l.clear(f)
	case l.Drop != nil:
		found, err := find("hand", f.Hand, l.Drop...)
		return sim.Command{Kind: sim.DropCards, Discard: found}, err
	case l.Belt != "":
		return l.useBelt(r)
	}
	found, err := find("hand", f.Hand, l.Play)
	if err != nil {
		return sim.Command{}, err
	}
	return l.aim(f, sim.PlayCard, found[0], f.Hand[found[0]])
}

func (l Line) useBelt(r *sim.Run) (sim.Command, error) {
	if r.Between() {
		return sim.Command{}, errors.New(`you aren't in a fight. To use your belt on a card in the row, "put" it there`)
	}
	at, err := l.Belt.onBelt(r.Fight)
	if err != nil {
		return sim.Command{}, err
	}
	return l.aim(r.Fight, sim.UseBelt, at, r.Fight.Belt[at])
}

func (l Line) clear(f *sim.Fight) (sim.Command, error) {
	found, err := find("hand", f.Hand, append([]sim.CardID{l.Clear}, l.Discard...)...)
	if err != nil {
		return sim.Command{}, err
	}
	return sim.Command{Kind: sim.ClearCard, Index: found[0], Discard: found[1:]}, nil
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
	case f.Kind(card).Targeted && c.Way != sim.Absorb && len(f.Enemies) > 1:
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

// another is where the first copy of a card is that isn't already used, or -1.
func another(pile []sim.Card, id sim.CardID, used []int) int {
	for i, held := range pile {
		if held.ID == id && !slices.Contains(used, i) {
			return i
		}
	}
	return -1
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
	case sim.Remember:
		return Line{Talent: c.Talent}
	case sim.OpenTree:
		return Line{Tree: c.Tree}
	case sim.Shift:
		return recordShift(f, c)
	case sim.Rest:
		return Line{Rest: true}
	case sim.Eat:
		return Line{Eat: c.Item}
	case sim.UseAbility:
		return Line{Ability: true}
	case sim.EndTurn:
		return Line{End: true}
	case sim.ClearCard:
		return Line{Clear: f.Hand[c.Index].ID, Discard: held(f, c.Discard)}
	case sim.DropCards:
		return Line{Drop: held(f, c.Discard)}
	}
	return recordUse(f, c)
}

// held names some of the cards in your hand.
func held(f *sim.Fight, cards []int) []sim.CardID {
	var ids []sim.CardID
	for _, i := range cards {
		ids = append(ids, f.Hand[i].ID)
	}
	return ids
}

func recordShift(f *sim.Fight, c sim.Command) Line {
	i := slices.IndexFunc(f.Placed, func(p sim.Placed) bool { return p.Num == c.Index })
	return Line{Move: numbered(f.Placed[i].Card, c.Index), At: &c.Target}
}

// recordUse is for playing a card, or using something on your belt.
func recordUse(f *sim.Fight, c sim.Command) Line {
	l, card := Line{Choose: c.Way, Find: c.Find}, sim.Card{}
	if c.Kind == sim.UseBelt {
		card = f.Belt[c.Index]
		l.Belt = numbered(card.ID, card.Which())
	} else {
		card = f.Hand[c.Index]
		l.Play = card.ID
	}
	if f.Kind(card).Targeted && c.Way != sim.Absorb {
		l.At = &c.Target
	}
	return l
}
