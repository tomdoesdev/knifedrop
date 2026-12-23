package headless

import (
	"bytes"
	"cmp"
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
	End     bool         `json:"end,omitempty"`
	Take    sim.CardID   `json:"take,omitempty"` // one you found by rummaging
	Belt    sim.CardID   `json:"belt,omitempty"`
	Drop    sim.CardID   `json:"drop,omitempty"`
	Rummage bool         `json:"rummage,omitempty"`
	Ability bool         `json:"ability,omitempty"`
	Choose  sim.Way      `json:"choose,omitempty"` // for a card that gives you a choice
	Find    []sim.CardID `json:"find,omitempty"`   // which cards to find with it
	Rest    bool         `json:"rest,omitempty"`
	Eat     sim.CardID   `json:"eat,omitempty"`     // what to eat while you rest
	Learn   sim.CardID   `json:"learn,omitempty"`   // a technique you're offered
	Replace sim.CardID   `json:"replace,omitempty"` // the card it takes the place of
	Refuse  bool         `json:"refuse,omitempty"`  // every technique you're offered, or everything you found by rummaging
	Put     CardRef      `json:"put,omitempty"`     // one of the row's cards, with "in"
	In      int          `json:"in,omitempty"`      // a place in the row, from 1
	Back    CardRef      `json:"back,omitempty"`    // take one back from the row
	GiveUp  CardRef      `json:"give_up,omitempty"` // turn one face down, for the Keeper
	Buckle  CardRef      `json:"buckle,omitempty"`  // move a tool to the row's belt
	Pick    CardRef      `json:"pick,omitempty"`    // a card for the row's deck, or "none"
	Walk    bool         `json:"walk,omitempty"`    // to the next card in the row
	GoDown  bool         `json:"go_down,omitempty"` // to the next level
	On      sim.Slot     `json:"on,omitempty"`      // the gear to apply an item to, if there's a choice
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
	case (l.At != nil || l.On != "") && l.Play == "" && l.Belt == "":
		return errors.New(`"at" and "on" only go with "play" and "belt"`)
	case (l.Learn == "") != (l.Replace == ""):
		return errors.New(`"learn" and "replace" go together`)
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
	return count(l.Play != "", l.Clear != "", l.Take != "", l.Belt != "", l.Drop != "",
		l.Rummage, l.Ability, l.End, l.Rest, l.Eat != "", l.Learn != "", l.Refuse, l.Reload,
		l.Put != "", l.Back != "", l.GiveUp != "", l.Buckle != "", l.Pick != "", l.Walk, l.GoDown)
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
	if id := cmp.Or(l.Take, l.Drop, l.Eat, l.Learn); id != "" && !id.Known() {
		return sim.Command{}, fmt.Errorf("there's nothing called %q", id)
	}
	switch {
	case l.Put != "", l.Back != "", l.GiveUp != "", l.Buckle != "", l.Pick != "", l.Walk, l.GoDown:
		return l.delve(r)
	case l.Learn != "":
		return sim.Command{Kind: sim.Learn, Item: l.Learn, Replace: l.Replace}, nil
	case l.Refuse && f.OnShow > 0:
		return sim.Command{Kind: sim.TakeNothing}, nil
	case l.Refuse:
		return sim.Command{Kind: sim.Refuse}, nil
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
	case l.Rummage:
		return sim.Command{Kind: sim.Rummage}, nil
	case l.Drop != "":
		return sim.Command{Kind: sim.DropItem, Item: l.Drop}, nil
	case l.Take != "":
		return l.take(f)
	case l.Belt != "":
		return l.aim(f, sim.UseBelt, l.Belt, "belt", f.Belt)
	}
	return l.aim(f, sim.PlayCard, l.Play, "hand", f.Hand)
}

func (l Line) clear(f *sim.Fight) (sim.Command, error) {
	found, err := find("hand", f.Hand, append([]sim.CardID{l.Clear}, l.Discard...)...)
	if err != nil {
		return sim.Command{}, err
	}
	return sim.Command{Kind: sim.ClearCard, Index: found[0], Discard: found[1:]}, nil
}

func (l Line) take(f *sim.Fight) (sim.Command, error) {
	if f.OnShow == 0 {
		return sim.Command{}, errors.New("you have to rummage before you can take anything")
	}
	found, err := find("choice", f.Found(), l.Take)
	if err != nil {
		return sim.Command{}, err
	}
	return sim.Command{Kind: sim.TakeItem, Index: found[0]}, nil
}

// aim is for a card or item that's used. If there's only one enemy to aim at, or
// one piece of gear it could go on, the line doesn't need to say so.
func (l Line) aim(f *sim.Fight, kind sim.CommandKind, id sim.CardID, where string, pile []sim.Card) (sim.Command, error) {
	found, err := find(where, pile, id)
	if err != nil {
		return sim.Command{}, err
	}
	c := sim.Command{Kind: kind, Index: found[0], On: l.On, Way: l.Choose, Find: l.Find}
	if slots := f.ApplyTo(pile[c.Index]); c.On == "" && len(slots) == 1 {
		c.On = slots[0]
	}
	switch {
	case l.At != nil:
		c.Target = *l.At
	case id.Kind().Targeted && len(f.Enemies) > 1:
		return c, fmt.Errorf(`%s needs a target, such as "at":"r1"`, id)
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
	case sim.Learn:
		return Line{Learn: c.Item, Replace: c.Replace}
	case sim.Refuse, sim.TakeNothing:
		return Line{Refuse: true}
	case sim.Rest:
		return Line{Rest: true}
	case sim.Eat:
		return Line{Eat: c.Item}
	case sim.UseAbility:
		return Line{Ability: true}
	case sim.EndTurn:
		return Line{End: true}
	case sim.ClearCard:
		l := Line{Clear: f.Hand[c.Index].ID}
		for _, i := range c.Discard {
			l.Discard = append(l.Discard, f.Hand[i].ID)
		}
		return l
	case sim.TakeItem:
		return Line{Take: f.Found()[c.Index].ID}
	case sim.Rummage:
		return Line{Rummage: true}
	case sim.DropItem:
		return Line{Drop: c.Item}
	}
	return recordUse(f, c)
}

// recordUse is for playing a card, or using something on your belt.
func recordUse(f *sim.Fight, c sim.Command) Line {
	l, id := Line{On: c.On, Choose: c.Way, Find: c.Find}, sim.CardID("")
	if c.Kind == sim.UseBelt {
		id = f.Belt[c.Index].ID
		l.Belt = id
	} else {
		id = f.Hand[c.Index].ID
		l.Play = id
	}
	if id.Kind().Targeted {
		l.At = &c.Target
	}
	return l
}
