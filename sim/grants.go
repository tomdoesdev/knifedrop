package sim

import "slices"

// Subject is someone who can have auras: You, or an enemy, counting from 1.
type Subject int

const You Subject = 0

// source is what gave someone an aura. It's empty for the rules themselves.
type source struct {
	name  string // a card, an item, an adventurer, or another aura
	enemy Subject
	worn  int // the number of the equipment, if you have it because you're wearing that
	using int // 1 more than the number of the card you're using, if you only have it until that's done

	hidden bool // a hidden reaction can share its ID with a visible card
	keeps  bool // it's an aura that's keeping up another, which keeping.go explains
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
	fresh  bool // it came from the card you're playing, so that card can't be what ends it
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
	return g.on == o.on && g.aura == o.aura && g.from == o.from && g.until == o.until && g.fresh == o.fresh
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
	n, a := 0, id.Kind(f.Catalog)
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
	By     Subject // the enemy who gave it to them, or You if it wasn't one
	Stacks int
	Left   int     // turns until the last of it ends, or 0 for the rest of the fight
	Parts  []Share // what each source gave them. lasting.go says when they end
}

// Share is what one source gave someone.
type Share struct {
	Stacks int
	Term
}

// Adds is how much an aura adds to a number, with every stack counted.
func (a AuraOn) Adds(s Stat) int { return a.Stacks * a.addsFor(s, a.on) }

// Explain is what it's doing to whoever has it, with every stack counted.
func (a AuraOn) Explain() string { return a.words(a.Stacks, a.on) }

// include counts one more grant.
func (a *AuraOn) include(g grant) {
	if a.By == You {
		a.By = g.from.enemy
	}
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
	a.Parts = append(a.Parts, Share{Stacks: g.stacks, Term: Term{Turns: g.left, Until: g.until}})
}

// called is how to say what a source is, or nothing if that says nothing new.
func (s source) called(cat *Catalog, gave AuraID) string {
	switch {
	case s.hidden || s.name == string(gave):
		return ""
	case CardID(s.name).Known(cat):
		return CardID(s.name).kind(cat).Name
	case AuraID(s.name).Known(cat):
		a := AuraID(s.name).Kind(cat)
		return pick(a.Hidden, "", a.Name)
	case AdventurerID(s.name).Known(cat):
		return AdventurerID(s.name).kind(cat).AbilityName
	}
	return s.name
}

// activeAuras keeps the first unpaused grant of each aura in grant order.
// Combat can snapshot the IDs without building the UI's source descriptions.
func (f *Fight) activeAuras(who Subject) []AuraID {
	var ids []AuraID
	for _, g := range f.grants {
		if g.on == who && !slices.Contains(ids, g.aura) && !f.paused(g) {
			ids = append(ids, g.aura)
		}
	}
	return ids
}

// Auras lists what someone has, oldest first, including how long each share lasts.
func (f *Fight) Auras(who Subject) []AuraOn {
	return project(f.activeAuras(who), func(id AuraID) AuraOn {
		a := AuraOn{Aura: id.Kind(f.Catalog), on: who.side(), Stacks: f.Stacks(who, id)}
		for _, g := range f.grants {
			if g.on == who && g.aura == id && !f.paused(g) {
				a.include(g)
			}
		}
		return a
	})
}

// Has says whether any of someone's auras has an effect. The rest of the game
// should ask this, and not where the effect came from.
func (f *Fight) Has(who Subject, id EffectID) bool {
	return slices.ContainsFunc(f.grants, func(g grant) bool {
		return g.on == who && g.aura.Kind(f.Catalog).hasFor(id, who.side()) && !f.paused(g)
	})
}

// extra is what someone's auras add to a number.
func (f *Fight) extra(who Subject, s Stat) int {
	return sumOf(f.activeAuras(who), func(id AuraID) int { return id.Kind(f.Catalog).addsFor(s, who.side()) * f.Stacks(who, id) })
}

// as does something in someone's name, so any auras it gives out know where they
// came from.
func (f *Fight) as(from source, do func()) {
	was := f.source
	defer func() { f.source = was }()
	f.source = from
	do()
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
	a := id.Kind(f.Catalog)
	t = t.or(a.usual)
	if a.more == startsAgain {
		f.startAgainFrom(heldAura{who, id}, t.Turns)
	}
	given := grant{on: who, aura: id, from: from, stacks: min(stacks, a.MaxStacks), left: t.Turns, until: t.Until, fresh: f.using.ID != ""}
	if a.more == lastsLonger {
		f.lengthen(given)
	} else {
		f.addTo(given, a.MaxStacks)
	}
	f.setPace(who)
	f.setHealth(who)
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
		if g.aura.Kind(f.Catalog).more != lastsLonger {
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
		if id.Kind(f.Catalog).MaxStacks == 1 {
			amount = 0 // there's only ever one, so it isn't worth saying
		}
		f.tell(who, Event{Kind: AuraGained, Aura: id, Text: id.Kind(f.Catalog).Name, Amount: amount})
	})
}

