package sim

import (
	"fmt"
	"strings"
)

// Text is what a card does at its level, for the player. It's worked out from the
// card's numbers, so it can't be wrong about them.
func (c *DelveCard) Text(cat *Catalog) string {
	var s sentences
	k := c.kind(cat)
	if k.Kind == Stopping {
		return StopID(c.ID).kind(cat).Text(cat, c.Level)
	}
	s.say(k.Says != "", "the reward depends on the danger of the last fight before it, or the first fight after it if there was none: %s", k.Says)
	s.monsters(cat, c)
	s.reaching(cat, c)
	if k.Becomes != "" {
		s.say(true, "afterwards, this becomes %s", article(k.Becomes.kind(cat).Name))
	}
	return s.text()
}

// Summary is the short text on a dungeon card. Keep the main outcome
// prominent and leave conditional rewards for the full tip.
func (c *DelveCard) Summary(cat *Catalog) string {
	k := c.kind(cat)
	switch {
	case k.Says != "":
		main, _, _ := strings.Cut(k.Says, ". ")
		return capital(main) + ". Dangerous fights give more."
	case k.fights():
		var line sentences
		line.monsters(cat, c)
		return line.text()
	}
	var line sentences
	line.reaching(cat, c)
	if len(line) == 0 {
		return c.Text(cat)
	}
	return line.text()
}

// said is a whole list, in one sentence.
func said(cat *Catalog, all []rowDeed, level int) string {
	var s sentences
	s.tell(cat, all, level, cat.happening)
	return strings.Join(s, ", ")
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
func (s *sentences) tell(cat *Catalog, all []rowDeed, level int, say func(r rowDeed, n int) string) {
	for r, n := range cat.shownAtLevel(all, level) {
		*s = append(*s, say(r, n))
	}
}

// These are the ways to say it. There's one for each kind of list.

func (cat *Catalog) happening(r rowDeed, n int) string {
	if r.on == youHave {
		return "you get " + r.meaning(cat, n)
	}
	if r.needs == needsDie {
		return r.die.says(cat)
	}
	return r.say(n)
}
func (cat *Catalog) levelled(r rowDeed, n int) string {
	return pick(r.leader, "one has ", "each has ") + r.meaning(cat, n)
}

// number is for anything that only matters if it's more than nothing.
func (s *sentences) number(format string, n int) { s.say(n > 0, format, n) }

// stacked is an aura's name in the middle of a sentence, and how many there are.
func (id AuraID) stacked(cat *Catalog, n int) string {
	return counted(id.Kind(cat).Name, n)
}

// monsters is who you'd fight.
func (s *sentences) monsters(cat *Catalog, c *DelveCard) {
	k := c.kind(cat)
	if k.Hidden {
		s.say(true, "a fight. You find out who it is when you get there")
	} else if k.fights() {
		names := project(c.Who(cat), func(id EnemyID) string { return cat.NewEnemy(id, 0).Name() })
		s.say(true, "fight: %s", together(names))
	}
	s.tell(cat, k.gained(c.Level), c.Level, cat.levelled)
}

// reaching is what happens when you get to it, and what it's worth.
func (s *sentences) reaching(cat *Catalog, c *DelveCard) {
	k := c.kind(cat)
	at := func(l Levels) int { return l.At(c.Level) }
	s.tell(cat, k.onReach, c.Level, cat.happening)
	s.tell(cat, k.onPast, c.Level, cat.happening)
	s.number("items to find: %d", at(k.Items))
	if n := at(k.Collars); n > 0 {
		text := cat.Collared(n)
		s.say(text != "", "%s", text)
	}
	s.tell(cat, k.onNextFight, c.Level, func(r rowDeed, n int) string { return "in the next fight, " + cat.levelled(r, n) })
}

// Rouses is what reaching a level of threat does to every monster, for the player.
func (cat *Catalog) Rouses(seen int) string {
	if seen > mostSeen {
		return "the Keeper comes"
	}
	var newMonsters []string
	for _, k := range cat.DelveCards() {
		if k.Appears(seen) && !k.Appears(seen-1) {
			newMonsters = append(newMonsters, article(k.Name))
		}
	}
	if len(newMonsters) > 0 {
		return "you can meet " + strings.Join(newMonsters, " and ")
	}
	if leastLevel(seen) > leastLevel(seen-1) {
		return fmt.Sprintf("every monster is at least level %d", leastLevel(seen))
	}
	return "the dungeon adds monsters to later deals"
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
	names := project(c.Enemies, Enemy.Name)
	if c.Hidden {
		names = append(names, "someone you can't see yet")
	}
	return together(names)
}

// Text is what a stop is for, on a level of the dungeon.
func (k StopKind) Text(cat *Catalog, level int) string {
	var s sentences
	s.say(k.Says != "", "%s", strings.TrimSuffix(k.Says, "."))
	found, costs := gives(k.onArrive, level, false), gives(k.onArrive, level, true)
	s.say(found != "", "you find %s", found)
	s.say(costs != "", "you %s", costs)
	if len(k.Offers) == 1 { // so there's room to say exactly what it is
		s.say(true, "%s: %s", k.Offers[0].Name, k.Offers[0].Says(cat, level))
	} else if k.Says == "" {
		s.say(len(k.Offers) > 0, "%s", together(project(k.Offers, func(o Offer) string { return o.Name })))
	}
	return s.text()
}

// gives is only the ones that cost you something, or only the others.
func gives(all []rowDeed, level int, costly bool) string {
	var s sentences
	for r, n := range atLevel(all, level) {
		if r.found != nil && r.costly == costly {
			s = append(s, r.found(n))
		}
	}
	return strings.Join(s, " and ")
}
