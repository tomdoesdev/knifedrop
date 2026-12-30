package sim

import (
	"fmt"
	"slices"
)

// These are all the kinds of deed. deed.go has what one of them is.
//
// To add one, put it in the list below: what it's given, what it does, how to say it, and how
// to show it. If it needs something no other deed does, add that to Deed, so that it's
// still only data.

// deedKind is everything that's true of a deed because of its name.
type deedKind struct {
	ActionSpec
	whom receiver
	do   func(f *Fight, who Subject, m moment, d Deed, n int) // nil if it does nothing by itself

	say  wording // how a card says it, or nil if a card can't do it
	show symbols // how anything says it in signs. signs.go explains them

	// How an enemy's plan says it, or nil if a move can't do it.
	hits  wording // when it's what comes of getting past your block
	lands wording // when it happens either way
	vague bool    // it can say so without knowing how much

	check func(*content, Deed) error // anything it needs of what it names, apart from being real

	// For cards. It's worked out from the deeds what kind of card it is.
	step   Rank
	draws  bool
	sweeps bool
	blow   bool // it's damage
	guards bool
	stops  bool // it stops whatever was about to happen
	rises  bool // it gets back up
	keeps  bool // it's still yours in the next fight
	noisy  bool // it adds threat
	wards  bool // it guards another enemy
	passes bool // it gets you to someone further back
	deals  bool // it puts a card of yours in your hand

	bend *bending // it changes dice you choose, or nil
}

type wording func(*content, Deed) string

// receiver is who a deed happens to.
type receiver int

const (
	toYou    receiver = iota
	toThem            // the enemy it's aimed at, or that the moment is about
	toHolder          // whoever has the aura
)

func (k *deedKind) reachesRanks() bool {
	return k.ActionSpec.Target == "all" || k.ActionSpec.Target == "ranks"
}

// deeds is all of them, by what they're called in Lua. Some set off others, so Go can't fill
// this in until everything they use is ready.
var deeds map[string]*deedKind

func init() { deeds = everyDeed() }

