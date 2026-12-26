package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"knifedrop/headless"
	"knifedrop/sim"
)

const help = `The board
  put rats 3           put a card in a place, or on top of what's there. It swaps with other cards,
                       and Another Prisoner keeps it for you
  back rats            take one back
  equip buckler        prepare gear before walking. Use "unequip buckler" to take it off
  equip greatsword remove hookblade buckler
  reset                put every card back where it was before you moved any
  walk                 go to the next card
  open                 try your luck with what's where you're standing, such as a coffin
  pick grit            take a card from loot or an unknown memory for your own deck, or "pick none"
  If you have two the same, add its number, such as "put rats#12 3"

The map
  go 3                 take the path to a stop, by its number on the map
  open                 open a vault
  rest                 clear a Strain, at a camp. The first time, you also get a Well Rested card

Growing, any time between fights
  trees                look through every tree, and what's in it
  remember striker     take a talent
  remember whos_next replace jab    trade one Jab for the offered card
  unlock shaman        open another tree

Fighting
  play punch r1        play a card at an enemy. The rank can be left out if there's only one
  play spike_pit r4    set a trap in an empty rank, then push or drag someone there
  play lightning choose absorb
                       take a strike in yourself, with the right talent
  move totem r3        move something you've put in the line, with the right talent
  play well_rested choose find punch roundhouse
  activate hookblade r2    use a charge and your quick action
  play buckler remove greatsword    equip from hand for this fight
  clear daze punch     clear a card by giving up others
  drop punch brace     discard cards, when you draw more than you can hold
  ability, end

Looking
  inspect r1           see what an enemy's doing, and what everything on it does. Without a rank, it's all of them
  log                  what's happened to you in this fight, what you've done to them, and what caused it
  signs                what everything here does, in the symbols that the real game uses
  look, map, trees, deck, piles, help, quit

A line from a scenario works too, such as {"walk":true}.
`

// plain are the commands that are just one word.
var plain = map[string]headless.Line{
	"rest": {Rest: true}, "end": {End: true},
	"walk": {Walk: true}, "open": {Open: true}, "reset": {Reset: true}, "ability": {Ability: true},
}

// named are the ones that take a single name, which can be more than one word.
var named = map[string]func(name string) headless.Line{
	"remember": readMemory,
	"unlock":   func(name string) headless.Line { return headless.Line{Tree: sim.TreeID(name)} },
	"back":     func(name string) headless.Line { return headless.Line{Back: headless.CardRef(name)} },
	"unequip":  func(name string) headless.Line { return headless.Line{Unequip: headless.CardRef(name)} },
	"pick":     func(name string) headless.Line { return headless.Line{Pick: headless.CardRef(name)} },
}

// read turns what you typed into a line.
func read(text string) (headless.Line, error) {
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		return headless.Parse([]byte(text))
	}
	words := strings.Fields(strings.ToLower(text))
	if len(words) == 0 {
		return headless.Line{}, errors.New("type a command, or help")
	}
	word, rest := words[0], words[1:]
	if len(rest) == 0 {
		return readPlain(word)
	}
	if line, ok := named[word]; ok {
		return line(strings.Join(rest, "_")), nil // so "iron boots" works
	}
	switch word {
	case "clear":
		return headless.Line{Clear: headless.CardRef(rest[0]), Discard: cards[headless.CardRef](rest[1:])}, nil
	case "drop":
		return headless.Line{Drop: cards[headless.CardRef](rest)}, nil
	case "move":
		return readMove(rest)
	case "put":
		return readPut(rest)
	case "go":
		return readGo(rest)
	case "play":
		return readUse(headless.Line{Play: headless.CardRef(rest[0])}, rest[1:])
	case "equip":
		return readUse(headless.Line{Equip: headless.CardRef(rest[0])}, rest[1:])
	case "activate":
		return readUse(headless.Line{Activate: headless.CardRef(rest[0])}, rest[1:])
	}
	return headless.Line{}, fmt.Errorf("there's no command called %q. Try help", word)
}

func readPlain(word string) (headless.Line, error) {
	if l, ok := plain[word]; ok {
		return l, nil
	}
	return headless.Line{}, fmt.Errorf("%q doesn't mean anything on its own. Try help", word)
}

func readGo(words []string) (headless.Line, error) {
	to, err := strconv.Atoi(words[0])
	if err != nil || len(words) != 1 || to < 1 {
		return headless.Line{}, errors.New("say which stop on the map to go to, by its number, such as: go 3")
	}
	return headless.Line{Go: to}, nil
}

