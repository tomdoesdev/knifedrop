package sim

import (
	"fmt"
	"strings"
)

// Text is what a card does at its level, for the player. It's worked out from the
// card's numbers, so it can't be wrong about them.
func (c *DelveCard) Text() string {
	k := c.Kind()
	at := func(l Levels) int { return l.At(c.Level) }
	var parts []string
	say := func(format string, args ...any) { parts = append(parts, fmt.Sprintf(format, args...)) }
	aura := func(id AuraID, n int) string {
		if n > 1 {
			return fmt.Sprintf("%s (%d)", strings.ToLower(id.Kind().Name), n)
		}
		return strings.ToLower(id.Kind().Name)
	}
	if k.fights() {
		names := []string{}
		for _, id := range k.enemies(c.Level) {
			names = append(names, NewEnemy(id, Square{}).Name())
		}
		say("fight: %s", together(names))
	}
	if m := c.merged(); m != nil {
		say("each is %s", aura(m.Aura, m.Stacks))
		if len(m.JoinedBy) > 0 {
			say("%d more join in", len(m.JoinedBy))
		}
	}
	if k.LovesTreasure != "" {
		say("%s for each treasure beside it", aura(k.LovesTreasure, 1))
	}
	if n := at(k.Hurts); n > 0 {
		say("lose %d health", n)
	}
	if n := at(k.Strain); n > 0 {
		say("+%d Strain", n)
	}
	if k.Aura != "" {
		say("you're %s: %s", aura(k.Aura, 1), k.Aura.Kind().Text)
	}
	if k.Releases != "" {
		say("%s climb out, and you fight them", k.Releases.Kind().Name)
	}
	if n := at(k.Relief); n > 0 {
		say("dealing with it is -%d threat", n)
	}
	if n := at(k.Threat); n > 0 {
		say("+%d threat", n)
	}
	if n := at(k.Gold); n > 0 {
		say("%d gold", n)
	}
	if n := at(k.Items); n > 0 {
		say("%d for your pack", n)
	}
	if k.Matching > 0 {
		say("+%d gold for each other %s beside it", k.Matching, k.Name)
	}
	if n := at(k.Collars); n > 0 {
		say("hits on the Keeper do %d more", n)
	}
	if n := at(k.Favour); n > 0 {
		say("%d%% more boons and fewer banes, for the rest of the level", n)
	}
	if n := at(k.Clears); n > 0 {
		say("clear %d Strain", n)
	}
	if n := at(k.Heals); n > 0 {
		say("heal %d", n)
	}
	if k.ByFire > 0 {
		say("%d more beside a fire", k.ByFire)
	}
	if k.Skips {
		say("skip an obstacle")
	}
	if k.MonstersGet != "" {
		say("monsters start %s", aura(k.MonstersGet, at(k.Stacks)))
	}
	if k.YouGet != "" {
		say("you start the fight %s", aura(k.YouGet, at(k.Stacks)))
	}
	if k.Lures {
		say("makes a card a level higher")
	}
	if k.Quiets {
		say("open it without a sound")
	}
	if k.Noisy {
		say("monsters beside it are a level higher")
	}
	if k.BesideMonsters != "" {
		say("monsters beside it start %s", aura(k.BesideMonsters, 1))
	}
	if k.Raises > 0 {
		say("treasure beside it is %d level higher", k.Raises)
	}
	if k.Enriches > 0 {
		say("treasure beside it is worth %d%% more", k.Enriches)
	}
	if k.Spoils > 0 {
		say("treasure beside it is worth %d%% less", k.Spoils)
	}
	if k.has(water) {
		say("puts out fires")
	}
	if k.Conducts {
		say("joins what's on each side of it")
	}
	if k.Becomes != "" {
		say("leaves %s", article(k.Becomes.Kind().Name))
	}
	if k.Kind == KeyCard {
		say("leave the level. Cards after it come with you, apart from fixed ones")
	}
	if k.Kind == Tool && k.Lost {
		say("lost once it's used")
	}
	for i, part := range parts {
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, ". ")
}

// together turns "Rat, Rat, Ogre" into "2 Rat, Ogre".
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
			order[i] = fmt.Sprintf("%d %s", count[n], n)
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
