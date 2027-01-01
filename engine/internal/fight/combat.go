package fight

import (
	"cmp"
	"maps"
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
	depth, reactions int
	forced, limited  bool               // the player has no other choice, and something was left out
	provoked         bool               // an enemy took part in this chain
	ending, leaving  map[ID]bool        // auras being removed, and those that this attack will end
	waiting          map[ID]bool        // auras that an earlier hit of this attack gave, for the next attack
	spent            map[ID]bool        // whose move an earlier hit of this attack has broken
	spare            ID                 // the enemy that a rehearsal keeps alive during its move
	waking           bool               // your auras are counting down
	played           map[effectKey]bool // what has had its one time for this card
	dark             bool               // a forecast left out a draw or a roll
	stopped          map[ID]bool        // whose move this attack has broken
	Threat           int
	Step             []core.Change // what threat changes about the enemies in this fight
	owed             int           // cards to draw when your next turn begins
	Pack             *core.Pack
	Class            string
	Disclose         func(func())
	Emit             func(Event) int
	Finish           func(won bool)
	Wait             func(picking bool)
	Hear             func(attacker ID, size int) // each hit, before block. Only a rehearsal listens
	Open             func()                      // something depends on a roll that nobody has seen
}

// engage leaves the exploration card in place through reward settlement.
// Combat piles hold references to deck copies. They never own the deck.
func (t *Resolver) Engage(e core.Encounter) error {
	b := &battle{Pool: slices.Clone(t.Hero.Dice), Draw: append(slices.Clone(t.Hero.Deck), t.brought()...)}
	t.Disclose(func() {
		luck.Shuffle(&t.Draws, b.Draw)
		t.first(b.Draw)
	})
	for _, key := range e.Team {
		b.Foes = append(b.Foes, t.newcomer(key))
	}
	t.Combat = b
	t.forced = true
	t.Wait(false)
	return t.openTurn()
}

// Newcomer is an enemy that joins the fight, with what threat does to its kind.
func (t *Resolver) newcomer(key string) foe {
	f := foe{Copy: t.Copy(key), HP: t.Pack.Enemies[key].HP}
	t.threaten(&f)
	f.Due = f.Plan(t.Pack).Turns
	return f
}

// An enemy that starts with an aura didn't get it from anyone. Its time
// begins with the first turn, and nothing answers it.
func (t *Resolver) threaten(f *foe) {
	for _, c := range t.Step {
		if c.Enemy != f.Key {
			continue
		}
		f.Opening = cmp.Or(c.Move, f.Opening)
		if def, ok := t.Pack.Auras[c.Aura]; ok {
			a := state.New(def, c.Stacks, def.Turns, f.ID)
			a.Copy = t.Copy(c.Aura)
			f.Auras = append(f.Auras, a)
		}
	}
}

// Brought are the cards from your items. Like any card that isn't from your
// deck, they're gone with the fight.
func (t *Resolver) brought() (cards []copyID) {
	for _, g := range t.Hero.Working(t.Pack.Classes[t.Class]) {
		for _, key := range t.Pack.Gear[g.Key].Cards {
			cards = append(cards, t.Copy(key))
		}
	}
	return cards
}

// First moves cards that start in your hand to the top of the pile.
func (t *Resolver) first(pile []copyID) {
	slices.SortStableFunc(pile, func(a, b copyID) int {
		return t.late(a) - t.late(b)
	})
}

func (t *Resolver) late(x copyID) int {
	if t.Hero.Card(x, t.Pack).Starts {
		return 0
	}
	return 1
}

// Deal is how many cards to draw as a turn starts. The draw itself stops at
// a full hand. Every card that starts in your hand comes first, however many.
func (t *Resolver) deal() int {
	b, starting := t.Combat, 0
	if b.Turn == 1 {
		for _, x := range b.Draw {
			starting += 1 - t.late(x)
		}
	}
	return max(t.Pack.Rules.Hand, starting) + t.owed
}

// Leave discards what you didn't play, apart from cards that stay.
func (t *Resolver) leave() {
	b := t.Combat
	var hand []copyID
	for _, x := range b.Hand {
		if t.Hero.Card(x, t.Pack).Stays {
			hand = append(hand, x)
			continue
		}
		b.Discard = append(b.Discard, x)
	}
	b.Hand = hand
}

