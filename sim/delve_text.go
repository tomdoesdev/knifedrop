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
	for i, part := range s {
		s[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(s, ". ")
}

// sentences is a card's text, as it's being written. The order they're added in
// is the order the player reads them.
type sentences []string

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
		for _, id := range k.enemies(c.Level) {
			names = append(names, NewEnemy(id, 0).Name())
		}
		s.say(true, "fight: %s", together(names))
	}
	if m := c.merged(); m != nil {
		s.aura("each is %s", m.Aura, m.Stacks)
		s.number("%d more join in", len(m.JoinedBy))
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
	s.say(k.Kind == KeyCard, "leave the level. Cards after it come with you, apart from fixed ones")
	s.say(k.Kind == Tool && k.Lost, "lost once it's used")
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
			order[i] = fmt.Sprintf("%d %ss", count[n], n)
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
	case g.Aura != "":
		return fmt.Sprintf("you start your next fight this round %s", strings.ToLower(g.Aura.Kind().Name))
	case g.Threat.At(level) > 0:
		return fmt.Sprintf("+%d threat", g.Threat.At(level))
	case g.Heals.At(level) > 0:
		return fmt.Sprintf("heal %d", g.Heals.At(level))
	}
	return fmt.Sprintf("%d gold", g.Gold.At(level))
}
