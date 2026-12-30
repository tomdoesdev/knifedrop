package engine

import (
	"slices"

	"knifedrop/engine/internal/core"
)

// battle is discarded as a unit on every exit. Pool holds the persistent
// dice by identity plus any temporary dice. Spending a roll affects neither.
type battle struct {
	UsedAbility, Borrowed, Redrawn bool
	Pending                        *pending
	Turn, Block                    int
	Hand, Draw, Discard            []copyID
	Pool                           []copyID
	Rolled                         []result
	Foes                           []foe
}

// A result points back to the rolled die. Only the face index changes
// during a flip. The printed number and mark follow from its definition.
type result struct {
	ID   ID
	Die  copyID
	Face int
}

func (r result) value(p *core.Pack) int {
	return p.Dice[r.Die.Key].Faces[r.Face-1]
}

type foe struct {
	copyID
	HP, Move, Due, Taken int
}

func (b battle) clone() *battle {
	b.Hand = slices.Clone(b.Hand)
	b.Draw = slices.Clone(b.Draw)
	b.Discard = slices.Clone(b.Discard)
	b.Pool = slices.Clone(b.Pool)
	b.Rolled = slices.Clone(b.Rolled)
	b.Foes = slices.Clone(b.Foes)
	if b.Pending != nil {
		p := *b.Pending
		p.Cards = slices.Clone(p.Cards)
		b.Pending = &p
	}
	return &b
}

// engage leaves the exploration card in place through reward settlement.
// Combat piles hold references to deck copies. They never own the deck.
func (t *transaction) engage(e core.Encounter) {
	b := &battle{Pool: slices.Clone(t.Hero.Dice), Draw: slices.Clone(t.Hero.Deck)}
	shuffle(&t.Draws, b.Draw)
	for _, key := range e.Team {
		def := t.pack.Enemies[key]
		b.Foes = append(b.Foes, foe{copyID: t.copy(key), HP: def.HP, Due: t.pack.Moves[def.Moves[0]].Turns})
	}
	t.Combat = b
	t.Decision = Fight
	t.openTurn()
}

func (t *transaction) openTurn() {
	b := t.Combat
	b.Turn++
	b.Block = 0
	b.Discard = append(b.Discard, b.Hand...)
	b.Hand = nil
	for range min(5, len(b.Draw)+len(b.Discard)) {
		t.draw()
	}
	t.rollTurn()
	t.emit(Event{Kind: "turn"})
}

func (t *transaction) draw() {
	b := t.Combat
	if len(b.Draw) == 0 {
		b.Draw, b.Discard = b.Discard, nil
		shuffle(&t.Draws, b.Draw)
	}
	b.Hand = append(b.Hand, b.Draw[0])
	b.Draw = b.Draw[1:]
}

func (t *transaction) roll(d copyID) {
	def := t.pack.Dice[d.Key]
	face := t.Rolls.index(len(def.Faces))
	t.Next++
	t.Combat.Rolled = append(t.Combat.Rolled, result{ID: t.Next, Die: d, Face: face + 1})
}

func (t *transaction) fight(c Command) error {
	switch c.Action {
	case "end":
		t.endTurn()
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

func (t *transaction) cast(c Command) error {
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
func (t *transaction) pay(c Command) (core.Card, string) {
	b := t.Combat
	at := slices.IndexFunc(b.Hand, func(x copyID) bool { return x.ID == c.Source })
	card := b.Hand[at]
	b.Discard = append(b.Discard, card)
	b.Hand = slices.Delete(b.Hand, at, at+1)
	mark := ""
	if c.Roll != 0 {
		i := slices.IndexFunc(b.Rolled, func(r result) bool { return r.ID == c.Roll })
		mark = t.pack.Dice[b.Rolled[i].Die.Key].Mark
		b.Rolled = slices.Delete(b.Rolled, i, i+1)
	}
	t.emit(Event{Kind: "paid", Source: c.Source, Target: c.Roll})
	return t.Hero.card(card, t.pack), mark
}

func (t *transaction) block(id ID, n int) {
	t.Combat.Block += n
	t.emit(Event{Kind: "block", Source: id, Amount: n})
}

// A direct hit notifies owned gear in acquisition order. A response is not
// itself a direct hit, so it cannot recursively trigger its own listener.
func (t *transaction) attack(c Command, def core.Card, mark string) error {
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
func (t *transaction) respond(enemy *foe, n int) error {
	for _, piece := range t.Hero.Gear {
		if enemy.HP == 0 {
			break
		}
		req, err := t.pack.Call(t.pack.Gear[piece.Key].OnHit, n)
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

func (t *transaction) hit(e *foe, id ID, n int) {
	loss := min(n, e.HP)
	e.HP -= loss
	e.Taken += loss
	t.emit(Event{Kind: "hit", Source: id, Target: e.ID, Amount: loss})
	m := e.plan(t.pack)
	if e.HP > 0 && m.Threshold > 0 && e.Taken >= m.Threshold {
		t.broke = true
		e.advance(t.pack)
		e.Due++
		t.emit(Event{Kind: "break", Source: id, Target: e.ID})
	}
}

func (e foe) plan(p *core.Pack) core.Move { return p.Moves[p.Enemies[e.Key].Moves[e.Move]] }
func (e *foe) advance(p *core.Pack) {
	e.Move = (e.Move + 1) % len(p.Enemies[e.Key].Moves)
	e.Due = e.plan(p).Turns
	e.Taken = 0
}

func (t *transaction) endTurn() {
	for i := range t.Combat.Foes {
		t.act(&t.Combat.Foes[i])
		if t.Hero.HP <= 0 {
			t.settle()
			return
		}
	}
	if !t.preview {
		t.openTurn()
	}
}

func (t *transaction) act(e *foe) {
	if e.HP == 0 {
		return
	}
	if e.Due > 1 {
		e.Due--
		t.emit(Event{Kind: "countdown", Source: e.ID})
		return
	}
	t.emit(Event{Kind: "strike", Source: e.ID})
	dmg := e.plan(t.pack).Damage
	stopped := min(dmg, t.Combat.Block)
	t.Combat.Block -= stopped
	loss := min(dmg-stopped, t.Hero.HP)
	if loss == t.Hero.HP {
		t.LastEnemy = t.pack.Enemies[e.Key].Art
	}
	t.Hero.HP -= loss
	e.advance(t.pack)
	t.emit(Event{Kind: "hurt", Source: e.ID, Amount: loss})
}

// Only this exit transfers control back from combat. Dropping the entire
// battle prevents promotion of temporary dice on any outcome.
func (t *transaction) settle() {
	switch {
	case t.Hero.HP <= 0:
		t.Decision = Defeat
	case slices.ContainsFunc(t.Combat.Foes, func(f foe) bool { return f.HP > 0 }):
		return
	default:
		t.Wins++
		t.Decision = Reward
		if t.pack.Rooms[t.Board.active().Key].Kind == "boss" {
			t.Decision = Victory
		}
	}
	t.Combat = nil
}
