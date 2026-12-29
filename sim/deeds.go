package sim

import (
	"fmt"
	"slices"
)

// A deed is one thing that can happen, such as damage(4) or draw(1). A card's on_use is a
// list of them, and so is whatever an effect or an enemy's move does at a moment.
// content_deeds.go reads them.
//
// To add one, write what it does here, and put it in the list called deeds.

type deed struct {
	name string
	do   hook
	to   receiver

	say  func(*content, CardKind) string // how a card says it, or nil if a card can't do it
	show show                            // how anything says it in signs. signs.go explains them

	// How an enemy's plan says it, or nil if a move can't do it.
	hits  func(*content) string // when it's what comes of getting past your block
	lands func(*content) string // when it happens either way

	// For cards. It's worked out from the deeds what kind of card it is.
	step   Rank
	draws  bool
	sweeps bool
	blow   bool // it's damage
	guards bool
	stops  bool                // it stops whatever was about to happen
	rises  bool                // it gets back up
	keeps  bool                // it's still yours in the next fight
	noisy  bool                // it adds threat
	wards  bool                // it guards another enemy
	reach  int                 // how many ranks it reaches, if you don't aim it
	timed  func(*content) bool // it only works on someone who's about to attack. nil if it always does
	passes bool                // it gets you to someone further back

	shuffles  []CardID // the cards it puts in your deck before a fight
	deals     CardID   // the card of yours it puts in your hand
	gives     AuraID   // the aura it gives someone
	custom    bool
	basis     string
	condition string
	check     func(*content) error // looks for what it names, once that's been read
	uses      []relative           // which numbers it takes from the moment
}

// receiver is who a deed happens to.
type receiver int

const (
	toYou    receiver = iota
	toThem            // the enemy it's aimed at, or that the moment is about
	toHolder          // whoever has the aura
)

// relative is a number that depends on the moment.
type relative string

const (
	byStrength relative = "n"    // how strong the effect is, for every stack
	bySize     relative = "size" // moments says what this is for each one
)

// quantity is how much of something there is: a number, times anything that isn't always
// the same.
type quantity struct {
	fixed int
	calc  *Rule
	by    []relative
}

func (q quantity) in(m moment) int {
	n := q.fixed
	for _, by := range q.by {
		if by == byStrength {
			n *= m.amount
		} else {
			n *= m.size
		}
	}
	return n
}

// Deeds without Lua arguments share their behavior. Each use gets a
// value copy so the loader can attach its own name and validation data.
func fixedDeed(d deed, owners ...owner) *deedBuilder {
	spec := ActionSpec{owners: owners, needsEnemy: d.to == toThem, requiresHook: d.say == nil}
	return &deedBuilder{spec, func(*given) deed { return d }}
}