// Auras go first, so you know what they'll do before any dice land.
func (t *Resolver) openTurn() error {
	b := t.Combat
	b.Turn++
	b.Block = 0
	t.leave()
	dice := slices.DeleteFunc(slices.Clone(b.Pool), func(d copyID) bool { return d.ID == b.Borrowed })
	t.played = nil
	t.hide(func() {
		t.drawUpTo(t.deal())
		t.rollTurn()
	})
	b.Ended, t.owed = false, 0
	turn := t.Emit(Event{Kind: "turn"})
	if err := t.wake(); err != nil || t.over() {
		return err
	}
	for _, d := range dice {
		if err := t.rolled(d, turn); err != nil {
			return err
		}
	}
	return t.react(trigger{when: "turn"})
}

// Draw takes one card, and says if there was one to take and room for it.
func (t *Resolver) draw() bool {
	b := t.Combat
	if len(b.Hand) >= t.Pack.Rules.MaxHand || len(b.Draw)+len(b.Discard) == 0 {
		return false
	}
	if len(b.Draw) == 0 {
		b.Draw, b.Discard = b.Discard, nil
		luck.Shuffle(&t.Draws, b.Draw)
	}
	b.Hand = append(b.Hand, b.Draw[0])
	b.Draw = b.Draw[1:]
	return true
}

func (t *Resolver) drawUpTo(n int) (drew int) {
	for drew < n && t.draw() {
		drew++
	}
	return drew
}

func (t *Resolver) roll(d copyID) {
	def := t.Pack.Dice[d.Key]
	face := t.Rolls.Index(len(def.Faces))
	t.Next++
	t.Combat.Rolled = append(t.Combat.Rolled, result{ID: t.Next, Die: d, Face: face + 1})
}

// PlayCard carries just the payment and targets chosen before the play.
type PlayCard struct {
	Source, Target, Modify ID
	Dice                   [3]ID
}

func (c PlayCard) Apply(t *Resolver) error {
	def, at := t.pay(c)
	t.enchant(c.Source, c.Modify, def.Enchant, at.parent)
	if c.Target != 0 {
		at.foe = c.Target
		at.rank = slices.IndexFunc(t.Combat.Foes, func(f foe) bool { return f.ID == c.Target }) + 1
		t.disrupt(at, def)
	}
	if def.Block > 0 {
		t.block(c.Source, you, def.Block, at.parent)
	}
	if err := t.react(at); err != nil {
		return err
	}
	if err := t.attack(at, def); err != nil {
		return err
	}
	return t.follow(at.card, def)
}

// A card stays out of the piles until it has done what it does, so it can
// never draw itself.
func (t *Resolver) putAway(x copyID, def core.Card) {
	pile := &t.Combat.Discard
	if def.Once {
		pile = &t.Combat.Gone
	}
	*pile = append(*pile, x)
}

// pay consumes the chosen result once. The conditional bonus below examines
// that payment, never another eligible die in the tray.
func (t *Resolver) pay(c PlayCard) (core.Card, trigger) {
	b := t.Combat
	at := slices.IndexFunc(b.Hand, func(x copyID) bool { return x.ID == c.Source })
	card := b.Hand[at]
	b.Hand = slices.Delete(b.Hand, at, at+1)
	paid := trigger{card: card, when: "played"}
	paid.dice = b.Charges[c.Source]
	delete(b.Charges, c.Source)
	for _, id := range c.Dice {
		if id != 0 {
			paid.dice = append(paid.dice, t.take(id))
		}
	}
	paid.parent = t.Emit(Event{Kind: "paid", Source: c.Source, Target: c.Dice[0]})
	return t.Hero.Card(card, t.Pack), paid
}

// Attack is everything that a card hits. Each hit changes size, lands and is
// answered by itself, before the next one. A response is not itself an
// attack, so it cannot set off its own listener.
func (t *Resolver) attack(at trigger, def core.Card) error {
	who := t.struck(at, def)
	if t.over() || len(who) == 0 {
		return nil
	}
	return t.assault(you, who, def.Strikes(), &at.parent, func(foe ID) error { return t.strike(at, def, foe) })
}

// Struck is who the card attacks. An attack on everyone goes from the front
// to the back, and leaves out whoever arrives during it.
func (t *Resolver) struck(at trigger, def core.Card) []ID {
	if t.over() {
		return nil
	}
	return slices.DeleteFunc(t.living(), func(id ID) bool {
		rank := t.rank(id)
		chosen := id == at.foe || def.Sweeps() && (len(def.Ranks) == 0 || slices.Contains(def.Ranks, rank))
		return !chosen || def.DamageAt(rank) == 0
	})
}

