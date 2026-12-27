package sim

import (
	"cmp"
	"fmt"
	"slices"
)

// Subject is someone who can have auras: You, or an enemy, counting from 1.
type Subject int

const You Subject = 0

// source is what gave someone an aura. It's empty for the rules themselves.
type source struct {
	name  string // a card, an item, an adventurer, or another aura
	enemy Subject
	worn  int // the number of the equipment, if you have it because you're wearing that
	using int // 1 more than the number of the card you're using, if you only have it until that's done

	keeps bool // it's an aura that's keeping up another, which keeping.go explains
}

// grant is one source's part in an aura. They're all kept apart, so using up
// one source's part can leave another's.
type grant struct {
	on     Subject
	aura   AuraID
	from   source
	stacks int
	left   int // turns, 0 if time doesn't end it, or expired
	until  Until
}

const expired = -1

// endsBefore is whether time would end one grant before another.
func (g grant) endsBefore(o grant) bool { return g.left > 0 && (o.left == 0 || g.left < o.left) }

// countDown takes away a turn, unless time doesn't end it.
func (g *grant) countDown() {
	if g.left <= 0 {
		return
	}
	if g.left--; g.left == 0 {
		g.left = expired
	}
}

// sameAs is whether two grants only differ by how much they give, and for how long.
func (g grant) sameAs(o grant) bool {
	return g.on == o.on && g.aura == o.aura && g.from == o.from && g.until == o.until
}

// heldAura is one aura that someone has, whichever grants are keeping it up.
type heldAura struct {
	who Subject
	id  AuraID
}

func (h heldAura) keptBy(g grant) bool { return g.on == h.who && g.aura == h.id }

// Stacks is how many of an aura someone has, up to its limit. If more of it only lasts
// longer, that's the strongest part of it.
func (f *Fight) Stacks(who Subject, id AuraID) int {
	return f.stacksWhere(id, heldAura{who, id}.keptBy)
}

// stacksWhere only counts some of the grants of an aura.
func (f *Fight) stacksWhere(id AuraID, counts func(grant) bool) int {
	n, a := 0, id.Kind()
	for _, g := range f.grants {
		switch {
		case !counts(g) || f.paused(g):
		case a.more == lastsLonger:
			n = max(n, g.stacks)
		default:
			n += g.stacks
		}
	}
	return min(n, a.MaxStacks)
}

// AuraOn is an aura as someone sees it, with every source added together.
type AuraOn struct {
	Aura
	on     holder
	Stacks int
	Left   int     // turns until the last of it ends, or 0 for the rest of the fight
	Parts  []Share // where it all came from
}

// Share is what one source gave someone.
type Share struct {
	From   string // for the player, or nothing if it's only from itself
	Stacks int
	Term
}

// Adds is how much an aura adds to a number, with every stack counted.
func (a AuraOn) Adds(s Stat) int { return a.Stacks * a.adds(s) }

// Explain is what it's doing to whoever has it, with every stack counted, and what ends it if
// that's the same for all of it.
func (a AuraOn) Explain() string {
	var t Term
	for i, p := range a.Parts {
		if i > 0 && p.Until != t.Until {
			return a.words(a.Stacks, a.on)
		}
		t.Until = p.Until
	}
	return a.explained(a.Stacks, a.on, t)
}

// Sources is each thing that gave them some, and how long it's for, if there's anything to
// say that the total doesn't.
func (a AuraOn) Sources() []string {
	from := []string{}
	for _, p := range a.Parts {
		if len(a.Parts) == 1 && p.From == "" {
			return from
		}
		from = append(from, p.describe())
	}
	return from
}

func (p Share) describe() string {
	return fmt.Sprintf("%d from %s%s", p.Stacks, cmp.Or(p.From, "something in this fight"), p.words())
}

// include counts one more grant.
func (a *AuraOn) include(g grant) {
	switch {
	case a.Parts == nil:
		a.Left = g.left
	case a.Left == 0 || g.left == 0:
		a.Left = 0
	case a.more == lastsLonger:
		a.Left += g.left
	default:
		a.Left = max(a.Left, g.left)
	}
	a.Parts = append(a.Parts, Share{From: g.from.called(g.aura), Stacks: g.stacks, Term: Term{Turns: g.left, Until: g.until}})
}

