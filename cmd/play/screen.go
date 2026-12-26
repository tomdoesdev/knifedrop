package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// screen draws what the player knows as text. Anything you could type is shown the
// way you'd type it.
type screen struct {
	io.Writer
	v player.View
}

func (s screen) say(format string, args ...any) { fmt.Fprintf(s, format+"\n", args...) }

// row is something you could type, and what it does.
func (s screen) row(typed, about string) { s.say("  %-26s %s", typed, about) }

// whereabouts is how far you've got. There's no round while you choose a path.
func whereabouts(row *player.Row) string {
	level := fmt.Sprintf("%s: level %d of %d", row.Name, row.Level, row.Levels)
	if row.Phase == sim.Routing {
		return level
	}
	return fmt.Sprintf("%s, round %d", level, row.Round)
}

func (s screen) draw() {
	v := s.v
	threat := fmt.Sprintf("Threat %d", v.Threat)
	if v.Row != nil {
		s.say("%s", whereabouts(v.Row))
		threat += fmt.Sprintf(" (level %d. At %d, %s)", v.Row.Seen, v.Row.NextAt, v.Row.Next)
	}
	health := fmt.Sprintf("Health %d of %d", v.Health, v.MaxHealth)
	if !v.Between {
		health += fmt.Sprintf("   Block %d", v.Block)
	}
	s.say("%s   %s   %s", v.Adventurer.Name, health, threat)
	if v.Strains > 0 || v.Exhaustion > 0 {
		s.say("Strain %d (you become exhausted at %d)   Exhaustion %d", v.Strains, v.ExhaustedAt, v.Exhaustion)
	}
	for _, a := range v.Auras {
		s.condition("Condition: ", a)
	}
	switch {
	case v.Ending != "":
		s.say("\n%s", v.Ending)
	case v.Between:
		s.between()
	default:
		s.fight()
	}
}

func (s screen) between() {
	v := s.v
	if v.Row != nil {
		s.cards(v.Row)
	}
	s.say("\nYou can:")
	for _, c := range v.Choices {
		s.row(write(headless.Record(nil, c.Command)), c.Name+". "+c.Note)
	}
	s.growing()
}

func (s screen) fight() {
	v := s.v
	s.say("\nRound %d   Exertion %d of %d%s", v.Round, v.Exertion, v.BarSize-v.Locked, nextBar(v))
	s.locked()
	s.stopping()
	s.dodging()
	s.footing()
	s.challenges(v.Row)
	if v.Winded {
		s.say("All your exertion is locked. You can only use your quick action, then end your turn. You get all of it back next turn")
	}
	if v.Warning != "" {
		s.say("%s", v.Warning)
	}
	s.say("\nEnemies, from front to back. Close attacks come from the front %d ranks. Ranged attacks come from the back %d:", v.FrontRanks, v.BackRanks)
	for _, e := range v.Enemies {
		s.say("  %s  %s, health %d of %d: %s%s%s%s", e.At, e.Name, e.Health, e.MaxHealth, e.Plan, breaks(e), auras(e.Auras), sheltered(e))
	}
	if len(v.Waiting) > 0 {
		s.say("  Waiting behind them: %s", strings.Join(v.Waiting, ", "))
	}
	if len(v.GettingUp) > 0 {
		s.say("  Getting back up next turn, unless you defeat the others first: %s", strings.Join(v.GettingUp, ", "))
	}
	for _, p := range v.Placed {
		s.placed(p)
	}
	s.coming()
	if v.Drop > 0 {
		s.dropping()
		return
	}
	s.held()
	s.otherwise()
}

// dropping is your hand when it's too full, and you can't do anything else yet.
func (s screen) dropping() {
	s.say("\nYou have too many cards. Cards to discard first: %d. Type drop and their names:", s.v.Drop)
	for _, c := range s.v.Hand {
		name, about := string(c.ID), fmt.Sprintf("%s. %s", c.Name, c.Text)
		if !c.Spare {
			name, about = "("+name+")", about+" (you can't discard this)"
		}
		s.row(name, about)
	}
	if len(s.v.Equipped) > 0 {
		s.say("Equipped: %s", counted(s.v.Equipped, func(c player.Card) sim.CardID { return c.ID }))
	}
}

