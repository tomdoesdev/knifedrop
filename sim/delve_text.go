package sim

import (
	"fmt"
	"strings"
)

// Text is what a card does at its level, for the player. It's worked out from the
// card's numbers, so it can't be wrong about them.
func (c *DelveCard) Text() string {
	var s sentences
	k := c.Kind()
	if k.Kind == Terrain {
		s.say(true, "%s", c.terrainText())
		s.challenge(k.Challenge, c.Level)
		s.say(true, "goes back in the deck if you don't fight in it")
		return s.text()
	}
	s.say(k.Says != "", "pays for the danger of every fight it touches: %s", k.Says)
	s.monsters(c)
	s.reaching(c)
	s.gamble(c)
	s.keeping(k, c.Level)
	s.using(c)
	s.neighbours(c)
	s.leaving(c.Kind())
	return s.text()
}

// Summary is the short text on a dungeon card. Keep the main outcome
// prominent and leave conditional rewards and neighbors for the full tip.
func (c *DelveCard) Summary() string {
	k := c.Kind()
	switch {
	case k.Kind == Terrain:
		return c.terrainText()
	case k.Says != "":
		main, _, _ := strings.Cut(k.Says, ". ")
		return capital(main) + ". More from dangerous fights."
	case k.fights():
		var line sentences
		line.monsters(c)
		return line.text()
	}
	var line sentences
	line.reaching(c)
	line.gamble(c)
	line.using(c)
	line.neighbours(c)
	if len(line) == 0 {
		return c.Text()
	}
	return line.text()
}

// challenge is what terrain asks for, and what comes of it.
func (s *sentences) challenge(c *Challenge, level int) {
	if c == nil {
		return
	}
	s.say(true, "challenge, for every fight in it before you cross: %s", c.Text)
	s.say(true, "if you do, %s", said(c.onKept, level))
	s.say(true, "if not, %s", said(c.onBroken, level))
}

// said is a whole list, in one sentence.
func said(all []rowDeed, level int) string {
	var s sentences
	s.tell(all, level, happening)
	return strings.Join(s, ", ")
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
		s[i] = capital(part)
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
	s.tell(k.onPast, c.Level, happening)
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
		s.say(true, "on your belt, in a fight: %s", item.Kind().Explained())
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
}

// leaving is what happens to it afterwards.
func (s *sentences) leaving(k DelveCardKind) {
	if k.Becomes != "" {
		s.say(true, "leaves %s", article(k.Becomes.Kind().Name))
	}
}

// Resting is what a gap just before a fight does for you.
func Resting() string { return caughtBreath.Kind().Text }

// Rouses is what reaching a level of threat does to every monster, for the player.
func Rouses(seen int) string {
	switch {
	case seen > mostSeen:
		return "the Keeper comes"
	case len(newcomers(seen)) > 0:
		return "you could meet " + strings.Join(newcomers(seen), " and ")
	case leastLevel(seen) > leastLevel(seen-1):
		return fmt.Sprintf("every monster is at least level %d", leastLevel(seen))
	}
	return "every group of monsters is one bigger"
}

// newcomers is the monsters that only start turning up at a level of threat.
func newcomers(seen int) []string {
	var all []string
	for _, k := range DelveCards() {
		if k.Appears(seen) && !k.Appears(seen-1) {
			all = append(all, article(k.Name))
		}
	}
	return all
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

// Text is what a stop on the map is for, on a level of the dungeon.
func (k StopKind) Text(level int) string {
	var s sentences
	for _, r := range k.onArrive {
		s.say(r.here != "", "%s", r.here)
	}
	if k.Guard != "" {
		s.say(true, "a level %d %s guards it, or higher if threat is", guardLevel(level), k.Guard.Kind().Name)
	}
	found := k.finds(k.onArrive, level)
	s.say(found != "", "you find %s", found)
	s.say(k.opens(), "open it for %s", k.finds(k.onOpen, level))
	s.say(k.onMet != nil, "do what each floor asks on the way, and get: %s", said(k.onMet, level))
	s.say(k.onUnmet != nil, "do what each floor asks on the way, or everyone on the last one is: %s", starting(k.onUnmet, level))
	return s.text()
}

// starting is every aura in a list, by name.
func starting(all []rowDeed, level int) string {
	var s sentences
	s.tell(all, level, func(r rowDeed, n int) string { return r.aura.stacked(n) })
	return strings.Join(s, ", ")
}

// finds is what there is to find, and then what it costs you.
func (k StopKind) finds(all []rowDeed, level int) string {
	found, costs := gives(all, level, false), gives(all, level, true)
	if costs != "" && found != "" {
		return found + ", but " + costs
	}
	return found
}

// gives is only the ones that cost you something, or only the others.
func gives(all []rowDeed, level int, costly bool) string {
	var s sentences
	for _, r := range all {
		if n := r.n.At(level); n > 0 && r.found != nil && r.costly == costly {
			s = append(s, r.found(n))
		}
	}
	return strings.Join(s, " and ")
}
