package sim

import (
	"maps"
	"slices"
)

// TurnFacts records gross changes. Healing cannot erase damage already taken,
// and recovery cannot change the price paid for earlier actions.
type TurnFacts struct {
	Opening, Peak, CardsPaid, DodgePaid, Forced, Recovered, Locked, Overexerted int
	Plays, Attacks, Hits, EnemyAttacks, Preparations                            int
	Lost, Healed, EnemyLost, EnemyHealed                                        int
	Items, Abilities, FromAuras, EnemyFromAuras                                 int
	targets                                                                     map[Subject]int
}

func (t TurnFacts) copy() TurnFacts {
	t.targets = maps.Clone(t.targets)
	return t
}

// Play history belongs to accepted commands. Chain progress can be granted
// without playing a card, and an automatic repeat is still one choice.
type playHistory struct {
	last                            Card
	target                          Subject
	same, copyCount, attacks, aimed int
}

func (h playHistory) prior(cat *Catalog, card Card, target Subject) playHistory {
	return playHistory{
		same:      countIf(card.ID == h.last.ID, h.same),
		copyCount: countIf(card.Num == h.last.Num && card.ID == h.last.ID, h.copyCount),
		attacks:   countIf(card.ID != "" && card.kind(cat).attack(), h.attacks),
		aimed:     countIf(target != You && target == h.target, h.aimed),
	}
}

func (h playHistory) after(cat *Catalog, c Card, target Subject, attack bool) playHistory {
	p := h.prior(cat, c, target)
	p.last, p.target = c, target
	p.same++
	p.copyCount++
	p.aimed += oneIf(target != You)
	p.attacks += oneIf(attack)
	return p
}

// The last command includes any automatic enemy response. Snapshot just the
// values needed by the next action rather than retaining an event log.
type actionFacts struct{ lost, enemyLost int }

type combatHistory struct {
	now, last, total TurnFacts
	endBar           int
	lastAction       actionFacts
	interrupted      bool
	plays            playHistory
	pending          []delivery
}

func (h combatHistory) copy() combatHistory {
	h.now, h.last, h.total = h.now.copy(), h.last.copy(), h.total.copy()
	h.pending = slices.Clone(h.pending)
	return h
}

// Facts returns a snapshot for the editor without exposing enemy identities
// or the contents of any hidden pile.
func (f *Fight) Facts() TurnFacts { return f.history.now.copy() }

func (f *Fight) beginHistory() {
	h := &f.history
	h.interrupted = false
	h.last, h.now, h.plays = h.now, TurnFacts{Opening: f.Exertion, Peak: f.Exertion}, playHistory{}
}

func (f *Fight) recordPlay(c Card, target Subject, cost int) {
	h := &f.history
	attack := f.kind(c).attack()
	if !c.kind(f.Catalog).Item() { // which never breaks a streak
		h.plays = h.plays.after(f.Catalog, c, target, attack)
		h.interrupted = false
	}
	h.record(func(t *TurnFacts) {
		t.Plays++
		t.Attacks += oneIf(attack)
		t.CardsPaid += cost
		t.Peak = max(t.Peak, f.Exertion)
	})
}

func (h *combatHistory) record(change func(*TurnFacts)) {
	change(&h.now)
	change(&h.total)
}

func (h *combatHistory) startAction(k CommandKind) actionFacts {
	switch k {
	case UseAbility:
		h.record(func(t *TurnFacts) { t.Abilities++ })
	case Activate:
		h.record(func(t *TurnFacts) { t.Items++ })
	}
	if k != PlayCard {
		h.interrupted = true
	}
	return actionFacts{h.total.Lost, h.total.EnemyLost}
}

func (h *combatHistory) finishAction(before actionFacts) {
	h.lastAction = actionFacts{h.total.Lost - before.lost, h.total.EnemyLost - before.enemyLost}
}

// Record loss at the health write, before a lethal blow can remove or move
// the target. Dispatch afterwards so reactions cannot invalidate enemy indices.
func (f *Fight) lostHealth(who Subject, before, amount int, kind DamageType, fromAura bool) func() {
	n := min(max(before, 0), amount)
	if n <= 0 {
		return func() {}
	}
	f.history.record(func(t *TurnFacts) { t.lose(who, n, fromAura) })
	when := onEnemyLoss
	if who == You {
		when = onHealthLoss
	}
	if len(f.Catalog.listeners[when]) == 0 && f.caption == nil {
		return func() {}
	}
	m := f.about(who, n)
	m.damage, m.fromAura = kind, fromAura
	m.before = before
	return func() { f.happens(You, when, m) }
}

func (t *TurnFacts) lose(who Subject, n int, fromAura bool) {
	if who == You {
		t.FromAuras += countIf(fromAura, n)
		t.Lost += n
		return
	}
	t.EnemyFromAuras += countIf(fromAura, n)
	t.EnemyLost += n
	if t.targets == nil {
		t.targets = make(map[Subject]int)
	}
	t.targets[who] += n
}
