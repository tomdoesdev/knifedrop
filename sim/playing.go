package sim

import (
	"cmp"
	"slices"
)

func (f *Fight) canPlay(c playInput) error {
	i := cardIndex(f.Hand, c.Num)
	switch {
	case f.Winded:
		return ErrWinded
	case i < 0:
		return ErrNoCard
	}
	held := f.Hand[i]
	switch {
	case len(c.Dice) > 0 && (c.Way == Absorb || held.kind(f.Catalog).Item()):
		return ErrSpareDie
	case c.Way == Absorb && f.Absorbs(held) == 0:
		return ErrNotTaken
	case c.Way == Absorb:
		return nil
	case held.kind(f.Catalog).Item():
		return errorIf(c.Way != "", ErrNoChoice) // worn from the hand, equipment needs no slot
	}
	if err := f.canPlayCard(f.kind(held), c); err != nil {
		return err
	}
	return cmp.Or(f.canPay(held, f.playedTarget(held, c.Target), c.Dice), f.canEnchant(f.kind(held), c.pickedDie, c.Dice))
}

func (f *Fight) canPlayCard(card CardKind, c playInput) error {
	if card.Play == nil || card.Has(Unplayable) {
		return ErrUnplayable
	}
	if err := f.checkTarget(card, c.Target); err != nil {
		return err
	}
	if card.Choose != (Choices{}) {
		return f.checkChoice(card, c)
	}
	return errorIf(c.Way != "", ErrNoChoice)
}

func (f *Fight) play(c playInput) {
	if c.Way == Absorb {
		f.absorb(c)
		return
	}
	card := takeOut(&f.Hand, cardIndex(f.Hand, c.Num))
	card.Charge = 0
	played := cardEvent(f.Catalog, CardPlayed, card)
	played.Dice = f.putOn(card.Num, c.Dice)
	f.paying, f.picked = card.Num, c.pickedDie
	target := f.playedTarget(card, c.Target)
	f.beginPlay(played, c.Target, target)
	cost := f.costOn(card, target)
	overexerted := f.overexerts(cost)
	f.tooFar = overexerted
	if f.trace != nil {
		f.explain(moment{them: target}, beforeCost, "cost", "%s · %d exertion", played.Name, cost)
	}
	f.diceDo(onDieSpent, played.Dice)
	if f.settle() { // a die can end the fight before the card does anything
		f.putAway(card)
		return
	}
	f.imbuing(card, func() { f.useUp(card, c, target) })
	f.putAway(card) // last, so a card that draws can't shuffle itself back in

	f.Exertion += cost
	f.used += len(c.Dice)
	f.recordPlay(card, target, cost)
	if len(f.justMoved()) > 0 {
		f.happens(You, onMoved, moment{candidate: card})
	}
	if overexerted {
		f.imbuing(card, f.pushTooFar)
	}
	delete(f.onCards, card.Num)
	f.paying = 0
	// Keep the Strain even if the card won the fight. Only an ordinary play advances chains.
	if !f.settle() && !overexerted {
		f.follow(card)
	}
}

// PlayResult belongs to a single physical card or piece of equipment.
// Aim names the original occupant even if the action pushed or killed it.
// Keep direct effects separate from secondary damage and triggered auras.
type PlayResult struct {
	action   Action
	Aim      Subject
	Reached  []Subject         // direct effects other than damage
	Defeated map[int][]Subject // direct kills by swing, including sweeps
}

// Freeze the intended target before movement. The event owns the result
// so later consumers can read it without scanning a second time.
func (f *Fight) beginPlay(e Event, at Rank, target Subject) {
	e.Target = at
	e.Play = &PlayResult{action: f.action, Aim: target}
	f.emit(e)
	f.playResult = e.Play
}

// A lethal swing can take several lives. Indirect damage has no swing,
// and each direct non-damage target is listed once in resolution order.
func (r *PlayResult) include(e Event) {
	if e.Lethal && e.Swing > 0 {
		if r.Defeated == nil {
			r.Defeated = make(map[int][]Subject)
		}
		r.Defeated[e.Swing] = append(r.Defeated[e.Swing], e.Who)
	}
	if e.Kind != EnemyHurt && e.Action.Direct(r.action) && !slices.Contains(r.Reached, e.Who) {
		r.Reached = append(r.Reached, e.Who)
	}
}

// A zero rank can also mean no choice was made. Such cards must break a
// streak of plays aimed at the front enemy.
func (f *Fight) playedTarget(card Card, at Rank) Subject {
	if !f.kind(card).Targeted {
		return You
	}
	return f.whoIsAt(at)
}