// called is how to say what a source is, or nothing if that says nothing new.
func (s source) called(gave AuraID) string {
	switch {
	case s.name == string(gave):
		return ""
	case CardID(s.name).Known():
		return CardID(s.name).Kind().Name
	case AuraID(s.name).Known():
		return AuraID(s.name).Kind().Name
	case AdventurerID(s.name).Known():
		return AdventurerID(s.name).Kind().AbilityName
	}
	return s.name
}

// Auras lists what someone has, oldest first. It leaves out anything that's paused.
func (f *Fight) Auras(who Subject) []AuraOn {
	var on []AuraOn
	for _, g := range f.grants {
		if g.on != who || f.paused(g) {
			continue
		}
		i := slices.IndexFunc(on, func(a AuraOn) bool { return a.ID == g.aura })
		if i < 0 {
			i = len(on)
			on = append(on, AuraOn{Aura: g.aura.Kind(), on: holderOf(who), Stacks: f.Stacks(who, g.aura)})
		}
		on[i].include(g)
	}
	return on
}

// Has says whether any of someone's auras has an effect. The rest of the game
// should ask this, and not where the effect came from.
func (f *Fight) Has(who Subject, id EffectID) bool {
	return slices.ContainsFunc(f.grants, func(g grant) bool { return g.on == who && g.aura.Kind().has(id) && !f.paused(g) })
}

// extra is what someone's auras add to a number.
func (f *Fight) extra(who Subject, s Stat) int {
	n := 0
	for _, a := range f.Auras(who) {
		n += a.Adds(s)
	}
	return n
}

// as does something in someone's name, so any auras it gives out know where they
// came from.
func (f *Fight) as(from source, do func()) {
	was := f.source
	f.source = from
	do()
	f.source = was
}

// SetAura gives someone an aura they start the fight with, so nothing reacts.
func (f *Fight) SetAura(who Subject, a AuraStack) {
	i := f.enemyNumbered(who)
	if i < 0 {
		f.put(who, a.Aura, source{name: a.From}, a.Stacks, a.Term)
		return
	}
	// Fixed starts and scenario setups already have a clock. Adjust it
	// by the change in wind-up so multiple sources respect the stack cap.
	e := &f.Enemies[i]
	before := e.extraWindup(e.move())
	f.put(who, a.Aura, source{name: a.From}, a.Stacks, a.Term)
	more := e.extraWindup(e.move()) - before
	e.left = max(1, e.left+more)
}

func (f *Fight) put(who Subject, id AuraID, from source, stacks int, t Term) {
	if stacks <= 0 {
		return
	}
	a := id.Kind()
	t = t.or(a.usual)
	if a.more == startsAgain {
		f.startAgainFrom(heldAura{who, id}, t.Turns)
	}
	given := grant{on: who, aura: id, from: from, stacks: min(stacks, a.MaxStacks), left: t.Turns, until: t.Until}
	if a.more == lastsLonger {
		f.lengthen(given)
	} else {
		f.addTo(given, a.MaxStacks)
	}
	f.setPace(who)
	f.keepUp()
}

// startAgainFrom makes everything that time would end last as long as the newest of it.
func (f *Fight) startAgainFrom(h heldAura, turns int) {
	for i := range f.grants {
		if g := &f.grants[i]; h.keptBy(*g) && g.left > 0 {
			g.left = turns
		}
	}
}

// addTo joins more of the same, if it'll end at the same time.
func (f *Fight) addTo(more grant, most int) {
	i := slices.IndexFunc(f.grants, func(g grant) bool { return g.sameAs(more) && g.left == more.left })
	if i < 0 {
		f.grants = append(f.grants, more)
		return
	}
	f.grants[i].stacks = min(f.grants[i].stacks+more.stacks, most)
}

// lengthen adds turns to something just as strong, from the same source.
func (f *Fight) lengthen(more grant) {
	i := slices.IndexFunc(f.grants, func(g grant) bool { return g.sameAs(more) && g.stacks == more.stacks && g.left != expired })
	switch {
	case i < 0:
		f.grants = append(f.grants, more)
	case f.grants[i].left == 0 || more.left == 0:
		f.grants[i].left = 0
	default:
		f.grants[i].left += more.left
	}
}

// waiting is every grant that something stronger has taken over from. Its time only starts
// once that's gone.
func (f *Fight) waiting() []bool {
	waits := make([]bool, len(f.grants))
	first := map[heldAura]int{}
	for i, g := range f.grants {
		if g.aura.Kind().more != lastsLonger {
			continue
		}
		h := heldAura{g.on, g.aura}
		at, found := first[h]
		if !found || g.goesBefore(f.grants[at]) {
			first[h] = i
		}
		waits[i] = true // until we know who's first
	}
	for _, i := range first {
		waits[i] = false
	}
	return waits
}