func everyDeed() map[string]*deedKind {
	return map[string]*deedKind{
		"pull_one": oneStep(-1, "pull it forward 1 rank", SignDragging),
		"push_one": oneStep(1, "push it back 1 rank", SignPushing),

		// To the enemy you aim at, or that the moment is about.
		"damage":        {ActionSpec: hitArgs.to("selected"), whom: toThem, blow: true, do: strikes, say: sayDamage, show: blowsOf(SignDamaging)},
		"sweep":         {ActionSpec: hitArgs.to("area"), whom: toThem, blow: true, sweeps: true, do: sweeps, say: quoting("%d damage to it and the enemies next to it"), show: blowsOf(SignSweeping)},
		"push":          {ActionSpec: moveArgs(optional(number("distance"))), whom: toThem, do: moves, say: sayMove("push it back "), show: distance(SignPushing)},
		"pull":          {ActionSpec: moveArgs(number("distance")), whom: toThem, do: moves, say: sayMove("pull it forward "), show: distance(SignDragging)},
		"swap":          {ActionSpec: moveArgs(number("first_rank"), optional(number("second_rank"))), whom: toThem, do: swaps, say: saySwap, show: showing(SignSwapping)},
		"drag":          fixed(deedKind{whom: toThem, do: drags, say: saying("pull it to rank 1"), show: showing(SignDragging)}),
		"delay":         {ActionSpec: ActionSpec{Target: "selected", delays: true}, whom: toThem, do: delays, say: sayDelay, show: showing(SignDelaying)},
		"apply":         {ActionSpec: giftArgs.to("selected"), whom: toThem, do: applies, say: sayApply, show: coin(theyHave)},
		"step_past":     {ActionSpec: moveArgs(), whom: toThem, passes: true, do: stepsPast, say: saying("swap it with the front enemy"), show: showing(SignSwapping)},
		"counter":       fromAura("damage", counter, SignDamaging),
		"damage_behind": fromAura("damage", damageBehind, SignDamaging, SignEveryone),
		"spill":         fromAura("limit", spill, SignDamaging, SignStepping).on(onKill),
		"damage_beside": {ActionSpec: ActionSpec{Args: []ActionArg{scaled("percent")}, needsEnemy: true, needsSize: true, requiresHook: true}, whom: toThem, do: damageBeside, show: bonus(SignEveryone)},
		"damage_next":   fromAura("damage", damageNext, SignDamaging, SignStepping),

		// To every enemy, or whoever's in some ranks. You don't aim these.
		"damage_all":   {ActionSpec: hitArgs.to("all"), blow: true, do: strikesRanks, say: quoting("%d damage to every enemy"), show: blowsOf(SignDamaging)},
		"damage_ranks": {ActionSpec: hitArgs.to("ranks"), blow: true, do: strikesRanks, say: sayRanks, show: blowsOf(SignDamaging)},
		"apply_all":    {ActionSpec: giftArgs.to("all"), do: appliesToRanks, say: giving("every enemy gets "), show: coin(theyHave)},
		"apply_ranks": {ActionSpec: giftArgs.to("ranks"), do: appliesToRanks, show: coin(theyHave), say: func(c *content, d Deed) string {
			return "enemies in " + d.Ranks.String() + " get " + d.gift(c)
		}},

		// To you.
		"block":      {ActionSpec: withArgs(scaled("block")), guards: true, do: yours((*Fight).gainBlock), say: quoting("%d block"), show: amountOf(SignBlocking)},
		"heal":       {ActionSpec: withArgs(scaled("health")), do: yours((*Fight).heal), say: quoting("heal %d health"), show: amountOf(SignHealing)},
		"recover":    {ActionSpec: withArgs(scaled("exertion")), do: recovers, say: quoting("recover %d exertion"), show: amountOf(SignBreathing)},
		"tire":       {ActionSpec: withArgs(scaled("exertion")), do: yours((*Fight).tire), say: quoting("add %d to your exertion"), show: amountOf(SignExerting)},
		"draw":       {ActionSpec: drawArgs, draws: true, do: draws, say: sayDraw("card"), show: several(SignDrawing)},
		"draw_bonus": {ActionSpec: drawArgs, draws: true, do: draws, say: sayDraw("bonus card"), show: several(SignBonusCard)},
		"set_up":     {ActionSpec: withArgs(number("discount")), draws: true, do: yours((*Fight).setUp), say: quoting("draw 1 bonus card. If it's an attack, it costs %d less"), show: showSetUp},
		"gain": {ActionSpec: giftArgs.to("gain"), do: gains, say: giving("you get "), show: coin(youHave), check: worksOnYou,
			hits: func(c *content, d Deed) string { return ", gives you " + counted(c.auras[d.Aura].Name, d.Amount.Fixed) }},
		"end_turn":      fixed(deedKind{do: simply(func(f *Fight) { f.stopping = true }), say: saying("end your turn"), show: showing(SignEnding)}, aUse),
		"start_chains":  fixed(deedKind{do: simply((*Fight).startChains)}),
		"restart_chain": fixed(deedKind{do: func(f *Fight, _ Subject, m moment, _ Deed, _ int) { f.startAgain(m.earned) }, show: showing(SignChaining)}).on(onFinisher),

		// To your dice.
		"roll":       {ActionSpec: withArgs(scaled("dice")), do: yours((*Fight).rollMore), say: sayDice("roll %d more %s"), show: amountOf(SignRolling)},
		"roll_fewer": {ActionSpec: withArgs(scaled("dice")), do: yours((*Fight).rollFewer), say: sayDice("roll %d fewer %s next turn"), show: losesDice},
		"match_die":  bends(withArgs(), matching, saying("make one die match another")),
		"flip_die":   bends(withArgs(), flipping, saying("flip a die over, so 1 becomes 6, and 2 becomes 5")),
		"raise_die":  bends(withArgs(number("health")), raising, quoting("raise a die by as much as you like, and lose %d health for each number")),
		"keep_die":   bends(withArgs(), keeping, saying("keep a die, with its number, for next turn")),

		"enchant": {ActionSpec: ActionSpec{Args: []ActionArg{identifier("enchantment")}, Enchants: true}, do: enchanting, say: sayEnchanting, check: checkEnchanting,
			show: showEnchanting, lands: enchantsYou, hits: func(c *content, d Deed) string { return ", " + enchantsYou(c, d) }},

		// To whoever has the aura.
		"hurt": {ActionSpec: withArgs(scaled("damage"), damageTypeArg).inHook(), whom: toHolder, show: amountOf(SignHurting),
			do: func(f *Fight, who Subject, _ moment, d Deed, n int) { f.hurt(who, n, d.Type) }},
		"mend": {ActionSpec: withArgs(scaled("health")).inHook(), whom: toHolder, show: amountOf(SignHealing), vague: true, lands: heals,
			hits: func(c *content, d Deed) string { return ", " + heals(c, d) },
			do:   func(f *Fight, who Subject, _ moment, _ Deed, n int) { f.mend(who, n) }},
		"leech": {ActionSpec: ActionSpec{Args: []ActionArg{scaled("health")}, owners: []owner{anAura}, needsSize: true}, whom: toHolder, show: amountOf(SignHealing),
			do: func(f *Fight, who Subject, m moment, _ Deed, n int) { f.mend(who, min(n, m.size)) }},
		"threat": {ActionSpec: withArgs(scaled("threat")), whom: toHolder, noisy: true, do: screams, say: quoting("gain %d threat"), show: amountOf(SignThreat)},
		"cure": {ActionSpec: withArgs(identifier("effect")), whom: toHolder, show: curing,
			do:  func(f *Fight, who Subject, _ moment, d Deed, _ int) { f.cure(who, d.Effect) },
			say: func(c *content, d Deed) string { return "stop " + c.effectNamed(d.Effect) }},
		"use_up": fixed(deedKind{whom: toHolder, do: usesUp}, anAura, aStop),

		// These are for an aura. stopping.go explains stop, which does nothing by itself. Neither
		// does shuffle_in, because Aura.shuffled finds it before there's a fight.
		"stop":           fixed(deedKind{stops: true}, aStop),
		"get_up":         fixed(deedKind{whom: toHolder, rises: true, do: func(f *Fight, who Subject, _ moment, _ Deed, _ int) { f.fallen = append(f.fallen, f.cast[who-1]) }, show: showing(SignStarting)}, anAura).on(onDeath),
		"shuffle_in":     {ActionSpec: withArgs(identifier("negative_card"), optional(number("cards"))).forOwners(aStart)},
		"at_everyone":    fixed(deedKind{do: simply((*Fight).performOnAll)}, aStop).on(beforeAgain),
		"others_act":     fixed(deedKind{do: func(f *Fight, _ Subject, m moment, _ Deed, _ int) { f.othersAct(m.placed) }}).on(onAct),
		"carry_over":     fixed(deedKind{whom: toThem, do: func(f *Fight, _ Subject, m moment, _ Deed, _ int) { f.carryOver(m.them) }}).on(onLanding),
		"keep_line":      fixed(deedKind{do: simply(func(f *Fight) { f.Carried = slices.Clone(f.Placed) })}).on(onFightEnd),
		"leave_standing": fixed(deedKind{do: simply(func(f *Fight) { f.left = f.standing() })}).on(onFightEnd),

		// These are what enemies do.
		"add_card": {ActionSpec: withArgs(identifier("negative_card")).inHook(), show: showing(SignBadCard), do: func(f *Fight, _ Subject, _ moment, d Deed, _ int) { f.slip(d.Card) },
			hits:  func(c *content, d Deed) string { return ", adds " + article(c.cards[d.Card].Name) + " to your deck" },
			lands: func(c *content, d Deed) string { return "adds " + article(c.cards[d.Card].Name) + " to your deck" }},
		"add_to_hand": {ActionSpec: handArgs(cardArg, optional(scaled("cards"))), deals: true, do: handsOver, show: several(SignBonusCard),
			say: func(c *content, d Deed) string { return c.cards[d.Card].handedOver(d.Amount.Fixed) }},
		"apply_others": {ActionSpec: giftArgs.inHook(), whom: toHolder, lands: giving("other enemies get "),
			do: func(f *Fight, who Subject, _ moment, d Deed, n int) { f.giveAuras(f.othersThan(who), d, n) },
			show: func(s signing, d Deed) []Signs {
				return []Signs{slices.Concat(means(SignEveryone), coin(theyHave)(s, d)[0])}
			}},
		"guard": {ActionSpec: giftArgs.forOwners(aMove), whom: toHolder, wards: true, check: endsWithGuard, lands: giving("another enemy gets "), show: coin(theyHave),
			do: func(f *Fight, who Subject, _ moment, d Deed, n int) { f.guard(who, d, n) }},
		"retreat": fixed(deedKind{whom: toHolder, do: retreats, lands: saying("then moves back"), show: showing(SignRetreats)}),
		"summon": {ActionSpec: withArgs(identifier("enemy")).forOwners(aMove), show: showing(SignSummoning),
			do:    func(f *Fight, _ Subject, _ moment, d Deed, _ int) { f.summon(d.Enemy) },
			lands: func(c *content, d Deed) string { return article(c.enemies[d.Enemy].name) + " joins" }},

		// These are for a card that's still in your deck, or one that gets in your way.
		"keep":         fixed(deedKind{keeps: true, do: func(f *Fight, _ Subject, m moment, _ Deed, _ int) { f.keep(m.holding) }}, aKept),
		"break_chains": fixed(deedKind{do: simply((*Fight).breakChains), show: showing(SignNo, SignChaining)}),
	}
}

