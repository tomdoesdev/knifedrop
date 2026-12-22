package sim

import (
	"fmt"
	"slices"
	"strings"
)

// AuraID names a condition, such as "burning".
type AuraID string

// Overexertion is the one aura the rules give out themselves.
const Overexertion AuraID = "overexerted"

// EffectID names something an aura does, such as "burning". Look for effects
// rather than auras, because many auras can share one.
type EffectID string

// Effect is one thing an aura can do. The aura says how strongly.
type Effect struct {
	ID   EffectID
	Name string

	adds      Stat
	losesTurn bool
	hooks
}

// Stat is a number in the rules that effects can add to.
type Stat string

const (
	DamageDealt Stat = "damage_dealt"
	DamageTaken Stat = "damage_taken"
)

// hooks are the moments an effect, or an aura itself, can react to. Any can be
// nil.
type hooks struct {
	beforeApplied func(*Fight, Subject, moment) bool // false stops it
	onApplied     hook                               // they have it now, and didn't before
	onTurn        hook                               // as each of your turns starts
	beforeRemoved hook                               // the last of it is about to go, but still counts
	afterRemoved  hook                               // it's gone

	turnDamage bool // onTurn does damage, for anyone planning ahead
}

type hook func(*Fight, Subject, moment)

// moment is what a hook gets to know.
type moment struct {
	stacks int
	amount int    // the effect's strength, for every stack
	why    ending // only when it's being removed
}

// ending is why an aura went away.
type ending string

const (
	ranOut    ending = "time"
	usedUp    ending = "spent"
	cured     ending = "cured"
	died      ending = "death" // whoever had it
	giverDied ending = "giver_died"
	putDown   ending = "dropped" // they stopped carrying what gave it
)

// Aura is a condition someone can have: a name, how it ends, and what it does.
// docs/auras.md explains how they work.
type Aura struct {
	ID   AuraID
	Name string
	Text string // what it does, but not for how long

	MaxStacks int
	Lasts     int // how many of your turns, or 0 if time doesn't end it

	parts   []part
	spentBy string // spentByHit, spentByLosingTurn, or nothing
	held    bool   // ends when the enemy who gave it dies
	ends    string // atRest or atRunEnd, if it outlasts the fight. On enemies, nothing does
}

const (
	spentByHit        = "hit"
	spentByLosingTurn = "lost_turn"

	atRest   = "rest"
	atRunEnd = "run"
)

// part is an effect and how strong it is. An aura's own hooks are one too.
type part struct {
	Effect
	strength int
}

func (a Aura) adds(s Stat) int {
	n := 0
	for _, p := range a.parts {
		if p.adds == s {
			n += p.strength
		}
	}
	return n
}

func (a Aura) has(id EffectID) bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.ID == id })
}

func (a Aura) losesTurn() bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.losesTurn })
}

// named is for whatever gives it out. Once someone has it, the time left
// matters more.
func (a Aura) named(stacks int) string {
	name := strings.ToLower(a.Name)
	if stacks > 1 {
		name = fmt.Sprintf("%d %s", stacks, name)
	}
	if a.Lasts == 1 {
		name += " for a turn"
	} else if a.Lasts > 1 {
		name += fmt.Sprintf(" for %d turns", a.Lasts)
	}
	return fmt.Sprintf("%s (%s)", name, a.Text)
}

var (
	auras   map[AuraID]Aura     // from sim/content/auras.lua
	effects map[EffectID]Effect // from sim/content/effects.lua
)

func (id EffectID) Known() bool { _, ok := effects[id]; return ok }

func (id AuraID) Known() bool { _, ok := auras[id]; return ok }

func (id AuraID) Aura() Aura {
	a, ok := auras[id]
	if !ok {
		panic("no such aura: " + string(id))
	}
	return a
}

// Subject is someone who can have auras: You, or an enemy, counting from 1.
type Subject int

const You Subject = 0

// source is what gave someone an aura. It's empty for the rules themselves.
type source struct {
	name    string // a card, an item, an adventurer, or another aura
	enemy   Subject
	carried bool // it lasts as long as you carry the item
}

