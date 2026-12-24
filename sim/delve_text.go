package sim

import (
	"fmt"
	"strings"
)

// Text is what a card does at its level, for the player. It's worked out from the
// card's numbers, so it can't be wrong about them.
func (c *DelveCard) Text() string {
	var s sentences
	if c.Kind().Kind == Terrain {
		return c.terrainText() + ". Returns to deck if unused"
	}
	pays := c.Kind().Pays
	s.say(c.Kind().Kind == Prize, "add up the danger of every fight it touches. Earn 1 memory at %d, 2 at %d, 3 at %d", pays[0], pays[1], pays[2])
	s.monsters(c)
	s.reaching(c)
	s.using(c)
	s.neighbours(c)
	s.leaving(c.Kind())
	return s.text()
}

// terrainText shows the actual bonuses for this level, on both sides of combat.
func (c *DelveCard) terrainText() string {
	var you, them []string
	for _, r := range c.Kind().onFight {
		text := r.aura.Kind().scaledText(r.n.At(c.Level))
		if r.yours {
			you = append(you, text)
		} else {
			them = append(them, text)
		}
	}
	mine, theirs := strings.Join(you, ", "), strings.Join(them, ", ")
	if mine == theirs {
		return "Both sides' " + mine
	}
	var s sentences
	s.say(mine != "", "%s", mine)
	s.say(theirs != "", "enemy %s", theirs)
	return s.text()
}

// sentences is a card's text, as it's being written. The order they're added in
// is the order the player reads them.
type sentences []string