// gain asks whether someone can have an aura, gives it to them, and lets it
// react. say puts it in the log.
func (f *Fight) gain(who Subject, id AuraID, stacks int, t Term, say func()) {
	if stacks <= 0 || !f.here(who) {
		return
	}
	a := id.Kind(f.Catalog)
	if f.refuses(who, a, stacks) {
		f.tell(who, Event{Kind: AuraRefused, Aura: id, Text: a.Name})
		return
	}
	already, before := f.holds(heldAura{who, id}), f.Stacks(who, id)
	f.put(who, id, f.source, stacks, t)
	say()
	now := f.Stacks(who, id)
	switch {
	case !already:
		f.react(who, id, onApplied, moment{stacks: now})
	case now > before:
		f.react(who, id, onRaised, moment{stacks: now - before, size: now})
	}
	f.dropGuard(who)
	if a.listensFor(beforeHurting, theyHave) && who != You {
		f.happens(You, onBlind, f.about(who, 0))
	}
}

// spend uses up stacks, starting with whichever would have ended first. It
// returns how many there were.
func (f *Fight) spend(who Subject, id AuraID, stacks int, aloud bool) int {
	mine := heldAura{who, id}.keptBy
	total := sumOf(f.grants, func(g grant) int { return countIf(mine(g), g.stacks) })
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

// callBack ends an aura early, and lets it do something because of that. It returns how many stacks there were.
func (f *Fight) callBack(who Subject, id AuraID) int {
	n := f.Stacks(who, id)
	f.endAuras(calledBack, true, heldAura{who, id}.keptBy)
	return n
}

// asIfCalledBack does what an aura would if something called it back early, and
// leaves it there. It returns how many stacks there are.
func (f *Fight) asIfCalledBack(who Subject, id AuraID) int {
	n := f.Stacks(who, id)
	if n > 0 {
		f.react(who, id, onCalledBack, moment{stacks: n, why: calledBack, removed: f.finalShares(heldAura{who, id})})
	}
	return n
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
	f.endAuras(cured, true, func(g grant) bool { return g.on == who && g.aura.Kind(f.Catalog).hasFor(id, who.side()) })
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
			f.tell(h.who, Event{Kind: AuraEnded, Aura: h.id, Text: h.id.Kind(f.Catalog).Name})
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
		last[h] = moment{stacks: f.Stacks(h.who, h.id), why: why, removed: f.finalShares(h)}
		if !slices.ContainsFunc(f.grants, func(o grant) bool { return h.keptBy(o) && !gone(o) }) {
			f.aboutToGo(h, last[h])
		}
	}
	return last
}

// Post-removal hooks cannot enumerate sources once the grants are
// gone. Capture each worn copy once, and only for listeners that need it.
func (f *Fight) finalShares(h heldAura) []finalShare {
	for _, when := range []When{afterRemoved, onGiverDied, onCalledBack} {
		r, found := find(f.Catalog.listeners[when][h.id], reaction.perCopy)
		if found {
			return project(f.appendSources(nil, h.who, r), func(source reaction) finalShare {
				return finalShare{source.worn, f.stacksFor(h.who, source)}
			})
		}
	}
	return nil
}

func (f *Fight) aboutToGo(h heldAura, m moment) {
	f.react(h.who, h.id, beforeRemoved, m)
	if m.why == ranOut {
		f.react(h.who, h.id, onTimeUp, m)
	}
}

func (f *Fight) hasGone(h heldAura, m moment) {
	f.react(h.who, h.id, afterRemoved, m)
	switch m.why {
	case giverDied:
		f.react(h.who, h.id, onGiverDied, m)
	case calledBack:
		f.react(h.who, h.id, onCalledBack, m)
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
		f.setHealth(h.who)
	}
	f.keepUp()
	return lost
}

// aurasPass happens as your turn starts. Everything that acts each turn does so,
// and then everything has one less turn to go. It can end the fight.
func (f *Fight) aurasPass() {
	// Snapshot the subjects before turn effects can kill anyone.
	who := project(f.Enemies, Enemy.Subject)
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
	return f.actEach(who, f.orderedReactions(who, onTurn), f.settle)
}

// goOff makes one aura do what it does each turn, now. It returns how many stacks it had.
func (f *Fight) goOff(who Subject, id AuraID) int {
	n := f.Stacks(who, id)
	mine := slices.DeleteFunc(f.orderedReactions(who, onTurn), func(r reaction) bool { return r.aura.ID != id })
	f.actEach(who, mine, func() bool { return false }) // the card that did this settles the fight
	return n
}

func (f *Fight) actEach(who Subject, acts []reaction, over func() bool) bool {
	// Respect cross-aura "after" dependencies. Snapshot each aura's count at
	// its first turn hook, since an earlier part can spend its own stacks.
	snapshots := map[AuraID]int{}
	for _, r := range acts {
		id := r.aura.ID
		current := f.Stacks(who, id)
		if current == 0 {
			continue
		}
		m := f.about(who, 0)
		m.aura = id
		if _, seen := snapshots[id]; !seen {
			snapshots[id] = current
			f.caption.observe(f, onTurn, m)
		}
		m.stacks = snapshots[id]
		reactionStep{onTurn, who, r}.trigger(f, m)
		if over() {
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
	// Damage is announced before its loss reactions, including a lethal one.
	after := f.vitals()
	after.Health -= n
	if who != You {
		after = Vitals{Health: max(0, f.Enemies[i].Health-n)}
	}
	f.tell(who, Event{Kind: AuraHurt, After: after, Text: f.cause, Amount: n, Type: t, Sum: why, Cause: Cause{Gave: f.giversOf(who, AuraID(f.source.name))}})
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
