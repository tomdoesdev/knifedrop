package main

import (
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

// Where signs rise up from.
func (a *app) overHead(who sim.Subject) (x, y float64) {
	on := a.people[who]
	switch {
	case on == nil || who == sim.You:
		return a.you().goal, floor - a.tallOf(sim.You) - 1
	case on.flight.since > 0: // behind you, so it doesn't cover them
		return on.goal - 340, floor - foeTall - 125
	}
	return on.goal, floor - foeTall + 15
}

func (a *app) riseOver(who sim.Subject, size float64, line ...sim.Sign) {
	x, y := a.overHead(who)
	a.rise(x, y, size, onDark, line...)
}

// foe is an enemy as they're shown now.
func (a *app) foe(who sim.Subject) *player.Enemy {
	return enemyIn(a.view, who)
}

func enemyIn(v player.View, who sim.Subject) *player.Enemy {
	return first(v.Enemies, func(e player.Enemy) bool { return e.Num == who })
}

func (a *app) act(who sim.Subject, clip string) {
	if on := a.people[who]; on != nil {
		on.play(clip, a.now)
	}
}

// showDiscarded sends the rest of your hand away, apart from what you're keeping.
func (a *app) showDiscarded(sim.Event) {
	a.loseDice()
	for _, s := range a.activeHand() {
		if s.card != nil && !s.card.Stays() {
			s.send(&a.playfield, discX, pilesY+a.spare(), .12)
		}
	}
}

// showRedrawn sends the cards you swapped back to your draw pile.
func (a *app) showRedrawn(sim.Event) {
	for _, s := range a.activeHand() {
		if s.card != nil && a.next != nil && !slices.ContainsFunc(a.next.Hand, s.matches) {
			s.send(&a.playfield, drawX, pilesY+a.spare(), .12)
		}
	}
}

// Match the physical copy in both lists. Skipping can send several cards
// before the next frame rematches sprites to hand positions.
func (a *app) throwCard(num int, x, y, k float64) {
	i := slices.IndexFunc(a.view.Hand, func(c player.Card) bool { return c.Num == num })
	if i < 0 {
		return
	}
	for _, s := range a.activeHand() {
		if s.matches(a.view.Hand[i]) {
			s.send(&a.playfield, x, y, k)
			break
		}
	}
	a.view.Hand = slices.Delete(slices.Clone(a.view.Hand), i, i+1)
}

// Items fly in from above the player, independent of hand positions.
func (a *app) flyItem(e sim.Event) {
	x, y := a.overHead(sim.You)
	f := face{Frame: "item", Art: "cards/" + string(e.Card.ID), Name: e.Name, Quick: true}
	a.fliers = append(a.fliers, flier{face: f, x: x, y: y, toX: 960, toY: 450, k: .2, tk: .8, since: a.now, takes: 420})
}

func (a *app) showOverexerted(sim.Event) {
	a.shake += 16
	a.riseOver(sim.You, 74, sim.Sign{Means: sim.SignOverexerts})
}

// Keep the display at this beat even when later reactions in the
// command have already healed the same character.
func (a *app) showHealth(e sim.Event) {
	setHealth(&a.view, e.Who, e.After.Health)
}

func setHealth(v *player.View, who sim.Subject, health int) {
	if who == sim.You {
		v.Health = health
	} else if foe := enemyIn(*v, who); foe != nil {
		foe.Health = health
	}
}

// Apply visible damage only after the projectile or melee swing arrives.
func (a *app) showHurt(e sim.Event) {
	a.hurt(e.Who)
	a.showHealth(e)
	a.riseOver(e.Who, 46+min(34, float64(e.Amount)*2), sim.Sign{Means: sim.SignDamaging, N: e.Amount})
	a.shake += min(20, 3+float64(e.Amount))
}

func (a *app) hurt(who sim.Subject) {
	if on := a.people[who]; on != nil {
		on.play("hurt", a.now)
		on.hit = a.now
	}
}

func (a *app) showAuraHurt(e sim.Event) {
	effect, _ := a.kit.look.Hurts(e.Cause.ID)
	a.flareOn(effect.ID, e.Who)
	a.hurt(e.Who)
	a.riseOver(e.Who, 48, sim.Sign{Means: sim.SignHurting, N: e.Amount})
	a.showHealth(e)
}

// Clear combat indicators when the death clip starts. The body stays on stage until it finishes.
func (a *app) die(who sim.Subject) {
	on := a.people[who]
	if on == nil {
		return
	}
	on.died = a.now
	for i := range on.ails {
		on.ails[i].fades(a.waits(on.ails[i]))
	}
	on.play("die", a.now)
	a.shake += 8
	a.riseOver(who, 58, sim.Sign{Means: sim.SignDying})
	if foe := a.foe(who); foe != nil {
		foe.Health, foe.Signs, foe.Breaks, foe.Auras = 0, nil, 0, nil
	}
}

func (a *app) showBroken(e sim.Event) {
	a.snapped[e.Who] = a.now
	a.shake += 12
	a.act(e.Who, "hurt")
	if on := a.people[e.Who]; on != nil {
		on.settle("reeling", a.now)
	}
	if foe := a.foe(e.Who); foe != nil {
		foe.Signs, foe.Breaks = nil, 0
	}
}

func (a *app) showMissed(e sim.Event) {
	a.act(e.Who, "strike")
	a.riseOver(e.Who, 52, sim.Sign{Means: sim.SignMissing})
}

func (a *app) showMended(e sim.Event) {
	a.moment("healed", e.Who)
	a.riseOver(e.Who, 46, sim.Sign{Means: sim.SignHealing, N: e.Amount, Plus: true})
	a.showHealth(e)
}

func (a *app) showMoved(e sim.Event) {
	if on := a.people[e.Who]; on != nil {
		on.goal = rankX(e.Target)
		if e.Kind == sim.EnemyMoved {
			on.play("walk", a.now)
		}
	}
	if foe := a.foe(e.Who); foe != nil {
		foe.At = e.Target
	}
}

func (a *app) showJoined(e sim.Event) {
	if a.next == nil || a.foe(e.Who) != nil {
		return
	}
	if foe := enemyIn(*a.next, e.Who); foe != nil {
		a.view.Enemies = append(slices.Clone(a.view.Enemies), *foe)
		a.stand(*foe)
	}
}

// Block is spent on impact, even if it stops all damage.
func (a *app) takeBlow(e sim.Event, target string) {
	a.hearBlow(e.Amount)
	a.view.Block, a.view.KeptBlock = e.After.Block, e.After.KeptBlock
	if e.Amount == 0 {
		a.act(sim.You, "block")
		a.moment("blocked", sim.You)
		a.riseOver(sim.You, 50, sim.Sign{Means: sim.SignBlocking, N: e.Blocked})
		a.shake += 4
		return
	}
	a.view.Health = e.After.Health
	a.view.Loses = max(0, a.view.Loses-e.Amount)
	a.flareOn(target, sim.You)
	a.hurt(sim.You)
	a.riseOver(sim.You, 54+min(30, float64(e.Amount)), sim.Sign{Means: sim.SignHurting, N: e.Amount})
	a.shake += min(26, 6+float64(e.Amount))
	a.flash = .5
}

func (a *app) showBlock(e sim.Event) {
	a.view.Block, a.view.KeptBlock = e.After.Block, e.After.KeptBlock
	a.moment("block", sim.You)
	a.riseOver(sim.You, 48, sim.Sign{Means: sim.SignBlocking, N: e.Amount, Plus: true})
}

func (a *app) showHealed(e sim.Event) {
	a.view.Health = e.After.Health
	a.moment("healed", sim.You)
	a.riseOver(sim.You, 50, sim.Sign{Means: sim.SignHealing, N: e.Amount, Plus: true})
}

func (a *app) showBreath(e sim.Event) {
	a.view.Exertion = max(0, a.view.Exertion-e.Amount)
	a.moment("breath", sim.You)
	a.riseOver(sim.You, 42, sim.Sign{Means: sim.SignBreathing, N: e.Amount})
}

// Use the same aura copy for the sound, gain effect and persistent overlay.
func (a *app) showAura(e sim.Event, found player.Aura) {
	effect, _ := a.kit.look.Gains(string(found.ID))
	a.hearAura(e, found.Sign)
	a.flareOn(effect.ID, e.Who)
	a.catches(e.Who, found)
	a.riseOver(e.Who, 44, found.Sign)
}

func (a *app) showStrike(e sim.Event) {
	a.flash = 1
	a.shake += 14
	a.struck, a.struckAt = e.Target, a.now
}

func (a *app) showPlaced(sim.Event) {
	if a.next != nil {
		a.view.Placed = a.next.Placed
	}
}

// showTurn is your next turn: a new hand, and nothing left of the last one.
// Whatever comes later in the turn hasn't happened yet.
func (a *app) showTurn(later []sim.Event) {
	if a.next == nil || a.next.Between {
		return
	}
	n := rewound(*a.next, later)
	a.view.Hand, a.view.Exertion, a.view.Block, a.view.KeptBlock, a.view.Locked = n.Hand, n.Exertion, n.Block, n.KeptBlock, n.Locked
	a.view.Draw, a.view.Discard, a.view.Round = n.Draw, n.Discard, n.Round
	a.act(sim.You, "")
}

func (a *app) showWounded(e sim.Event) {
	a.hurt(sim.You)
	a.view.Health = e.After.Health
	a.riseOver(sim.You, 50, sim.Sign{Means: sim.SignHurting, N: e.Amount})
}
