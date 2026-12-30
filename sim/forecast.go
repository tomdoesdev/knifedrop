package sim

import (
	"math/rand/v2"
	"slices"
)

// Copy is an exact copy, except for what future shuffles will do.
func (f *Fight) Copy(seed uint64) *Fight {
	g := f.fork(f.Person.clone(), seed)
	g.detach()
	g.Draw, g.Discard = slices.Clone(f.Draw), slices.Clone(f.Discard)
	return g
}

// Visible freezes the public fight for previews that may be requested
// after play has advanced. Never retain a draw order or live random stream.
func (f *Fight) Visible() *Fight {
	g := f.fork(f.Person.clone(), 0)
	g.detach()
	g.Draw, g.Discard = publicPile(f.Draw), publicPile(f.Discard)
	return g
}

// Sort copies by identity so even a deferred preview cannot recover the
// order of a hidden pile. Identical hands give the same forecast.
func publicPile(pile []Card) []Card {
	cards := slices.Clone(pile)
	slices.SortFunc(cards, func(a, b Card) int { return a.Num - b.Num })
	return cards
}

// Internal predictions are short lived. Combat replaces the permanent
// deck on write, so each target can share it until its forecast completes.
func (f *Fight) prediction() *Fight {
	you := *f.Person
	g := f.fork(&you, 0)
	g.forecasting = true
	// Ordinary predictions only count these cards or append to the discard.
	// Detach before drawing, searching or shuffling, never per target.
	g.Draw, g.Discard = slices.Clip(f.Draw), slices.Clip(f.Discard)
	return g
}

// No copy inherits the active resolver or the caller's Lua trace.
func (f *Fight) fork(you *Person, seed uint64) *Fight {
	c := Fight{fightState: f.fightState}
	c.Person = you
	c.history = f.history.copy()
	c.pendingDraws = slices.Clone(f.pendingDraws)
	c.rng, c.tray = rand.New(rand.NewPCG(seed, 0)), f.tray.fork(seed)
	c.cast = slices.Clone(f.cast)
	c.Enemies, c.grants, c.Placed = slices.Clone(f.Enemies), slices.Clone(f.grants), slices.Clone(f.Placed)
	c.played, c.fallen, c.once, c.moved = slices.Clone(f.played), slices.Clone(f.fallen), slices.Clone(f.once), slices.Clone(f.moved)
	for _, pile := range []*[]Card{&c.Equipped, &c.Hand, &c.Graveyard} {
		*pile = slices.Clone(*pile)
	}
	return &c
}

// Prediction separates damage done by the command (including reactions)
// from the player's outlook once any forced enemy turn has finished.
type Prediction struct {
	Critical Description
	Losses   map[Rank]int
	Words    Description // direct hits only
	Breaks   bool
	Then     Aftermath
}

// Predict follows the same checked command as Apply. Read the immediate
// result before continuing that same fight through the end of the action.
func (f *Fight) Predict(c Command) (Prediction, error) {
	if err := f.Check(c); err != nil {
		return Prediction{}, err
	}
	g := f.prediction()
	if c.Way == Find {
		g.Draw = publicPile(f.Draw)
	}
	var p Prediction
	probe := f.captionFor(c)
	g.caption = probe
	var coming []int
	events := g.resolve(c, func() {
		p = f.immediate(c, g)
		// Record later attacks while the current moves are still visible.
		// A forced response will advance the clocks and choose new moves.
		if g.ending() || g.Outcome != Ongoing {
			g.caption = nil // speculative plans are not events of this command
			coming = g.laterAttacks()
			g.caption = probe
		}
	})
	g.caption = nil
	probe.finish(f, &p)
	p.Then = f.after(g, events, coming)
	return p, nil
}

// immediate compares the original board with the instant before any enemy
// response. A pushed enemy keeps its identity even after a swap.
func (f *Fight) immediate(c Command, g *Fight) Prediction {
	who := f.whoIsAt(c.Target)
	p := Prediction{Losses: f.losses(g), Breaks: f.breakable(c.Target) && g.broke(who)}
	if c.Kind == PlayCard {
		card := CardByNumber(f.Hand, c.Num)
		p.Words = f.kind(card).against(g.events, who, card)
	}
	return p
}

func (f *Fight) breakable(target Rank) bool {
	i := f.enemyAt(target)
	return i >= 0 && f.ToBreak(f.Enemies[i]) > 0
}

func (f *Fight) broke(who Subject) bool {
	return f.enemyNumbered(who) >= 0 && slices.ContainsFunc(f.events, func(e Event) bool { return e.Kind == EnemyBroken && e.Who == who })
}

// losses reports health changes by original rank, even after a swap.
func (f *Fight) losses(g *Fight) map[Rank]int {
	lost := map[Rank]int{}
	for _, e := range f.Enemies {
		if now := g.targetHealth(e.num); now < e.Health {
			lost[e.At] = e.Health - now
		}
	}
	return lost
}

// TurnPreview is everything the player can predict about ending this turn.
type TurnPreview struct {
	Loses  int     `json:"loses"` // health
	Dies   bool    `json:"dies"`
	Dodges Dodging `json:"dodges"`
	Coming []int   `json:"coming"` // how hard they'd hit on each turn, from this one

	Uncertain bool `json:"uncertain,omitempty"` // it depends on what you'd roll next, so more could happen than this

	NextBar int  `json:"-"` // projected exertion even if the fight ends
	next    *Bar // your exertion once it's your turn again, unless the fight's over
}

