package fight

import (
	"slices"

	core "knifedrop/content"
)

// Preview tracks information withheld from one simulation. A hidden move
// differs from the gap after a stop, when even actual play has no move yet.
type Preview struct {
	changed   bool // a draw or roll has changed what a script could see
	moves     map[ID]bool
	cancelled []ID
	report    func()
}

// NewPreview reports the first moment when a result depends on hidden
// information. A forecast flags its estimate. A rehearsal records which
// moves could still land at that moment.
func NewPreview(report func()) *Preview {
	return &Preview{moves: make(map[ID]bool), report: report}
}

func (p *Preview) open() {
	if p != nil && p.report != nil {
		p.report()
		p.report = nil
	}
}

func (p *Preview) hidden(id ID) bool { return p != nil && p.moves[id] }

// Only the announced move matters. Once a hidden result could change
// the turn, further interruptions and deaths are estimates.
func (p *Preview) cancel(e *foe) {
	if p != nil && p.report != nil && e.Preparing() {
		p.cancelled = append(p.cancelled, e.ID)
	}
}

// Cancelled excludes a death during or after the actor's own move.
func (p *Preview) Cancelled(id ID) bool { return slices.Contains(p.cancelled, id) }

// Reading the hand or tray only matters after something was withheld.
func (p *Preview) peek() {
	if p != nil && p.changed {
		p.open()
	}
}

// A hidden outcome can spend a use or fade an aura. Later reactions can
// depend on this even when the first effect makes no visible change.
func (t *Resolver) maySpend(l listener, amount int) {
	if l.effect.Limit != "" || t.fadeCost(l.ID, amount) > 0 {
		t.Preview.open()
	}
}

// An unseen move might break. That can release a guard or provoke a
// reaction even when the move itself is too far away to land this turn.
func (t *Resolver) doubt(at trigger, e *foe, by ID) {
	if !t.Preview.hidden(e.ID) {
		return
	}
	at.when, at.foe = "broken", e.ID
	answers := func(side ID) bool {
		at.self = side
		return len(t.listeners(at)) > 0
	}
	if e.Guard.Target != 0 || slices.ContainsFunc(witnesses(by, e.ID), answers) {
		t.Preview.open()
	}
}

// A group spends one use, even if several targets accept it. A visible
// target that accepts guarantees that use. A hidden delay can be in the
// estimate while a hidden interrupt is absent, so neither is proof.
func (t *Resolver) previewUse(at trigger, l listener, req core.Request, hidden, who []ID) {
	if req.Op != "interrupt" && req.Op != "delay" {
		return
	}
	// A broken move can still release its guard or provoke a reaction.
	if req.Op == "interrupt" {
		for _, id := range hidden {
			t.doubt(at, t.Combat.Foe(id), l.by)
		}
	}
	if !slices.ContainsFunc(who, func(id ID) bool { return !t.Preview.hidden(id) }) {
		t.maySpend(l, req.Amount)
	}
}