func readPut(words []string) (headless.Line, error) {
	in, err := strconv.Atoi(words[len(words)-1])
	if err != nil || len(words) != 2 {
		return headless.Line{}, errors.New("say which card, and where to put it, such as: put rats 3")
	}
	return headless.Line{Put: headless.CardRef(words[0]), In: in}, nil
}

func readMove(words []string) (headless.Line, error) {
	l := headless.Line{Move: headless.CardRef(words[0]), At: new(sim.Rank)}
	if len(words) != 2 {
		return l, errors.New("say what to move, and where to, such as: move totem r3")
	}
	return l, l.At.UnmarshalText([]byte(words[1]))
}

// readUse reads what comes after the name of a card or equipped item.
func readUse(l headless.Line, words []string) (headless.Line, error) {
	var err error
	for len(words) > 0 && err == nil {
		words, err = readHow(&l, words)
	}
	return l, err
}

// readHow reads one thing about how to use it, and returns the words after that.
func readHow(l *headless.Line, words []string) ([]string, error) {
	switch {
	case words[0] == "remove" && len(words) > 1:
		l.Remove = cards[headless.CardRef](words[1:])
		return nil, nil
	case words[0] == "choose" && len(words) > 1:
		l.Choose, l.Find = sim.Way(words[1]), cards[sim.CardID](words[2:])
		return nil, nil
	}
	l.At = new(sim.Rank)
	return words[1:], l.At.UnmarshalText([]byte(words[0]))
}

func cards[ID ~string](words []string) []ID {
	var ids []ID
	for _, w := range words {
		ids = append(ids, ID(w))
	}
	return ids
}

// write is what you'd type for a line.
func write(l headless.Line) string {
	for word, line := range plain {
		if same(line, l) {
			return word
		}
	}
	words := append(verb(l), details(l)...)
	return strings.TrimSuffix(fmt.Sprintln(words...), "\n")
}

// verb is what to do, and what with.
func verb(l headless.Line) []any {
	switch {
	case l.Replace != "":
		return []any{"remember", l.Talent, "replace", l.Replace}
	case l.Talent != "":
		return []any{"remember", l.Talent}
	case l.Tree != "":
		return []any{"unlock", l.Tree}
	case l.Move != "":
		return []any{"move", l.Move}
	case l.Clear != "":
		return []any{"clear", l.Clear}
	case l.Drop != nil:
		return []any{"drop"}
	case l.Put != "":
		return []any{"put", l.Put, l.In}
	case l.Go != 0:
		return []any{"go", l.Go}
	case l.Back != "":
		return []any{"back", l.Back}
	case l.Equip != "":
		return []any{"equip", l.Equip}
	case l.Unequip != "":
		return []any{"unequip", l.Unequip}
	case l.Pick != "":
		return []any{"pick", l.Pick}
	case l.Play != "":
		return []any{"play", l.Play}
	case l.Activate != "":
		return []any{"activate", l.Activate}
	}
	return nil
}

// details is everything after that.
func details(l headless.Line) []any {
	var words []any
	if len(l.Remove) > 0 {
		words = append(words, "remove")
		for _, ref := range l.Remove {
			words = append(words, ref)
		}
	}
	for _, id := range slices.Concat(l.Discard, l.Drop) {
		words = append(words, id)
	}
	if l.At != nil {
		words = append(words, *l.At)
	}
	if l.Choose != "" {
		words = append(words, "choose", l.Choose)
	}
	for _, id := range l.Find {
		words = append(words, id)
	}
	return words
}

func same(a, b headless.Line) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

// readMemory accepts multiword names on both sides of "replace".
func readMemory(name string) headless.Line {
	talent, outgoing, _ := strings.Cut(name, "_replace_")
	return headless.Line{Talent: talentNamed(talent), Replace: headless.CardRef(outgoing)}
}

// talentNamed also accepts the displayed name when a talent has been
// renamed. Recordings and existing commands keep using the stable ID.
func talentNamed(name string) sim.TalentID {
	id := sim.TalentID(name)
	if id.Known() {
		return id
	}
	words := strings.ReplaceAll(name, "_", " ")
	for _, tree := range sim.Trees() {
		for _, choice := range tree.Talents() {
			if strings.EqualFold(choice.Kind().Name, words) {
				return choice
			}
		}
	}
	return id
}