// Bar is how much of your exertion you've used, and how much of it you can't.
type Bar struct {
	Used   int `json:"used"`
	Locked int `json:"locked"`

	Winded bool `json:"winded,omitempty"` // you'd lose that turn
}

// Left is how much you can still use. A card that costs that much or more overexerts you.
func (b Bar) Left() int { return max(0, BarSize-b.Locked-b.Used) }

// barNow is where a copy's exertion ended up, if there's going to be another turn.
// There's no bar if you roll dice.
func (f *Fight) barNow() *Bar {
	if f.Outcome != Ongoing || f.RollsDice() {
		return nil
	}
	return &Bar{Used: f.Exertion, Locked: f.Locked, Winded: f.Winded}
}

// PreviewTurn uses one copy so health, dodges and the first attack clock
// reflect the same reactions. The enemies have already chosen their moves.
func (f *Fight) PreviewTurn() TurnPreview { return f.previewTurn(f.Health) }

// A play can itself cost or restore health. Compare the whole sequence
// with the health displayed before the player picked up the card.
func (f *Fight) previewTurn(health int) TurnPreview {
	t := TurnPreview{Coming: f.laterAttacks()}
	if f.Outcome == Ongoing {
		g, events := f.stop(0)
		t.Loses, t.Dies, t.Dodges = max(0, health-g.Health), g.Outcome == Lost, dodgedIn(events)
		t.Uncertain = g.uncertain
		t.next = g.barNow()
		if t.Dies {
			// Show the full amount to block, even past the lethal blow.
			_, events = f.stop(plenty)
		}
		t.Coming[0] = hurtIn(events)
	}
	if t.next != nil {
		t.NextBar = t.next.Used
	} else {
		t.NextBar = max(0, f.Exertion-f.Recovery())
	}
	return t
}

// stop runs the ordinary end-turn command without recording a public log.
func (f *Fight) stop(extraHealth int) (*Fight, []Event) {
	g := f.prediction()
	g.Health += extraHealth
	return g, g.resolve(Command{Kind: EndTurn}, nil)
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

	Uncertain bool         `json:"uncertain,omitempty"` // the outcome depends on a hidden draw
	Turn      *TurnPreview `json:"turn,omitempty"`      // the whole turn, including a forced end
	Next      *Bar         `json:"next,omitempty"`      // your exertion next turn, if you ended your turn then
}

// after describes what remains for the player once the command has resolved.
func (f *Fight) after(g *Fight, events []Event, coming []int) Aftermath {
	// A forced response can depend on a hidden draw (e.g. a held-card
	// shield). Even an already simulated death is speculative in that case.
	if g.uncertain {
		return Aftermath{Uncertain: true}
	}
	after := Aftermath{Dies: g.Outcome == Lost, Steadies: f.Footing().Flat && g.Footing().Fleet}
	if coming != nil {
		after.Loses, after.Next = max(0, f.Health-g.Health), g.barNow()
		// The command already resolved the response. Do not simulate another
		// turn or reuse the damage from passing without playing this card.
		coming[0] = hurtIn(events)
		after.Turn = &TurnPreview{Loses: after.Loses, Dies: after.Dies, Coming: coming, Dodges: dodgedIn(events), NextBar: g.Exertion, next: after.Next}
	} else {
		turn := g.previewTurn(f.Health)
		after.Turn, after.Next = &turn, turn.next
	}
	return after
}

// A partial draw can affect recovery and held-card hooks. Ordinary cards
// that count alike can be forecast exactly without knowing which was on top.
func (f *Fight) previewDraw(n int) {
	f.Draw = publicPile(f.Draw)
	pile := f.Draw
	if n > len(pile) {
		n -= len(pile)
		f.Discard = publicPile(f.Discard)
		pile = f.Discard
	}
	f.uncertain = f.uncertain || f.unknownCards(pile, n)
}

func (f *Fight) unknownCards(pile []Card, n int) bool {
	if n <= 0 || n >= len(pile) {
		return false
	}
	first := pile[0]
	ordinary := f.ordinary(first)
	return slices.ContainsFunc(pile[1:], func(c Card) bool {
		same := c.ID == first.ID && c.Growth == first.Growth && c.Given == first.Given
		return !same && (!ordinary || !f.ordinary(c))
	})
}

// These cards each grant one breath and have no individual end-turn rule.
func (f *Fight) ordinary(c Card) bool {
	k := f.kind(c)
	return (k.yours() || k.Item()) && !c.Bonus(f.Catalog) && !k.Has(Retain) && k.onWait == nil && k.beforeBreath == nil
}

// Dodging is what Fleet Footwork does about everyone who's about to hit you.
type Dodging struct {
	Damage int `json:"damage"` // how much of it you dodge
	Cost   int `json:"cost"`   // in exertion
}

// dodgedIn adds up what you dodged after your turn had ended.
func dodgedIn(events []Event) Dodging {
	var all Dodging
	for _, e := range events {
		all.Damage += e.Incoming.Dodge.Damage
		all.Cost += e.Incoming.Dodge.Cost
	}
	return all
}
