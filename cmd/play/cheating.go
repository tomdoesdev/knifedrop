package main

import (
	"slices"
	"strconv"
	"strings"

	"knifedrop/headless"
	"knifedrop/sim"
)

const cheatHelp = `Testing. These change your run however you like. Use the names from a scenario, such as war_horn
  cheat card war horn 3
                       get a card or equipment, with that many stars. In a fight, it goes in your hand
  cheat remove punch   lose one of your cards
  cheat stars punch 2  set how many stars a card has
  cheat imbue ember into punch
                       put any memory fragment into a card. To take it out, use "cheat imbue into punch"
  cheat die loaded die get another die. Add "into die 2" to change your second one. Without a kind, you lose it
  cheat enchant weighted into die 2 side 5
                       put any enchantment on one of your dice. Without a name, you take them all off
  cheat fragment ember carry a memory fragment
  cheat aura slow 2    get 2 stacks of an effect. With 0, you lose all of it
  cheat deck pugilist  swap your cards for the ones a class starts with. Without a class, you have none
  cheat class pugilist
  cheat adventurer pip
  cheat health 40      or max_health, memories, threat, slots, or imbue_slots
  cheat meet merchant  walk straight into a stop, an elite or any other fight on the board
  cheat grid 3         deal any of the grids on this level (recorded grids only)
  cheat refresh        get back your exertion, ability and charges
  cheat win            end the fight
`

// readCheat takes a name that can be more than one word, one of your cards, and a number.
func readCheat(words []string) (headless.Line, error) {
	c := headless.Cheat{Do: sim.CheatKind(words[0])}
	words = words[1:]
	if n := len(words); n > 0 {
		if to, err := strconv.Atoi(words[n-1]); err == nil {
			c.To, words = to, words[:n-1]
		}
	}
	name, onto := words, []string(nil)
	if i := slices.Index(words, "into"); i >= 0 {
		name, onto = words[:i], words[i+1:]
	}
	switch c.Do {
	case sim.CheatDie, sim.CheatEnchant:
		return headless.Line{Cheat: diceCheat(c, name, onto)}, nil
	case sim.CheatStars, sim.CheatRemove:
		name, onto = nil, words
	}
	c.ID, c.On = strings.Join(name, "_"), headless.CardRef(strings.Join(onto, "_"))
	return headless.Line{Cheat: &c}, nil
}

// diceCheat is for one of your dice. The number that was last is a side if it says so.
func diceCheat(c headless.Cheat, name, onto []string) *headless.Cheat {
	c.ID = strings.Join(name, "_")
	last := c.To
	c.To = 0
	if len(onto) > 0 {
		readDie(append(onto, strconv.Itoa(last)), &c.Die, &c.To)
	}
	return &c
}

// cheatWords is the other way round.
func cheatWords(c headless.Cheat) []any {
	words := []any{"cheat", c.Do}
	if c.ID != "" {
		words = append(words, c.ID)
	}
	if c.Die > 0 {
		return append(append(words, "into"), dieWords(c.Die, c.To)...)
	}
	if c.On != "" && c.Do == sim.CheatImbue {
		words = append(words, "into")
	}
	if c.On != "" {
		words = append(words, c.On)
	}
	if c.To != 0 {
		words = append(words, c.To)
	}
	return words
}