func (s sentences) text() string {
	for i, part := range s {
		s[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(s, ". ")
}

func (s *sentences) say(applies bool, format string, args ...any) {
	if applies {
		*s = append(*s, fmt.Sprintf(format, args...))
	}
}

// tell is what a list does at a level, said in the way that fits that kind of list.
func (s *sentences) tell(all []rowDeed, level int, say func(r rowDeed, n int) string) {
	for _, r := range all {
		if n := r.n.At(level); n > 0 {
			*s = append(*s, say(r, n))
		}
	}
}

// These are the ways to say it. There's one for each kind of list.

func happening(r rowDeed, n int) string { return r.say(n) }
func fighting(r rowDeed, n int) string  { return r.starts(n) }
func carrying(r rowDeed, n int) string  { return r.on(n) }
func levelled(r rowDeed, n int) string  { return r.can(n) }

// number is for anything that only matters if it's more than nothing.
func (s *sentences) number(format string, n int) { s.say(n > 0, format, n) }

// stacked is an aura's name in the middle of a sentence, and how many there are.
func (id AuraID) stacked(n int) string {
	name := strings.ToLower(id.Kind().Name)
	if n > 1 {
		return fmt.Sprintf("%s (%d)", name, n)
	}
	return name
}

// monsters is who you'd fight.
func (s *sentences) monsters(c *DelveCard) {
	k := c.Kind()
	if k.fights() {
		var names []string
		for _, id := range c.Who() {
			names = append(names, NewEnemy(id, 0).Name())
		}
		s.say(true, "fight: %s", together(names))
	}
	s.tell(k.gained(c.Level), c.Level, levelled)
}

// reaching is what happens when you get to it, and what it's worth.
func (s *sentences) reaching(c *DelveCard) {
	k := c.Kind()
	at := func(l Levels) int { return l.At(c.Level) }
	s.tell(k.onReach, c.Level, happening)
	if k.Releases != "" {
		s.say(true, "%s climb out, and you fight them", k.Releases.Kind().Name)
	}
	s.tell(k.onPast, c.Level, happening)
	s.number("%d gold", at(k.Gold))
	s.number("items to find: %d", at(k.Items))
	s.number("hits on the Keeper do %d more", at(k.Collars))
	for _, near := range k.forEach {
		s.tell(near.does, c.Level, func(r rowDeed, n int) string { return r.each(k.called(near.who), n) })
	}
}

// called is what a card says for one of its neighbours.
func (k DelveCardKind) called(who string) string {
	switch id := DelveCardID(who); {
	case id == k.ID:
		return "other " + k.Name
	case id.Known():
		return id.Kind().Name
	}
	return who
}

// using is what a tool does to the card it's on.
func (s *sentences) using(c *DelveCard) {
	k := c.Kind()
	s.tell(k.whileOn, c.Level, carrying)
	s.tell(k.onFight, c.Level, fighting)
	if item := c.InFight(); item != "" {
		s.say(true, "on your belt, in a fight: %s", item.Kind().Text)
	}
}

// neighbours is what it does to the cards beside it.
func (s *sentences) neighbours(c *DelveCard) {
	k := c.Kind()
	for _, near := range k.beside {
		who := k.called(near.who)
		if who == string(Monsters) {
			who = "monsters"
		}
		s.tell(near.does, c.Level, func(r rowDeed, n int) string { return r.near(who, n) })
	}
	s.say(k.has(water), "puts out fires")
	s.say(k.Conducts, "joins what's on each side of it")
}

// leaving is what happens to it afterwards.
func (s *sentences) leaving(k DelveCardKind) {
	if k.Becomes != "" {
		s.say(true, "leaves %s", article(k.Becomes.Kind().Name))
	}
}

// Rouses is what reaching a level of threat does to every monster, for the player.
func Rouses(seen int) string {
	switch {
	case seen > mostSeen:
		return "the Keeper comes"
	case leastLevel(seen) > leastLevel(seen-1):
		return fmt.Sprintf("every monster is at least level %d", leastLevel(seen))
	}
	return "every group of monsters is one bigger"
}

// together turns "Rat, Rat, Ogre" into "2 Rats, Ogre".
func together(names []string) string {
	var order []string
	count := map[string]int{}
	for _, n := range names {
		if count[n]++; count[n] == 1 {
			order = append(order, n)
		}
	}
	for i, n := range order {
		if count[n] > 1 {
			order[i] = fmt.Sprintf("%d %ss", count[n], strings.TrimSuffix(n, "s"))
		}
	}
	return strings.Join(order, ", ")
}

// Names is who's in the fight, for the player.
func (c Clash) Names() string {
	var names []string
	for _, e := range c.Enemies {
		names = append(names, e.Name())
	}
	return together(names)
}

// Text is what a place does if you leave it empty, on a level of the dungeon.
func (g GroundKind) Text(level int) string {
	var s sentences
	s.tell(g.onTread, level, happening)
	s.number("%d gold", g.Gold.At(level))
	return strings.Join(s, ", ") // in the middle of a sentence
}

// With is what a place is for, if you put the right thing there.
func (g GroundKind) With(level int) string {
	var s sentences
	s.say(g.onFight != nil, "fight here for these in your deck: %s", cardNames(g.deck(level), loaded.cards))
	s.number("treasure here is worth %d more gold", g.Gold.At(level))
	return s.text()
}

// Under is what a place is doing for the card you've put there, or nothing if it's
// only covered.
func (d *Delve) Under(i int) string {
	c := d.Row[i]
	if c == nil || c.Given || d.Grounds[i] == "" {
		return ""
	}
	g, k := d.Grounds[i].Kind(), c.Kind()
	var s sentences
	s.say(g.onFight != nil && k.fights(), "in your deck to fight here: %s", cardNames(g.deck(d.Level), loaded.cards))
	if k.leavesTreasure() {
		s.number("%d more gold in the treasure", g.Gold.At(d.Level))
	}
	return s.text()
}

// leavesTreasure is whether there'll be treasure there once you're past it.
func (k DelveCardKind) leavesTreasure() bool {
	return k.Kind == Treasure || k.Becomes != "" && k.Becomes.Kind().Kind == Treasure
}

// Text is what a stop on the map is for, on a level of the dungeon.
func (k StopKind) Text(level int) string {
	var s sentences
	s.say(k.Rest, "rest, or press on and make your next path a round shorter")
	s.say(k.Down, "the way down")
	if k.Guard != "" {
		s.say(true, "a level %d %s guards it, or higher if threat is", guardLevel(level), k.Guard.Kind().Name)
	}
	s.say(k.onArrive != nil, "you find %s", k.finds(k.onArrive, level))
	s.say(k.opens(), "open it for %s", k.finds(k.onOpen, level))
	return s.text()
}

// finds is what there is to find, and then what it costs you.
func (k StopKind) finds(all []rowDeed, level int) string {
	var found, costs sentences
	for _, r := range all {
		part := &found
		if r.costly {
			part = &costs
		}
		if n := r.n.At(level); n > 0 {
			*part = append(*part, r.found(n))
		}
	}
	text := strings.Join(found, " and ")
	if len(costs) > 0 && text != "" {
		text += ", but " + strings.Join(costs, " and ")
	}
	return text
}

// Way is what it does to the rows that lead there.
func (k StopKind) Way() string {
	var s sentences
	s.say(k.Quiet, "one less fixed card in each row")
	s.number("%d%% more boons", k.Boons)
	s.number("%d%% more banes", k.Banes)
	return s.text()
}
