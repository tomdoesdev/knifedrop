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
	Emit    func(Event) int
	Private func(Event)
	Random  *luck.Tape
	Finish  func(won bool)
	Wait    func(picking bool)
}

// engage leaves the exploration card in place through reward settlement.
// Combat piles hold references to deck copies. They never own the deck.
func (t *Resolver) Engage(e core.Encounter, danger core.Danger) error {
	b := &battle{Pool: slices.Clone(t.Hero.Dice), Draw: slices.Clone(t.Hero.Deck)}
	luck.Shuffle(t.source(&t.Draws, "shuffle"), b.Draw)
	for _, key := range e.Team {
		def := t.Pack.Enemies[key]
		f := foe{Copy: t.Copy(key), HP: def.HP}
		if key == danger.Enemy {
			f.Opening = danger.Move
		}
		f.Due = f.Plan(t.Pack).Turns
		b.Foes = append(b.Foes, f)
	}
	t.Combat = b
	t.Wait(false)
	return t.openTurn()
}

func (t *Resolver) openTurn() error {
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
	_, err := t.react(trigger{when: "turn"})
	return err
}

func (t *Resolver) draw() {
	b := t.Combat
	if len(b.Draw) == 0 {
		b.Draw, b.Discard = b.Discard, nil
		luck.Shuffle(t.source(&t.Draws, "shuffle"), b.Draw)
	}
	b.Hand = append(b.Hand, b.Draw[0])
	b.Draw = b.Draw[1:]
	t.Private(Event{Kind: "draw", Target: b.Hand[len(b.Hand)-1].ID})
}

func (t *Resolver) source(stream *luck.Stream, purpose string) luck.Source {
	return luck.Source{Stream: stream, Purpose: purpose, Tape: t.Random}
}

func (t *Resolver) roll(d copyID) {
	def := t.Pack.Dice[d.Key]
	face := t.source(&t.Rolls, "roll").Index(len(def.Faces))
	t.Next++
	t.Combat.Rolled = append(t.Combat.Rolled, result{ID: t.Next, Die: d, Face: face + 1})
	t.Private(Event{Kind: "rolled", Source: d.ID, Target: t.Next, Amount: face + 1})
}

func (t *Resolver) Play(c Command) error {
	switch c.Action {
	case "end":
		return t.EndTurn()
	case "redraw":
		t.redraw(c)
	case "ability":
		t.ability(c.Roll)
	case "borrow":
		t.borrow()
	case "charge":
		t.charge(c)
	case "play":
		return t.cast(c)
	}
	return nil
}

func (t *Resolver) cast(c Command) error {
	def, at := t.pay(c)
	t.enchant(c, def.Enchant, at.parent)
	if c.Target != 0 {
		index := slices.IndexFunc(t.Combat.Foes, func(f foe) bool { return f.ID == c.Target })
		at.target = &t.Combat.Foes[index]
		def.Damage = def.DamageAt(index + 1)
		t.disrupt(at, def)
	}
	if def.Block > 0 {
		t.block(c.Source, def.Block, at.parent)
	}
	if _, err := t.react(at); err != nil {
		return err
	}
	if def.Damage > 0 {
		if err := t.attack(at, def); err != nil {
			return err
		}
	}
	t.settle()
	t.follow(c.Source, def)
	return nil
}

// pay consumes the chosen result once. The conditional bonus below examines
// that payment, never another eligible die in the tray.
func (t *Resolver) pay(c Command) (core.Card, trigger) {
	b := t.Combat
	at := slices.IndexFunc(b.Hand, func(x copyID) bool { return x.ID == c.Source })
	card := b.Hand[at]
	b.Discard = append(b.Discard, card)
	b.Hand = slices.Delete(b.Hand, at, at+1)
	paid := trigger{card: card, when: "played"}
	paid.dice = b.Charges[c.Source]
	delete(b.Charges, c.Source)
	for _, id := range c.Payment() {
		if id != 0 {
			paid.dice = append(paid.dice, t.take(id))
		}
	}
	paid.parent = t.Emit(Event{Kind: "paid", Source: c.Source, Target: c.Roll})
	return t.Hero.Card(card, t.Pack), paid
}

func (t *Resolver) block(id ID, n, parent int) {
	t.Combat.Block += n
	t.Emit(Event{Kind: "block", Parent: parent, Source: id, Amount: n})
}

// A direct hit notifies owned gear in acquisition order. A response is not
// itself a direct hit, so it cannot recursively trigger its own listener.
func (t *Resolver) attack(at trigger, def core.Card) error {
	at.when, at.amount = "power", def.Damage
	if def.Mark != "" && slices.ContainsFunc(at.dice, func(d result) bool { return d.Mark(t.Pack) == def.Mark }) {
		at.amount += def.Bonus
	}
	power, err := t.react(at)
	if err != nil {
		return err
	}
	at.parent = t.hit(at.target, at.card.ID, power, at.parent)
	if at.target.HP <= 0 {
		return nil
	}
	at.when, at.amount = "hit", power
	_, err = t.react(at)
	return err
}

func (t *Resolver) hit(e *foe, id ID, n, parent int) int {
	loss := min(t.protected(e.ID, n), e.HP)
	e.HP -= loss
	e.Taken += loss
	hit := t.Emit(Event{Kind: "hit", Parent: parent, Source: id, Target: e.ID, Amount: loss})
	m := e.Plan(t.Pack)
	if e.HP == 0 {
		t.unlink(e.ID, hit)
	} else if m.Threshold > 0 && e.Taken >= m.Threshold {
		t.cancel(e, id, hit, "break")
	}
	return hit
}

// EndTurn uses the same ordered response for play and a forecast. Never
// advance to a hidden hand when only the current outcome is requested.
func (t *Resolver) EndTurn() error {
	if err := t.respond(); err != nil || t.Hero.HP <= 0 {
		return err
	}
	if err := t.tick(); err != nil {
		return err
	}
	if t.Preview {
		return nil
	}
	return t.openTurn()
}

func (t *Resolver) respond() error {
	t.ageGuards()
	// Snapshot the line so a newly summoned ally waits until the next round.
	for i, old := range slices.Clone(t.Combat.Foes) {
		if old.HP == 0 {
			continue
		}
		if err := t.act(&t.Combat.Foes[i]); err != nil {
			return err
		}
		if t.Hero.HP <= 0 {
			t.settle()
			return nil
		}
	}
	return nil
}

func (t *Resolver) act(e *foe) error {
	if e.HP == 0 {
		return nil
	}
	if e.Due > 1 {
		e.Due--
		t.Emit(Event{Kind: "countdown", Source: e.ID})
		return nil
	}
	if m := e.Plan(t.Pack); m.Damage == 0 {
		e.Advance(t.Pack)
		t.support(e, m)
		return nil
	}
	strike := t.Emit(Event{Kind: "strike", Source: e.ID})
	dmg, err := t.react(trigger{when: "prevent", amount: e.Plan(t.Pack).Damage, target: e, parent: strike})
	if err != nil {
		return err
	}
	stopped := min(dmg, t.Combat.Block)
	t.Combat.Block -= stopped
	loss := min(dmg-stopped, t.Hero.HP)
	if loss == t.Hero.HP {
		t.LastEnemy = t.Pack.Enemies[e.Key].Art
	}
	t.Hero.HP -= loss
	e.Advance(t.Pack)
	t.Emit(Event{Kind: "hurt", Parent: strike, Source: e.ID, Amount: loss})
	return nil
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