// useUp is everything that comes of playing a card, up to when it leaves your hand.
func (f *Fight) useUp(card Card, c playInput, target Subject) {
	f.playFromHand(card, c)
	if f.kind(card).attack() {
		f.attacked() // charge footwork only once, even for a repeated sweep
	}
	for i := range f.grants {
		f.grants[i].fresh = false
	}
	if do := card.kind(f.Catalog).onPlay; do != nil {
		f.as(source{name: string(card.ID)}, func() { do(f, You, moment{card: true, holding: card.Num}) })
	}
	m := f.about(target, 0)
	m.candidate, m.isAttack = card, f.kind(card).attack()
	f.happens(You, onPlay, m)
}

// pushTooFar puts a Strain in your deck until the fight ends. Locked pips are what it costs you now, so this is for later.
func (f *Fight) pushTooFar() {
	f.history.record(func(t *TurnFacts) { t.Overexerted++ })
	strain := f.newCard(Strain)
	f.Discard = append(f.Discard, strain)
	f.emit(cardEvent(f.Catalog, Overexerted, strain))
	f.happens(You, onOverexert, moment{})
}

// putAway is where a card goes once you've played it.
func (f *Fight) putAway(card Card) {
	if card.kind(f.Catalog).Item() {
		return
	}
	k := f.kind(card)
	card = card.afterHolding()
	if k.Has(Purge) {
		if i := f.ownCard(card.Num); i >= 0 {
			f.removeCard(i)
		}
	}
	if k.Has(Expend) || k.Has(Purge) || card.Fleeting(f.Catalog) {
		f.Graveyard = append(f.Graveyard, card)
		return
	}
	f.Discard = append(f.Discard, card)
}

// attackContext lives for one play, including repeats and nested reactions.
// A sweep reaches several enemies in one swing. Reaching one again starts the next.
type attackContext struct {
	chosen      playInput // selections are meaningful only during this play
	repeated    bool
	hitOnce     bool // a sweep is one simultaneous blow, even across several ranks
	subsequent  Sum
	using       Card
	bonus       Sum // bonus for the current damage source
	usingBonus  Sum // restored for direct hits inside a reaction
	scaling     Sum
	swinging    bool // a direct hit, eligible for the attacker's bonuses
	landedBlows int  // direct blows landed, excluding those intercepted
	swing       int
	struck      []Subject
}

// withBonus does something with a different bonus from the card that caused it. It isn't
// you hitting anyone yourself.
func (f *Fight) withBonus(n Sum, do func()) {
	bonus, swinging := f.bonus, f.swinging
	defer func() { f.bonus, f.swinging = bonus, swinging }()
	f.bonus, f.swinging = n, false
	do()
}

// impact labels direct blows at the point of contact, even when a shield
// stops one. Reactions between blows never advance the card's animation.
func (f *Fight) impact(who Subject, e Event) {
	if who != You && f.swinging && f.using.ID != "" {
		if len(f.struck) == 0 || slices.Contains(f.struck, who) {
			f.swing++
			f.struck = f.struck[:0]
		}
		f.struck = append(f.struck, who)
		e.Swing, e.Card = f.swing, f.using
	}
	f.tell(who, e)
}

// RepeatSource uses the same Lua answers as play, including the card's
// temporary effects. Overexertion already doubles the card on its own.
func (f *Fight) RepeatSource(card Card) (why string) {
	f.imbuing(card, func() {
		if !f.WouldOverexert(card) {
			why = f.repeatSource(card)
		}
	})
	return why
}

func (f *Fight) repeatSource(card Card) string {
	if k := f.kind(card); k.Item() || !k.attack() {
		return ""
	}
	answers := f.asks(You, beforeRepeat, moment{candidate: card})
	if answers.total() > 0 {
		return answers.names()
	}
	return ""
}

// Ready is whether you have what a card asks for, so it would do more if you played it now. Only
// an effect of its own can tell, by answering lights_up.
func (f *Fight) Ready(card Card) bool {
	return slices.ContainsFunc(card.whileUsed(f.Catalog, card.ID), func(id AuraID) bool {
		a := id.Kind(f.Catalog)
		return slices.ContainsFunc(a.parts, func(p part) bool {
			m := reaction{aura: &a, part: &p}.told(moment{candidate: card, stacks: 1})
			return p.only.counts(youHave) && p.lightsUp != nil && p.lightsUp(f, You, m)
		})
	})
}

