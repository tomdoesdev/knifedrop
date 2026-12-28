package sim

import (
	"maps"
	"slices"
)

// TurnFacts records gross changes. Healing cannot erase damage already taken,
// and recovery cannot change the price paid for earlier actions.
type TurnFacts struct {
	Opening, Peak, CardsPaid, DodgePaid, Forced, Recovered, Locked int
	Plays, Attacks, Hits, EnemyAttacks, Preparations               int
	Lost, Healed, EnemyLost, EnemyHealed                           int
	Items, Abilities, FromAuras, EnemyFromAuras                    int
	targets                                                        map[Subject]int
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

func consecutive(same bool, n int) int {
	if same {
		return n
	}
	return 0
}

func (h playHistory) prior(card Card, target Subject) playHistory {
	return playHistory{
		same:      consecutive(card.ID == h.last.ID, h.same),
		copyCount: consecutive(card.Num == h.last.Num && card.ID == h.last.ID, h.copyCount),
		attacks:   consecutive(card.ID != "" && card.Kind().attack(), h.attacks),
		aimed:     consecutive(target != You && target == h.target, h.aimed),
	}
}

func (h playHistory) after(c Card, target Subject, attack bool) playHistory {
	p := h.prior(c, target)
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
	now, last, total   TurnFacts
	endBar             int
	lastAction, action actionFacts
	interrupted        bool
	plays              playHistory
	blows              int
	repeated           bool
	pending            []delivery
	trace              *[]RuleStep
}

func (h combatHistory) copy() combatHistory {
	h.now, h.last, h.total = h.now.copy(), h.last.copy(), h.total.copy()
	h.pending = slices.Clone(h.pending)
	h.trace = nil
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
	attack := f.Kind(c).attack()
	if !c.Kind().Item() { // which never breaks a streak
		h.plays = h.plays.after(c, target, attack)
		h.interrupted = false
	}
	h.record(func(t *TurnFacts) {
		t.Plays++
		if attack {
			t.Attacks++
		}
		t.CardsPaid += cost
		t.Peak = max(t.Peak, f.Exertion)
	})
}

func (h *combatHistory) record(change func(*TurnFacts)) {
	change(&h.now)
	change(&h.total)
}

func (h *combatHistory) startAction(k CommandKind) {
	h.action = actionFacts{h.total.Lost, h.total.EnemyLost}
	switch k {
	case UseAbility:
		h.record(func(t *TurnFacts) { t.Abilities++ })
	case Activate:
		h.record(func(t *TurnFacts) { t.Items++ })
	}
	if k != PlayCard {
		h.interrupted = true
	}
}

func (h *combatHistory) finishAction() {
	h.lastAction = actionFacts{h.total.Lost - h.action.lost, h.total.EnemyLost - h.action.enemyLost}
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
	if !loaded.observed[when] {
		return func() {}
	}
	m := f.about(who, n)
	m.damage, m.fromAura = kind, fromAura
	m.before = before
	return func() { f.notify(when, m) }
}

func (t *TurnFacts) lose(who Subject, n int, fromAura bool) {
	if who == You {
		if fromAura {
			t.FromAuras += n
		}
		t.Lost += n
		return
	}
	if fromAura {
		t.EnemyFromAuras += n
	}
	t.EnemyLost += n
	if t.targets == nil {
		t.targets = make(map[Subject]int)
	}
	t.targets[who] += n
}

// notify avoids scanning every aura for events the loaded content never uses.
func (f *Fight) notify(when When, m moment) {
	if loaded.observed[when] {
		f.happens(You, when, m)
	}
}