// fixed is for one that isn't given anything.
func fixed(k deedKind, owners ...owner) *deedKind {
	k.owners, k.needsEnemy, k.requiresHook = owners, k.whom == toThem, k.say == nil
	return &k
}

// fromAura is damage that only comes from something an aura does.
func fromAura(unit string, do func(*Fight, Subject, moment, Deed, int), shown string, whom ...string) *deedKind {
	return &deedKind{ActionSpec: ActionSpec{Args: []ActionArg{scaled(unit)}, needsEnemy: true, requiresHook: true}, whom: toThem, do: do,
		show: func(s signing, d Deed) []Signs {
			return []Signs{slices.Concat(amountOf(shown)(s, d)[0], means(whom...))}
		}}
}

// oneStep moves someone exactly one rank. An ordinary push and drag go further.
func oneStep(step Rank, text, sign string) *deedKind {
	how := pick(step > 0, EnemyPushed, EnemyDragged)
	return fixed(deedKind{whom: toThem, step: step, say: saying(text), show: showing(sign), do: func(f *Fight, _ Subject, m moment, _ Deed, _ int) {
		// A blocked step in a speculative preview consumes nothing.
		if from := m.rank(f); f.canAim(from) && f.checkStep(from, step) == nil {
			f.forceMove(from, from+step, how)
		}
	}})
}