// deeds is all of them, by what they're called in Lua.
var deeds = map[string]*deedBuilder{
	"pull_one": stepDeed(-1, "pull it forward 1 rank", SignDragging),
	"push_one": stepDeed(1, "push it back 1 rank", SignPushing),
	// To the enemy you aim at, or that the moment is about.
	"damage": {hitArgs.to("selected"), damageDeed},
	"sweep": {hitArgs.to("area"), func(g *given) deed {
		q, times, t := g.amount(), g.times(), g.ofType()
		return deed{to: toThem, sweeps: true, blow: true, do: some(q, sweepsWith(t, times)), say: words("%d damage to it and the enemies next to it", q), show: hitSigns(SignSweeping, q, times)}
	}},
	"push":          {moveArgs(optional(number("distance"))), moveDeed},
	"pull":          {moveArgs(number("distance")), moveDeed},
	"swap":          {moveArgs(number("first_rank"), optional(number("second_rank"))), swapDeed},
	"drag":          fixedDeed(deed{to: toThem, do: at((*Fight).drag), say: words("pull it to rank 1"), show: showing(SignDragging)}),
	"delay":         {ActionSpec{Target: "selected"}, delayDeed},
	"apply":         {giftArgs.to("selected"), applyDeed},
	"step_past":     {moveArgs().shows(SignSwapping), stepPastDeed},
	"counter":       blowDeed("damage", counter, SignDamaging),
	"damage_behind": blowDeed("damage", damageBehind, SignDamaging, SignEveryone),
	"spill":         blowDeed("limit", spill, SignDamaging, SignStepping).on(onKill),
	"damage_beside": {ActionSpec{Args: []ActionArg{scaled("percent")}, needsEnemy: true, needsSize: true, requiresHook: true}, besideDeed},
	"damage_next":   blowDeed("damage", damageNext, SignDamaging, SignStepping),

	// To every enemy, or whoever's in some ranks. You don't aim these.
	"damage_all": {hitArgs.to("all"), func(g *given) deed { return damageRanks(g, everyRank, "every enemy") }},
	"damage_ranks": {hitArgs.to("ranks"), func(g *given) deed {
		to := g.span()
		return damageRanks(g, to, to.String())
	}},
	"apply_all": {giftArgs.to("all"), func(g *given) deed { return applyRanks(g, everyRank, "every enemy gets ") }},
	"apply_ranks": {giftArgs.to("ranks"), func(g *given) deed {
		to := g.span()
		return applyRanks(g, to, "enemies in "+to.String()+" get ")
	}},

	// To you.
	"block":      playerDeed("block", "%d block", SignBlocking, yours((*Fight).gainBlock)),
	"heal":       playerDeed("health", "heal %d health", SignHealing, yours((*Fight).heal)),
	"recover":    playerDeed("exertion", "recover %d exertion", SignBreathing, recovers),
	"tire":       playerDeed("exertion", "add %d to your exertion", SignExerting, yours((*Fight).tire)),
	"draw":       {drawArgs, drawDeed},
	"draw_bonus": {drawArgs.shows(SignBonusCard), drawDeed},
	"set_up": {withArgs(number("discount")), func(g *given) deed {
		q := g.amount()
		return deed{draws: true, do: some(q, yours((*Fight).setUp)), say: words("draw 1 bonus card. If it's an attack, it costs %d less", q),
			show: func(s signing) []Signs {
				return []Signs{means(SignBonusCard), slices.Concat(means(SignAttackCard, SignThen), Signs{{Means: SignExerting, N: -s.amount(q)}})}
			}}
	}},
	"gain":          {giftArgs.to("gain"), gainDeed},
	"end_turn":      fixedDeed(deed{do: func(f *Fight, _ Subject, _ moment) { f.stopping = true }, say: words("end your turn"), show: showing(SignEnding)}, aUse),
	"start_chains":  fixedDeed(deed{do: func(f *Fight, _ Subject, _ moment) { f.startChains() }}),
	"restart_chain": fixedDeed(deed{do: func(f *Fight, _ Subject, m moment) { f.startAgain(m.earned) }, show: showing(SignChaining)}).on(onFinisher),

	// To whoever has the aura.
	"hurt": {withArgs(scaled("damage"), damageTypeArg).inHook(), func(g *given) deed {
		q, t := g.amount(), g.ofType()
		return deed{to: toHolder, do: some(q, func(f *Fight, who Subject, _ moment, n int) { f.hurt(who, n, t) }), show: signs(SignHurting, q)}
	}},
	"mend": {withArgs(scaled("health")).inHook(), func(g *given) deed {
		q := g.amount()
		return deed{to: toHolder, do: some(q, func(f *Fight, who Subject, _ moment, n int) { f.mend(who, n) }),
			hits: func(c *content) string { return ", " + heals(q)(c) }, lands: heals(q), show: signs(SignHealing, q)}
	}},
	"leech": {ActionSpec{Args: []ActionArg{scaled("health")}, owners: []owner{anAura}, needsSize: true}, func(g *given) deed {
		q := g.amount()
		return deed{to: toHolder, do: some(q, func(f *Fight, who Subject, m moment, n int) { f.mend(who, min(n, m.size)) }), show: signs(SignHealing, q)}
	}},
	"threat": {withArgs(scaled("threat")), func(g *given) deed {
		q := g.amount()
		return deed{to: toHolder, noisy: true, do: some(q, screams), say: words("gain %d threat", q), show: signs(SignThreat, q)}
	}},
	"cure": {withArgs(identifier("effect")), func(g *given) deed {
		id := EffectID(g.id("an effect"))
		return deed{to: toHolder, check: hasEffectCalled(id), do: func(f *Fight, who Subject, _ moment) { f.cure(who, id) },
			say: func(c *content, _ CardKind) string { return "stop " + c.effectNamed(id) }, show: curing(id)}
	}},
	"use_up": fixedDeed(deed{to: toHolder, do: usesUp}, anAura, aStop),

	// These are for an aura. stopping.go explains stop, which does nothing by itself.
	"stop":           fixedDeed(deed{stops: true, do: func(*Fight, Subject, moment) {}}, aStop),
	"get_up":         fixedDeed(deed{to: toHolder, rises: true, do: func(f *Fight, who Subject, _ moment) { f.fallen = append(f.fallen, f.cast[who-1]) }, show: showing(SignStarting)}, anAura).on(onDeath),
	"shuffle_in":     {withArgs(identifier("negative_card"), optional(number("cards"))).forOwners(aStart), shuffleInDeed},
	"at_everyone":    fixedDeed(deed{do: func(f *Fight, _ Subject, _ moment) { f.performOnAll() }}, aStop).on(beforeAgain),
	"others_act":     fixedDeed(deed{do: func(f *Fight, _ Subject, m moment) { f.othersAct(m.placed) }}).on(onAct),
	"carry_over":     fixedDeed(deed{to: toThem, do: func(f *Fight, _ Subject, m moment) { f.carryOver(m.them) }}).on(onLanding),
	"keep_line":      fixedDeed(deed{do: func(f *Fight, _ Subject, _ moment) { f.Carried = slices.Clone(f.Placed) }}).on(onFightEnd),
	"leave_standing": fixedDeed(deed{do: func(f *Fight, _ Subject, _ moment) { f.left = f.standing() }}).on(onFightEnd),

	// These are what enemies do.
	"add_card":    {withArgs(identifier("negative_card")).inHook(), addCardDeed},
	"add_to_hand": {handArgs(cardArg, optional(scaled("cards"))), addToHandDeed},
	"apply_others": {giftArgs.inHook(), func(g *given) deed {
		it := g.gift()
		return deed{to: toHolder, gives: it.aura, do: some(it.n, func(f *Fight, who Subject, _ moment, n int) { f.giveAuras(f.othersThan(who), it, n) }),
			lands: planned(it.n, func(c *content) string { return "other enemies get " + it.named(c) }),
			show:  func(s signing) []Signs { return []Signs{slices.Concat(means(SignEveryone), it.coins(theyHave)(s)[0])} }}
	}},
	"guard": {giftArgs.forOwners(aMove), func(g *given) deed {
		it := g.gift()
		return deed{to: toHolder, gives: it.aura, wards: true, check: endsWithGuard(it),
			do:    some(it.n, func(f *Fight, who Subject, _ moment, n int) { f.guard(who, it, n) }),
			lands: planned(it.n, func(c *content) string { return "another enemy gets " + it.named(c) }), show: it.coins(theyHave)}
	}},
	"retreat": fixedDeed(deed{to: toHolder, do: retreats, lands: saying("then moves back"), show: showing(SignRetreats)}),
	"summon": {withArgs(identifier("enemy")).forOwners(aMove), func(g *given) deed {
		id := EnemyID(g.id("an enemy"))
		return deed{check: hasEnemyCalled(id), do: func(f *Fight, _ Subject, _ moment) { f.summon(id) },
			lands: func(c *content) string { return article(c.enemies[id].name) + " joins" }, show: showing(SignSummoning)}
	}},

	// These are for a card that's still in your deck, or one that gets in your way.
	"keep":         fixedDeed(deed{keeps: true, do: func(f *Fight, _ Subject, m moment) { f.keep(m.holding) }}, aKept),
	"break_chains": fixedDeed(deed{do: func(f *Fight, _ Subject, _ moment) { f.breakChains() }, show: showing(SignNo, SignChaining)}),
}

