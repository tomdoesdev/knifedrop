package fight

import (
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
)

// Held says who has an aura. Effects can change both lists at any time, so
// look an aura up again by ID instead of keeping a pointer.
type held struct {
	owner ID
	state.Aura
}

func (t *Resolver) auras(owner ID) *[]state.Aura {
	if t.over() {
		return nil
	}
	if e := t.Combat.Foe(owner); e != nil {
		return &e.Auras
	}
	if owner != you {
		return nil
	}
	return &t.Combat.Auras
}

// Everyone's auras, yours first and then the enemies' from front to back.
func (t *Resolver) everyAura() (out []held) {
	if t.over() {
		return nil
	}
	for _, id := range t.everyone() {
		for _, a := range *t.auras(id) {
			out = append(out, held{id, a})
		}
	}
	return out
}

func (t *Resolver) everyone() []ID { return append([]ID{you}, t.line()...) }

// Find gives the aura as it is now, or nothing once it's gone.
func (t *Resolver) find(id ID) (h held, now *state.Aura) {
	if t.over() {
		return held{}, nil
	}
	for _, owner := range t.everyone() {
		list := *t.auras(owner)
		if i := slices.IndexFunc(list, func(a state.Aura) bool { return a.ID == id }); i >= 0 {
			return held{owner, list[i]}, &list[i]
		}
	}
	return held{}, nil
}

// Wake is the start of your turn for auras. Each one acts, and then counts
// down if you gave it. So a bleed of 3 turns hurts three times. One that you
// give meanwhile is for the turn ahead, so it keeps its whole time.
func (t *Resolver) wake() error {
	t.waking = true
	defer func() { t.waking = false }()
	for _, old := range t.everyAura() {
		h, now := t.find(old.ID)
		if now == nil {
			continue
		}
		if err := t.pulse(h); err != nil || t.over() {
			return err
		}
	}
	t.settled(true)
	return nil
}

// Settled ends a countdown. From here, anything given during it has the same
// time left as if it had been there before.
func (t *Resolver) settled(yours bool) {
	for _, h := range t.everyAura() {
		if (h.From == you) == yours {
			_, now := t.find(h.ID)
			now.Fresh = false
		}
	}
}

func (t *Resolver) pulse(h held) error {
	list := audience{when: "turn", owner: h.owner}
	list.aura(t.Pack, h.Aura)
	if err := t.dispatch(trigger{when: "turn"}, list.listeners); err != nil {
		return err
	}
	if t.Pack.Auras[h.Key].Fades == "turn" {
		if err := t.fade(h.ID, 1, 0); err != nil {
			return err
		}
	}
	return t.countdown(h.ID, true)
}

// Countdown takes a turn off for one side. Look at who gave the aura now,
// because an effect may have given it again a moment ago.
func (t *Resolver) countdown(id ID, yours bool) error {
	if _, now := t.find(id); now == nil || now.Fresh || (now.From == you) != yours {
		return nil
	}
	return t.age(id)
}

// Tick counts down what enemies gave, after they act. One given since then
// keeps its whole time, so that it lasts through your next turn.
func (t *Resolver) tick() error {
	for _, h := range t.everyAura() {
		if err := t.countdown(h.ID, false); err != nil || t.over() {
			return err
		}
	}
	t.settled(false)
	return nil
}

// Age takes a turn off. An aura without a number of turns has none to lose.
func (t *Resolver) age(id ID) error {
	_, now := t.find(id)
	if now == nil || now.Turns == 0 {
		return nil
	}
	now.Turns--
	now.Fresh = true // it has had its turn, so what it has left is whole
	if now.Turns > 0 {
		return nil
	}
	return t.end(id, id, 0, "expire")
}

// Fade takes stacks off. Without any left, the aura is over.
func (t *Resolver) fade(id ID, n, parent int) error {
	_, now := t.find(id)
	if now == nil || n <= 0 {
		return nil
	}
	if now.Stacks > n {
		now.Stacks -= n
		return nil
	}
	return t.end(id, id, parent, "expire")
}

// FadeCost is shared by predictions and actual use. The aura may still
// be present during a lifecycle hook, or gone by the time an effect lands.
func (t *Resolver) fadeCost(id ID, amount int) int {
	h, now := t.find(id)
	if now == nil {
		return 0
	}
	switch t.Pack.Auras[h.Key].Fades {
	case "effect":
		return 1
	case "amount":
		return amount
	}
	return 0
}

// Recheck after the effect because it can remove its own aura.
func (t *Resolver) fadeAfterUse(l listener, amount, parent int) error {
	if n := t.fadeCost(l.ID, amount); n > 0 {
		return t.fade(l.ID, n, parent)
	}
	return nil
}

