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

	say    func(*content, CardKind) string // how a card says it, or nil if a card can't do it
	show   show                            // how anything says it in signs. signs.go explains them
	caught func(*content) string           // how a card that catches you says it, or nil

	// How an enemy's plan says it, or nil if a move can't do it.
	hits  func(*content) string // when it's what comes of getting past your block
	lands func(*content) string // when it happens either way

	only []owner // whose moments it's for, or nothing if it's for anyone's

	// For cards. It's worked out from the deeds what kind of card it is.
	step   Rank
	draws  bool
	sweeps bool
	blow   bool // it's damage
	guards bool
	once   bool                // it's used up, so you only get one go
	stops  bool                // it stops whatever was about to happen
	rises  bool                // it gets back up
	keeps  bool                // it's still yours in the next fight
	noisy  bool                // it adds threat
	calls  bool                // it's to every enemy
	evades func(*content) bool // it's so that nobody hits you, so it isn't hitting them. nil if it never does
	timed  func(*content) bool // it only works on someone who's about to attack. nil if it always does
	passes bool                // it gets you to someone further back

	shuffles []CardID             // the cards it puts in your deck before a fight
	deals    CardID               // the card of yours it puts in your hand
	gives    AuraID               // the aura it gives someone
	check    func(*content) error // looks for what it names, once that's been read
	uses     []relative           // which numbers it takes from the moment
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
	by    []relative
}

func (q quantity) in(m moment) int {
	n := q.fixed
	for _, by := range q.by {
		n *= map[relative]int{byStrength: m.amount, bySize: m.size}[by]
	}
	return n
}

