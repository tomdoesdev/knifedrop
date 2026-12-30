package fight

import (
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
	"knifedrop/engine/internal/luck"
	"knifedrop/engine/internal/model"
	"knifedrop/engine/player"
)

type ID = model.ID
type copyID = model.Copy
type Command = model.Command
type Event = player.Event
type battle = state.Battle
type result = state.Result
type foe = state.Foe
type pending = state.Pending

// Resolver is scoped to a single command. Run owns transitions between
// encounters and receives ordered public cues at the moment they happen.
type Resolver struct {
	*state.Field
	Pack    *core.Pack
	Class   string
	Preview bool
	Broke   bool
	Emit    func(Event)
	Finish  func(won bool)
	Wait    func(picking bool)
}

// engage leaves the exploration card in place through reward settlement.
// Combat piles hold references to deck copies. They never own the deck.
func (t *Resolver) Engage(e core.Encounter) {
	b := &battle{Pool: slices.Clone(t.Hero.Dice), Draw: slices.Clone(t.Hero.Deck)}
	luck.Shuffle(&t.Draws, b.Draw)
	for _, key := range e.Team {
		def := t.Pack.Enemies[key]
		b.Foes = append(b.Foes, foe{Copy: t.Copy(key), HP: def.HP, Due: t.Pack.Moves[def.Moves[0]].Turns})
	}
	t.Combat = b
	t.Wait(false)
	t.openTurn()
}

func (t *Resolver) openTurn() {
	b := t.Combat
	b.Turn++
	b.Block = 0
	b.Discard = append(b.Discard, b.Hand...)
	b.Hand = nil
	for range min(5, len(b.Draw)+len(b.Discard)) {
		t.draw()
	}
	t.rollTurn()
	t.Emit(Event{Kind: "turn"})
}

func (t *Resolver) draw() {
	b := t.Combat
	if len(b.Draw) == 0 {
		b.Draw, b.Discard = b.Discard, nil
		luck.Shuffle(&t.Draws, b.Draw)
	}
	b.Hand = append(b.Hand, b.Draw[0])
	b.Draw = b.Draw[1:]
}

func (t *Resolver) roll(d copyID) {
	def := t.Pack.Dice[d.Key]
	face := t.Rolls.Index(len(def.Faces))
	t.Next++
	t.Combat.Rolled = append(t.Combat.Rolled, result{ID: t.Next, Die: d, Face: face + 1})
}

func (t *Resolver) Play(c Command) error {
	switch c.Action {
	case "end":
		t.EndTurn()
	case "redraw":
		t.redraw(c)
	case "ability":
		t.ability(c.Roll)
	case "borrow":
		t.borrow()
	case "play":
		return t.cast(c)
	}
	return nil
}

func (t *Resolver) cast(c Command) error {
	def, mark := t.pay(c)
	if def.Block > 0 {
		t.block(c.Source, def.Block)
	}
	if def.Damage > 0 {
		if err := t.attack(c, def, mark); err != nil {
			return err
		}
	}
	t.settle()
	t.follow(c.Source, def)
	return nil
}

// pay consumes the chosen result once. The conditional bonus below examines
// that payment, never another eligible die in the tray.
func (t *Resolver) pay(c Command) (core.Card, string) {
	b := t.Combat
	at := slices.IndexFunc(b.Hand, func(x copyID) bool { return x.ID == c.Source })
	card := b.Hand[at]
	b.Discard = append(b.Discard, card)
	b.Hand = slices.Delete(b.Hand, at, at+1)
	mark := ""
	if c.Roll != 0 {
		i := slices.IndexFunc(b.Rolled, func(r result) bool { return r.ID == c.Roll })
		mark = t.Pack.Dice[b.Rolled[i].Die.Key].Mark
		b.Rolled = slices.Delete(b.Rolled, i, i+1)
	}
	t.Emit(Event{Kind: "paid", Source: c.Source, Target: c.Roll})
	return t.Hero.Card(card, t.Pack), mark
}

func (t *Resolver) block(id ID, n int) {
	t.Combat.Block += n
	t.Emit(Event{Kind: "block", Source: id, Amount: n})
}

// A direct hit notifies owned gear in acquisition order. A response is not
// itself a direct hit, so it cannot recursively trigger its own listener.
func (t *Resolver) attack(c Command, def core.Card, mark string) error {
	n := def.Damage
	if mark != "" && mark == def.Mark {
		n += def.Bonus
	}
	i := slices.IndexFunc(t.Combat.Foes, func(f foe) bool { return f.ID == c.Target })
	enemy := &t.Combat.Foes[i]
	t.hit(enemy, c.Source, n)
	return t.respond(enemy, n)
}

// respond runs hooks in ownership order, with the triggering damage as input.
func (t *Resolver) respond(enemy *foe, n int) error {
	for _, piece := range t.Hero.Gear {
		if enemy.HP == 0 {
			break
		}
		req, err := t.Pack.Call(t.Pack.Gear[piece.Key].OnHit, n)
		if err != nil {
			return err
		}
		if req.Op == "block" {
			t.block(piece.ID, req.Amount)
			continue
		}
		t.hit(enemy, piece.ID, req.Amount)
	}
	return nil
}

func (t *Resolver) hit(e *foe, id ID, n int) {
	loss := min(n, e.HP)
	e.HP -= loss
	e.Taken += loss
	t.Emit(Event{Kind: "hit", Source: id, Target: e.ID, Amount: loss})
	m := e.Plan(t.Pack)
	if e.HP > 0 && m.Threshold > 0 && e.Taken >= m.Threshold {
		t.Broke = true
		e.Advance(t.Pack)
		e.Due++
		t.Emit(Event{Kind: "break", Source: id, Target: e.ID})
	}
}

func (t *Resolver) EndTurn() {
	for i := range t.Combat.Foes {
		t.act(&t.Combat.Foes[i])
		if t.Hero.HP <= 0 {
			t.settle()
			return
		}
	}
	if !t.Preview {
		t.openTurn()
	}
}

func (t *Resolver) act(e *foe) {
	if e.HP == 0 {
		return
	}
	if e.Due > 1 {
		e.Due--
		t.Emit(Event{Kind: "countdown", Source: e.ID})
		return
	}
	t.Emit(Event{Kind: "strike", Source: e.ID})
	dmg := e.Plan(t.Pack).Damage
	stopped := min(dmg, t.Combat.Block)
	t.Combat.Block -= stopped
	loss := min(dmg-stopped, t.Hero.HP)
	if loss == t.Hero.HP {
		t.LastEnemy = t.Pack.Enemies[e.Key].Art
	}
	t.Hero.HP -= loss
	e.Advance(t.Pack)
	t.Emit(Event{Kind: "hurt", Source: e.ID, Amount: loss})
}

// Report the outcome once, leaving progression and the disposal of the
// combat-only pool to the run.
func (t *Resolver) settle() {
	if t.Hero.HP <= 0 {
		t.Finish(false)
		return
	}
	if !slices.ContainsFunc(t.Combat.Foes, func(f foe) bool { return f.HP > 0 }) {
		t.Finish(true)
	}
}
