package main

import (
	"errors"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
	"knifedrop/session"
)

// Contention after rollback permits a retry. A stale or unconfirmed
// revision must instead reload the authoritative decision from disk.
func (a *app) needsReload() bool {
	if a.remote != nil {
		return false
	}
	return a.slot.Slot == nil || errors.Is(a.failure, session.ErrChanged) || errors.Is(a.failure, session.ErrUncertain)
}

// A notice has exactly one action. Resolve its caption and behavior together
// so the control can never retry a move while offering to reload a save.
type saveAction struct {
	title, label string
	apply        func()
}

func (a *app) recoveryAction() saveAction {
	if a.needsReload() {
		return saveAction{"Check saved progress", "Reload save", a.reloadProgress}
	}
	if c := a.retryMove; c.Action != "" {
		return saveAction{"Save in use", "Retry move", func() { a.commit(c) }}
	}
	return saveAction{"Action refused", "Return", func() { a.failure = nil }}
}

// A press from the underlying scene cannot confirm a newly opened notice.
// The button's drawn zone follows screen scaling and window height.
func (a *app) recoverInput() {
	if a.in.pressed {
		a.held = a.under()
	}
	click := a.in.released && a.held.kind == "retry" && a.held.same(a.under())
	if !click && !a.asked(binding.Menu, binding.Confirm) {
		return
	}
	action := a.recoveryAction()
	a.letGo()
	a.zones = nil
	a.retryMove = engine.Command{}
	action.apply()
}

// Don't discard local controls until a replacement profile opens. Return
// to the title because a competing window might have started a new run.
func (a *app) reloadProgress() {
	slot, err := openProfile(a.slot.dir, a.content)
	if err != nil {
		if a.slot.Slot == nil {
			a.failure = err
		} else {
			a.failure = errors.Join(session.ErrUncertain, err)
		}
		return
	}
	a.back()
	a.failure = a.slot.close()
	a.slot = slot
	a.origin = 0
}

func (a *app) saveNotice(p pen) {
	a.veil(p, faint(ink, .88))
	p = p.to(0, a.extra/2)
	action := a.recoveryAction()
	a.zones = a.zones[:0]
	p.fitted(bold, 70, 960, 403, 1490, cream, middle, action.title)
	p.fitted(label, 32, 960, 520, 1570, bone, middle, session.Explain(a.failure))
	a.button(p, "retry", 0, 960, 685, 510, action.label)
}