// Use the same quantity for the effect, its wording and its icon.
func playerDeed(unit, text, sign string, apply func(*Fight, Subject, moment, int)) *deedBuilder {
	return &deedBuilder{withArgs(scaled(unit)).shows(sign), func(g *given) deed {
		q := g.amount()
		return deed{guards: g.name == "block", do: some(q, apply), say: words(text, q), show: signs(sign, q)}
	}}
}

// damageDeed is one blow, or several if it says how many times.
func damageDeed(g *given) deed {
	q, times := g.amount(), g.times()
	t := g.ofType()
	return deed{
		to: toThem, blow: true,
		do: some(q, func(f *Fight, _ Subject, m moment, n int) { f.blows(m, n, times, t) }),
		say: func(_ *content, c CardKind) string {
			text := fmt.Sprintf("%d damage", q.fixed)
			if c.Item() {
				text += " to any enemy"
			}
			if times > 1 {
				text += fmt.Sprintf(", %d times", times)
			}
			return text
		},
		show: hitSigns(SignDamaging, q, times),
	}
}

// All patterns expose the same hit count to the card face and forecast.
func hitSigns(symbol string, q quantity, times int) show {
	return func(s signing) []Signs {
		sign := Sign{Means: symbol, N: s.amount(q)}
		if times > 1 {
			sign.Times = times
		}
		return []Signs{{sign}}
	}
}