// nextBar is nothing while you have cards to discard, because it depends on what you keep.
func nextBar(v player.View) string {
	if v.Drop > 0 {
		return ""
	}
	return fmt.Sprintf(". It'll be %d next turn if you end your turn now", v.NextBar)
}

// locked is what overexerting has done to the bar, or could do next.
func (s screen) locked() {
	v := s.v
	if v.Locked > 0 && !v.Winded {
		s.say("Locked exertion: %d of %d. Next turn it'll be %d if you don't overexert", v.Locked, v.BarSize, v.NextLocked)
	}
	if !v.Winded && v.Locks > 0 && v.Locks == v.BarSize-v.Locked {
		s.say("Warning: if you overexert and don't defeat an enemy, you lose your next turn")
	}
}

// stopping is what ending your turn now would do to your health.
func (s screen) stopping() {
	switch {
	case s.v.Dies:
		s.say("Warning: if you end your turn now, you die")
	case s.v.Loses > 0:
		s.say("If you end your turn now, you lose %d health", s.v.Loses)
	}
}

// dodging is what dodging would take if you ended your turn now. How much it saves you is
// already off what they'll hit for.
func (s screen) dodging() {
	if s.v.Dodges.Cost > 0 {
		s.say("If you end your turn now, dodging uses %d exertion", s.v.Dodges.Cost)
	}
}

// footing is how you're standing, and how much you could still dodge.
func (s screen) footing() {
	if text := s.v.Footing.Describe(); text != "" {
		s.say("%s", text)
	}
}

// breaks says what it takes to stop an enemy doing what it's doing.
func breaks(e player.Enemy) string {
	if e.Breaks == 0 {
		return ""
	}
	return fmt.Sprintf(". Do %d damage to break it", e.Breaks)
}

// sheltered says if your hits won't do much, because of someone in front.
func sheltered(e player.Enemy) string {
	if text := e.Shelter.Describe(); text != "" {
		return ". " + text
	}
	return ""
}

// coming is how hard they'll all hit on each of the next few turns, as far as you know.
func (s screen) coming() {
	if len(s.v.Coming) == 0 {
		return
	}
	var later []string
	for _, n := range s.v.Coming[1:] {
		later = append(later, strconv.Itoa(n))
	}
	s.say("This turn you'll take %d damage, after what you block and dodge. On the turns after that, the attacks they've already started will hit for %s", s.v.Coming[0], strings.Join(later, ", "))
}

// held is everything you could use.
func (s screen) held() {
	v := s.v
	s.say("\nHand:")
	for _, c := range v.Chains {
		s.say("  Chain: you've played %s. Play %s to earn %s", strings.Join(c.Done, ", "), strings.Join(c.Left, ", "), c.Earns)
	}
	for _, c := range v.Hand {
		s.card("play", handName(v.Hand, c), c)
	}
	if len(v.Equipped) > 0 {
		s.say("Equipment you're wearing:")
	}
	for _, c := range v.Equipped {
		if !c.Quick {
			s.row("Wearing "+string(c.ID), c.Name+". "+c.Text)
			continue
		}
		s.card("activate", itemName(v.Equipped, c), c)
	}
	s.notes(slices.Concat(notesOn(v.Hand), notesOn(v.Equipped)))
}

func notesOn(cards []player.Card) []sim.Note {
	var all []sim.Note
	for _, c := range cards {
		all = append(all, c.Notes...)
	}
	return all
}

// notes is what everything that's only been named means, once each.
func (s screen) notes(all []sim.Note) {
	said := map[string]bool{}
	for _, n := range all {
		if !said[n.Name] {
			s.say("  %s: %s", n.Name, n.Text)
		}
		said[n.Name] = true
	}
}