// Until lists what an attack will end. Choose them before it happens, so
// that one given by the same attack waits for the next.
func (t *Resolver) until(owner ID, what string) (ids []ID) {
	for _, h := range t.everyAura() {
		if h.owner == owner && t.Pack.Auras[h.Key].Ends == what {
			ids = append(ids, h.ID)
		}
	}
	return ids
}

// UpTo is everything that ends once this attack is over, on both sides.
func (t *Resolver) upTo(attacker ID, victims []ID) []ID {
	ids := t.until(attacker, "attack")
	for _, id := range victims {
		ids = append(ids, t.until(id, "hit")...)
	}
	return ids
}

func (t *Resolver) endEach(ids []ID, parent int) error {
	for _, id := range ids {
		if err := t.end(id, id, parent, "expire"); err != nil {
			return err
		}
	}
	return nil
}

// Orphans end along with the enemy that gave them.
func (t *Resolver) orphans(giver ID, parent int) error {
	var ids []ID
	for _, h := range t.everyAura() {
		if h.From == giver && t.Pack.Auras[h.Key].Ends == "giver" {
			ids = append(ids, h.ID)
		}
	}
	return t.endEach(ids, parent)
}

// Cure takes stacks off an aura, or all of it without a number. Without a
// name, it ends everything harmful. A copy given by what follows is a new
// one and keeps its full time.
func (t *Resolver) cure(owner ID, r core.Request, source ID, parent int) error {
	left := r.Amount
	for _, old := range t.curable(owner, r.Aura) {
		h, _ := t.find(old.ID) // the last one can change this one, or take it away
		if r.Amount > 0 && left < h.Stacks {
			return t.fade(h.ID, left, parent)
		}
		left -= h.Stacks
		if err := t.end(h.ID, source, parent, "cured"); err != nil {
			return err
		}
	}
	return nil
}

// Curable puts hidden auras last. The card talks about what players can see,
// so it has to take from that first.
func (t *Resolver) curable(owner ID, key string) []held {
	list := slices.DeleteFunc(t.everyAura(), func(h held) bool {
		def := t.Pack.Auras[h.Key]
		return h.owner != owner || def.Kept || h.Key != key && (key != "" || !def.Harmful)
	})
	seen := slices.DeleteFunc(slices.Clone(list), func(h held) bool { return t.Pack.Auras[h.Key].Hidden })
	return append(seen, slices.DeleteFunc(list, func(h held) bool { return !t.Pack.Auras[h.Key].Hidden })...)
}

// End removes an aura. It's still there during ending and timeout. Only the
// old one hears what comes after, even if someone has given it again.
func (t *Resolver) end(id, source ID, parent int, why string) error {
	h, now := t.find(id)
	if now == nil || t.ending[id] {
		return nil
	}
	if t.ending == nil {
		t.ending = make(map[ID]bool)
	}
	t.ending[id] = true
	defer delete(t.ending, id)
	if err := t.lastWords(h, parent, why); err != nil {
		return err
	}
	if _, now = t.find(id); now == nil {
		return nil // its last words killed whoever had it
	}
	list := t.auras(h.owner)
	*list = slices.DeleteFunc(*list, func(a state.Aura) bool { return a.ID == id })
	parent = t.announce("cleanse", h, source, parent)
	if err := t.lifecycle(h, "ended", parent); err != nil {
		return err
	}
	return t.lifecycle(h, why, parent)
}

func (t *Resolver) lastWords(h held, parent int, why string) error {
	if err := t.lifecycle(h, "ending", parent); err != nil || why != "expire" {
		return err
	}
	return t.lifecycle(h, "timeout", parent)
}

// A lifecycle moment belongs to one aura, which may already be gone.
func (t *Resolver) lifecycle(h held, when string, parent int) error {
	list := audience{when: when, owner: h.owner, lifecycle: true}
	list.aura(t.Pack, h.Aura)
	return t.dispatch(trigger{when: when, amount: h.Stacks, parent: parent}, list.listeners)
}

// Nobody is told about a hidden aura, so what follows from one has the same
// cause as the aura itself.
func (t *Resolver) announce(kind string, h held, source ID, parent int) int {
	def := t.Pack.Auras[h.Key]
	if def.Hidden {
		return parent
	}
	if source == h.ID {
		source = h.owner
	}
	return t.Emit(Event{Kind: kind, Source: source, Target: h.owner, Name: def.Name, Amount: h.Stacks, Parent: parent})
}
