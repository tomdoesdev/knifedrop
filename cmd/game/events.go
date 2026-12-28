package main

import (
	"slices"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// showing is what you see for each thing that can happen. Anything that isn't here is skipped,
// and still ends up right, because the screen always finishes at the real view.
func showing() map[sim.EventKind]func(*app, sim.Event) {
	return map[sim.EventKind]func(*app, sim.Event){
		sim.CardPlayed:    (*app).showPlayed,
		sim.CardCleared:   (*app).showCleared,
		sim.CardFaded:     (*app).showFaded,
		sim.HandDiscarded: (*app).showDiscarded,
		sim.ItemUsed:      (*app).showItem,
		sim.Overexerted:   (*app).showOverexerted,
		sim.AbilityUsed:   (*app).showAbility,

		sim.EnemyHurt:      (*app).showHurt,
		sim.HitStopped:     (*app).showStopped,
		sim.AuraHurt:       (*app).showAuraHurt,
		sim.EnemyDied:      (*app).showDied,
		sim.EnemyBroken:    (*app).showBroken,
		sim.EnemyDelayed:   onThem(sim.SignDelaying, 200),
		sim.EnemyMissed:    (*app).showMissed,
		sim.EnemyLostTurn:  onThem(sim.SignReeling, 200),
		sim.EnemyPrepared:  (*app).showPrepared,
		sim.EnemyWoundUp:   theirClip("wind_up"),
		sim.EnemyHealed:    (*app).showMended,
		sim.EnemyPushed:    (*app).showMoved,
		sim.EnemyDragged:   (*app).showMoved,
		sim.EnemyMoved:     (*app).showMoved,
		sim.EnemyJoined:    (*app).showJoined,
		sim.EnemyRose:      (*app).showJoined,
		sim.PlayerAttacked: (*app).showAttacked,
		sim.AttackDodged:   (*app).showDodged,

		sim.BlockGained:     (*app).showBlock,
		sim.BlockKept:       (*app).showKept,
		sim.Healed:          (*app).showHealed,
		sim.ExertionLowered: (*app).showBreath,
		sim.ExertionRaised:  (*app).showExertion,
		sim.PipsLocked:      onYou(sim.SignLocking),
		sim.AuraGained:      (*app).showAura,
		sim.AuraEnded:       (*app).loses,
		sim.AuraRefused:     onAnyone(sim.SignNo),
		sim.NoiseMade:       (*app).showNoise,
		sim.ThreatChanged:   (*app).showNoise,

		sim.StrikeLanded: (*app).showStrike,
		sim.CardPlaced:   (*app).showPlaced,
		sim.PlacedMoved:  (*app).showPlaced,
		sim.PlacedLost:   (*app).showPlaced,
		sim.CardEarned:   onYou(sim.SignBonusCard),
		sim.CardAdded:    onYou(sim.SignBadCard),
		sim.TurnStarted:  (*app).showTurn,

		sim.MemoriesGained:   counted(sim.SignLearning),
		sim.MemoriesSpent:    (*app).showSpent,
		sim.ImbueSlotGained:  onYou(sim.SignImbuing),
		sim.FragmentFound:    onYou(sim.SignFragment),
		sim.CardStarred:      onYou(sim.SignStar),
		sim.CardForgotten:    onYou(sim.SignForgetting),
		sim.ItemFound:        onYou(sim.SignItems),
		sim.StrainGained:     onYou(sim.SignBadCard),
		sim.StrainRested:     (*app).showRested,
		sim.SlotGained:       (*app).showSlot,
		sim.Wounded:          (*app).showWounded,
		sim.CollarFound:      counted(sim.SignCollar),
		sim.TreasureGathered: onYou("chest"),
	}
}

// Where signs rise up from.
func (a *app) overHead(who sim.Subject) (x, y float64) {
	on := a.people[who]
	switch {
	case on == nil || who == sim.You:
		return a.you().goal, floor - 236
	case on.flight.since > 0: // behind you, so it doesn't cover them
		return on.goal - 340, floor - 330
	}
	return on.goal, floor - 190
}

func (a *app) riseOver(who sim.Subject, size float64, line ...sim.Sign) {
	x, y := a.overHead(who)
	a.rise(x, y, size, onDark, line...)
}

// foe is an enemy as they're shown now.
func (a *app) foe(who sim.Subject) *player.Enemy {
	i := slices.IndexFunc(a.view.Enemies, func(e player.Enemy) bool { return e.Num == who })
	if i < 0 {
		return nil
	}
	return &a.view.Enemies[i]
}

func onYou(means string) func(*app, sim.Event) {
	return func(a *app, _ sim.Event) {
		a.then(func() { a.riseOver(sim.You, 46, sim.Sign{Means: means}) })
		a.wait(200)
	}
}

func counted(means string) func(*app, sim.Event) {
	return func(a *app, e sim.Event) {
		a.then(func() { a.riseOver(sim.You, 46, sim.Sign{Means: means, N: e.Amount, Plus: true}) })
		a.wait(220)
	}
}

func onThem(means string, wait float64) func(*app, sim.Event) {
	return func(a *app, e sim.Event) {
		a.then(func() { a.riseOver(e.Who, 48, sim.Sign{Means: means}) })
		a.wait(wait)
	}
}

func onAnyone(means string) func(*app, sim.Event) { return onThem(means, 160) }

func theirClip(clip string) func(*app, sim.Event) {
	return func(a *app, e sim.Event) {
		a.then(func() { a.act(e.Who, clip) })
		a.wait(210)
	}
}

func (a *app) act(who sim.Subject, clip string) {
	if on := a.people[who]; on != nil {
		on.play(clip, a.now)
	}
}

// gesture is you doing something, up to the moment it lands.
func (a *app) gesture(clip string) {
	a.then(func() { a.act(sim.You, clip) })
	a.wait(a.you().lands(clip))
}

func (a *app) showPlayed(e sim.Event) {
	a.then(func() { a.throwCard(e.Card.ID, 1180, 300, .62) })
	if e.Card.ID.Kind().Shape() == sim.Attack {
		a.attack(e.Card, a.aimedCard(), a.rest)
		return
	}
	a.perform(a.playing(e.Card.ID), a.reached(e))
}

// aimedCard is whoever you're about to hit, or you if you aren't aiming at anyone.
func (a *app) aimedCard() sim.Subject {
	for _, foe := range a.view.Enemies {
		if foe.At == a.aimed && a.people[foe.Num] != nil {
			return foe.Num
		}
	}
	return sim.You
}

func (a *app) showCleared(e sim.Event) {
	a.then(func() { a.throwCard(e.Card.ID, discX, pilesY, .12) })
	a.wait(140)
}

// showDiscarded sends the rest of your hand away, apart from what you're keeping.
func (a *app) showDiscarded(sim.Event) {
	a.then(func() {
		for i, c := range a.view.Hand {
			if i < len(a.sprites) && a.sprites[i].id != "" && !c.Stays() {
				a.sprites[i].send(a, discX, pilesY, .12)
			}
		}
	})
	a.wait(200)
}

// showFaded is a card you won't see again in this fight, so it doesn't go to a pile.
func (a *app) showFaded(e sim.Event) {
	a.then(func() { a.throwCard(e.Card.ID, wide/2, -200, .4) })
	a.wait(140)
}

// throwCard sends a card from your hand to somewhere.
func (a *app) throwCard(id sim.CardID, x, y, k float64) {
	i := slices.IndexFunc(a.view.Hand, func(c player.Card) bool { return c.ID == id })
	if i < 0 {
		return
	}
	if a.lifted >= 0 && a.lifted < len(a.view.Hand) && a.view.Hand[a.lifted].ID == id {
		i = a.lifted
	}
	if i < len(a.sprites) {
		a.sprites[i].send(a, x, y, k)
	}
	a.view.Hand = slices.Delete(slices.Clone(a.view.Hand), i, i+1)
	a.lifted = -1
}

func (a *app) showItem(e sim.Event) {
	a.then(func() {
		x, y := a.overHead(sim.You)
		f := face{Frame: "item", Art: "cards/" + string(e.Card.ID), Name: e.Name, Quick: true}
		a.fliers = append(a.fliers, flier{face: f, x: x, y: y, toX: 960, toY: 450, k: .2, tk: .8, since: a.now, takes: 420})
	})
	a.perform(a.playing(e.Card.ID), a.reached(e))
}

func (a *app) showAbility(sim.Event) {
	a.perform(a.kit.look.Acting(look.Abilities, a.whoYouAre(), a.kit.look.Usual().Rest), nil)
}

func (a *app) showOverexerted(sim.Event) {
	a.then(func() {
		a.shake += 16
		a.riseOver(sim.You, 74, sim.Sign{Means: sim.SignOverexerts})
	})
	a.wait(330)
}

func (a *app) lose(e *player.Enemy, amount int) {
	if e != nil {
		e.Health = max(0, e.Health-amount)
	}
}

func (a *app) showHurt(e sim.Event) {
	jumps := a.jumping(e)
	a.then(func() {
		jumps()
		a.hurt(e.Who)
		a.lose(a.foe(e.Who), e.Amount)
		a.riseOver(e.Who, 46+min(34, float64(e.Amount)*2), sim.Sign{Means: sim.SignDamaging, N: e.Amount})
		a.shake += min(20, 3+float64(e.Amount))
	})
	a.wait(a.untilNext(e))
}

func (a *app) hurt(who sim.Subject) {
	if on := a.people[who]; on != nil {
		on.play("hurt", a.now)
		on.hit = a.now
	}
}

func (a *app) showStopped(e sim.Event) { a.then(func() { a.moment("stopped", e.Who) }) }

func (a *app) showAuraHurt(e sim.Event) {
	effect, _ := a.kit.look.Hurts(e.Cause.ID)
	a.then(func() {
		a.flareOn(effect.ID, e.Who)
		a.hurt(e.Who)
		a.riseOver(e.Who, 48, sim.Sign{Means: sim.SignHurting, N: e.Amount})
		if e.Who == sim.You {
			a.view.Health -= e.Amount
			return
		}
		a.lose(a.foe(e.Who), e.Amount)
	})
	a.wait(210)
}

func (a *app) showDied(e sim.Event) {
	a.then(func() {
		on := a.people[e.Who]
		if on == nil {
			return
		}
		on.died = a.now
		a.suffer(on, nil)
		on.play("die", a.now)
		a.shake += 8
		a.riseOver(e.Who, 58, sim.Sign{Means: sim.SignDying})
		if foe := a.foe(e.Who); foe != nil {
			foe.Health, foe.Signs, foe.Breaks, foe.Auras = 0, nil, 0, nil
		}
	})
	if on := a.people[e.Who]; on != nil && !on.torn && a.worthy(e.Who) {
		a.later(260, func() { a.tear(e.Who) }) // something else killed them, such as Burning
	}
	a.wait(200)
	a.later(520, func() {
		a.view.Enemies = slices.DeleteFunc(slices.Clone(a.view.Enemies), func(foe player.Enemy) bool { return foe.Num == e.Who })
		delete(a.people, e.Who)
	})
}

func (a *app) showBroken(e sim.Event) {
	a.then(func() {
		a.snapped[e.Who] = a.now
		a.shake += 12
		a.act(e.Who, "hurt")
		if on := a.people[e.Who]; on != nil {
			on.settle("reeling", a.now)
		}
		if foe := a.foe(e.Who); foe != nil {
			foe.Signs, foe.Breaks = nil, 0
		}
	})
	a.wait(380)
}

func (a *app) showMissed(e sim.Event) {
	a.then(func() {
		a.act(e.Who, "strike")
		a.riseOver(e.Who, 52, sim.Sign{Means: sim.SignMissing})
	})
	a.wait(220)
}

func (a *app) showMended(e sim.Event) {
	a.then(func() {
		a.moment("healed", e.Who)
		a.riseOver(e.Who, 46, sim.Sign{Means: sim.SignHealing, N: e.Amount, Plus: true})
		if foe := a.foe(e.Who); foe != nil {
			foe.Health = min(foe.MaxHealth, foe.Health+e.Amount)
		}
	})
	a.wait(180)
}

func (a *app) showMoved(e sim.Event) {
	a.then(func() {
		if on := a.people[e.Who]; on != nil {
			on.goal = rankX(e.Target)
			if e.Kind == sim.EnemyMoved {
				on.play("walk", a.now)
			}
		}
		if foe := a.foe(e.Who); foe != nil {
			foe.At = e.Target
		}
	})
	a.wait(190)
}

func (a *app) showJoined(e sim.Event) {
	a.then(func() {
		if a.next != nil && a.foe(e.Who) == nil {
			a.join(e.Who)
		}
	})
	a.wait(240)
}

func (a *app) join(who sim.Subject) {
	for _, foe := range a.next.Enemies {
		if foe.Num == who {
			a.view.Enemies = append(slices.Clone(a.view.Enemies), foe)
			a.stand(foe)
		}
	}
}

// showAttacked is an enemy hitting you. You block it if nothing got through.
func (a *app) showAttacked(e sim.Event) {
	target := a.attacks(e.Who)
	a.then(func() {
		a.hearBlow(e.Amount)
		a.view.Block = max(0, a.view.Block-e.Blocked)
		a.view.KeptBlock = min(a.view.KeptBlock, a.view.Block) // the rest of it goes first
		if e.Amount == 0 {
			a.act(sim.You, "block")
			a.moment("blocked", sim.You)
			a.riseOver(sim.You, 50, sim.Sign{Means: sim.SignBlocking, N: e.Blocked})
			a.shake += 4
			return
		}
		a.view.Health -= e.Amount
		a.flareOn(target, sim.You)
		a.hurt(sim.You)
		a.riseOver(sim.You, 54+min(30, float64(e.Amount)), sim.Sign{Means: sim.SignHurting, N: e.Amount})
		a.shake += min(26, 6+float64(e.Amount))
		a.flash = .5
	})
	a.wait(260)
}

func (a *app) showDodged(e sim.Event) {
	a.attacks(e.Who)
	a.then(func() {
		a.hear("dodge")
		a.act(sim.You, "dodge")
		a.riseOver(sim.You, 50, sim.Sign{Means: sim.SignDodged, N: e.Amount})
	})
	a.wait(240)
}

func (a *app) showBlock(e sim.Event) {
	a.then(func() {
		a.view.Block += e.Amount
		a.moment("block", sim.You)
		a.riseOver(sim.You, 48, sim.Sign{Means: sim.SignBlocking, N: e.Amount, Plus: true})
	})
	a.wait(130)
}

// showKept is block that's stayed for your new turn. showTurn has already counted it.
func (a *app) showKept(e sim.Event) {
	a.then(func() {
		a.riseOver(sim.You, 48, sim.Sign{Means: sim.SignBlocking, N: e.Amount})
	})
	a.wait(130)
}

func (a *app) showHealed(e sim.Event) {
	a.then(func() {
		a.view.Health = min(a.view.MaxHealth, a.view.Health+e.Amount)
		a.moment("healed", sim.You)
		a.riseOver(sim.You, 50, sim.Sign{Means: sim.SignHealing, N: e.Amount, Plus: true})
	})
	a.wait(180)
}

func (a *app) showBreath(e sim.Event) {
	a.then(func() {
		a.view.Exertion = max(0, a.view.Exertion-e.Amount)
		a.moment("breath", sim.You)
		a.riseOver(sim.You, 42, sim.Sign{Means: sim.SignBreathing, N: e.Amount})
	})
	a.wait(130)
}

func (a *app) showExertion(e sim.Event) {
	a.then(func() { a.view.Exertion += e.Amount })
	a.wait(60)
}

func (a *app) showAura(e sim.Event) {
	sign, ok := a.auraNamed(e.Who, e.Text)
	if !ok {
		return // it's gone again already
	}
	effect, _ := a.kit.look.Gains(string(e.Aura))
	a.then(func() {
		a.hearAura(e, sign)
		a.flareOn(effect.ID, e.Who)
		a.catches(e)
		a.riseOver(e.Who, 44, sign)
	})
	a.wait(180)
}

// auraNamed finds what an aura looks like on someone, once everything's finished.
func (a *app) auraNamed(who sim.Subject, name string) (sim.Sign, bool) {
	if a.next == nil {
		return sim.Sign{}, false
	}
	auras := a.next.Auras
	for _, e := range a.next.Enemies {
		if e.Num == who {
			auras = e.Auras
		}
	}
	for _, each := range auras {
		if each.Name == name {
			return each.Sign, true
		}
	}
	return sim.Sign{}, false
}

func (a *app) showNoise(e sim.Event) {
	if e.Amount == 0 {
		return
	}
	a.then(func() {
		a.view.Threat += e.Amount
		a.rise(960, 120, 40, onDark, sim.Sign{Means: sim.SignThreat, N: e.Amount, Plus: true})
	})
	a.wait(90)
}

func (a *app) showStrike(e sim.Event) {
	a.then(func() {
		a.flash = 1
		a.shake += 14
		a.struck, a.struckAt = e.Target, a.now
	})
	a.wait(260)
}

func (a *app) showPlaced(sim.Event) {
	a.then(func() {
		if a.next != nil {
			a.view.Placed = a.next.Placed
		}
	})
	a.wait(120)
}

// showTurn is your next turn: a new hand, and nothing left of the last one.
func (a *app) showTurn(sim.Event) {
	a.then(func() {
		if a.next == nil || a.next.Between {
			return
		}
		n := *a.next
		a.view.Hand, a.view.Exertion, a.view.Block, a.view.KeptBlock, a.view.Locked = n.Hand, n.Exertion, n.Block, n.KeptBlock, n.Locked
		a.view.Draw, a.view.Discard, a.view.Round = n.Draw, n.Discard, n.Round
		a.act(sim.You, "")
	})
	a.wait(260)
}

func (a *app) showRested(sim.Event) {
	a.then(func() { a.riseOver(sim.You, 46, sim.Sign{Means: sim.SignBadCard}, sim.Sign{Means: sim.SignClearing}) })
	a.wait(220)
}

func (a *app) showSpent(e sim.Event) {
	a.then(func() { a.riseOver(sim.You, 46, sim.Sign{Means: sim.SignLearning, N: -e.Amount}) })
	a.wait(160)
}

func (a *app) showSlot(sim.Event) {
	a.then(func() { a.riseOver(sim.You, 46, sim.Sign{Means: "bag", N: 1}) })
	a.wait(220)
}

func (a *app) showWounded(e sim.Event) {
	a.then(func() {
		a.hurt(sim.You)
		a.view.Health -= e.Amount
		a.riseOver(sim.You, 50, sim.Sign{Means: sim.SignHurting, N: e.Amount})
	})
	a.wait(260)
}
