package sim

import (
	"math/rand/v2"
	"slices"
)

// Copy is an exact copy, except for what future shuffles will do.
func (f *Fight) Copy(seed uint64) *Fight {
	c, you := *f, *f.Person // your deck is shared, because whatever changes it makes a new one
	c.Person = &you
	c.history = f.history.copy()
	c.pendingDraws = slices.Clone(f.pendingDraws)
	c.rng = rand.New(rand.NewPCG(seed, 0))
	c.events, c.log, c.cast = nil, nil, slices.Clone(f.cast)
	c.Enemies, c.grants, c.Placed = slices.Clone(f.Enemies), slices.Clone(f.grants), slices.Clone(f.Placed)
	c.played, c.fallen, c.once, c.moved = slices.Clone(f.played), slices.Clone(f.fallen), slices.Clone(f.once), slices.Clone(f.moved)
	for _, pile := range []*[]Card{&c.Equipped, &c.Hand, &c.Draw, &c.Discard, &c.Graveyard} {
		*pile = slices.Clone(*pile)
	}
	return &c
}

// Equipped items use the movement requirement of their activation.
// A drawn copy can still be equipped while Immobilized.
func (f *Fight) blockedPreview(card Card) bool {
	k := f.Kind(card)
	if k.Item() && slices.Contains(f.Equipped, card) {
		k = k.Gear.Active
	}
	return f.movementBlocked(k)
}

// previewUse distinguishes using a piece you're wearing from a drawn copy.
func (f *Fight) previewUse(card Card, at Rank) {
	if f.blockedPreview(card) {
		return
	}
	if card.Kind().Item() {
		if slices.Contains(f.Equipped, card) {
			f.activate(card, at)
		}
		return
	}
	if i := slices.Index(f.Hand, card); i >= 0 {
		takeOut(&f.Hand, i)
	}
	over := f.WouldOverexert(card)
	f.imbuing(card, func() { f.useUp(card, Command{Target: at}, over) })
}

// Forecast is how much health each enemy would lose to a card or item, before
// anyone else acts. It's worked out by really doing it, to a copy.
func (f *Fight) Forecast(card Card, target Rank) map[Rank]int {
	lost, _ := f.Preview(card, target)
	return lost
}

// Preview resolves a play once on a copy. Health loss includes reactions and
// is capped at remaining HP. The caption shows the card's own blows only.
func (f *Fight) Preview(card Card, target Rank) (map[Rank]int, Description) {
	g := f.Copy(0) // enemies' health never depends on what you'd draw
	g.previewUse(card, target)
	return f.HealthChanges(g), f.Kind(card).against(g.events, f.whoIsAt(target), card)
}

// HealthChanges reports losses by original rank, even after a swap.
func (f *Fight) HealthChanges(g *Fight) map[Rank]int {
	lost := map[Rank]int{}
	for _, e := range f.Enemies {
		now := 0
		if i := g.enemyNumbered(e.num); i >= 0 {
			now = g.Enemies[i].Health
		}
		if now < e.Health {
			lost[e.At] = e.Health - now
		}
	}
	return lost
}

// WouldBreak says if a card or item would break what the enemy there is doing.
func (f *Fight) WouldBreak(card Card, target Rank) bool {
	i := f.enemyAt(target)
	if i < 0 || f.ToBreak(f.Enemies[i]) == 0 {
		return false
	}
	g := f.Copy(0)
	g.previewUse(card, target)
	who := f.Enemies[i].num // not everyone's left reeling, so what happened is the only way to know
	return g.enemyNumbered(who) >= 0 && slices.ContainsFunc(g.events, func(e Event) bool { return e.Kind == EnemyBroken && e.Who == who })
}

// IfYouStop is how much health you'd lose if you ended your turn now, up to when
// you could act again, and whether that would kill you. It gives nothing away,
// because enemies have already chosen, and your health doesn't depend on what you'd
// draw.
func (f *Fight) IfYouStop() (lost int, dies bool) {
	if f.Outcome != Ongoing {
		return 0, false
	}
	g := f.Copy(0)
	g.endTurn()
	return max(0, f.Health-g.Health), g.Outcome == Lost
}