// Strike is one hit by a card. The marked die counts for every one of them.
func (t *Resolver) strike(at trigger, def core.Card, foe ID) error {
	if !t.alive(foe) || t.over() {
		return nil
	}
	at.foe, at.rank = foe, t.rank(foe)
	parts := player.Base(at.card.ID, "card", def.Damage)
	parts.Add(at.card.ID, "rank", def.DamageAt(at.rank)-def.Damage)
	for _, d := range at.dice {
		if def.Mark != "" && d.Mark(t.Pack) == def.Mark {
			parts.Add(d.Die.ID, def.Mark, def.Bonus)
			break
		}
	}
	return t.swing(at, you, foe, blow{at.card.ID, parts})
}

// An assault is a whole attack by either side, with all of its hits. An aura
// that lasts until the next attack is over once everyone has answered the
// last of them. Its hits break no more than one move of each enemy. What ends
// then follows from the parent, which a strike can change.
func (t *Resolver) assault(attacker ID, victims []ID, hits int, parent *int, strike func(victim ID) error) error {
	ids := t.upTo(attacker, victims)
	t.leaving, t.stopped = map[ID]bool{}, map[ID]bool{}
	defer func() { t.leaving, t.stopped, t.waiting, t.spent = nil, nil, nil, nil }()
	for _, id := range ids {
		t.leaving[id] = true
	}
	for _, id := range slices.Repeat(victims, hits) {
		t.nextHit(attacker, victims)
		if err := strike(id); err != nil {
			return err
		}
	}
	return t.endEach(ids, *parent)
}

// NextHit looks at what the earlier hits did. A move that they broke is the
// only one this attack breaks, and an aura that they gave is for the next
// attack. The first hit has none of these.
func (t *Resolver) nextHit(attacker ID, victims []ID) {
	t.spent, t.waiting = maps.Clone(t.stopped), map[ID]bool{}
	for _, id := range t.upTo(attacker, victims) {
		t.waiting[id] = !t.leaving[id]
	}
}

// A blow is one hit before anything changes its size.
type blow struct {
	source ID
	parts  player.Sum
}

func (t *Resolver) swing(at trigger, attacker, victim ID, b blow) error {
	uses, err := t.size(at, attacker, victim, &b.parts)
	if err != nil {
		return err
	}
	return t.land(at, attacker, b, uses)
}

// Land deals the damage and tells both sides. Fully blocked still lands, but
// an attack that something stopped doesn't.
func (t *Resolver) land(at trigger, attacker ID, s blow, uses []use) error {
	victim := at.foe
	if attacker != you {
		victim = you
	}
	at.amount = s.parts.Total()
	if t.Hear != nil {
		t.Hear(attacker, at.amount)
	}
	var err error
	if at.parent, err = t.hit(at, wound{by: attacker, source: s.source, to: victim, parts: s.parts}); err != nil {
		return err
	}
	if err := t.countAttack(uses, at.parent); err != nil || at.amount == 0 {
		return err
	}
	if err := t.answer(at, "hit", attacker); err != nil {
		return err
	}
	return t.answer(at, "struck", victim)
}

// Nobody answers an attack once the enemy in it has died.
func (t *Resolver) answer(at trigger, when string, self ID) error {
	if t.over() || !t.alive(at.foe) {
		return nil
	}
	at.when, at.self = when, self
	return t.react(at)
}

// EndTurn uses the same ordered response for play and a forecast. Never
// advance to a hidden hand when only the current outcome is requested.
func (t *Resolver) EndTurn() error {
	t.forced, t.played = true, nil // a forecast plays the card and ends the turn in one go
	t.tell()
	t.Combat.Expire()
	for _, part := range []func() error{t.closeTurn, t.respond, t.tick, t.openTurn} {
		if err := part(); err != nil || t.over() {
			return err
		}
	}
	return nil
}

func (t *Resolver) closeTurn() error {
	for i := range t.Combat.Foes {
		t.Combat.Foes[i].Block = 0
	}
	return t.react(trigger{when: "turn_end"})
}

func (t *Resolver) respond() error {
	t.ageGuards()
	// Snapshot the line so a newly summoned ally waits until the next round.
	for _, e := range slices.Clone(t.Combat.Foes) {
		if t.over() || !t.alive(e.ID) {
			continue
		}
		if err := t.act(t.Combat.Foe(e.ID)); err != nil {
			return err
		}
	}
	t.forget()
	return nil
}