// playFromHand scopes choices and damage bonuses to the play. Its temporary
// auras are already active and stay in force through the on-play hooks.
func (f *Fight) playFromHand(card Card, c playInput) {
	parent := f.attackContext
	defer func() { f.attackContext = parent }()
	swinging := f.kind(card).attack()
	var lasting, first Sum
	if swinging {
		lasting = f.cardBonus(card)
		first = lasting.with(f.fleetingBonus()...)
	}
	f.attackContext = attackContext{using: card, chosen: c, usingBonus: first, subsequent: lasting, swinging: swinging}
	f.scaling, f.movedBefore = f.attackScaling(card), len(f.moved)
	f.bonus = f.usingBonus
	f.as(source{name: string(card.ID)}, func() {
		if f.tooFar {
			f.playTwice(card, c.Target, "overexertion", f.performAgain)
		} else if why := f.repeatSource(card); why != "" {
			f.playTwice(card, c.Target, why, f.perform)
		} else {
			f.perform(card, c.Target)
		}
	})
}

// playTwice is mostly the reward for giving a card everything you have left. The second
// time follows whoever it was aimed at, in case the first one moved them.
func (f *Fight) playTwice(card Card, target Rank, why string, again func(Card, Rank)) {
	who := f.playedTarget(card, target)
	f.perform(card, target)
	if len(f.Enemies) == 0 {
		return
	}
	if i := f.enemyNumbered(who); i >= 0 {
		target = f.Enemies[i].At
	}
	said := len(f.events)
	f.repeated = true
	again(card, target)
	if len(f.events) > said { // otherwise there was nobody left to hit
		e := cardEvent(f.Catalog, PlayedAgain, card)
		e.Text, e.Action = why, f.action
		f.events = slices.Insert(f.events, said, e)
	}
}

func (f *Fight) canClear(c clearInput) error {
	if f.Winded {
		return ErrWinded
	}
	i := cardIndex(f.Hand, c.Num)
	if i < 0 {
		return ErrNoCard
	}
	card := f.Hand[i].kind(f.Catalog)
	if !card.Negative() {
		return ErrNotClear
	}
	if card.stuck {
		return card.clearCost()
	}
	return f.canPayToClear(card, c)
}

// canPayToClear checks the cards you'd give up.
func (f *Fight) canPayToClear(card CardKind, c clearInput) error {
	if slices.Contains(c.Discard, c.Num) {
		return ErrBadDiscard
	}
	if err := f.canGiveUp(c.Discard); err != nil {
		return err
	}
	notAttack := func(num int) bool { return !CardByNumber(f.Hand, num).kind(f.Catalog).attack() }
	if len(c.Discard) != card.clearCards+card.clearAttacks || card.clearAttacks > 0 && slices.ContainsFunc(c.Discard, notAttack) {
		return card.clearCost()
	}
	return nil
}

// canGiveUp says why you can't discard some cards of your choice.
func (f *Fight) canGiveUp(cards []int) error {
	for n, num := range cards {
		i := cardIndex(f.Hand, num)
		if i < 0 {
			return ErrNoCard
		}
		if slices.Contains(cards[:n], num) || !f.Hand[i].Spare(f.Catalog) {
			return ErrBadDiscard
		}
	}
	return nil
}

// stillHolding is what cards that get in your way do as your turn ends.
func (f *Fight) stillHolding() {
	for _, card := range slices.Clone(f.Hand) {
		if do := card.kind(f.Catalog).onWait; do != nil {
			f.as(source{name: string(card.ID)}, func() { do(f, You, moment{card: true, holding: card.Num}) })
		}
	}
}

// discardHand is your turn ending. Ethereal cards go first, then everything that you can't keep.
func (f *Fight) discardHand() {
	var kept []Card
	discarded := 0
	for _, card := range f.Hand {
		k := f.kind(card)
		switch {
		case card.fresh:
			card.fresh = false
			kept = append(kept, card)
		case k.Has(Ethereal):
			f.Graveyard = append(f.Graveyard, card.afterHolding())
			f.emit(cardEvent(f.Catalog, CardFaded, card))
		case k.Has(Retain):
			kept = append(kept, card)
		default:
			f.Discard = append(f.Discard, card.afterHolding())
			discarded++
		}
	}
	if f.Hand = kept; discarded > 0 {
		f.emit(Event{Kind: HandDiscarded, Amount: discarded})
	}
}

func (f *Fight) clear(c clearInput) {
	card := CardByNumber(f.Hand, c.Num)
	var kept []Card
	for _, other := range f.Hand {
		switch {
		case other.Num == c.Num:
			f.Graveyard = append(f.Graveyard, other)
		case slices.Contains(c.Discard, other.Num):
			f.Discard = append(f.Discard, other.afterHolding())
		default:
			kept = append(kept, other)
		}
	}
	f.Hand = kept
	f.cleared(card)
}