// getsThrough is how much their attacks would hurt you if you ended your turn now, after
// your block, and whatever you'd dodge. If they'd kill you, it still counts all of them, so
// you can see how much you'd have to stop.
func (f *Fight) getsThrough() int {
	if f.Outcome != Ongoing {
		return 0
	}
	g := f.Copy(0)
	if g.endTurn(); g.Outcome == Lost {
		g = f.Copy(0)
		g.Health += plenty
		g.endTurn()
	}
	return hurtIn(g.events)
}

// plenty is more health than any turn could take.
const plenty = 1_000_000

// hurtIn adds up what got through to you when you were attacked.
func hurtIn(events []Event) int {
	n := 0
	for _, e := range events {
		if e.Kind == PlayerAttacked {
			n += e.Amount
		}
	}
	return n
}

// Aftermath is what doing something would mean for you, and not for whoever you do it to.
type Aftermath struct {
	Loses    int  `json:"loses"`    // health, if it ends your turn
	Dies     bool `json:"dies"`     // you would, and not them
	Steadies bool `json:"steadies"` // it gets your footing back
}

// IfYouDo is what would come of a command, worked out by really doing it, to a copy. It can't
// know what you'd draw, so there's nothing for the copy to draw.
func (f *Fight) IfYouDo(c Command) Aftermath {
	g := f.Copy(0)
	g.Draw, g.Discard = nil, nil
	if _, err := g.Apply(c); err != nil {
		return Aftermath{}
	}
	after := Aftermath{Dies: g.Outcome == Lost, Steadies: f.Footing().Flat && g.Footing().Fleet}
	if after.Dies || g.Round > f.Round {
		after.Loses = max(0, f.Health-g.Health)
	}
	return after
}

// Dodging is what Fleet Footwork does about everyone who's about to hit you.
type Dodging struct {
	Damage int `json:"damage"` // how much of it you dodge
	Cost   int `json:"cost"`   // in exertion
}

// IfYouDodge is what you'd dodge if you ended your turn now. Whatever you couldn't is in
// IfYouStop.
func (f *Fight) IfYouDodge() Dodging {
	if f.Outcome != Ongoing {
		return Dodging{}
	}
	g := f.Copy(0)
	g.endTurn()
	return dodgedIn(g.events)
}

// dodgedIn adds up what you dodged after your turn had ended.
func dodgedIn(events []Event) Dodging {
	var all Dodging
	for _, e := range events {
		if e.Kind == AttackDodged {
			all.Damage += e.Amount
			all.Cost += e.Blocked
		}
	}
	return all
}

// NextBar is how full the bar would be next turn if you stopped now. Being hurt can
// change it, so it's worked out by really stopping, in a copy.
func (f *Fight) NextBar() int { return f.Copy(0).stop() }

// NextBarAfter is the same, but if you played a card first. It can't know what that
// card might draw, so there's nothing for the copy to draw.
func (f *Fight) NextBarAfter(card Card, target Rank) int {
	if f.blockedPreview(card) {
		return f.NextBar()
	}
	g := f.Copy(0)
	g.Draw, g.Discard = nil, nil
	if i := slices.Index(g.Hand, card); i >= 0 {
		takeOut(&g.Hand, i)
	}
	if slices.Contains(g.Equipped, card) {
		g.activate(card, target)
		return g.stop()
	}
	cost, kind := g.Cost(card), g.Kind(card)
	if kind.Play != nil && (!kind.Targeted || g.checkTarget(kind, target) == nil) {
		g.previewUse(card, target)
	}
	g.Exertion += cost
	g.recordPlay(card, f.playedTarget(card, target), cost)
	return g.stop()
}

// stop ends your turn, and says how full the bar is afterwards. If that ends the
// fight, it's how full it would have been.
func (f *Fight) stop() int {
	bar, next := max(0, f.Exertion-f.Recovery()), f.Round+1
	if f.settle() {
		return bar
	}
	if f.endTurn(); f.Outcome == Ongoing && f.Round == next {
		return f.Exertion
	}
	return bar
}
