package sim

import (
	"fmt"
	"strings"
)

// Text is what a card does at its level, for the player. It's worked out from the
// card's numbers, so it can't be wrong about them.
func (c *DelveCard) Text() string {
	var s sentences
	s.monsters(c)
	s.reaching(c)
	s.using(c)
	s.neighbours(c.Kind())
	s.leaving(c.Kind())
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

// number is for anything that only matters if it's more than nothing.
func (s *sentences) number(format string, n int) { s.say(n > 0, format, n) }

func (s *sentences) aura(format string, id AuraID, stacks int) {
	if id != "" {
		s.say(true, format, id.stacked(stacks))
	}
}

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
	for _, g := range k.gains(c.Level) {
		a := g.Aura.Kind()
		s.say(!g.Leader, "each is %s: %s", strings.ToLower(a.Name), a.Text)
		s.say(g.Leader, "one is %s: %s", strings.ToLower(a.Name), a.Text)
	}
	s.aura("%s for each treasure beside it", k.LovesTreasure, 1)
}

// reaching is what happens when you get to it, and what it's worth.
func (s *sentences) reaching(c *DelveCard) {
	k := c.Kind()
	at := func(l Levels) int { return l.At(c.Level) }
	s.number("lose %d health", at(k.Hurts))
	s.number("+%d Strain", at(k.Strain))
	if k.Aura != "" {
		s.say(true, "you're %s: %s", k.Aura.stacked(1), k.Aura.Kind().Text)
	}
	if k.Releases != "" {
		s.say(true, "%s climb out, and you fight them", k.Releases.Kind().Name)
	}
	s.number("dealing with it is -%d threat", at(k.Relief))
	s.number("+%d threat", at(k.Threat))
	s.number("%d gold", at(k.Gold))
	s.number("items to find: %d", at(k.Items))
	s.say(k.Matching > 0, "+%d gold for each other %s beside it", k.Matching, k.Name)
	s.number("hits on the Keeper do %d more", at(k.Collars))
	s.number("%d%% more boons and fewer banes, for the rest of the level", at(k.Favour))
	s.number("%d%% chance of a keepsake, if there's a tree left to open", at(k.Keepsake))
	s.number("clear %d Strain", at(k.Clears))
	s.number("heal %d", at(k.Heals))
	s.number("%d more beside a fire", k.ByFire)
}

// using is what a tool does to the card it's on.
func (s *sentences) using(c *DelveCard) {
	k := c.Kind()
	stacks := k.Stacks.At(c.Level)
	s.say(k.Skips, "skip an obstacle")
	s.aura("monsters start %s", k.MonstersGet, stacks)
	s.aura("you start the fight %s", k.YouGet, stacks)
	s.say(k.Lures, "makes a card a level higher")
	s.say(k.Quiets, "open it without a sound")
	if item := c.InFight(); item != "" {
		s.say(true, "on your belt, in a fight: %s", item.Kind().Text)
	}
}

// neighbours is what it does to the cards beside it.
func (s *sentences) neighbours(k DelveCardKind) {
	s.say(k.Noisy, "monsters beside it are a level higher")
	s.aura("monsters beside it start %s", k.BesideMonsters, 1)
	s.number("treasure beside it is %d level higher", k.Raises)
	s.number("treasure beside it is worth %d%% more", k.Enriches)
	s.number("treasure beside it is worth %d%% less", k.Spoils)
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
	switch {
	case g.Hurts.At(level) > 0:
		return fmt.Sprintf("lose %d health", g.Hurts.At(level))
	case g.Aura != "":
		return fmt.Sprintf("you start your next fight this round %s", strings.ToLower(g.Aura.Kind().Name))
	case g.Threat.At(level) > 0:
		return fmt.Sprintf("+%d threat", g.Threat.At(level))
	case g.Heals.At(level) > 0:
		return fmt.Sprintf("heal %d", g.Heals.At(level))
	}
	return fmt.Sprintf("%d gold", g.Gold.At(level))
}

// With is what a place is for, if you put the right thing there.
func (g GroundKind) With(level int) string {
	var s sentences
	if g.Fight != "" {
		s.say(true, "fight here for these in your deck: %s", cardNames(g.Fight.Kind().cards, loaded.cards))
	}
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
	if g.Fight != "" && k.fights() {
		s.say(true, "in your deck to fight here: %s", cardNames(g.Fight.Kind().cards, loaded.cards))
	}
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
	if found := k.found(level); found != "" {
		s.say(!k.opens(), "you find %s", found)
		s.say(k.opens(), "open it for %s, but +%d threat", found, k.Threat.At(level))
	}
	return s.text()
}

// found is what's in it.
func (k StopKind) found(level int) string {
	var parts sentences
	parts.number("%d gold", k.Gold.At(level))
	parts.number("%d items", k.Items.At(level))
	return strings.Join(parts, " and ")
}

// Way is what it does to the rows that lead there.
func (k StopKind) Way() string {
	var s sentences
	s.say(k.Quiet, "one less fixed card in each row")
	s.number("%d%% more boons", k.Boons)
	s.number("%d%% more banes", k.Banes)
	return s.text()
}
