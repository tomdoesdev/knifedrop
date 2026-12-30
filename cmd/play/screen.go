package main

import (
	"fmt"
	"io"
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
	v       player.View
	catalog *sim.Catalog // the same definitions used by the run
}

func (s screen) say(format string, args ...any) { fmt.Fprintf(s, format+"\n", args...) }

// row is something you could type, and what it does.
func (s screen) row(typed, about string) { s.say("  %-26s %s", typed, about) }

// whereabouts is how far you've got. There's no round while you choose a path.
func whereabouts(row *player.Row) string {
	if v := row.Stacks; v != nil {
		return fmt.Sprintf("%s · Level %d of %d · %d/%d wins", row.Name, row.Level, row.Levels, v.Wins, v.Goal)
	}
	return fmt.Sprintf("%s: level %d of %d, grid %d of %d", row.Name, row.Level, row.Levels, row.Round, len(row.Grids))
}

// block says how much of it is permanent, if any is.
func block(v player.View) string {
	if v.KeptBlock == 0 {
		return fmt.Sprintf("Block %d", v.Block)
	}
	return fmt.Sprintf("Block %d (%d permanent)", v.Block, v.KeptBlock)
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
		health += "   " + block(v)
	}
	s.say("%s   %s   %s", v.Adventurer.Name, health, threat)
	if v.Strains > 0 {
		s.say("Strain in your deck until this fight ends: %d", v.Strains)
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
	if len(v.Choices) > 0 {
		s.say("\nYou can:")
	}
	for _, c := range v.Choices {
		s.row(write(headless.Record(nil, c.Command)), c.Name+". "+c.Note)
	}
	s.growing()
}

func (s screen) fight() {
	v := s.v
	if v.Dice != nil {
		s.dice()
	} else {
		s.say("\nRound %d   Exertion left: %d. Used: %d. If you end your turn now, you'll have %s next turn", v.Round, v.Left(), v.Exertion, exertionLeft(v.Next()))
		s.locked()
	}
	s.stopping()
	s.dodging()
	s.footing()
	if v.Winded {
		s.say("You're out of breath. You can only use an item or your ability, then end your turn")
	}
	s.say("\nEnemies, from front to back. Close attacks come from the front %d ranks. Ranged attacks come from the back %d:", v.FrontRanks, v.BackRanks)
	for _, e := range v.Enemies {
		s.say("  %s  %s, health %d of %d: %s%s%s%s", e.At, e.Name, e.Health, e.MaxHealth, e.Plan, breaks(e), auras(e.Auras), sheltered(e)+guarding(e))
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
	s.held()
	s.otherwise()
}

func exertionLeft(b sim.Bar) string {
	if b.Winded {
		return "none, because you lose that turn"
	}
	if b.Locked > 0 {
		return fmt.Sprintf("%d left and %d locked", b.Left(), b.Locked)
	}
	return fmt.Sprintf("%d left", b.Left())
}

// locked is what overexerting has done to the bar, or could do next.
func (s screen) locked() {
	v := s.v
	if v.Locked > 0 {
		s.say("Locked until this fight ends: %d of %d exertion", v.Locked, v.BarSize)
	}
	if !v.Winded && v.CostsATurn {
		s.say("Warning: if you overexert and don't defeat an enemy, you lose your next turn")
	}
}

// stopping is what ending your turn now would do to your health.
func (s screen) stopping() {
	switch {
	case s.v.Unknown:
		s.say("Nobody can tell what happens if you end your turn now")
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

// guarding says who it's about to guard.
func guarding(e player.Enemy) string {
	if e.Guards == "" {
		return ""
	}
	return ". It will guard the " + e.Guards
}

// sheltered says if your hits won't do much, because someone's taking them.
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
	if v.CanRedraw {
		s.say("  Once this fight, you can swap cards you don't want: redraw, and then their names")
	}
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
		s.card("activate", handName(v.Equipped, c), c)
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
			s.say("  %s: %s", n.Name, n.Whole())
		}
		said[n.Name] = true
	}
}

// otherwise is what you can do apart from using what you're holding.
func (s screen) otherwise() {
	v := s.v
	s.say("You can also:")
	if v.Dice != nil {
		s.bending()
	} else if v.CanAbility {
		s.row("ability", fmt.Sprintf("%s (%d left): %s", v.Adventurer.AbilityName, v.AbilityLeft, v.Adventurer.Ability))
	}
	s.row("end", "End your turn")
	if v.UsedItem {
		s.say("You've used an item this turn")
	}
	if v.UsedAbility {
		s.say("You've used your ability this turn")
	}
}

// costing leaves out equipment, which is always free.
func (s screen) costing(item bool, cost int, dice sim.DiceCost) string {
	switch {
	case item:
		return ""
	case s.v.Adventurer.Dice > 0:
		return fmt.Sprintf("Costs: %s. ", dice)
	}
	return fmt.Sprintf("Costs %d. ", cost)
}