// blowDeed is damage that only comes from something an aura does.
func blowDeed(unit string, do func(*Fight, Subject, moment, int), shown string, whom ...string) *deedBuilder {
	return &deedBuilder{ActionSpec{Args: []ActionArg{scaled(unit)}, needsEnemy: true, requiresHook: true}, func(g *given) deed {
		q := g.amount()
		return deed{to: toThem, do: some(q, do), show: func(s signing) []Signs {
			return []Signs{slices.Concat(signs(shown, q)(s)[0], means(whom...))}
		}}
	}}
}

// besideDeed is a percentage of a hit, for whoever was on either side.
func besideDeed(g *given) deed {
	q := g.amount()
	return deed{to: toThem, do: some(q, damageBeside), show: func(s signing) []Signs { return []Signs{{{Means: SignEveryone, N: s.amount(q), Plus: true}}} }}
}

// blows is damage to one enemy. If it's from an aura, it isn't you hitting them, so it can't
// reach anyone else.
func (f *Fight) blows(m moment, n, times int, t DamageType) {
	at := m.rank(f)
	if at == nowhere {
		return
	}
	if m.card {
		f.multiHit(times, true, func() { f.hitAs(at, n, t) })
		return
	}
	for range times {
		f.damage(at, n, t)
	}
}

// applyDeed gives an aura to whoever you're aiming at. If it only Blinds them for this turn,
// it's so that they miss you, and dodging.go says who that works on.
func applyDeed(g *given) deed {
	it := g.gift()
	return deed{
		to: toThem, gives: it.aura, timed: it.timed,
		do: some(it.n, func(f *Fight, _ Subject, m moment, n int) {
			switch {
			case it.timed(&f.Catalog.content):
				f.blindFor(m.rank(f), it)
			case m.card:
				f.giveAuras(m.hit, it, n)
			case m.them != You:
				f.giveAura(m.them, it.aura, n, it.term)
			}
		}),
		say: func(c *content, _ CardKind) string {
			if it.timed(c) {
				return "an enemy that is about to attack gets " + it.named(c)
			}
			return it.named(c)
		},
		show: it.coins(theyHave),
	}
}

// gainDeed gives you an aura. An enemy can lose a turn, but you can't.
func gainDeed(g *given) deed {
	it := g.gift()
	return deed{
		gives: it.aura,
		check: func(c *content) error {
			return invalidIf(c.auras[it.aura].listens(beforeAct), "%s only works on enemies", it.aura)
		},
		do:   some(it.n, func(f *Fight, _ Subject, _ moment, n int) { f.giveAura(You, it.aura, n, it.term) }),
		say:  func(c *content, _ CardKind) string { return "you get " + it.named(c) },
		hits: planned(it.n, func(c *content) string { return ", gives you " + counted(c.auras[it.aura].Name, it.n.fixed) }),
		show: it.coins(youHave),
	}
}