// otherwise is what you can do apart from using what you're holding.
func (s screen) otherwise() {
	v := s.v
	s.say("You can also:")
	if v.CanAbility {
		s.row("ability", v.Adventurer.AbilityName+": "+v.Adventurer.Ability)
	}
	s.row("end", "End your turn")
	switch {
	case !v.Quick:
		s.say("You've used your quick action")
	}
}

// itemName is what you'd type for something on your equipment, which only needs a number
// if there's another like it.
func itemName(equipment []player.Card, c player.Card) string {
	if slices.ContainsFunc(equipment, func(o player.Card) bool { return o.ID == c.ID && o.Num != c.Num }) {
		return fmt.Sprintf("%s#%d", c.ID, c.Num)
	}
	return string(c.ID)
}

// handName only needs a number for a bonus card, if you have one of your own as well.
func handName(hand []player.Card, c player.Card) string {
	if c.Item {
		return itemName(hand, c)
	}
	if c.BonusCard && slices.ContainsFunc(hand, func(o player.Card) bool { return o.ID == c.ID && !o.BonusCard }) {
		return fmt.Sprintf("%s#%d", c.ID, c.Num)
	}
	return string(c.ID)
}

// card shows each way to use something, or why there isn't one.
func (s screen) card(verb, name string, c player.Card) {
	typed, about := verb+" "+name, c.Name+". "
	if !c.Quick && !c.Negative {
		about += fmt.Sprintf("Costs %d. ", c.Cost)
	}
	about += withCritical(c.Text, c.Super)
	if c.Quick {
		about += fmt.Sprintf(" (charges left: %d)", c.Uses)
	}
	about += extras(c) + losses(c.Losses)
	switch {
	case c.Clears:
		s.row("clear "+string(c.ID)+" ...", about+" (add the names of the cards to discard)")
	case !c.Playable:
		s.row("("+name+")", about)
	case len(c.Targets) > 0:
		s.say("  %s", about)
		s.targets(typed, c)
	case len(c.Ways) > 0:
		s.say("  %s", about)
		s.ways(typed, c)
	default:
		s.row(typed, about+over(c.Overexerts)+after(c.Then))
	}
}

// withCritical spells out the divider for the terminal.
func withCritical(text, extra string) string {
	if extra == "" {
		return text
	}
	return strings.TrimSuffix(text, ".") + ". " + extra
}

// extras is what a card would do now, on top of what it says.
func extras(c player.Card) string {
	text := ""
	if c.Bonus > 0 && len(c.Words) == 0 {
		text = fmt.Sprintf(" (+%d damage now)", c.Bonus)
	}
	if c.Repeats {
		text += " (happens twice)"
	}
	if c.Continues {
		text += " (next in your chain)"
	}
	if c.Timely {
		text += " (works well now)"
	}
	if c.BonusCard {
		text += " (bonus card)"
	}
	if c.Cheaper > 0 {
		text += fmt.Sprintf(" (costs %d less)", c.Cheaper)
	}
	return text
}

func (s screen) targets(typed string, c player.Card) {
	for _, t := range c.Targets {
		does := fmt.Sprintf("loses %d health", t.Loses)
		if c.Strikes {
			does = "lands there next turn"
		} else if t.Sets {
			does = "places it there"
		}
		s.row(fmt.Sprintf("%s %s", typed, t.At), does+outcome(t)+losses(t.Others)+super(t)+over(c.Overexerts)+after(t.Then))
	}
	if c.Absorbs > 0 {
		s.row(fmt.Sprintf("%s choose %s", typed, sim.Absorb), fmt.Sprintf("use it on yourself, to recover %d exertion", c.Absorbs))
	}
}

// losses follows rank order so a cleave preview reads the same on every redraw.
func losses(byRank map[sim.Rank]int) string {
	var text string
	for at := range sim.Rank(sim.Ranks) {
		if n := byRank[at]; n > 0 {
			text += fmt.Sprintf(" (%s loses %d health)", at, n)
		}
	}
	return text
}

func outcome(t player.Target) string {
	switch {
	case t.Dies:
		return ", and dies"
	case t.Breaks:
		return ", and you break its move"
	}
	return ""
}