// These are how to say them.

func saying(text string) wording { return func(*content, Deed) string { return text } }

// quoting puts the number where the %d is.
func quoting(format string) wording {
	return func(_ *content, d Deed) string { return fmt.Sprintf(format, d.Amount.Fixed) }
}

// sayDice is for some dice, or only 1.
func sayDice(format string) wording {
	return func(_ *content, d Deed) string {
		n := d.Amount.Fixed
		return fmt.Sprintf(format, n, pick(n == 1, "die", "dice"))
	}
}

func losesDice(s signing, d Deed) []Signs {
	return []Signs{{{Means: SignRolling, N: -s.amount(d.Amount)}}}
}

func giving(whom string) wording {
	return func(c *content, d Deed) string { return whom + d.gift(c) }
}

// gift is the aura it gives someone, how much of it, and for how long.
func (d Deed) gift(c *content) string { return c.auras[d.Aura].named(d.Amount.Fixed, d.Term) }

func sayDamage(_ *content, d Deed) string {
	text := fmt.Sprintf("%d damage", d.Amount.Fixed)
	if d.Times > 1 {
		text += fmt.Sprintf(", %d times", d.Times)
	}
	return text
}

func sayRanks(_ *content, d Deed) string {
	return fmt.Sprintf("%d damage to %s", d.Amount.Fixed, d.Ranks)
}

func sayApply(c *content, d Deed) string {
	if d.timed(c) {
		return "an enemy that is about to attack gets " + d.gift(c)
	}
	return d.gift(c)
}

// heals is for an enemy, so the only number it might not know yet is how much gets through.
func heals(_ *content, d Deed) string {
	if len(d.Amount.By) > 0 {
		return "heals for the damage you take"
	}
	return fmt.Sprintf("heals %d health", d.Amount.Fixed)
}

// handedOver is how to say that you're given some.
func (c CardKind) handedOver(n int) string {
	if n > 1 {
		return fmt.Sprintf("gain %d %s (cost %d)", n, c.Name, c.Cost)
	}
	return fmt.Sprintf("gain %s (cost %d)", c.Name, c.Cost)
}

func worksOnYou(c *content, d Deed) error {
	return invalidIf(c.auras[d.Aura].listens(beforeAct), "%s only works on enemies", d.Aura)
}

// And these are what they do.

func simply(do func(*Fight)) func(*Fight, Subject, moment, Deed, int) {
	return func(f *Fight, _ Subject, _ moment, _ Deed, _ int) { do(f) }
}