// addCardDeed puts something that gets in your way in your discard pile.
func addCardDeed(g *given) deed {
	id := CardID(g.id("a negative card"))
	return deed{
		check: func(c *content) error {
			return invalidIf(!c.cards[id].Negative(), "there's no negative card called %q", id)
		},
		do:    func(f *Fight, _ Subject, _ moment) { f.slip(id) },
		hits:  func(c *content) string { return ", adds " + article(c.cards[id].Name) + " to your deck" },
		lands: func(c *content) string { return "adds " + article(c.cards[id].Name) + " to your deck" },
		show:  showing(SignBadCard),
	}
}

// addToHandDeed gives you a bonus card, or several, until the fight ends or the card says otherwise.
func addToHandDeed(g *given) deed {
	change := g.change
	id, q := CardID(g.id("a card of yours")), g.amount()
	return deed{
		deals: id,
		check: func(c *content) error {
			if k := c.cards[id]; !k.yours() || k.Name == "" {
				return fmt.Errorf("there's no card called %q that could be yours", id)
			}
			return nil
		},
		do: some(q, func(f *Fight, _ Subject, _ moment, n int) {
			start := len(f.Hand)
			for range n {
				f.hold(id)
			}
			c := change
			c.start, c.end = start, len(f.Hand)
			c.apply(f.Catalog, f.Hand)
		}),
		say:  func(c *content, _ CardKind) string { return c.cards[id].handedOver(q.fixed) },
		show: several(SignBonusCard, q),
	}
}

// shuffleInDeed puts cards in your deck, before there's a fight for it to do anything in. So
// Aura.shuffled finds them, and it does nothing by itself.
func shuffleInDeed(g *given) deed {
	id, q := CardID(g.id("a card")), g.amount()
	if len(q.by) > 0 {
		g.fail("shuffle_in can't use %s, because it happens once for every stack", q.by[0])
	}
	return deed{
		shuffles: slices.Repeat([]CardID{id}, q.fixed),
		check: func(c *content) error {
			if k := c.cards[id]; !k.Negative() {
				return fmt.Errorf("there's no card called %q that gets in your way", id)
			}
			return nil
		},
		do: func(*Fight, Subject, moment) {},
	}
}

// handedOver is how to say that you're given some.
func (c CardKind) handedOver(n int) string {
	if n > 1 {
		return fmt.Sprintf("gain %d %s (cost %d)", n, c.Name, c.Cost)
	}
	return fmt.Sprintf("gain %s (cost %d)", c.Name, c.Cost)
}

func hasEnemyCalled(id EnemyID) func(*content) error {
	return func(c *content) error {
		_, ok := c.enemies[id]
		return invalidIf(!ok, "there's no enemy called %q", id)
	}
}

func hasEffectCalled(id EffectID) func(*content) error {
	return func(c *content) error {
		return invalidIf(!c.hasEffect(id), "there's no effect called %q", id)
	}
}

// A hidden grant still determines targeting and runs in combat. Suppress
// the whole phrase or sign group before adding targets and punctuation.
func (d deed) hidden(c *content) bool {
	return d.gives != "" && c.auras[d.gives].Hidden
}

// checkNames looks for whatever a deed gives out or looks for.
func (d deed) checkNames(c *content) error {
	if a, ok := c.auras[d.gives]; d.gives != "" && (!ok || a.private) {
		return fmt.Errorf("there's no aura called %q", d.gives)
	}
	if err := checkEach([]string{d.basis, d.condition}, c.checkBasis); err != nil || d.check == nil {
		return err
	}
	return d.check(c)
}

// The rest are for putting deeds together.

// some does nothing if there's nothing to do it with.
func some(q quantity, do func(*Fight, Subject, moment, int)) hook {
	return func(f *Fight, who Subject, m moment) {
		if n := q.resolve(f, m); n > 0 {
			do(f, who, m, n)
		}
	}
}

// at does something to wherever the enemy is now.
func at(do func(*Fight, Rank)) hook {
	return func(f *Fight, _ Subject, m moment) { do(f, m.rank(f)) }
}

func yours(do func(*Fight, int)) func(*Fight, Subject, moment, int) {
	return func(f *Fight, _ Subject, _ moment, n int) { do(f, n) }
}

