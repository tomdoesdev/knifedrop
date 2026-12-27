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

const help = `The Hollow Stair
  select 2             pick an open card in this row
  swap quiet_corner 12 swap a card from your hand with an open card
  force skeletons 13   use a monster to reach a locked card. You fight that monster too
  scout select 2       see what select, swap, or force would do, without doing it
  undo                 take back your last pick
  commit               start walking, once you've picked a card from every row
  walk                 go on to the next card on your route
  equip buckler        put equipment in a slot before you walk, so you start fights with it.
                       To put it back in your deck, use "unequip buckler"
  pick grit            take a card you've been offered, or "pick none"
  If you have two of a card, add its number, such as "force rats#12 13"

The map
  go 3                 go to a stop, by its number on the map
  open                 open a vault
  rest                 clear 1 Strain at a camp. The first time, you also get a Well Rested card
  prepare              gain 1 equipment slot at a camp, instead of resting

Talents, any time between fights
  trees                see every tree, and the talents in it
  remember striker     take a talent
  remember whos_next replace jab    trade one Jab for the offered card
  unlock shaman        open another tree

Fighting
  play punch r1        play a card on an enemy. If there's only one, you can leave out the rank
  play spike_pit r4    place a trap in an empty rank, then move an enemy there
  play lightning choose absorb
                       use Lightning on yourself, if you have the talent for it
  move totem r3        move something you've placed, if you have the talent for it
  play well_rested choose find punch roundhouse
                       choose what a card does, and which cards to find
  activate hookblade r2
                       use a charge and your quick action
  play buckler         wear equipment from your hand for this fight. It doesn't need a slot
  clear daze punch     clear a negative card, by discarding the cards you name
  ability              use your adventurer's ability
  end                  end your turn

Looking
  inspect r1           see what an enemy is doing, and what affects it. Leave out the rank to see them all
  log                  see what has happened in this fight, and why
  signs                see what everything does, as the symbols in the real game
  look, map, trees, deck, piles, help, quit

A line from a scenario works too, such as {"walk":true}.
`

// plain are the commands that are just one word.
var plain = map[string]headless.Line{
	"undo": {Undo: true}, "commit": {Commit: true},
	"rest": {Rest: true}, "prepare": {Prepare: true}, "end": {End: true},
	"walk": {Walk: true}, "open": {Open: true}, "ability": {Ability: true},
}

// named are the ones that take a single name, which can be more than one word.
var named = map[string]func(name string) headless.Line{
	"remember": readMemory,
	"unlock":   func(name string) headless.Line { return headless.Line{Tree: sim.TreeID(name)} },

	"equip":   func(name string) headless.Line { return headless.Line{Equip: headless.CardRef(name)} },
	"unequip": func(name string) headless.Line { return headless.Line{Unequip: headless.CardRef(name)} },
	"pick":    func(name string) headless.Line { return headless.Line{Pick: headless.CardRef(name)} },
}

// read turns what you typed into a line.
func read(text string) (headless.Line, error) {
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		return headless.Parse([]byte(text))
	}
	words := strings.Fields(strings.ToLower(text))
	if len(words) == 0 {
		return headless.Line{}, errors.New("type a command, or type help to see them all")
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
	case "move":
		return readMove(rest)
	case "imbue":
		return readImbue(rest)
	case "select", "swap", "force":
		return readSlot(word, rest)
	case "go":
		return readGo(rest)
	case "play":
		return readUse(headless.Line{Play: headless.CardRef(rest[0])}, rest[1:])
	case "activate":
		return readUse(headless.Line{Activate: headless.CardRef(rest[0])}, rest[1:])
	}
	return headless.Line{}, fmt.Errorf("there's no command called %q. Type help to see them all", word)
}

func readPlain(word string) (headless.Line, error) {
	if l, ok := plain[word]; ok {
		return l, nil
	}
	return headless.Line{}, fmt.Errorf("%q needs something after it. Type help to see how to use it", word)
}

func readGo(words []string) (headless.Line, error) {
	to, err := strconv.Atoi(words[0])
	if err != nil || len(words) != 1 || to < 1 {
		return headless.Line{}, errors.New("type the number of the stop to go to, such as: go 3")
	}
	return headless.Line{Go: to}, nil
}

// readImbue also accepts names with spaces, on either side of "into".
func readImbue(words []string) (headless.Line, error) {
	fragment, card, ok := strings.Cut(strings.Join(words, "_"), "_into_")
	if !ok {
		return headless.Line{}, errors.New("type the fragment, and the card to put it in, such as: imbue ember into punch")
	}
	return headless.Line{Imbue: sim.FragmentID(fragment), Into: headless.CardRef(card)}, nil
}

func readMove(words []string) (headless.Line, error) {
	l := headless.Line{Move: headless.CardRef(words[0]), At: new(sim.Rank)}
	if len(words) != 2 {
		return l, errors.New("type what to move, and the rank to move it to, such as: move totem r3")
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
	case l.Imbue != "":
		return []any{"imbue", l.Imbue, "into", l.Into}
	case l.Clear != "":
		return []any{"clear", l.Clear}
	case l.Select > 0:
		return []any{"select", l.Select}
	case l.Swap != "":
		return []any{"swap", l.Swap, l.In}
	case l.Force != "":
		return []any{"force", l.Force, l.In}
	case l.Go != 0:
		return []any{"go", l.Go}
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
	for _, id := range l.Discard {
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
