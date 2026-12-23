package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"knifedrop/headless"
	"knifedrop/sim"
)

const help = `The row of cards
  put rope 3           put a card in a place, or on top of what's there. It swaps with other cards
  back rope            take one back
  give potion          turn a good card face down for the Keeper, which lowers threat
  buckle picks         move a tool from your hand to your belt, to use later in the row, or in a fight
  walk                 go to the next card. After the first, you can only use what's on your belt
  pick potion          add a card to the deck, or "pick none"
  If you have two the same, add its number, such as "put rope#12 3"

The map
  go 3                 take the path to a stop, by its number on the map
  open                 open a vault
  rest, eat ration     clear a Strain, at a camp
  learn siphon slash   learn a technique in place of a card, or "refuse" them all.
                       You can do this any time before the next fight

Fighting
  play slash r1        play a card at an enemy. The rank can be left out if there's only one
  play well_rested choose find slash cleave
  belt bomb r1         use something on your belt
  belt oil on weapon   put it on some gear
  clear daze slash     clear a card by giving up others
  ability, end

Looking
  look, map, deck, piles, help, quit

A line from a scenario works too, such as {"walk":true}.
`

// plain are the commands that are just one word.
var plain = map[string]headless.Line{
	"rest": {Rest: true}, "refuse": {Refuse: true}, "end": {End: true},
	"walk": {Walk: true}, "open": {Open: true}, "ability": {Ability: true},
}

// named are the ones that take a single name, which can be more than one word.
var named = map[string]func(name string) headless.Line{
	"eat":    func(name string) headless.Line { return headless.Line{Eat: sim.CardID(name)} },
	"back":   func(name string) headless.Line { return headless.Line{Back: headless.CardRef(name)} },
	"give":   func(name string) headless.Line { return headless.Line{GiveUp: headless.CardRef(name)} },
	"buckle": func(name string) headless.Line { return headless.Line{Buckle: headless.CardRef(name)} },
	"pick":   func(name string) headless.Line { return headless.Line{Pick: headless.CardRef(name)} },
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
		return line(strings.Join(rest, "_")), nil // so "flash powder" works
	}
	switch word {
	case "clear":
		return headless.Line{Clear: sim.CardID(rest[0]), Discard: cards(rest[1:])}, nil
	case "learn":
		return readLearn(rest)
	case "put":
		return readPut(rest)
	case "go":
		return readGo(rest)
	case "play":
		return readUse(headless.Line{Play: sim.CardID(rest[0])}, rest[1:])
	case "belt":
		return readUse(headless.Line{Belt: headless.CardRef(rest[0])}, rest[1:])
	}
	return headless.Line{}, fmt.Errorf("there's no command called %q. Try help", word)
}

func readPlain(word string) (headless.Line, error) {
	if l, ok := plain[word]; ok {
		return l, nil
	}
	return headless.Line{}, fmt.Errorf("%q doesn't mean anything on its own. Try help", word)
}

func readLearn(words []string) (headless.Line, error) {
	if len(words) != 2 {
		return headless.Line{}, errors.New("say what to learn, and which card it replaces, such as: learn siphon slash")
	}
	return headless.Line{Learn: sim.CardID(words[0]), Replace: sim.CardID(words[1])}, nil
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
		return headless.Line{}, errors.New("say which card, and where to put it, such as: put rope 3")
	}
	return headless.Line{Put: headless.CardRef(words[0]), In: in}, nil
}

// readUse reads what comes after the name of a card or belt item.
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
	case words[0] == "on" && len(words) > 1:
		l.On = sim.Slot(words[1])
		return words[2:], nil
	case words[0] == "choose" && len(words) > 1:
		l.Choose, l.Find = sim.Way(words[1]), cards(words[2:])
		return nil, nil
	}
	l.At = new(sim.Rank)
	return words[1:], l.At.UnmarshalText([]byte(words[0]))
}

func cards(words []string) []sim.CardID {
	var ids []sim.CardID
	for _, w := range words {
		ids = append(ids, sim.CardID(w))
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
	case l.Eat != "":
		return []any{"eat", l.Eat}
	case l.Learn != "":
		return []any{"learn", l.Learn, l.Replace}
	case l.Clear != "":
		return []any{"clear", l.Clear}
	case l.Put != "":
		return []any{"put", l.Put, l.In}
	case l.Go != 0:
		return []any{"go", l.Go}
	case l.Back != "":
		return []any{"back", l.Back}
	case l.GiveUp != "":
		return []any{"give", l.GiveUp}
	case l.Buckle != "":
		return []any{"buckle", l.Buckle}
	case l.Pick != "":
		return []any{"pick", l.Pick}
	case l.Play != "":
		return []any{"play", l.Play}
	case l.Belt != "":
		return []any{"belt", l.Belt}
	}
	return nil
}

// details is everything after that.
func details(l headless.Line) []any {
	var words []any
	for _, id := range l.Discard {
		words = append(words, id)
	}
	if l.At != nil {
		words = append(words, *l.At)
	}
	if l.On != "" {
		words = append(words, "on", l.On)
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