// Strains is how many are in your deck.
func (f *Fight) Strains() int {
	return countOf(Strain, f.Hand, f.Draw, f.Discard)
}

// WouldOverexert says whether playing a card now would fill what you can use of the bar, whoever you aim it at.
// One that costs nothing never does, even if the bar's already full.
func (f *Fight) WouldOverexert(card Card) bool {
	return f.overexerts(f.Cost(card))
}

// WouldOverexertAt is the same if you aim it at a rank.
func (f *Fight) WouldOverexertAt(card Card, at Rank) bool {
	return f.overexerts(f.CostAt(card, at))
}

func (f *Fight) overexerts(cost int) bool {
	return cost > 0 && f.Exertion+cost >= f.Limit()
}

// Cost is how much exertion a card adds. If that depends on who you aim it at, this is the least it could be.
func (f *Fight) Cost(card Card) int {
	least, _ := f.costs(card)
	return least
}

// CostAt is how much exertion a card adds if you aim it at a rank.
func (f *Fight) CostAt(card Card, at Rank) int { return f.costOn(card, f.playedTarget(card, at)) }

// CostVaries is whether what a card costs depends on who you aim it at now.
func (f *Fight) CostVaries(card Card) bool {
	least, most := f.costs(card)
	return least != most
}

// costs is the least and the most that a card could cost now.
func (f *Fight) costs(card Card) (least, most int) {
	priced := false
	f.imbuing(card, func() { priced = f.answered(beforeCost) })
	if !priced || !f.kind(card).Targeted || len(f.Enemies) == 0 {
		cost := f.costOn(card, You)
		return cost, cost
	}
	kind := f.kind(card)
	able := slices.DeleteFunc(slices.Clone(f.Enemies), func(e Enemy) bool { return f.checkTarget(kind, e.At) != nil })
	if len(able) == 0 {
		able = f.Enemies // you can't play it now, so say what it would cost
	}
	all := project(able, func(e Enemy) int { return f.costOn(card, e.Subject()) })
	return slices.Min(all), slices.Max(all)
}

// costOn is what a card costs if you aim it at someone, or at nobody. Equipment is always free, and
// dice pay for everything if you have those.
func (f *Fight) costOn(card Card, target Subject) int {
	kind := f.kind(card)
	if kind.Item() || f.RollsDice() {
		return 0 // whatever anything else costs
	}
	return max(kind.leastCost(), kind.Cost-f.cheaper(card, target))
}

// cheaper is how much less a card costs, because of everything that changes it.
func (f *Fight) cheaper(card Card, target Subject) (n int) {
	m := f.about(target, 0)
	m.isAttack, m.candidate = f.kind(card).attack(), card
	f.imbuing(card, func() { n = f.asks(You, beforeCost, m).total() })
	return n
}

// leastCost is what a card costs, however easy it gets. An attack that draws is never free,
// or it could keep finding you more of them.
func (c CardKind) leastCost() int {
	return oneIf(c.draws && c.attack())
}

// AttackBonus is the extra damage a card would do now, on top of its own.
func (f *Fight) AttackBonus(card Card) int { return f.attackBonus(card).total() }

func (f *Fight) attackBonus(card Card) Sum {
	if !f.kind(card).attack() {
		return nil
	}
	return f.cardBonus(card).with(f.fleetingBonus()...)
}

// cardBonus follows the specific card through every blow of a multi-hit attack.
func (f *Fight) cardBonus(card Card) (bonus Sum) {
	f.imbuing(card, func() { bonus = f.lastingBonusFor(card) })
	return bonus
}

func (f *Fight) lastingBonusFor(card Card) Sum {
	var n Sum
	for _, a := range f.Auras(You) {
		n = n.with(Part{a.Adds(DamageDealt) - f.fleeting(a.ID), a.label()})
	}
	return n.with(f.asks(You, beforeAttack, moment{candidate: card, isAttack: true, attack: attacking{health: f.Health, full: f.MaxHealth()}})...)
}

// fleetingBonus is from what one attack uses up, so only its first blow gets it.
func (f *Fight) fleetingBonus() Sum {
	var n Sum
	for _, a := range f.Auras(You) {
		n = n.with(Part{f.fleeting(a.ID), a.label()})
	}
	return n
}

// fleeting is how much of an aura's damage is only for one attack.
func (f *Fight) fleeting(id AuraID) int {
	stacks := sumOf(f.grants, func(g grant) int { return countIf(g.on == You && g.aura == id && g.until == untilAttack, g.stacks) })
	return stacks * id.Kind(f.Catalog).addsFor(DamageDealt, youHave)
}