// grant is one source's part in an aura. They're all kept apart, so using up
// one source's part can leave another's.
type grant struct {
	on     Subject
	aura   AuraID
	from   source
	stacks int
	left   int // turns, 0 if time doesn't end it, or expired
}

const expired = -1

// Stacks is how many of an aura someone has, up to its limit.
func (f *Fight) Stacks(who Subject, id AuraID) int {
	n := 0
	for _, g := range f.grants {
		if g.on == who && g.aura == id {
			n += g.stacks
		}
	}
	return min(n, id.Aura().MaxStacks)
}

// AuraOn is an aura as someone sees it, with every source added together.
type AuraOn struct {
	Aura
	Stacks int
	Left   int // turns until the last of it ends, or 0 for the rest of the fight
}

// Auras lists what someone has, oldest first.
func (f *Fight) Auras(who Subject) []AuraOn {
	var on []AuraOn
	for _, g := range f.grants {
		if g.on != who {
			continue
		}
		if i := slices.IndexFunc(on, func(a AuraOn) bool { return a.ID == g.aura }); i >= 0 {
			on[i].Left = max(on[i].Left, g.left)
			continue
		}
		on = append(on, AuraOn{g.aura.Aura(), f.Stacks(who, g.aura), g.left})
	}
	return on
}

// Adds is how much an aura adds to a number, with every stack counted.
func (a AuraOn) Adds(s Stat) int { return a.Stacks * a.adds(s) }

// DamageATurn is how much health an aura costs as each of your turns starts,
// leaving out anything a script might do.
func (a AuraOn) DamageATurn() int {
	n := 0
	for _, p := range a.parts {
		if p.turnDamage {
			n += a.Stacks * p.strength
		}
	}
	return n
}

// Has says whether any of someone's auras has an effect. The rest of the game
// should ask this, and not where the effect came from.
func (f *Fight) Has(who Subject, id EffectID) bool {
	return slices.ContainsFunc(f.grants, func(g grant) bool { return g.on == who && g.aura.Aura().has(id) })
}

// extra is what someone's auras add to a number.
func (f *Fight) extra(who Subject, s Stat) int {
	n := 0
	for _, a := range f.Auras(who) {
		n += a.Adds(s)
	}
	return n
}

// losesTurn finds the aura that will cost an enemy its next action, if any.
func (f *Fight) losesTurn(e Enemy) (Aura, bool) {
	for _, a := range f.Auras(e.num) {
		if a.losesTurn() {
			return a.Aura, true
		}
	}
	return Aura{}, false
}

// SetAura gives someone an aura they start the fight with, so nothing reacts.
func (f *Fight) SetAura(who Subject, id AuraID, stacks int) { f.put(who, id, source{}, stacks) }

func (f *Fight) put(who Subject, id AuraID, from source, stacks int) {
	if stacks <= 0 {
		return
	}
	i := slices.IndexFunc(f.grants, func(g grant) bool { return g.on == who && g.aura == id && g.from == from })
	if i < 0 {
		i = len(f.grants)
		f.grants = append(f.grants, grant{on: who, aura: id, from: from})
	}
	g, a := &f.grants[i], id.Aura()
	if g.left == expired {
		g.stacks = 0 // it was about to go, so this is a new one
	}
	g.stacks, g.left = min(g.stacks+stacks, a.MaxStacks), a.Lasts
}

// giveAura is for cards, items, abilities, enemies, and other auras.
func (f *Fight) giveAura(who Subject, id AuraID, stacks int) {
	f.gain(who, id, f.source, stacks, func() {
		amount := f.Stacks(who, id)
		if id.Aura().MaxStacks == 1 {
			amount = 0 // there's only ever one, so it isn't worth saying
		}
		f.emit(Event{Kind: AuraGained, Who: who, Name: f.nameOf(who), Text: id.Aura().Name, Amount: amount})
	})
}