// deeds is all of them, by what they're called in Lua.
var deeds = map[string]func(*given) deed{
	"pull_one":   stepDeed(-1, "pull it forward 1 rank", SignDragging),
	"push_one":   stepDeed(1, "push it back 1 rank", SignPushing),
	"burn_front": burnFront,
	"wide_swing": wideSwing,
	// To the enemy you aim at, or that the moment is about.
	"damage": damageDeed,
	"sweep": func(g *given) deed {
		q, t := g.amount("damage"), g.ofType()
		return deed{to: toThem, sweeps: true, blow: true, do: some(q, sweepsWith(t)), say: words("%d damage to it and the enemies next to it", q), show: signs(SignSweeping, q)}
	},
	"push": func(*given) deed {
		return deed{to: toThem, do: at((*Fight).push), say: words(fmt.Sprintf("push it back %d ranks", pushRanks)), show: showing(SignPushing)}
	},
	"drag": func(*given) deed {
		return deed{to: toThem, do: at((*Fight).drag), say: words("pull it to rank 1"), show: showing(SignDragging)}
	},
	"delay": func(*given) deed {
		return deed{to: toThem, do: at((*Fight).delay), say: words("delay it by 1 turn"), show: showing(SignDelaying)}
	},
	"apply": applyDeed,
	"step_past": func(*given) deed {
		return deed{to: toThem, passes: true, evades: func(*content) bool { return true }, do: at((*Fight).stepPast), say: words("swap it with the front enemy"), show: showing(SignSwapping)}
	},
	"counter":       blowDeed(counter, SignDamaging),
	"damage_behind": blowDeed(damageBehind, SignDamaging, SignEveryone),
	"spill":         blowDeed(spill, SignDamaging, SignStepping),
	"damage_beside": besideDeed,
	"damage_next":   blowDeed(damageNext, SignDamaging, SignStepping),

	// To every enemy.
	"apply_all": func(g *given) deed {
		it := g.gift()
		return deed{gives: it.aura, calls: true, do: some(it.n, func(f *Fight, _ Subject, _ moment, n int) { f.giveAuras(f.inLine(), it, n) }),
			say: func(c *content, _ CardKind) string { return "every enemy gets " + it.named(c) }, show: it.coins(theyHave)}
	},

	// To you.
	"block": func(g *given) deed {
		q := g.amount("block")
		return deed{guards: true, do: some(q, yours((*Fight).gainBlock)), say: words("%d block", q), show: signs(SignBlocking, q)}
	},
	"heal": func(g *given) deed {
		q := g.amount("health")
		return deed{do: some(q, yours((*Fight).heal)), say: words("heal %d health", q), show: signs(SignHealing, q)}
	},
	"recover": func(g *given) deed {
		q := g.amount("exertion")
		return deed{do: some(q, recovers), say: words("recover %d exertion", q), show: signs(SignBreathing, q)}
	},
	"tire": func(g *given) deed {
		q := g.amount("exertion")
		return deed{do: some(q, yours((*Fight).tire)), say: words("add %d to your exertion", q), show: signs(SignExerting, q)}
	},
	"draw": func(g *given) deed {
		q := g.amount("cards")
		say := words("draw %d cards", q)
		if q.fixed == 1 {
			say = words("draw 1 card")
		}
		return deed{draws: true, do: some(q, yours((*Fight).drawSoon)), say: say, show: several(SignDrawing, q)}
	},
	"draw_bonus": func(g *given) deed {
		q := g.amount("cards")
		say := words("draw %d bonus cards", q)
		if q.fixed == 1 {
			say = words("draw 1 bonus card")
		}
		return deed{draws: true, do: some(q, yours((*Fight).drawExtra)), say: say, show: several(SignBonusCard, q)}
	},
	"set_up": func(g *given) deed {
		q := g.amount("exertion")
		return deed{draws: true, do: some(q, yours((*Fight).setUp)), say: words("draw 1 bonus card. If it's an attack, it costs %d less", q),
			show: func(s signing) []Signs {
				return []Signs{means(SignBonusCard), slices.Concat(means(SignAttackCard, SignThen), Signs{{Means: SignExerting, N: -s.amount(q)}})}
			}}
	},
	"gain": gainDeed,
	"end_turn": func(*given) deed {
		return deed{only: []owner{aUse}, do: func(f *Fight, _ Subject, _ moment) { f.stopping = true }, say: words("end your turn"), show: showing(SignEnding)}
	},
	"start_chains": func(*given) deed { return deed{do: func(f *Fight, _ Subject, _ moment) { f.startChains() }} },
	"restart_chain": func(*given) deed {
		return deed{do: func(f *Fight, _ Subject, m moment) { f.startAgain(m.earned) }, show: showing(SignChaining)}
	},

	// To whoever has the aura, or to you if it's a card that catches you.
	"hurt": func(g *given) deed {
		q, t := g.amount("damage"), g.ofType()
		return deed{to: toHolder, do: some(q, func(f *Fight, who Subject, _ moment, n int) { f.hurt(who, n, t) }), caught: saying("you take %d damage", q), show: signs(SignHurting, q)}
	},
	"mend": func(g *given) deed {
		q := g.amount("health")
		return deed{to: toHolder, do: some(q, func(f *Fight, who Subject, _ moment, n int) { f.mend(who, n) }),
			hits: func(c *content) string { return ", " + heals(q)(c) }, lands: heals(q), show: signs(SignHealing, q)}
	},
	"leech": func(g *given) deed {
		q := g.amount("health")
		return deed{to: toHolder, only: []owner{anAura}, do: some(q, func(f *Fight, who Subject, m moment, n int) { f.mend(who, min(n, m.size)) }), show: signs(SignHealing, q)}
	},
	"threat": func(g *given) deed {
		q := g.amount("threat")
		return deed{to: toHolder, noisy: true, do: some(q, screams), say: words("gain %d threat", q), caught: saying("you gain %d threat", q), show: signs(SignThreat, q)}
	},
	"cure": func(g *given) deed {
		id := EffectID(g.id("an effect"))
		return deed{to: toHolder, check: hasEffectCalled(id), do: func(f *Fight, who Subject, _ moment) { f.cure(who, id) },
			say: func(c *content, _ CardKind) string { return "stop " + c.effectNamed(id) }, show: curing(id)}
	},
	"use_up": func(*given) deed {
		return deed{to: toHolder, only: []owner{anAura, aStop, aPlay}, once: true, do: usesUp}
	},

	// These are for an aura. stopping.go explains stop, which does nothing by itself.
	"stop": func(*given) deed {
		return deed{only: []owner{aStop}, stops: true, do: func(*Fight, Subject, moment) {}}
	},
	"get_up": func(*given) deed {
		return deed{to: toHolder, only: []owner{anAura}, rises: true, do: func(f *Fight, who Subject, _ moment) { f.fall(who) }, show: showing(SignStarting)}
	},
	"shuffle_in": shuffleInDeed,
	"at_everyone": func(*given) deed {
		return deed{only: []owner{aStop}, do: func(f *Fight, _ Subject, _ moment) { f.performOnAll() }}
	},
	"others_act": func(*given) deed {
		return deed{do: func(f *Fight, _ Subject, m moment) { f.othersAct(m.placed) }}
	},
	"carry_over": func(*given) deed {
		return deed{to: toThem, do: func(f *Fight, _ Subject, m moment) { f.carryOver(m.them) }}
	},
	"keep_line": func(*given) deed {
		return deed{do: func(f *Fight, _ Subject, _ moment) { f.Carried = f.stillGoing() }}
	},
	"leave_standing": func(*given) deed {
		return deed{do: func(f *Fight, _ Subject, _ moment) { f.left = f.standing() }}
	},

	// These are what enemies do.
	"add_card":    addCardDeed,
	"add_to_hand": addToHandDeed,
	"apply_others": func(g *given) deed {
		it := g.gift()
		return deed{to: toHolder, gives: it.aura, do: some(it.n, func(f *Fight, who Subject, _ moment, n int) { f.giveAuras(f.othersThan(who), it, n) }),
			lands: planned(it.n, func(c *content) string { return "other enemies get " + it.named(c) }),
			show:  func(s signing) []Signs { return []Signs{slices.Concat(means(SignEveryone), it.coins(theyHave)(s)[0])} }}
	},
	"retreat": func(*given) deed {
		return deed{to: toHolder, do: retreats, lands: saying("then moves back"), show: showing(SignRetreats)}
	},
	"summon": func(g *given) deed {
		id := EnemyID(g.id("an enemy"))
		return deed{only: []owner{aMove}, check: hasEnemyCalled(id), do: func(f *Fight, _ Subject, _ moment) { f.summon(id) },
			lands: func(c *content) string { return article(c.enemies[id].name) + " joins" }, show: showing(SignSummoning)}
	},

	// These are for a card you're still holding, or one that gets in your way.
	"discard": func(*given) deed {
		return deed{only: []owner{aHeld}, do: func(f *Fight, _ Subject, m moment) { f.letGo(m.holding) }, show: showing(SignDiscarding)}
	},
	"vanish": func(*given) deed {
		return deed{only: []owner{aHeld}, do: func(f *Fight, _ Subject, m moment) { f.vanish(m.holding) }, show: showing(SignNo, SignAnyCard)}
	},
	"keep": func(*given) deed {
		return deed{only: []owner{aKept}, keeps: true, do: func(f *Fight, _ Subject, m moment) { f.keep(m.holding) }}
	},
	"break_chains": func(*given) deed {
		return deed{do: func(f *Fight, _ Subject, _ moment) { f.breakChains() }, show: showing(SignNo, SignChaining)}
	},
}