func yours(do func(*Fight, int)) func(*Fight, Subject, moment, Deed, int) {
	return func(f *Fight, _ Subject, _ moment, _ Deed, n int) { do(f, n) }
}

func strikes(f *Fight, _ Subject, m moment, d Deed, n int) { f.blows(m, n, d.Times, d.Type) }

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

// sweeps still reaches the ranks on either side if whoever was in the middle has died.
func sweeps(f *Fight, _ Subject, m moment, d Deed, n int) {
	at := m.rank(f)
	if at == nowhere {
		at = m.at
	}
	if at != nowhere {
		f.multiHit(d.Times, m.card, func() { f.sweep(at, n, d.Type, m.card) })
	}
}

// applies gives an aura to whoever you're aiming at. If it only Blinds them for this turn,
// it's so that they miss you, and dodging.go says who that works on.
func applies(f *Fight, _ Subject, m moment, d Deed, n int) {
	switch {
	case d.timed(&f.Catalog.content):
		f.blindFor(m.rank(f), d)
	case m.card:
		// Aimed and legacy calls keep the initial group. Other targets
		// arrive here one at a time with their own single-subject group.
		f.giveAuras(m.hit, d, n)
	case m.them != You:
		f.giveAura(m.them, d.Aura, n, d.Term)
	}
}

// gains gives you an aura. An enemy can lose a turn, but you can't.
func gains(f *Fight, _ Subject, _ moment, d Deed, n int) { f.giveAura(You, d.Aura, n, d.Term) }

// handsOver gives you bonus cards, until the fight ends or the card says otherwise.
func handsOver(f *Fight, _ Subject, _ moment, d Deed, n int) {
	start := len(f.Hand)
	for range n {
		f.hold(d.Card)
	}
	handChange{discount: d.Discount, start: start, end: len(f.Hand)}.apply(f.Catalog, f.Hand)
}

// usesUp is one stack of an aura.
func usesUp(f *Fight, who Subject, m moment, _ Deed, _ int) { f.spend(who, m.aura, 1, !m.quiet) }

// recovers gets some breath back. An aura says nothing if you haven't lost any.
func recovers(f *Fight, _ Subject, m moment, _ Deed, n int) {
	if m.card || f.Exertion > 0 {
		f.calm(n)
	}
}

// screams is noise. An aura says who's making it.
func screams(f *Fight, who Subject, m moment, _ Deed, n int) {
	if m.card {
		f.makeNoise(n)
	} else {
		if n = f.raiseThreat(n); n > 0 {
			f.tell(who, Event{Kind: NoiseMade, Text: f.cause, Amount: n})
		}
	}
}

// counter is you hitting someone without playing a card.
func counter(f *Fight, _ Subject, m moment, _ Deed, n int) {
	f.withBonus(f.lastingBonusFor(Card{}), func() {
		f.swinging = true
		f.hit(m.rank(f), n)
	})
}

func damageBehind(f *Fight, _ Subject, m moment, _ Deed, n int) {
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

func damageBeside(f *Fight, _ Subject, m moment, _ Deed, percent int) {
	n := m.size * percent / 100
	for _, who := range m.near {
		if i := f.enemyNumbered(who); i >= 0 && n > 0 {
			f.blow(f.Enemies[i].At, Sum{{n, m.aura.Kind(f.Catalog).label()}}, Physical)
		}
	}
}

// spill transfers only the excess from a direct killing blow. Indirect
// kills have no excess, so a single blow cannot clear the whole line.
func spill(f *Fight, who Subject, m moment, d Deed, limit int) {
	if m.size > 0 {
		damageNext(f, who, m, d, min(limit, m.size))
	}
}

// damageNext is for whoever's next behind them, even if they've just died.
func damageNext(f *Fight, _ Subject, m moment, _ Deed, n int) {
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
func retreats(f *Fight, who Subject, _ moment, _ Deed, _ int) {
	if i := f.enemyNumbered(who); i >= 0 {
		f.retreat(&f.Enemies[i])
	}
}

// othersThan is every other enemy, even if they're waiting.
func (f *Fight) othersThan(who Subject) []Subject {
	return collect(f.Enemies, func(e Enemy) (Subject, bool) { return e.num, e.num != who })
}

func (f *Fight) giveAuras(to []Subject, d Deed, stacks int) {
	for _, who := range to {
		f.giveAura(who, d.Aura, stacks, d.Term)
	}
}
