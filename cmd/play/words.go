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

const help = `Exploring
  explore              walk somewhere new, until something happens
  n ne e se s sw w nw  take one step. Walking into someone attacks them
  to 12 4              walk to a spot on the map, counting from its edges
  to up, to down       walk to the stairs, if you know where they are
  step ...             take only the first step of any of those, such as "step explore"
  stairs               take the stairs you're on
  bash e, pray, wait   break down a locked door, pray at a shrine, or let a turn pass
  take potion          pick something up. Also "drop potion", and "wear longsword"
  rest, eat ration     clear a Strain
  learn siphon slash   learn a technique in place of a card, or "refuse" them all
  next                 go on to the next fight, if you aren't in a dungeon

The row of cards
  put rope 3           put a card in a place, or on top of what's there. It swaps with other cards
  back rope            take one back
  give potion          turn a good card face down for the Keeper, which lowers threat
  buckle picks         move a tool from your hand to your belt
  walk                 go to the next card. After the first, you can only use what's on your belt
  pick potion          add a card to the deck, or "pick none"
  down                 go down to the next level
  If you have two the same, add its number, such as "put rope#12 3"

Fighting
  play slash a1        play a card at an enemy. The square can be left out if there's only one
  play oil on offhand  put an item on some gear
  play well_rested choose find slash cleave
  belt bomb a1         use something on your belt
  rummage, take knife  find items in your pack, then take one for next turn, or "refuse" them
  clear daze slash     clear a card by giving up others
  ability, drop potion, end

Looking
  look, deck, piles, help, quit

A line from a scenario works too, such as {"explore":true}.
`

// plain are the commands that are just one word.
var plain = map[string]headless.Line{
	"wait": {Wait: true}, "pray": {Pray: true}, "stairs": {Stairs: true}, "rest": {Rest: true}, "next": {Next: true},
	"refuse": {Refuse: true}, "end": {End: true}, "rummage": {Rummage: true}, "walk": {Walk: true}, "down": {GoDown: true}, "ability": {Ability: true},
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
	if word == "step" && len(rest) > 0 {
		l, err := read(strings.Join(rest, " "))
		l.Far = false
		return l, err
	}
	if len(rest) == 0 {
		if l, ok := plain[word]; ok {
			return l, nil
		}
		if word == "explore" {
			return headless.Line{Explore: true, Far: true}, nil
		}
		if slices.Contains(sim.Directions, sim.Direction(word)) {
			return headless.Line{Go: sim.Direction(word)}, nil
		}
		return headless.Line{}, fmt.Errorf("%q doesn't mean anything on its own. Try help", word)
	}
	name := strings.Join(rest, "_") // so "flash powder" works
	switch word {
	case "go":
		return headless.Line{Go: sim.Direction(name)}, nil
	case "bash":
		return headless.Line{Bash: sim.Direction(name)}, nil
	case "to":
		return readPlace(rest)
	case "take":
		return headless.Line{Take: sim.CardID(name)}, nil
	case "drop":
		return headless.Line{Drop: sim.CardID(name)}, nil
	case "eat":
		return headless.Line{Eat: sim.CardID(name)}, nil
	case "wear":
		return headless.Line{Wear: name}, nil
	case "clear":
		return headless.Line{Clear: sim.CardID(rest[0]), Discard: cards(rest[1:])}, nil
	case "learn":
		if len(rest) != 2 {
			return headless.Line{}, errors.New("say what to learn, and which card it replaces, such as: learn siphon slash")
		}
		return headless.Line{Learn: sim.CardID(rest[0]), Replace: sim.CardID(rest[1])}, nil
	case "back":
		return headless.Line{Back: headless.CardRef(name)}, nil
	case "give":
		return headless.Line{GiveUp: headless.CardRef(name)}, nil
	case "buckle":
		return headless.Line{Buckle: headless.CardRef(name)}, nil
	case "pick":
		return headless.Line{Pick: headless.CardRef(name)}, nil
	case "put":
		in, err := strconv.Atoi(rest[len(rest)-1])
		if err != nil || len(rest) != 2 {
			return headless.Line{}, errors.New("say which card, and where to put it, such as: put rope 3")
		}
		return headless.Line{Put: headless.CardRef(rest[0]), In: in}, nil
	case "play":
		return readUse(headless.Line{Play: sim.CardID(rest[0])}, rest[1:])
	case "belt":
		return readUse(headless.Line{Belt: sim.CardID(rest[0])}, rest[1:])
	}
	return headless.Line{}, fmt.Errorf("there's no command called %q. Try help", word)
}

func readPlace(words []string) (headless.Line, error) {
	if len(words) == 1 {
		return headless.Line{ToStairs: words[0], Far: true}, nil
	}
	x, err := strconv.Atoi(strings.TrimSuffix(words[0], ","))
	y, err2 := strconv.Atoi(words[1])
	if err != nil || err2 != nil || len(words) > 2 {
		return headless.Line{}, errors.New("say where, such as: to 12 4, or to down")
	}
	return headless.Line{Toward: &sim.Point{X: x, Y: y}, Far: true}, nil
}

// readUse reads what comes after the name of a card or belt item.
func readUse(l headless.Line, words []string) (headless.Line, error) {
	for len(words) > 0 {
		switch {
		case words[0] == "on" && len(words) > 1:
			l.On, words = sim.Slot(words[1]), words[2:]
		case words[0] == "choose" && len(words) > 1:
			l.Choose, l.Find, words = sim.Way(words[1]), cards(words[2:]), nil
		default:
			l.At = new(sim.Square)
			if err := l.At.UnmarshalText([]byte(words[0])); err != nil {
				return l, err
			}
			words = words[1:]
		}
	}
	return l, nil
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
	var words []any
	switch {
	case l.Go != "":
		words = []any{l.Go}
	case l.Bash != "":
		words = []any{"bash", l.Bash}
	case l.Explore:
		words = []any{"explore"}
	case l.Toward != nil:
		words = []any{"to", l.Toward.X, l.Toward.Y}
	case l.ToStairs != "":
		words = []any{"to", l.ToStairs}
	case l.Take != "":
		words = []any{"take", l.Take}
	case l.Drop != "":
		words = []any{"drop", l.Drop}
	case l.Eat != "":
		words = []any{"eat", l.Eat}
	case l.Wear != "":
		words = []any{"wear", l.Wear}
	case l.Learn != "":
		words = []any{"learn", l.Learn, l.Replace}
	case l.Clear != "":
		words = []any{"clear", l.Clear}
	case l.Put != "":
		words = []any{"put", l.Put, l.In}
	case l.Back != "":
		words = []any{"back", l.Back}
	case l.GiveUp != "":
		words = []any{"give", l.GiveUp}
	case l.Buckle != "":
		words = []any{"buckle", l.Buckle}
	case l.Pick != "":
		words = []any{"pick", l.Pick}
	case l.Play != "":
		words = []any{"play", l.Play}
	case l.Belt != "":
		words = []any{"belt", l.Belt}
	}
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
	text := strings.TrimSuffix(fmt.Sprintln(words...), "\n")
	if !l.Far && (l.Explore || l.Toward != nil || l.ToStairs != "") {
		text = "step " + text
	}
	return text
}

func same(a, b headless.Line) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
