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
	return f.HealthChanges(f.withCard(card, target))
}

// A zero seed keeps previews independent of the next real shuffle.
func (f *Fight) withCard(card Card, target Rank) *Fight {
	g := f.Copy(0)
	g.previewUse(card, target)
	return g
}

// Preview describes only the card's own blows, while losses include reactions.
func (f *Fight) Preview(card Card, target Rank) (map[Rank]int, Description) {
	lost, words, _ := f.PreviewTarget(card, target)
	return lost, words
}

// PreviewTarget resolves the card once for all the indicators over an enemy.
// A break can wear off during the play, so look for the event on a survivor.
func (f *Fight) PreviewTarget(card Card, target Rank) (map[Rank]int, Description, bool) {
	g := f.withCard(card, target)
	who := f.whoIsAt(target)
	return f.HealthChanges(g), f.Kind(card).against(g.events, who, card), f.breakable(target) && g.broke(who)
}

func (f *Fight) breakable(target Rank) bool {
	i := f.enemyAt(target)
	return i >= 0 && f.ToBreak(f.Enemies[i]) > 0
}

func (f *Fight) broke(who Subject) bool {
	return f.enemyNumbered(who) >= 0 && slices.ContainsFunc(f.events, func(e Event) bool { return e.Kind == EnemyBroken && e.Who == who })
}

// HealthChanges reports losses by original rank, even after a swap.
func (f *Fight) HealthChanges(g *Fight) map[Rank]int {
	lost := map[Rank]int{}
	for _, e := range f.Enemies {
		if now := g.targetHealth(e.num); now < e.Health {
			lost[e.At] = e.Health - now
		}
	}
	return lost
}

// WouldBreak says if a card or item would break what the enemy there is doing.
func (f *Fight) WouldBreak(card Card, target Rank) bool {
	return f.breakable(target) && f.withCard(card, target).broke(f.whoIsAt(target))
}

// TurnPreview is everything the player can predict about ending this turn.
type TurnPreview struct {
	Loses  int     `json:"loses"` // health
	Dies   bool    `json:"dies"`
	Dodges Dodging `json:"dodges"`
	Coming []int   `json:"coming"` // how hard they'd hit on each turn, from this one

	next *Bar // your exertion once it's your turn again, unless the fight's over
}

// Bar is how much of your exertion you've used, and how much of it you can't.
type Bar struct {
	Used   int `json:"used"`
	Locked int `json:"locked"`
}

// Left is how much you can still use. A card that costs that much or more overexerts you.
func (b Bar) Left() int { return max(0, BarSize-b.Locked-b.Used) }

// barNow is where a copy's exertion ended up, if there's going to be another turn.
func (f *Fight) barNow() *Bar {
	if f.Outcome != Ongoing {
		return nil
	}
	return &Bar{Used: f.Exertion, Locked: f.Locked}
}

// PreviewTurn uses one copy so health, dodges and the first attack clock
// reflect the same reactions. The enemies have already chosen their moves.
func (f *Fight) PreviewTurn() TurnPreview {
	t := TurnPreview{Coming: f.laterAttacks()}
	if f.Outcome != Ongoing {
		return t
	}
	g := f.Copy(0)
	g.endTurn()
	t.Loses, t.Dies, t.Dodges = max(0, f.Health-g.Health), g.Outcome == Lost, dodgedIn(g.events)
	t.next = g.barNow()
	if t.Dies {
		// Show the full amount to block, even past the lethal blow.
		g = f.Copy(0)
		g.Health += plenty
		g.endTurn()
	}
	t.Coming[0] = hurtIn(g.events)
	return t
}

// IfYouStop reports the actual loss up to the next chance to act.
func (f *Fight) IfYouStop() (lost int, dies bool) {
	t := f.PreviewTurn()
	return t.Loses, t.Dies
}

// plenty is more health than any turn could take.
const plenty = 1_000_000

// hurtIn adds up what got through to you when you were attacked.
func hurtIn(events []Event) int {
	return sumOf(events, func(e Event) int { return countIf(e.Kind == PlayerAttacked, e.Amount) })
}

// Aftermath is what doing something would mean for you, and not for whoever you do it to.
type Aftermath struct {
	Loses    int  `json:"loses"`    // health, if it ends your turn
	Dies     bool `json:"dies"`     // you would, and not them
	Steadies bool `json:"steadies"` // it gets your footing back

	Turn *TurnPreview `json:"turn,omitempty"` // what would still be coming, if it's still your turn
	Next *Bar         `json:"next,omitempty"` // your exertion next turn, if you ended your turn then
}

// IfYouDo is what would come of a command, worked out by really doing it, to a copy. It can't
// know what you'd draw, so there's nothing for the copy to draw.
func (f *Fight) IfYouDo(c Command) Aftermath {
	g := f.Copy(0)
	g.Draw, g.Discard = nil, nil
	if _, err := g.Apply(c); err != nil {
		return Aftermath{}
	}
	return f.After(g)
}

// After reads the player's outcome from an already simulated command.
func (f *Fight) After(g *Fight) Aftermath {
	after := Aftermath{Dies: g.Outcome == Lost, Steadies: f.Footing().Flat && g.Footing().Fleet}
	if after.Dies || g.Round > f.Round {
		after.Loses, after.Next = max(0, f.Health-g.Health), g.barNow()
		return after
	}
	turn := g.PreviewTurn()
	after.Turn, after.Next = &turn, turn.next
	return after
}

// Dodging is what Fleet Footwork does about everyone who's about to hit you.
type Dodging struct {
	Damage int `json:"damage"` // how much of it you dodge
	Cost   int `json:"cost"`   // in exertion
}

// IfYouDodge reports damage avoided and exertion spent ending this turn.
func (f *Fight) IfYouDodge() Dodging { return f.PreviewTurn().Dodges }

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