// gain asks whether someone can have an aura, gives it to them, and lets it
// react. say puts it in the log.
func (f *Fight) gain(who Subject, id AuraID, from source, stacks int, say func()) {
	if stacks <= 0 || !f.here(who) {
		return
	}
	a, allowed := id.Aura(), true
	f.react(who, a, moment{stacks: stacks}, func(p part, m moment) {
		if allowed && p.beforeApplied != nil {
			allowed = p.beforeApplied(f, who, m)
		}
	})
	if !allowed {
		f.emit(Event{Kind: AuraRefused, Who: who, Name: f.nameOf(who), Text: a.Name})
		return
	}
	already := f.Stacks(who, id) > 0
	f.put(who, id, from, stacks)
	say()
	if !already {
		f.react(who, a, moment{stacks: f.Stacks(who, id)}, func(p part, m moment) { p.onApplied.run(f, who, m) })
	}
}

func (h hook) run(f *Fight, who Subject, m moment) {
	if h != nil {
		h(f, who, m)
	}
}

const tooDeep = 20 // auras setting off auras

// react goes through everything an aura does. Whatever that leads to happens in
// the aura's name.
func (f *Fight) react(who Subject, a Aura, m moment, each func(part, moment)) {
	if f.reacting++; f.reacting > tooDeep {
		panic(fmt.Sprintf("aura %s: it never stops setting itself off", a.ID))
	}
	was, cause := f.source, f.cause
	for _, p := range a.parts {
		f.source, f.cause = source{name: string(a.ID)}, p.Name
		m.amount = p.strength * m.stacks
		each(p, m)
	}
	f.source, f.cause = was, cause
	f.reacting--
}

// spend uses up stacks, starting with whichever would have ended first. It
// returns how many there were.
func (f *Fight) spend(who Subject, id AuraID, stacks int, aloud bool) int {
	mine := func(g grant) bool { return g.on == who && g.aura == id }
	total := 0
	for _, g := range f.grants {
		if mine(g) {
			total += g.stacks
		}
	}
	if stacks >= total {
		for i := range f.grants {
			if mine(f.grants[i]) {
				f.grants[i].left = expired
			}
		}
		f.endAuras(usedUp, aloud, func(g grant) bool { return mine(g) && g.left == expired })
		return total
	}
	for range stacks {
		first := -1
		for i, g := range f.grants {
			if mine(g) && (first < 0 || g.left > 0 && (f.grants[first].left == 0 || g.left < f.grants[first].left)) {
				first = i
			}
		}
		if f.grants[first].stacks--; f.grants[first].stacks == 0 {
			f.grants = slices.Delete(f.grants, first, first+1)
		}
	}
	return stacks
}

// wasHit uses up anything that only lasts until a hit.
func (f *Fight) wasHit(who Subject) {
	for _, a := range f.Auras(who) {
		if a.spentBy == spentByHit {
			f.spend(who, a.ID, 1, true)
		}
	}
}

// endAuras takes away every grant that matches. An aura only ends once nothing
// else is keeping it up. Giving it again just before it goes keeps it.
func (f *Fight) endAuras(why ending, aloud bool, gone func(grant) bool) {
	type held struct {
		who Subject
		id  AuraID
	}
	last := map[held]moment{}
	for _, g := range slices.Clone(f.grants) {
		h := held{g.on, g.aura}
		same := func(o grant) bool { return o.on == h.who && o.aura == h.id }
		if _, asked := last[h]; asked || !gone(g) || !slices.ContainsFunc(f.grants, same) {
			continue
		}
		last[h] = moment{f.Stacks(h.who, h.id), 0, why}
		if !slices.ContainsFunc(f.grants, func(o grant) bool { return same(o) && !gone(o) }) {
			f.react(h.who, h.id.Aura(), last[h], func(p part, m moment) { p.beforeRemoved.run(f, h.who, m) })
		}
	}
	var lost []held
	f.grants = slices.DeleteFunc(f.grants, func(g grant) bool {
		if !gone(g) {
			return false
		}
		if h := (held{g.on, g.aura}); !slices.Contains(lost, h) {
			lost = append(lost, h)
		}
		return true
	})
	for _, h := range lost {
		if f.Stacks(h.who, h.id) > 0 {
			continue
		}
		if aloud && f.here(h.who) {
			f.emit(Event{Kind: AuraEnded, Who: h.who, Name: f.nameOf(h.who), Text: h.id.Aura().Name})
		}
		f.react(h.who, h.id.Aura(), last[h], func(p part, m moment) { p.afterRemoved.run(f, h.who, m) })
	}
}