// damageDeed is one blow, or several if it says how many times.
func damageDeed(g *given) deed {
	q, times := g.amount("damage"), g.times()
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
		show: func(s signing) []Signs {
			sign := Sign{Means: SignDamaging, N: s.amount(q)}
			if times > 1 {
				sign.Times = times
			}
			return []Signs{{sign}}
		},
	}
}

// blowDeed is damage that only comes from something an aura does.
func blowDeed(do func(*Fight, Subject, moment, int), shown string, whom ...string) func(*given) deed {
	return func(g *given) deed {
		q := g.amount("damage")
		return deed{to: toThem, do: some(q, do), show: func(s signing) []Signs {
			return []Signs{slices.Concat(signs(shown, q)(s)[0], means(whom...))}
		}}
	}
}

// besideDeed is a percentage of a hit, for whoever was on either side.
func besideDeed(g *given) deed {
	q := g.amount("a percentage")
	g.uses = append(g.uses, bySize)
	return deed{to: toThem, do: some(q, damageBeside), show: func(s signing) []Signs { return []Signs{{{Means: SignEveryone, N: s.amount(q), Plus: true}}} }}
}

// blows is damage to one enemy. If it's from an aura, it isn't you hitting them, so it can't
// reach anyone else.
func (f *Fight) blows(m moment, n, times int, t DamageType) {
	at := m.rank(f)
	if m.card {
		f.rain(at, n, times)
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
		to: toThem, gives: it.aura, evades: it.timed, timed: it.timed,
		do: some(it.n, func(f *Fight, _ Subject, m moment, n int) {
			switch {
			case it.timed(loaded):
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
			if c.auras[it.aura].stops(beforeAct) {
				return fmt.Errorf("%s only works on enemies", it.aura)
			}
			return nil
		},
		do:     some(it.n, func(f *Fight, _ Subject, _ moment, n int) { f.giveAura(You, it.aura, n, it.term) }),
		say:    func(c *content, _ CardKind) string { return "you get " + it.named(c) },
		caught: func(c *content) string { return "you get " + it.named(c) },
		hits:   planned(it.n, func(c *content) string { return ", gives you " + c.auras[it.aura].counted(it.n.fixed) }),
		show:   it.coins(youHave),
	}
}

// addCardDeed puts something that gets in your way in your discard pile.
func addCardDeed(g *given) deed {
	id := CardID(g.id("a negative card"))
	return deed{
		check: func(c *content) error {
			if !c.cards[id].Negative() {
				return fmt.Errorf("there's no negative card called %q", id)
			}
			return nil
		},
		do:    func(f *Fight, _ Subject, _ moment) { f.slip(id) },
		hits:  func(c *content) string { return ", adds " + article(c.cards[id].Name) + " to your deck" },
		lands: func(c *content) string { return "adds " + article(c.cards[id].Name) + " to your deck" },
		show:  showing(SignBadCard),
	}
}

// addToHandDeed gives you a bonus card, or several, until the fight ends or the card says otherwise.
func addToHandDeed(g *given) deed {
	id, q := CardID(g.id("a card of yours")), quantity{fixed: 1}
	if g.more() {
		q = g.amount("how many")
	}
	return deed{
		deals: id,
		check: func(c *content) error {
			if k := c.cards[id]; !k.yours() && !k.once || k.Name == "" {
				return fmt.Errorf("there's no card called %q that could be yours", id)
			}
			return nil
		},
		do: some(q, func(f *Fight, _ Subject, _ moment, n int) {
			for range n {
				f.hold(id)
			}
		}),
		say:  func(c *content, _ CardKind) string { return c.cards[id].handedOver(q.fixed) },
		show: several(SignBonusCard, q),
	}
}

// shuffleInDeed puts cards in your deck, before there's a fight for it to do anything in. So
// Aura.shuffled finds them, and it does nothing by itself.
func shuffleInDeed(g *given) deed {
	id, q := CardID(g.id("a card")), quantity{fixed: 1}
	if g.more() {
		q = g.amount("how many")
	}
	if len(q.by) > 0 {
		g.fail("shuffle_in can't use %s, because it happens once for every stack", q.by[0])
	}
	return deed{
		only: []owner{aStart}, shuffles: slices.Repeat([]CardID{id}, q.fixed),
		check: func(c *content) error {
			if k := c.cards[id]; !k.Negative() && !k.Ground {
				return fmt.Errorf("there's no card called %q that gets in your way, or comes from the ground", id)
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
		if _, ok := c.enemies[id]; !ok {
			return fmt.Errorf("there's no enemy called %q", id)
		}
		return nil
	}
}

func hasEffectCalled(id EffectID) func(*content) error {
	return func(c *content) error {
		if !c.hasEffect(id) {
			return fmt.Errorf("there's no effect called %q", id)
		}
		return nil
	}
}

// checkNames looks for whatever a deed gives out or looks for.
func (d deed) checkNames(c *content) error {
	if _, ok := c.auras[d.gives]; !ok && d.gives != "" {
		return fmt.Errorf("there's no aura called %q", d.gives)
	}
	if d.check == nil {
		return nil
	}
	return d.check(c)
}

// The rest are for putting deeds together.

// some does nothing if there's nothing to do it with.
func some(q quantity, do func(*Fight, Subject, moment, int)) hook {
	return func(f *Fight, who Subject, m moment) {
		if n := q.in(m); n > 0 {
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
		var numbers []any
		for _, n := range q {
			numbers = append(numbers, n.fixed)
		}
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
func sweepsWith(t DamageType) func(*Fight, Subject, moment, int) {
	return func(f *Fight, _ Subject, m moment, n int) {
		at := m.rank(f)
		if at == nowhere {
			at = m.at
		}
		if at != nowhere {
			f.sweep(at, n, t)
		}
	}
}

// usesUp is one stack of an aura, or the whole of a card.
func usesUp(f *Fight, who Subject, m moment) {
	if m.card {
		f.usedUp = true
	} else {
		f.spend(who, m.aura, 1, !m.quiet)
	}
}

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
		f.cryOut(who, n)
	}
}

// counter is you hitting someone without playing a card.
func counter(f *Fight, _ Subject, m moment, n int) {
	f.withBonus(f.lastingBonus(0), func() {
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
			f.blow(f.Enemies[i].At, Sum{{n, m.aura.Kind().Name}}, Physical)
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
	var all []Subject
	for _, e := range f.Enemies {
		if e.num != who {
			all = append(all, e.num)
		}
	}
	return all
}

func (f *Fight) giveAuras(to []Subject, it gift, stacks int) {
	for _, who := range to {
		f.giveAura(who, it.aura, stacks, it.term)
	}
}
