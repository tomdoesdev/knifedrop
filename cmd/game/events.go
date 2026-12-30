package main

import (
	"cmp"
	"slices"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// Sound is queued before the animation at the same point on the timeline.
// Only multi-beat actions need to schedule their own waits.
type eventAction func(*app, sim.Event)
type schedule func(*planner, sim.Event)

var playback = map[sim.EventKind]struct {
	sound eventAction
	show  schedule
}{
	sim.CardPlayed:    {func(a *app, e sim.Event) { a.hear("card"); a.hearCard(e.Card) }, (*planner).planCard},
	sim.CardCleared:   {sounds("discard"), timed(140, func(a *app, e sim.Event) { a.throwCard(e.Card.Num, discX, pilesY+a.spare(), .12) })},
	sim.CardFaded:     {sounds("discard"), timed(140, func(a *app, e sim.Event) { a.throwCard(e.Card.Num, wide/2, -200-a.spare(), .4) })},
	sim.CardsRedrawn:  {sounds("discard"), timed(200, (*app).showRedrawn)},
	sim.HandDiscarded: {sounds("discard"), timed(200, (*app).showDiscarded)},
	sim.ItemUsed:      {sounds("equipped"), (*planner).planItem},
	sim.Overexerted:   {sounds("overexert"), timed(330, (*app).showOverexerted)},
	sim.AbilityUsed:   {sounds("rest"), (*planner).planAbility},

	sim.DiceRolled:    {sounds("discard"), timed(rollFor+rollStays, (*app).showRolled)},
	sim.DieTurned:     {sounds("placed"), timed(turnFor, (*app).showTurnedDie)},
	sim.DiceEnchanted: {sounds("equipped"), timed(enchantsFor/2, (*app).showEnchanted)},
	sim.DieKept:       {sounds("placed"), timed(200, (*app).showKeptDie)},
	sim.CardCharged:   {sounds("equipped"), timed(200, (*app).showCharged)},

	sim.EnemyHurt:      {func(a *app, e sim.Event) { a.hear(pick(e.Amount >= aLot, "hit_hard", "hit")) }, (*planner).planHurt},
	sim.HitStopped:     {sounds("blocked"), timed(0, func(a *app, e sim.Event) { a.moment("stopped", e.Who) })},
	sim.AuraHurt:       {func(a *app, e sim.Event) { a.hear("types/"+string(e.Type), pick(e.Who == sim.You, "hurt", "hit")) }, timed(210, (*app).showAuraHurt)},
	sim.EnemyDied:      {func(a *app, e sim.Event) { a.hear("killed"); a.hearVoice(e.Who) }, (*planner).planDeath},
	sim.EnemyBroken:    {sounds("break"), timed(380, (*app).showBroken)},
	sim.EnemyDelayed:   {sounds("delayed"), onThem(sim.SignDelaying, 200)},
	sim.EnemyMissed:    {sounds("miss"), timed(220, (*app).showMissed)},
	sim.EnemyLostTurn:  {sounds("stunned"), onThem(sim.SignReeling, 200)},
	sim.EnemyPrepared:  {(*app).hearPrepared, (*planner).planPrepared},
	sim.EnemyWoundUp:   {sounds("wind_up"), timed(210, func(a *app, e sim.Event) { a.act(e.Who, "wind_up") })},
	sim.EnemyHealed:    {sounds("healed"), timed(180, (*app).showMended)},
	sim.EnemyPushed:    {sounds("move"), timed(190, (*app).showMoved)},
	sim.EnemyDragged:   {sounds("move"), timed(190, (*app).showMoved)},
	sim.EnemyMoved:     {sounds("move"), timed(190, (*app).showMoved)},
	sim.EnemyJoined:    {sounds("joined"), timed(240, (*app).showJoined)},
	sim.EnemyRose:      {sounds("joined"), timed(240, (*app).showJoined)},
	sim.PlayerAttacked: {(*app).hearSwing, (*planner).planEnemyHit},

	sim.BlockGained:     {sounds("guard"), timed(130, (*app).showBlock)},
	sim.BlockKept:       {sounds("guard"), timed(130, func(a *app, e sim.Event) { a.riseOver(sim.You, 48, sim.Sign{Means: sim.SignBlocking, N: e.Amount}) })},
	sim.Healed:          {sounds("healed"), timed(180, (*app).showHealed)},
	sim.ExertionLowered: {sounds("breath"), timed(130, (*app).showBreath)},
	sim.ExertionRaised:  {nil, timed(60, func(a *app, e sim.Event) { a.view.Exertion += e.Amount })},
	sim.PipsLocked:      {sounds("locked"), onYou(sim.SignLocking)},
	sim.OutOfBreath:     {sounds("locked"), onYou(sim.SignReeling)},
	sim.AuraGained:      {nil, (*planner).planAura},
	sim.AuraEnded:       {nil, timed(0, (*app).loses)},
	sim.AuraRefused:     {sounds("no"), onThem(sim.SignNo, 160)},
	sim.NoiseMade:       {louder("threat"), (*planner).planNoise},
	sim.ThreatChanged:   {louder("threat"), (*planner).planNoise},

	sim.StrikeLanded: {sounds("strike"), timed(260, (*app).showStrike)},
	sim.CardPlaced:   {sounds("placed"), timed(120, (*app).showPlaced)},
	sim.PlacedMoved:  {sounds("placed"), timed(120, (*app).showPlaced)},
	sim.PlacedLost:   {sounds("killed"), timed(120, (*app).showPlaced)},
	sim.CardEarned:   {sounds("earned"), onYou(sim.SignBonusCard)},
	sim.CardAdded:    {sounds("bad_card"), onYou(sim.SignBadCard)},
	sim.TurnStarted:  {sounds("turn"), (*planner).planTurn},

	sim.MemoriesGained:   {sounds("memories"), counted(sim.SignLearning)},
	sim.MemoriesSpent:    {sounds("treasure"), timed(160, func(a *app, e sim.Event) { a.riseOver(sim.You, 46, sim.Sign{Means: sim.SignLearning, N: -e.Amount}) })},
	sim.ImbueSlotGained:  {sounds("equipped"), onYou(sim.SignImbuing)},
	sim.FragmentFound:    {sounds("memory"), onYou(sim.SignFragment)},
	sim.CardStarred:      {sounds("earned"), onYou(sim.SignStar)},
	sim.DieImproved:      {sounds("earned"), onYou(sim.SignRolling)},
	sim.DieSwapped:       {sounds("earned"), onYou(sim.SignRolling)},
	sim.CardForgotten:    {sounds("discard"), onYou(sim.SignForgetting)},
	sim.StopReached:      {sounds("path"), nil},
	sim.ItemFound:        {sounds("found"), onYou(sim.SignItems)},
	sim.SlotGained:       {sounds("equipped"), timed(220, func(a *app, _ sim.Event) { a.riseOver(sim.You, 46, sim.Sign{Means: "bag", N: 1}) })},
	sim.Wounded:          {sounds("hurt"), timed(260, (*app).showWounded)},
	sim.CollarFound:      {sounds("treasure"), counted(sim.SignCollar)},
	sim.TreasureGathered: {sounds("treasure"), onYou("chest")},

	sim.FightStarted:     {sounds("fight"), nil},
	sim.FightEnded:       {(*app).hearVictory, nil},
	sim.KeeperMet:        {sounds("keeper"), nil},
	sim.ThreatRose:       {sounds("noticed"), nil},
	sim.CardsOffered:     {sounds("memory"), nil},
	sim.CardChosen:       {sounds("card"), nil},
	sim.SpareKept:        {sounds("card"), nil},
	sim.FragmentsOffered: {sounds("remembered"), nil},
	sim.NewClass:         {sounds("remembered"), nil},
	sim.Rested:           {sounds("rested"), nil},
}

// A planner schedules one command without moving actors or changing
// the displayed view. Only adjacent effects need to share a beat.
type planner struct {
	sequence
	app    *app
	next   *sim.Event
	rest   []sim.Event // everything after the one being scheduled
	attack attack
	torn   []sim.Subject // already scheduled by a finisher
}

// beforeFight leaves travel and room effects on the outgoing screen. Only
// defer the opening if the fight survives its own starting effects.
func (a *app) beforeFight(events []sim.Event) []sim.Event {
	if a.fighting() || a.next.Between || a.next.Ending != "" {
		return events
	}
	for i, e := range events {
		if e.Kind == sim.FightStarted {
			a.opening = events[i:]
			return events[:i]
		}
	}
	return events
}

// playOpening runs the first turn on its own stage, using the same input
// lock and cues as later turns. The final frame is already showing, so go
// back to the numbers before the events, and let DiceRolled introduce the
// dice on its own beat.
func (a *app) playOpening(final player.View) {
	a.next = &final
	a.view = rewound(withTheDead(final, a.session.Began()), a.opening)
	a.setTheStage()
	a.loseDice()
	a.timeline = a.planEvents(a.opening)
	a.opening = nil
}

// withTheDead is a frame with anyone who began the fight and isn't in it any more. They need somewhere to stand while
// they're being hurt.
func withTheDead(v player.View, began []player.Enemy) player.View {
	v.Enemies = slices.Clone(v.Enemies)
	for _, e := range began {
		if enemyIn(v, e.Num) == nil && !e.At.Waiting() {
			v.Enemies = append(v.Enemies, e)
		}
	}
	slices.SortStableFunc(v.Enemies, func(a, b player.Enemy) int { return cmp.Compare(a.At, b.At) })
	return v
}

// rewound is a frame with its numbers as they were before some events. It
// undoes what playing each of them does. A change that has no event counts
// as being there from the start.
func rewound(v player.View, events []sim.Event) player.View {
	v.Enemies = slices.Clone(v.Enemies)
	for _, e := range slices.Backward(events) {
		switch e.Kind {
		case sim.NoiseMade, sim.ThreatChanged:
			v.Threat -= e.Amount
		case sim.ExertionRaised:
			v.Exertion -= e.Amount
		case sim.ExertionLowered:
			v.Exertion += e.Amount
		case sim.BlockGained:
			v.Block, v.KeptBlock = e.After.Block-e.Amount, e.After.KeptBlock
		case sim.Healed, sim.EnemyHealed:
			setHealth(&v, e.Who, e.After.Health-e.Amount)
		case sim.Wounded, sim.AuraHurt, sim.EnemyHurt:
			setHealth(&v, e.Who, e.After.Health+e.Amount)
		}
	}
	return v
}

// planEvents turns the completed simulation into a timeline without playing it.
func (a *app) planEvents(events []sim.Event) timeline {
	p := planner{app: a}
	for i, e := range events {
		p.next = nil
		if i+1 < len(events) {
			p.next = &events[i+1]
		}
		p.rest = events[i+1:]
		p.show(e)
	}
	if a.next != nil && a.fighting() && a.next.Between {
		p.wait(620) // take in the last blow
	}
	return p.finish()
}

// Schedule sound before movement at the same instant, including follow-up swings.
func (p *planner) show(e sim.Event) {
	if e.Swing > p.attack.swing && p.attack.swing > 0 && e.Card.Num == p.attack.card {
		p.swing(e.Card, e.Swing)
	}
	a, action := p.app, playback[e.Kind]
	if action.sound != nil {
		p.then(func() { action.sound(a, e) })
	}
	if action.show != nil {
		action.show(p, e)
	}
}

// timed queues a single beat. The delay separates it from the next event,
// even if an earlier effect is still moving.
func timed(ms float64, act eventAction) schedule {
	return func(p *planner, e sim.Event) {
		a := p.app
		p.step(ms, func() { act(a, e) })
	}
}

func onYou(means string) schedule {
	return timed(200, func(a *app, _ sim.Event) { a.riseOver(sim.You, 46, sim.Sign{Means: means}) })
}

func counted(means string) schedule {
	return timed(220, func(a *app, e sim.Event) { a.riseOver(sim.You, 46, sim.Sign{Means: means, N: e.Amount, Plus: true}) })
}

func onThem(means string, wait float64) schedule {
	return timed(wait, func(a *app, e sim.Event) { a.riseOver(e.Who, 48, sim.Sign{Means: means}) })
}

// gesture is you doing something, up to the moment it lands.
func (p *planner) gesture(clip, self string) {
	a := p.app
	p.step(a.you().lands(clip), func() { a.act(sim.You, clip) })
	p.then(func() { a.flareOn(self, sim.You) })
}

func (p *planner) planCard(e sim.Event) {
	a, num := p.app, e.Card.Num
	p.then(func() {
		a.spendDice(e)
		a.throwCard(num, 1180, 300, .62)
	})
	if e.Card.Shape(a.catalog) == sim.Attack {
		p.startAttack(e)
		return
	}
	p.perform(a.playing(e.Card), e.Play.Reached)
}

func (p *planner) planTurn(sim.Event) {
	a, later := p.app, p.rest
	p.step(260, func() { a.showTurn(later) })
}

func (p *planner) planItem(e sim.Event) {
	a := p.app
	p.then(func() { a.flyItem(e) })
	p.perform(a.playing(e.Card), e.Play.Reached)
}

func (p *planner) planAbility(sim.Event) {
	a := p.app
	p.perform(a.kit.look.Acting(look.Abilities, a.whoYouAre(), a.kit.look.Usual().Rest), nil)
}

// Capture the source while it is still on stage, even if a reaction will kill it.
func (p *planner) planHurt(e sim.Event) {
	a := p.app
	jumps := a.jumping(e)
	p.step(p.untilNext(e), func() {
		jumps()
		a.showHurt(e)
	})
}

func (p *planner) planDeath(e sim.Event) {
	a, who := p.app, e.Who
	p.then(func() { a.die(who) })
	if a.people[who] != nil && !slices.Contains(p.torn, who) && a.worthy(who) {
		p.later(260, func() { a.tear(who) }) // something else killed them, such as Burning
	}
	p.wait(200)
	p.later(520, func() {
		a.view.Enemies = slices.DeleteFunc(slices.Clone(a.view.Enemies), func(foe player.Enemy) bool { return foe.Num == who })
		delete(a.people, who)
	})
}

// A partial dodge has two reactions to a single swing. Let the dodge
// finish before showing the rest of the blow against your guard or health.
func (p *planner) planEnemyHit(e sim.Event) {
	a := p.app
	target := p.attacks(e)
	if n := e.Incoming.Dodge.Damage; n > 0 {
		p.step(240, func() {
			a.hear("dodge")
			a.act(sim.You, "dodge")
			a.riseOver(sim.You, 50, sim.Sign{Means: sim.SignDodged, N: n})
		})
	}
	if !e.FullyDodged() {
		p.step(260, func() { a.takeBlow(e, target) })
	}
}

// An aura may have ended again before the command finished. Only show a lasting gain.
func (p *planner) planAura(e sim.Event) {
	a := p.app
	if a.next == nil {
		return
	}
	found := auraByID(aurasIn(*a.next, e.Who), e.Aura)
	if found == nil {
		return
	}
	p.step(180, func() { a.showAura(e, *found) })
}

func (p *planner) planNoise(e sim.Event) {
	a := p.app
	if e.Amount == 0 {
		return
	}
	p.step(90, func() {
		a.view.Threat += e.Amount
		a.rise(960, a.ceiling()+120, 40, onDark, sim.Sign{Means: sim.SignThreat, N: e.Amount, Plus: true})
	})
}
