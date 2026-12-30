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

const stairHelp = `The Hollow Stair (recorded grids)
  select 2             pick an open card in this row
  swap quiet_corner 12 swap a card from your hand with an open card
  force skeletons 13   use a monster to reach a locked card. You fight that monster too
  scout select 2       see what select, swap, or force would do, without doing it
  undo                 take back your last pick
  commit               start walking, once you've picked a card from every row
  walk                 go on to the next card on your route
  level                see this level's grids
`

const stackHelp = `Three Stacks
  use 2                fight or visit the face-up encounter on stack 2
  pass 1               give up this room and any unsold stock for the run
  tool <name> 1        use a carried tool on stack 1, using the name shown on the table
  leave                leave the merchant here or move on from Camp
  keeper               fight the Keeper when you reach the approach
  level                see this level's progress and remembered cards
`

const help = `
Between fights
  equip war horn       put equipment in a slot, so you start fights with it. You can do this
                       any time before a fight. To put it back in your deck, use "unequip war horn"
  merge war horn       use up spare copies to give your equipment another star
  pick grit            take a card or memory fragment you've been offered, or "pick none"
  reroll               ask for other memory fragments. You can do this once
  If you have two of a card, add its number, such as "equip war_horn#12"

Stops
  take sleep           take what a camp, merchant, vault or event offers you
  take dream on punch  the same, for one of your cards
  take sharpen on die 2 side 5
                       the same, for one of your dice. Only add a side if it asks for one
  take catch the echo copy ember
                       the same, for one of your memory fragments
  take war horn give shepherds crook shepherds crook
                       swap spare copies for equipment on sale, instead of paying

Your cards, any time between fights
  imbue ember into punch
                       put a memory fragment into one of your cards, for the rest of the run
  classes              see every class, and its fragments

Fighting
  play punch r1        play a card on an enemy. If there's only one, you can leave out the rank
  play feint r1 with 1 4
                       if you roll dice, choose which ones to use, by what they show. If you
                       don't, it uses the lowest ones that work. If 2 show the same, add an
                       enchantment, such as 4:jagged
  charge haymaker with 5 2
                       put dice towards a card that needs them to add up. It keeps them until the
                       fight ends. Once it's full, you can play it without any dice
  ability with 3       change a die. Some abilities need 2, such as "ability with 3 5", or a number,
                       such as "ability with 3 to 5"
                       If a few sides have the number, you can say which, such as "to 5 side 2"
  play whet r1 with 3 on 5
                       if something enchants a die, choose which one. If you don't, it's the lowest one
                       you have left. If it goes on one side, you can say which, such as "on 5 side 2"
  borrow               take a die from your next turn, and roll it now
  borrow 2             choose which of your own dice that is
  play lightning choose absorb
                       use Lightning on yourself, if you have an effect that lets you
  move totem r3        move something you've placed, if you have an effect that lets you.
                       It takes the place of your ability this turn
  play grit choose find punch roundhouse
                       choose what the card does. Use a number like punch#3 to find a particular copy
  activate grudge plate r2
                       use a charge from equipment you're wearing. You can use one item each turn
  play war horn        wear equipment from your hand for this fight. It's free, and doesn't need a slot
  clear daze punch     clear a negative card, by discarding the cards you name
  ability [r2]         use your adventurer's ability, aiming if needed
  redraw daze punch    once each fight, swap cards in your hand for others.
                       The ones you name go back into your draw pile
  end                  end your turn

Looking
  inspect r1           see what an enemy is doing, and what affects it. Leave out the rank to see them all
  log                  see what has happened in this fight, and why
  signs                see what everything does, as the symbols in the real game
  look, classes, deck, piles, help, quit
  help cheat           see how to change your run, to test something

A line from a scenario works too, such as {"pick":"none"}.
`

// plain are the commands that are just one word.
var plain = map[string]headless.Line{
	"leave": {Leave: true}, "keeper": {Keeper: true},
	"undo": {Undo: true}, "commit": {Commit: true},
	"reroll": {Reroll: true}, "end": {End: true},
	"walk": {Walk: true}, "ability": {Ability: true}, "borrow": {Borrow: true},
}