// cure ends every aura with an effect, whichever auras they are.
func (f *Fight) cure(who Subject, id EffectID) {
	f.endAuras(cured, true, func(g grant) bool { return g.on == who && g.aura.Aura().has(id) })
}

// aurasPass happens as your turn starts. Everything that acts each turn does so,
// and then everything has one less turn to go. It can end the fight.
func (f *Fight) aurasPass() {
	var who []Subject // gathered first, because enemies that die leave the list
	for _, e := range f.Enemies {
		who = append(who, e.num)
	}
	for _, w := range append(who, You) {
		for _, a := range f.Auras(w) {
			stacks := f.Stacks(w, a.ID)
			if stacks == 0 {
				continue // something else has ended it
			}
			f.react(w, a.Aura, moment{stacks: stacks}, func(p part, m moment) { p.onTurn.run(f, w, m) })
			if f.settle() {
				return
			}
		}
	}
	for i := range f.grants {
		if g := &f.grants[i]; g.left > 0 {
			if g.left--; g.left == 0 {
				g.left = expired
			}
		}
	}
	f.endAuras(ranOut, true, func(g grant) bool { return g.left == expired })
	f.settle()
}

// deeds are what a hook can do without a script.
var deeds = map[string]func(*Fight, Subject, int){
	"damage":    (*Fight).hurt,
	"attention": (*Fight).cryOut,
}

// hurt is damage from an aura. It isn't a hit, so nothing blocks it or adds to
// it.
func (f *Fight) hurt(who Subject, n int) {
	i := f.enemyNumbered(who)
	if n == 0 || i < 0 && (who != You || f.Health <= 0) {
		return
	}
	f.emit(Event{Kind: AuraHurt, Who: who, Name: f.nameOf(who), Text: f.cause, Amount: n})
	if who == You {
		f.Health -= n
	} else if f.Enemies[i].Health -= n; f.Enemies[i].Health <= 0 {
		f.kill(i)
	}
}

func (f *Fight) cryOut(who Subject, n int) {
	f.Attention += n
	f.emit(Event{Kind: NoiseMade, Who: who, Name: f.nameOf(who), Text: f.cause, Amount: n})
}

// kill takes an enemy out of the fight, with everything it was keeping up.
func (f *Fight) kill(i int) {
	e := f.Enemies[i]
	f.emit(Event{Kind: EnemyDied, Who: e.num, Name: e.Name(), Target: e.At})
	f.Enemies = slices.Delete(f.Enemies, i, i+1)
	f.endAuras(died, false, func(g grant) bool { return g.on == e.num })
	f.endAuras(giverDied, true, func(g grant) bool { return g.from.enemy == e.num && g.aura.Aura().held })
}

// carryAuras gives you the auras of everything you're carrying, and takes away
// those of anything you aren't.
func (f *Fight) carryAuras(give func(AuraID, source)) {
	carrying := map[CardID]bool{} // by kind, because two gems don't make you see any better
	for _, card := range slices.Concat(f.everything()...) {
		id, aura := card.ID, card.Kind().whileCarried
		if aura == "" || carrying[id] {
			continue
		}
		carrying[id] = true
		from := source{name: string(id), carried: true}
		if !slices.ContainsFunc(f.grants, func(g grant) bool { return g.from == from }) {
			give(aura, from)
		}
	}
	f.endAuras(putDown, true, func(g grant) bool { return g.from.carried && !carrying[CardID(g.from.name)] })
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

// Overexertion is how many stacks you have. They last until the fight ends.
func (f *Fight) Overexertion() int { return f.Stacks(You, Overexertion) }

// Forecast is how much health each enemy would lose to a card or item, before
// anyone else acts. It's worked out by really doing it, to a copy.
func (f *Fight) Forecast(card Card, target Square) map[Square]int {
	g := f.Copy(0) // enemies' health never depends on what you'd draw
	g.carryOut(card, target)
	lost := map[Square]int{}
	for _, e := range f.Enemies {
		now := 0
		if i := g.enemyNumbered(e.num); i >= 0 {
			now = g.Enemies[i].Health
		}
		if now < e.Health {
			lost[e.At] = e.Health - now
		}
	}
	return lost
}