// words is how a card says something that's always the same, apart from its number.
func words(format string, q ...quantity) func(*content, CardKind) string {
	say := saying(format, q...)
	return func(c *content, _ CardKind) string { return say(c) }
}

func saying(format string, q ...quantity) func(*content) string {
	return func(*content) string {
		numbers := project(q, func(n quantity) any { return n.fixed })
		return fmt.Sprintf(format, numbers...)
	}
}

// planned is nil if the number isn't known until it happens, because an enemy's plan has to
// say what it is.
func planned(q quantity, say func(*content) string) func(*content) string {
	if len(q.by) > 0 {
		return nil
	}
	return say
}

// heals is for an enemy, so the only number it might not know yet is how much gets through.
func heals(q quantity) func(*content) string {
	if len(q.by) > 0 {
		return saying("heals for the damage you take")
	}
	return saying("heals %d health", q)
}

// And these are what some of them do.

// sweepsWith still reaches the ranks on either side if whoever was in the middle has died.
func sweepsWith(t DamageType, times int) func(*Fight, Subject, moment, int) {
	return func(f *Fight, _ Subject, m moment, n int) {
		at := m.rank(f)
		if at == nowhere {
			at = m.at
		}
		if at != nowhere {
			f.multiHit(times, m.card, func() { f.sweep(at, n, t) })
		}
	}
}

// usesUp is one stack of an aura.
func usesUp(f *Fight, who Subject, m moment) { f.spend(who, m.aura, 1, !m.quiet) }

// recovers gets some breath back. An aura says nothing if you haven't lost any.
func recovers(f *Fight, _ Subject, m moment, n int) {
	if m.card || f.Exertion > 0 {
		f.calm(n)
	}
}

// screams is noise. An aura says who's making it.
func screams(f *Fight, who Subject, m moment, n int) {
	if m.card {
		f.makeNoise(n)
	} else {
		f.Threat += n
		f.tell(who, Event{Kind: NoiseMade, Text: f.cause, Amount: n})
	}
}

// counter is you hitting someone without playing a card.
func counter(f *Fight, _ Subject, m moment, n int) {
	f.withBonus(f.lastingBonusFor(Card{}), func() {
		f.swinging = true
		f.hit(m.rank(f), n)
	})
}

func damageBehind(f *Fight, _ Subject, m moment, n int) {
	at := m.rank(f)
	if at == nowhere {
		return
	}
	for _, who := range f.inLine() {
		if i := f.enemyNumbered(who); i >= 0 && f.Enemies[i].At > at {
			f.damage(f.Enemies[i].At, n, Physical)
		}
	}
}

func damageBeside(f *Fight, _ Subject, m moment, percent int) {
	n := m.size * percent / 100
	for _, who := range m.near {
		if i := f.enemyNumbered(who); i >= 0 && n > 0 {
			f.blow(f.Enemies[i].At, Sum{{n, m.aura.Kind(f.Catalog).label()}}, Physical)
		}
	}
}

// spill transfers only the excess from a direct killing blow. Indirect
// kills have no excess, so a single blow cannot clear the whole line.
func spill(f *Fight, who Subject, m moment, limit int) {
	if m.size > 0 {
		damageNext(f, who, m, min(limit, m.size))
	}
}

// damageNext is for whoever's next behind them, even if they've just died.
func damageNext(f *Fight, _ Subject, m moment, n int) {
	if m.them == You {
		return
	}
	for at := m.at + 1; !at.Waiting(); at++ {
		if f.enemyAt(at) >= 0 {
			f.damage(at, n, Physical)
			return
		}
	}
}

// retreats is only for an enemy, and only if they're still alive.
func retreats(f *Fight, who Subject, _ moment) {
	if i := f.enemyNumbered(who); i >= 0 {
		f.retreat(&f.Enemies[i])
	}
}

// othersThan is every other enemy, even if they're waiting.
func (f *Fight) othersThan(who Subject) []Subject {
	return collect(f.Enemies, func(e Enemy) (Subject, bool) { return e.num, e.num != who })
}

func (f *Fight) giveAuras(to []Subject, it gift, stacks int) {
	for _, who := range to {
		f.giveAura(who, it.aura, stacks, it.term)
	}
}