// goesBefore is whether one grant takes over from another.
func (g grant) goesBefore(o grant) bool {
	return g.stacks > o.stacks || g.stacks == o.stacks && g.endsBefore(o)
}

// giveAura is for cards, items, abilities, enemies, and other auras.
func (f *Fight) giveAura(who Subject, id AuraID, stacks int, t Term) {
	f.gain(who, id, stacks, t, func() {
		amount := f.Stacks(who, id)
		if id.Kind().MaxStacks == 1 {
			amount = 0 // there's only ever one, so it isn't worth saying
		}
		f.tell(who, Event{Kind: AuraGained, Aura: id, Text: id.Kind().Name, Amount: amount})
	})
}

// gain asks whether someone can have an aura, gives it to them, and lets it
// react. say puts it in the log.
func (f *Fight) gain(who Subject, id AuraID, stacks int, t Term, say func()) {
	if stacks <= 0 || !f.here(who) {
		return
	}
	a := id.Kind()
	if f.refuses(who, a, stacks) {
		f.tell(who, Event{Kind: AuraRefused, Aura: id, Text: a.Name})
		return
	}
	already := f.holds(heldAura{who, id})
	f.put(who, id, f.source, stacks, t)
	say()
	if !already {
		f.react(who, a, onApplied, moment{stacks: f.Stacks(who, id)})
	}
	if a.stops(beforeHurting) && who != You {
		f.happens(You, onBlind, f.about(who, 0))
	}
}

// spend uses up stacks, starting with whichever would have ended first. It
// returns how many there were.
func (f *Fight) spend(who Subject, id AuraID, stacks int, aloud bool) int {
	mine := heldAura{who, id}.keptBy
	total := 0
	for _, g := range f.grants {
		if mine(g) {
			total += g.stacks
		}
	}
	if stacks >= total {
		f.spendAll(mine, aloud)
		return total
	}
	for range stacks {
		i := f.firstToEnd(mine)
		if f.grants[i].stacks--; f.grants[i].stacks == 0 {
			f.grants = slices.Delete(f.grants, i, i+1)
		}
	}
	f.keepUp()
	return stacks
}

// spendAll marks the grants before ending them, so that one given again on the
// way out is kept.
func (f *Fight) spendAll(mine func(grant) bool, aloud bool) {
	for i := range f.grants {
		if mine(f.grants[i]) {
			f.grants[i].left = expired
		}
	}
	f.endAuras(usedUp, aloud, func(g grant) bool { return mine(g) && g.left == expired })
}

// firstToEnd is which of the matching grants would run out first, or -1. Any that
// time doesn't end come last.
func (f *Fight) firstToEnd(mine func(grant) bool) int {
	first := -1
	for i, g := range f.grants {
		if mine(g) && (first < 0 || g.endsBefore(f.grants[first])) {
			first = i
		}
	}
	return first
}

// wasHit uses up everything that only lasts until a hit, so they all count for the same one.
func (f *Fight) wasHit(who Subject) { f.endsWith(who, untilHit) }

// endsWith uses up everything of someone's that was only until something happened.
func (f *Fight) endsWith(who Subject, happened Until) {
	f.spendAll(func(g grant) bool { return g.on == who && g.until == happened }, true)
}

// cure ends every aura with an effect, whichever auras they are.
func (f *Fight) cure(who Subject, id EffectID) {
	f.endAuras(cured, true, func(g grant) bool { return g.on == who && g.aura.Kind().has(id) })
}

// endAuras takes away every grant that matches. An aura only ends once nothing
// else is keeping it up. Giving it again just before it goes keeps it.
func (f *Fight) endAuras(why ending, aloud bool, gone func(grant) bool) {
	last := f.beforeRemoved(why, gone)
	for _, h := range f.takeGrants(gone) {
		if f.holds(h) {
			continue
		}
		if aloud && f.here(h.who) {
			f.tell(h.who, Event{Kind: AuraEnded, Aura: h.id, Text: h.id.Kind().Name})
		}
		f.hasGone(h, last[h])
	}
}

