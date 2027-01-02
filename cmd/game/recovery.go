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

func (a *app) recoverInput() {
	if !a.in.released && !a.asked(binding.Menu, binding.Confirm) {
		return
	}
	c := a.retryMove
	a.retryMove = engine.Command{}
	switch {
	case a.needsReload():
		a.reloadProgress()
	case session.Busy(a.failure) && c.Action != "":
		a.commit(c)
	default:
		a.failure = nil
	}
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
	title, button := "Action refused", "Return"
	switch {
	case a.needsReload():
		title, button = "Check saved progress", "Reload save"
	case session.Busy(a.failure) && a.retryMove.Action != "":
		title, button = "Save in use", "Retry move"
	}
	p.fitted(bold, 70, 960, 403, 1490, cream, middle, title)
	p.fitted(label, 32, 960, 520, 1570, bone, middle, session.Explain(a.failure))
	a.button(p, "retry", 0, 960, 685, 510, button)
}
