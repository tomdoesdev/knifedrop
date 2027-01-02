// Package binding turns keys into named actions. The rest of the client asks
// what the player wants to do, and never which key they pressed.
package binding

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/luafile"
)

const file = "ui/controls.lua"

type Action string

const (
	Confirm Action = "confirm"
	Back    Action = "back"
	Cancel  Action = "cancel"
	Skip    Action = "skip"

	Next  Action = "next"
	Left  Action = "left"
	Right Action = "right"
	Up    Action = "up"
	Down  Action = "down"

	Room1     Action = "room_1"
	Room2     Action = "room_2"
	Room3     Action = "room_3"
	Inventory Action = "inventory"
	Deck      Action = "deck"
	Dice      Action = "dice"
	Peek      Action = "peek"
	Swap      Action = "swap"
	EndTurn   Action = "end_turn"

	TurnLeft  Action = "turn_left"
	TurnRight Action = "turn_right"

	NextSample     Action = "next_sample"
	PreviousSample Action = "previous_sample"
	Reload         Action = "reload"
	Guides         Action = "guides"
)

// A Place is somewhere keys have their own meaning. Its name goes in errors.
type Place string

const (
	Menu     Place = "a menu"
	Playback Place = "an animation"
	Table    Place = "the table"
	Fight    Place = "a fight"
	Dragging Place = "holding an item with the mouse"
	Moving   Place = "moving an item with the keyboard"
	Preview  Place = "the layout preview"
)

var menu = []Action{Confirm, Back, Cancel, Next, Left, Right, Up, Down}

// Each place has groups of actions, and an earlier group gets a shared key
// first. That's how the arrows can turn an item in the mouse's hand, but move
// one that the keyboard is holding.
var places = map[Place][][]Action{
	Menu:     {menu},
	Playback: {{Skip, Confirm, Back, Cancel}},
	Table:    {menu, {Room1, Room2, Room3, Inventory, Deck, Dice, Peek, Swap}},
	Fight:    {menu, {EndTurn, Deck, Dice}},
	Dragging: {{Confirm, Back, Cancel, TurnLeft, TurnRight}},
	Moving:   {{Confirm, Back, Cancel, Left, Right, Up, Down}, {TurnLeft, TurnRight}},
	Preview:  {menu, {NextSample, PreviousSample, Reload, Guides}},
}

// Set is a checked choice of keys. An empty one ignores every key.
type Set struct{ keys map[Action][]ebiten.Key }

// Load reads the keys that ship with the game.
func Load(files fs.FS) (Set, error) {
	data, err := fs.ReadFile(files, file)
	if err != nil {
		return Set{}, err
	}
	var names map[string][]string
	if err := luafile.Decode(file, data, &names); err != nil {
		return Set{}, err
	}
	s, err := New(names)
	if err != nil {
		return Set{}, fmt.Errorf("%s: %w", file, err)
	}
	return s, nil
}

// New is the only way to make a set, so whoever chose the keys, each action
// can be reached and no key means two things at once.
func New(names map[string][]string) (Set, error) {
	s := Set{keys: map[Action][]ebiten.Key{}}
	var wrong []error
	for _, name := range slices.Sorted(maps.Keys(names)) {
		keys, err := parse(names[name])
		if err != nil {
			wrong = append(wrong, fmt.Errorf("%s: %w", name, err))
		}
		s.keys[Action(name)] = keys
	}
	if err := errors.Join(wrong...); err != nil {
		return Set{}, err
	}
	if err := errors.Join(s.unknown(), s.check()); err != nil {
		return Set{}, err
	}
	return s, nil
}

func parse(names []string) ([]ebiten.Key, error) {
	var out []ebiten.Key
	for _, name := range names {
		k, err := Key(name)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, nil
}

// Actions lists every action once, in the order they first appear.
func Actions() []Action {
	var all []Action
	for _, p := range slices.Sorted(maps.Keys(places)) {
		for _, a := range slices.Concat(places[p]...) {
			if !slices.Contains(all, a) {
				all = append(all, a)
			}
		}
	}
	return all
}

func (s Set) unknown() error {
	var wrong []error
	for _, a := range slices.Sorted(maps.Keys(s.keys)) {
		if !slices.Contains(Actions(), a) {
			wrong = append(wrong, fmt.Errorf("there's no action called %s", a))
		}
	}
	return errors.Join(wrong...)
}

func (s Set) check() error {
	var wrong []error
	for _, a := range Actions() {
		if len(s.keys[a]) == 0 {
			wrong = append(wrong, fmt.Errorf("%s needs a key", a))
		}
	}
	for _, p := range slices.Sorted(maps.Keys(places)) {
		for _, group := range places[p] {
			wrong = append(wrong, s.shared(p, group), s.hidden(p, group))
		}
	}
	return errors.Join(wrong...)
}

// Shared finds a key that means two things in the same group.
func (s Set) shared(p Place, group []Action) error {
	owner := map[ebiten.Key]Action{}
	for _, a := range group {
		for _, k := range s.keys[a] {
			if first, taken := owner[k]; taken && first != a {
				return fmt.Errorf("%s is both %s and %s in %s", Name(k), first, a, p)
			}
			owner[k] = a
		}
	}
	return nil
}

// Hidden finds an action whose every key goes to an earlier group.
func (s Set) hidden(p Place, group []Action) error {
	for _, a := range group {
		if len(s.keys[a]) > 0 && len(s.Keys(p, a)) == 0 {
			return fmt.Errorf("%s needs a key that does nothing else in %s", a, p)
		}
	}
	return nil
}

// At is what a key does here, or nothing.
func (s Set) At(p Place, k ebiten.Key) Action {
	for _, group := range places[p] {
		for _, a := range group {
			if slices.Contains(s.keys[a], k) {
				return a
			}
		}
	}
	return ""
}

// Keys lists what works for an action here, in the author's order.
func (s Set) Keys(p Place, a Action) []ebiten.Key {
	var out []ebiten.Key
	for _, k := range s.keys[a] {
		if s.At(p, k) == a {
			out = append(out, k)
		}
	}
	return out
}

// Label names the first key that works here, for words on the screen.
func (s Set) Label(p Place, a Action) string {
	if keys := s.Keys(p, a); len(keys) > 0 {
		return Name(keys[0])
	}
	return ""
}
