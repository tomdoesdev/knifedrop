package fight

import (
	"cmp"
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
type die = model.Die
type foe = state.Foe
type pending = state.Pending
type effectKey = state.EffectKey

// Resolver is scoped to a single command. Run owns transitions between
// encounters and receives ordered public cues at the moment they happen.
type Resolver struct {
	*state.Field
	// The command owns any number of separate attacks and reaction chains.
	currentAttack attackState
	chain         *reactionChain
	forced        bool               // the player has no other choice
	ending        map[ID]bool        // auras being removed
	waking        bool               // your auras are counting down
	played        map[effectKey]bool // what has had its one time for this card
	lined         []ID               // the line as it was when you played this card
	owed          int                // cards to draw when your next turn begins

	// Actual play has no preview. A rehearsal also measures individual attacks.
	Preview *Preview
	warning *rehearsal

	Pack    *core.Pack
	Class   string
	Threat  int
	Step    []core.Change // what threat changes about the enemies in this fight
	Opening Opening       // only a scene has one

	Emit   func(Event) int
	Skip   func(Skip)
	Finish func(won bool)
	Wait   func(picking bool)
}

// engage leaves the exploration card in place through reward settlement.
// Combat piles hold references to deck copies. They never own the deck.
func (t *Resolver) Engage(e core.Encounter) error {
	b := &battle{Pool: slices.Clone(t.Hero.Dice), Draw: append(slices.Clone(t.Hero.Deck), t.brought()...)}
	if t.Preview == nil {
		luck.Shuffle(&t.Draws, b.Draw)
		t.first(b.Draw)
		if err := t.stack(b.Draw); err != nil {
			return err
		}
	}
	for _, key := range e.Team {
		b.Foes = append(b.Foes, t.newcomer(key))
	}
	t.wounded(b.Foes)
	t.Combat = b
	for i := range b.Foes {
		t.choose(&b.Foes[i])
	}
	t.forced = true
	t.Wait(false)
	return t.action(t.openTurn)
}

// Newcomer is an enemy that joins the fight, with what threat does to its kind.
// It chooses a move once it has its place.
func (t *Resolver) newcomer(key string) foe {
	f := foe{Copy: t.Copy(key), HP: t.Pack.Enemies[key].HP, Undecided: true}
	t.threaten(&f)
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
	if b.Turn == 1 && len(t.Opening.Hand) > 0 {
		return len(t.Opening.Hand) + t.owed
	}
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
	dice := b.Rolling()
	t.played = nil
	t.clearTray()
	kept := slices.Clone(b.Rolled)
	t.hide(func() { t.drawUpTo(t.deal()) })
	fresh := make([]result, len(dice))
	for i, d := range dice {
		fresh[i] = t.roll(d)
	}
	b.Ended, t.owed = false, 0
	turn := t.Emit(Event{Kind: "turn"})
	if err := t.wake(); err != nil || t.over() {
		return err
	}
	if err := t.diceReady(fresh, kept, turn); err != nil {
		return err
	}
	return t.react(trigger{when: "turn"})
}

// DiceReady lets things answer the dice you rolled, and then the ones you held.
func (t *Resolver) diceReady(fresh, kept []result, turn int) error {
	for _, r := range fresh {
		if err := t.rolled(r, turn); err != nil {
			return err
		}
	}
	for _, r := range kept {
		if err := t.held(r.ID, turn); err != nil {
			return err
		}
	}
	return nil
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

// PlayCard carries just the payment and targets chosen before the play.
type PlayCard struct {
	Source, Target, Modify ID
	Dice                   [3]ID
}

func (c PlayCard) Apply(t *Resolver) error {
	t.lined = t.line()
	defer func() { t.lined = nil }()
	def, at := t.pay(c)
	t.cover(c.Source, c.Modify, def.Cover, at.parent)
	if c.Target != 0 {
		at.foe = c.Target
		if err := t.disrupt(at, def); err != nil || t.over() {
			return err
		}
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
		rank := t.stood(id)
		chosen := id == at.foe || def.Sweeps() && def.Reaches(rank)
		return !chosen || def.DamageAt(rank) == 0
	})
}

// Strike is one hit by a card. The marked die counts for every one of them.
func (t *Resolver) strike(at trigger, def core.Card, foe ID) error {
	if !t.alive(foe) || t.over() {
		return nil
	}
	at.foe = foe
	parts := player.Base(at.card.ID, "card", def.Damage)
	parts.Add(at.card.ID, "rank", def.DamageAt(t.stood(foe))-def.Damage)
	for _, d := range at.dice {
		if def.Mark != "" && d.Mark() == def.Mark {
			parts.Add(d.Die.ID, def.Mark, def.Bonus)
			break
		}
	}
	return t.swing(at, you, foe, blow{at.card.ID, parts})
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
	t.warning.hear(attacker, at.amount)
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
	// Only playback needs a snapshot of the warnings. A forecast already
	// simulates these attacks and never draws the intermediate steps.
	if t.Preview == nil {
		t.tell()
	}
	if err := t.handOver(); err != nil || t.over() {
		return err
	}
	return t.inTurn(t.tick, t.openTurn)
}

// HandOver is the end of your turn and then the enemies' turn.
func (t *Resolver) handOver() error {
	t.Combat.Expire()
	return t.inTurn(t.closeTurn, t.respond)
}

// InTurn does one action after another, for as long as the fight goes on.
func (t *Resolver) inTurn(parts ...func() error) error {
	for _, part := range parts {
		if err := t.action(part); err != nil || t.over() {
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
	for _, id := range t.living() {
		if t.over() || !t.alive(id) {
			continue
		}
		if err := t.action(func() error { return t.act(t.Combat.Foe(id)) }); err != nil {
			return err
		}
	}
	t.forget()
	return nil
}