// Number duplicate cards so upgraded, imbued and bonus copies can be chosen separately.
func handName(hand []player.Card, c player.Card) string {
	if slices.ContainsFunc(hand, func(o player.Card) bool { return o.ID == c.ID && o.Num != c.Num }) {
		return fmt.Sprintf("%s#%d", c.ID, c.Num)
	}
	return string(c.ID)
}

// card shows each way to use something, or why there isn't one.
func (s screen) card(verb, name string, c player.Card) {
	typed, about := verb+" "+name, c.Name+". "
	if !c.Quick && !c.Negative {
		about += s.costing(c.Item, c.Cost, c.Dice)
		if c.CostVaries {
			about = strings.TrimSuffix(about, ". ") + " or more, depending on who you aim it at. "
		}
	}
	about += withCritical(c.Text, c.Super)
	if c.Quick {
		about += fmt.Sprintf(" (charges left: %d)", c.Uses)
	}
	about += extras(c) + losses(c.Losses)
	defer s.enchanting(c.Enchants)
	defer s.charging(name, c)
	switch {
	case c.Clears:
		s.row("clear "+name+" ...", about+" (add the names of the cards to discard)")
	case !c.Playable:
		s.row("("+name+")", about)
	case len(c.Targets) > 0:
		s.say("  %s", about)
		s.targets(typed, c)
	case len(c.Ways) > 0:
		s.say("  %s", about)
		s.ways(typed, c)
	default:
		s.row(typed+with(c.Pays), about+over(c.Overexerts)+after(c.Then)+s.still(c.Then.Turn))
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
	if c.RepeatSource != "" {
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
		if c.CostVaries {
			does = fmt.Sprintf("costs %d, ", t.Cost) + does
		}
		s.row(fmt.Sprintf("%s %s%s", typed, t.At, with(t.Pays)), does+outcome(t)+losses(t.Others)+super(t)+over(c.Aimed(&t).Overexerts)+after(t.Then)+s.still(t.Then.Turn))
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
		if w.Finds > 0 {
			s.findOptions()
		}
	}
}

// List search options in public order, with the exact references accepted
// by the parser. Cards with different growth are separate rows.
func (s screen) findOptions() {
	for _, card := range s.v.Search {
		var refs []string
		for _, num := range card.Numbers {
			refs = append(refs, fmt.Sprintf("%s#%d", card.ID, num))
		}
		label := card.Name
		if card.MostStars > 1 {
			label += " " + strings.Repeat("★", card.Stars)
		}
		if card.Fragment != nil {
			label += " + " + card.Fragment.Name
		}
		s.row(strings.Join(refs, " "), label)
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
	case then.Uncertain:
		text = ", and the turn depends on what you draw"
	case then.Turn != nil && then.Turn.Uncertain:
		text = ", and the turn depends on what you roll next"
	case then.Dies:
		text = ", and you'd die"
	case then.Loses > 0:
		text = fmt.Sprintf(", and you'd lose %d health this turn", then.Loses)
	}
	if then.Steadies {
		text += ", and you could dodge again"
	}
	if then.Next != nil {
		text += ". Exertion next turn: " + exertionLeft(*then.Next)
	}
	return text
}

// still is what would keep coming after you'd used something, if that's changed.
func (s screen) still(turn *sim.TurnPreview) string {
	if turn == nil || slices.Equal(turn.Coming, s.v.Coming) {
		return ""
	}
	var later []string
	for _, n := range turn.Coming[1:] {
		later = append(later, strconv.Itoa(n))
	}
	return fmt.Sprintf(". Then you'd take %d damage this turn, and %s on the turns after", turn.Coming[0], strings.Join(later, ", "))
}

func (s screen) deck() {
	for _, c := range s.v.Deck {
		cleared := ""
		if c.Cleared > 0 {
			cleared = fmt.Sprintf(", %d cleared", c.Cleared)
		}
		s.say("  %d %-18s %s%s (%s%s)", c.Count, c.ID, s.costing(c.Item, c.Cost, c.Dice), withCritical(c.Text, c.Super), c.From, cleared)
	}
	s.notes(notesIn(s.v.Deck))
	s.ownDice()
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
	name := counted(a)
	if a.Left > 0 {
		name += fmt.Sprintf(", turns left: %d", a.Left)
	}
	return name
}

func counted(a player.Aura) string {
	name := strings.ToLower(a.Name)
	if a.Stacks > 0 {
		name += fmt.Sprintf(" (%d)", a.Stacks)
	}
	return name
}

// condition is what one does, and how long it's for.
func (s screen) condition(before string, a player.Aura) {
	lasts := ""
	if a.Lasts != "" {
		lasts = " (" + a.Lasts + ")"
	}
	s.say("%s%s: %s%s", before, counted(a), a.Text, lasts)
}

func auras(all []player.Aura) string {
	text := ""
	for _, a := range all {
		text += "; " + aura(a)
	}
	return text
}

// loadout only offers changes while you plan a grid, or at a stop.
func (s screen) loadout(edit bool) {
	s.say("Equipment slots used: %d of %d", len(s.v.Equipped), s.v.Slots)
	for _, c := range s.v.Equipped {
		typed := "Wearing " + string(c.ID)
		if edit {
			typed = "unequip " + string(c.ID)
		}
		s.row(typed, c.Name+". "+c.Text)
		s.merging(c, edit)
	}
	if edit {
		s.pack()
	}
}

func (s screen) pack() {
	for _, c := range s.v.Pack {
		about := c.Name + ". " + c.Text
		if c.Playable {
			s.row("equip "+string(c.ID), about)
		} else {
			s.row("("+string(c.ID)+")", about+" (no free slot)")
		}
		s.merging(c, true)
	}
}

// merging is how many spares you have of a piece, and whether you could use them.
func (s screen) merging(c player.Card, edit bool) {
	if !edit || c.Copies.Spares == 0 {
		return
	}
	s.say("      %s", c.Copies.Describe())
	if c.Copies.Can {
		s.row("merge "+string(c.ID), fmt.Sprintf("Use %d spares to give it another star", c.Copies.Needs))
	}
}

// dice is what you have to pay with, instead of exertion.
func (s screen) dice() {
	d := s.v.Dice
	s.say("\nRound %d   Your dice: %s   Dice next turn: %d", s.v.Round, showing(d.Now), d.Next)
	for _, n := range d.Notes {
		s.say("  %s: %s", n.Name, n.Text)
	}
	if len(d.Kept) > 0 {
		s.say("Kept for next turn: %s", showing(d.Kept))
	}
}

func showing(dice []player.Die) string {
	if len(dice) == 0 {
		return "none left"
	}
	var all []string
	for _, d := range dice {
		all = append(all, called(d))
	}
	return strings.Join(all, ", ")
}

// called is what it shows, and what's working on it.
func called(d player.Die) string {
	if len(d.Names) == 0 {
		return strconv.Itoa(d.Shows)
	}
	return fmt.Sprintf("%d %s", d.Shows, strings.Join(d.Names, " and "))
}

// with is how to type which dice you're using.
func with(dice []sim.DieRef) string {
	if len(dice) == 0 {
		return ""
	}
	text := " with"
	for _, d := range dice {
		text += " " + d.String()
	}
	return text
}

// charging is for a card you could put dice towards.
func (s screen) charging(name string, c player.Card) {
	if s.v.Dice != nil && c.Dice.Left() > 0 && len(s.v.Dice.Now) > 0 {
		s.row("charge "+name+" with ...", fmt.Sprintf("Add up some dice. It needs %d more, and keeps what you add. Play it once it's full", c.Dice.Left()))
	}
}

// enchanting is how to choose a die for something to enchant.
func (s screen) enchanting(e *sim.Enchanting) {
	if e == nil {
		return
	}
	on, which := "on "+strconv.Itoa(s.v.Dice.Now[0].Shows), ""
	if e.OneSide {
		on, which = on+" side 1", ", and on which side"
	}
	s.say("    Add %q to choose which die gets %s%s", on, e.Name, which)
}

// bending is what you could do about your dice.
func (s screen) bending() {
	v := s.v
	if v.CanAbility {
		about := fmt.Sprintf("%s (%d left): %s", v.Adventurer.AbilityName, v.AbilityLeft, v.Adventurer.Ability)
		if len(v.Dice.Bends) == 0 {
			s.row("ability", about)
			s.enchanting(v.Dice.Enchants)
		} else {
			s.row("ability with ...", about)
			s.bend(v.Dice.Bends[0])
		}
	}
	if v.Dice.CanBorrow {
		s.row("borrow", fmt.Sprintf("Take a die from your next turn, and roll it now. Dice next turn: %d", v.Dice.Next-1))
		for _, d := range v.Dice.Lendables {
			s.row(fmt.Sprintf("borrow %d", d.Own), "Take your "+d.Name)
		}
	}
}

// bend is one example, which shows how to type the rest.
func (s screen) bend(b sim.Bend) {
	typed := "ability" + with(b.Names)
	about := fmt.Sprintf("Your %d becomes a %s", b.Before.Shows, b.Into)
	if b.To > 0 {
		typed += fmt.Sprintf(" to %d", b.To)
	}
	if b.Side > 0 {
		typed += fmt.Sprintf(" side %d", b.Side)
	}
	if b.Keeps {
		about = fmt.Sprintf("You keep the %d for next turn", b.Before.Shows)
	}
	if b.Loses > 0 {
		about += fmt.Sprintf(", and you lose %d health", b.Loses)
	}
	s.say("    Such as: %s. %s", typed, about)
}