func super(t player.Target) string {
	if t.Super {
		return ", with the extra effect for this rank"
	}
	return ""
}

func (s screen) ways(typed string, c player.Card) {
	for _, w := range c.Ways {
		if !w.Works {
			continue
		}
		which := ""
		if w.Finds > 0 {
			which = fmt.Sprintf(" (add the names of %d cards from your draw pile)", w.Finds)
		}
		s.row(fmt.Sprintf("%s choose %s", typed, w.Way), w.Text+which)
	}
}

func over(exerts bool) string {
	if exerts {
		return ", and you'd overexert"
	}
	return ""
}

// after is what doing something would mean for you.
func after(then sim.Aftermath) string {
	text := ""
	switch {
	case then.Dies:
		text = ", and you'd die"
	case then.Loses > 0:
		text = fmt.Sprintf(", and you'd lose %d health this turn", then.Loses)
	}
	if then.Steadies {
		text += ", and you could dodge again"
	}
	return text
}

func (s screen) deck() {
	for _, c := range s.v.Deck {
		cleared := ""
		if c.Cleared > 0 {
			cleared = fmt.Sprintf(", %d cleared", c.Cleared)
		}
		s.say("  %d %-18s Costs %d. %s (%s%s)", c.Count, c.ID, c.Cost, withCritical(c.Text, c.Super), c.From, cleared)
	}
	s.notes(notesIn(s.v.Deck))
}

func notesIn(cards []player.DeckCard) []sim.Note {
	var all []sim.Note
	for _, c := range cards {
		all = append(all, c.Notes...)
	}
	return all
}

func (s screen) piles() {
	s.say("Draw pile, in no order: %s", strings.Join(s.v.Draw, ", "))
	s.say("Discard pile: %s", strings.Join(s.v.Discard, ", "))
	s.say("Defeated enemies: %s", strings.Join(s.v.Graveyard, ", "))
}

func aura(a player.Aura) string {
	name := strings.ToLower(a.Name)
	if a.Stacks > 0 {
		name += fmt.Sprintf(" (%d)", a.Stacks)
	}
	if a.Left > 0 {
		name += fmt.Sprintf(", turns left: %d", a.Left)
	}
	return name
}

// condition is what one does, and everything that gave it to them.
func (s screen) condition(before string, a player.Aura) {
	s.say("%s%s: %s", before, aura(a), a.Text)
	for _, from := range a.From {
		s.say("    %s", from)
	}
}

func auras(all []player.Aura) string {
	text := ""
	for _, a := range all {
		text += "; " + aura(a)
	}
	return text
}

// counted lists things by the name you'd type.
func counted[T any](all []T, id func(T) sim.CardID) string {
	count := map[sim.CardID]int{}
	for _, each := range all {
		count[id(each)]++
	}
	var parts []string
	for _, id := range slices.Sorted(maps.Keys(count)) {
		part := string(id)
		if count[id] > 1 {
			part = fmt.Sprintf("%d %s", count[id], id)
		}
		parts = append(parts, part)
	}
	return cmp.Or(strings.Join(parts, ", "), "nothing")
}

// loadout only offers changes while setting out a board.
func (s screen) loadout(edit bool) {
	s.say("Equipment slots used: %d of %d", len(s.v.Equipped), s.v.Slots)
	for _, c := range s.v.Equipped {
		typed := "Wearing " + string(c.ID)
		if edit {
			typed = "unequip " + itemName(s.v.Equipped, c)
		}
		s.row(typed, c.Name+". "+c.Text)
	}
	if edit {
		s.pack()
	}
}

func (s screen) pack() {
	for _, c := range s.v.Pack {
		name := itemName(s.v.Pack, c)
		about := fmt.Sprintf("%s. Costs %d. %s", c.Name, c.Cost, c.Text)
		if c.Playable {
			s.row("equip "+name, about)
		} else {
			s.row("("+name+")", about+" (no free slot)")
		}
	}
}