// named are the ones that take a single name, which can be more than one word.
var named = map[string]func(name string) headless.Line{
	"equip":   func(name string) headless.Line { return headless.Line{Equip: headless.CardRef(name)} },
	"unequip": func(name string) headless.Line { return headless.Line{Unequip: headless.CardRef(name)} },
	"merge":   func(name string) headless.Line { return headless.Line{Merge: headless.CardRef(name)} },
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
		return line(strings.Join(rest, "_")), nil // so "war horn" works
	}
	switch word {
	case "cheat":
		return readCheat(rest)
	case "clear":
		return headless.Line{Clear: headless.CardRef(rest[0]), Discard: cards[headless.CardRef](rest[1:])}, nil
	case "redraw":
		return headless.Line{Redraw: cards[headless.CardRef](rest)}, nil
	case "move":
		return readMove(rest)
	case "imbue":
		return readImbue(rest)
	case "take":
		return readTake(rest), nil
	case "use", "pass", "tool":
		return readStack(word, rest)
	case "select", "swap", "force":
		return readSlot(word, rest)
	case "play":
		return readUse(headless.Line{Play: headless.CardRef(rest[0])}, rest[1:])
	case "charge":
		return readUse(headless.Line{Charge: headless.CardRef(rest[0])}, rest[1:])
	case "ability":
		return readUse(headless.Line{Ability: true}, rest)
	case "borrow":
		own, err := strconv.Atoi(rest[0])
		return headless.Line{Borrow: true, To: own}, err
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
		l.Choose, l.Find = sim.Way(words[1]), cards[headless.CardRef](words[2:])
		return nil, nil
	case words[0] == "with" && len(words) > 1:
		return readDice(l, words[1:])
	case words[0] == "to" && len(words) > 1:
		return readNumber(&l.To, words[1:])
	case words[0] == "on" && len(words) > 1:
		die, err := sim.ReadDieRef(words[1])
		l.Die = &die
		return words[2:], err
	case words[0] == "side" && len(words) > 1:
		return readNumber(&l.Side, words[1:])
	}
	l.At = new(sim.Rank)
	return words[1:], l.At.UnmarshalText([]byte(words[0]))
}

func readNumber(n *int, words []string) ([]string, error) {
	var err error
	*n, err = strconv.Atoi(words[0])
	return words[1:], err
}

// readDice takes every die, such as 5 or 5:jagged, and leaves whatever comes after them.
func readDice(l *headless.Line, words []string) ([]string, error) {
	for len(words) > 0 {
		die, err := sim.ReadDieRef(words[0])
		if err != nil {
			break
		}
		l.Dice, words = append(l.Dice, die), words[1:]
	}
	if l.Dice == nil {
		return nil, errors.New("type what your dice show after \"with\", such as: play jab with 3")
	}
	return words, nil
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
	case l.Cheat != nil:
		return cheatWords(*l.Cheat)
	case l.Move != "":
		return []any{"move", l.Move}
	case l.Imbue != "":
		return []any{"imbue", l.Imbue, "into", l.Into}
	case l.Take != "":
		return takeWords(l)
	case l.Stack != 0, l.Pass != 0:
		return stackWords(l)
	case l.Clear != "":
		return []any{"clear", l.Clear}
	case len(l.Redraw) > 0:
		return []any{"redraw"}
	case l.Select > 0:
		return []any{"select", l.Select}
	case l.Swap != "":
		return []any{"swap", l.Swap, l.In}
	case l.Force != "":
		return []any{"force", l.Force, l.In}
	case l.Equip != "":
		return []any{"equip", l.Equip}
	case l.Unequip != "":
		return []any{"unequip", l.Unequip}
	case l.Merge != "":
		return []any{"merge", l.Merge}
	case l.Pick != "":
		return []any{"pick", l.Pick}
	case l.Play != "":
		return []any{"play", l.Play}
	case l.Charge != "":
		return []any{"charge", l.Charge}
	case l.Ability:
		return []any{"ability"}
	case l.Borrow:
		return []any{"borrow", l.To}
	case l.Activate != "":
		return []any{"activate", l.Activate}
	}
	return nil
}

// details is everything after that.
func details(l headless.Line) []any {
	var words []any
	for _, id := range slices.Concat(l.Discard, l.Redraw) {
		words = append(words, id)
	}
	if l.At != nil {
		words = append(words, *l.At)
	}
	words = append(words, usingDice(l)...)
	if l.Choose != "" {
		words = append(words, "choose", l.Choose)
	}
	for _, id := range l.Find {
		words = append(words, id)
	}
	return words
}

func usingDice(l headless.Line) []any {
	var words []any
	if len(l.Dice) > 0 {
		words = append(words, "with")
	}
	for _, n := range l.Dice {
		words = append(words, n)
	}
	if l.To > 0 && !l.Borrow {
		words = append(words, "to", l.To)
	}
	if l.Die != nil {
		words = append(words, "on", *l.Die)
	}
	if l.Side > 0 {
		words = append(words, "side", l.Side)
	}
	return words
}

func same(a, b headless.Line) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