// beforeRemoved lets each aura react to losing the last of its grants. It returns
// how each one stood just before that.
func (f *Fight) beforeRemoved(why ending, gone func(grant) bool) map[heldAura]moment {
	last := map[heldAura]moment{}
	for _, g := range slices.Clone(f.grants) { // a reaction can change the real list
		h := heldAura{g.on, g.aura}
		if _, asked := last[h]; asked || !gone(g) || !f.holds(h) {
			continue
		}
		last[h] = moment{stacks: f.Stacks(h.who, h.id), why: why}
		if !slices.ContainsFunc(f.grants, func(o grant) bool { return h.keptBy(o) && !gone(o) }) {
			f.aboutToGo(h, last[h])
		}
	}
	return last
}

func (f *Fight) aboutToGo(h heldAura, m moment) {
	f.react(h.who, h.id.Kind(), beforeRemoved, m)
	if m.why == ranOut {
		f.react(h.who, h.id.Kind(), onTimeUp, m)
	}
}

func (f *Fight) hasGone(h heldAura, m moment) {
	f.react(h.who, h.id.Kind(), afterRemoved, m)
	if m.why == giverDied {
		f.react(h.who, h.id.Kind(), onGiverDied, m)
	}
}

// takeGrants removes every grant that matches, and returns the auras they were
// part of.
func (f *Fight) takeGrants(gone func(grant) bool) []heldAura {
	var lost []heldAura
	f.grants = slices.DeleteFunc(f.grants, func(g grant) bool {
		if !gone(g) {
			return false
		}
		if h := (heldAura{g.on, g.aura}); !slices.Contains(lost, h) {
			lost = append(lost, h)
		}
		return true
	})
	for _, h := range lost {
		f.cancelDeliveries(h)
		f.setPace(h.who)
	}
	f.keepUp()
	return lost
}

// aurasPass happens as your turn starts. Everything that acts each turn does so,
// and then everything has one less turn to go. It can end the fight.
func (f *Fight) aurasPass() {
	var who []Subject // gathered first, because enemies that die leave the list
	for _, e := range f.Enemies {
		who = append(who, e.num)
	}
	for _, w := range append(who, You) {
		if f.aurasAct(w) {
			return
		}
	}
	for i, waits := range f.waiting() {
		if !waits {
			f.grants[i].countDown()
		}
	}
	f.endAuras(ranOut, true, func(g grant) bool { return g.left == expired })
	f.settle()
}

// aurasAct does whatever someone's auras do each turn, and says whether that
// ended the fight.
func (f *Fight) aurasAct(who Subject) bool {
	for _, a := range f.Auras(who) {
		stacks := f.Stacks(who, a.ID)
		if stacks == 0 {
			continue // something else has ended it
		}
		f.react(who, a.Aura, onTurn, moment{stacks: stacks})
		if f.settle() {
			return true
		}
	}
	return false
}

// hurt is damage from an aura. It isn't a hit, so nothing blocks it or adds to
// it.
func (f *Fight) hurt(who Subject, n int, t DamageType) {
	i := f.enemyNumbered(who)
	why := f.softened(who, Sum{{N: n}}, t)
	n = why.total()
	if n == 0 || i < 0 && (who != You || f.Health <= 0) {
		return
	}
	f.tell(who, Event{Kind: AuraHurt, Text: f.cause, Amount: n, Type: t, Sum: why, Cause: Cause{Gave: f.giversOf(who, AuraID(f.source.name))}})
	f.loseToAura(who, i, n, t)
}

func (f *Fight) loseToAura(who Subject, i, n int, t DamageType) {
	if who == You {
		defer f.lostHealth(who, f.Health, n, t, true)()
		f.Health -= n
	} else {
		defer f.lostHealth(who, f.Enemies[i].Health, n, t, true)()
		if f.Enemies[i].Health -= n; f.Enemies[i].Health <= 0 {
			f.kill(i)
		}
	}
}

func (f *Fight) cryOut(who Subject, n int) {
	f.Threat += n
	f.tell(who, Event{Kind: NoiseMade, Text: f.cause, Amount: n})
}

// here is false for enemies that have died.
func (f *Fight) here(who Subject) bool { return who == You || f.enemyNumbered(who) >= 0 }

func (f *Fight) enemyNumbered(who Subject) int {
	return slices.IndexFunc(f.Enemies, func(e Enemy) bool { return e.num == who })
}

// nameOf is empty for you.
func (f *Fight) nameOf(who Subject) string {
	if i := f.enemyNumbered(who); i >= 0 {
		return f.Enemies[i].Name()
	}
	return ""
}
