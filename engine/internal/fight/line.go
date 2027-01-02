package fight

import (
	"slices"

	core "knifedrop/content"
)

// Line is every enemy by identity, from front to back. An empty place still has
// the one who died there.
func (t *Resolver) line() []ID {
	ids := make([]ID, len(t.Combat.Foes))
	for i, e := range t.Combat.Foes {
		ids[i] = e.ID
	}
	return ids
}

func (t *Resolver) living() []ID {
	return slices.DeleteFunc(t.line(), func(id ID) bool { return !t.alive(id) })
}

// At is whoever stands at a rank, if anyone does.
func (t *Resolver) at(rank int) []ID {
	if line := t.line(); rank <= len(line) {
		return line[rank-1 : rank]
	}
	return nil
}

func (t *Resolver) rank(id ID) int { return t.Combat.Rank(id) }

// Stood is the same place as your card counts it: where the enemy was when you
// played the card. Anything else counts where it is now.
func (t *Resolver) stood(id ID) int {
	if i := slices.Index(t.lined, id); i >= 0 {
		return i + 1
	}
	return t.rank(id)
}

// Free says if an enemy can go to a place. Nobody goes past either end of the
// line, and nothing moves one that's fixed or takes its place.
func (t *Resolver) free(id ID, place int) bool {
	foes := t.Combat.Foes
	if place < 1 || place > len(foes) || place == t.rank(id) {
		return false
	}
	return !t.fixed(id) && !t.fixed(foes[place-1].ID)
}

func (t *Resolver) fixed(id ID) bool {
	return t.alive(id) && t.Pack.Enemies[t.Combat.Foe(id).Key].Fixed
}

// Shove moves an enemy one place at a time, for as long as it lives and nothing is
// in the way. What answers a step can move it too, so look where it is each time.
func (t *Resolver) shove(at trigger, id, source ID, way, n int) error {
	for range n {
		if t.over() || !t.alive(id) || !t.free(id, t.rank(id)+way) {
			return nil
		}
		if err := t.trade(at, id, source, t.rank(id)+way); err != nil {
			return err
		}
	}
	return nil
}

// Trade puts an enemy in a place, and whoever is there where it was. Each keeps
// all that it has. The one that was passed answers first, and then the one that
// moved. An empty place has nobody to pass.
func (t *Resolver) trade(at trigger, id, source ID, place int) error {
	foes, from := t.Combat.Foes, t.rank(id)
	other := foes[place-1].ID
	foes[from-1], foes[place-1] = foes[place-1], foes[from-1]
	at.parent = t.Emit(Event{Kind: "shift", Source: source, Target: id, Amount: place, Parent: at.parent})
	if !t.alive(other) {
		return nil
	}
	at.when, at.amount = "crossed", 0
	at.self, at.foe, at.passed = other, other, id
	if err := t.react(at); err != nil {
		return err
	}
	at.self, at.foe, at.passed = id, id, other
	return t.react(at)
}

// Stay tells players that someone can't move. Anything else that does nothing is
// left out without a word.
func (t *Resolver) stay(at trigger, l listener, op string, who []ID) {
	if !core.ActionOf(op).One {
		return
	}
	for _, id := range who {
		t.Emit(Event{Kind: "stay", Source: l.source, Target: id, Parent: at.parent})
	}
}

func (t *Resolver) summon(source ID, key string, parent int) {
	b := t.Combat
	i := slices.IndexFunc(b.Foes, func(e foe) bool { return e.HP == 0 })
	if i < 0 && len(b.Foes) >= core.MaxFoes {
		return
	}
	e := t.newcomer(key)
	for i := range e.Auras {
		e.Auras[i].Fresh = true // this turn is nearly over, and isn't one of its own
	}
	if i < 0 {
		i, b.Foes = len(b.Foes), append(b.Foes, e)
	} else {
		b.Foes[i] = e
	}
	t.choose(&b.Foes[i])
	t.Emit(Event{Kind: "summon", Source: source, Target: e.ID, Parent: parent})
}
