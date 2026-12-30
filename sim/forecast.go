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
	Loses  int   `json:"loses"` // health
	Dies   bool  `json:"dies"`
	Coming []int `json:"coming"` // how hard they'd hit on each turn, from this one

	Uncertain bool `json:"uncertain,omitempty"` // it depends on what you'd roll next, so more could happen than this
}

// PreviewTurn uses one copy so health and the first attack clock
// reflect the same reactions. The enemies have already chosen their moves.
func (f *Fight) PreviewTurn() TurnPreview { return f.previewTurn(f.Health) }

// A play can itself cost or restore health. Compare the whole sequence
// with the health displayed before the player picked up the card.
func (f *Fight) previewTurn(health int) TurnPreview {
	t := TurnPreview{Coming: f.laterAttacks()}
	if f.Outcome == Ongoing {
		g, events := f.stop(0)
		t.Loses, t.Dies = max(0, health-g.Health), g.Outcome == Lost
		t.Uncertain = g.uncertain
		if t.Dies {
			// Show the full amount to block, even past the lethal blow.
			_, events = f.stop(plenty)
		}
		t.Coming[0] = hurtIn(events)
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
	Loses int  `json:"loses"` // health, if it ends your turn
	Dies  bool `json:"dies"`  // you would, and not them

	Uncertain bool         `json:"uncertain,omitempty"` // the outcome depends on a hidden draw
	Turn      *TurnPreview `json:"turn,omitempty"`      // the whole turn, including a forced end
}

// after describes what remains for the player once the command has resolved.
func (f *Fight) after(g *Fight, events []Event, coming []int) Aftermath {
	// A forced response can depend on a hidden draw (e.g. a held-card
	// shield). Even an already simulated death is speculative in that case.
	if g.uncertain {
		return Aftermath{Uncertain: true}
	}
	after := Aftermath{Dies: g.Outcome == Lost}
	if coming != nil {
		after.Loses = max(0, f.Health-g.Health)
		// The command already resolved the response. Do not simulate another
		// turn or reuse the damage from passing without playing this card.
		coming[0] = hurtIn(events)
		after.Turn = &TurnPreview{Loses: after.Loses, Dies: after.Dies, Coming: coming}
	} else {
		turn := g.previewTurn(f.Health)
		after.Turn = &turn
	}
	return after
}

// A partial draw can affect how many cards you leave, and held-card hooks. Ordinary cards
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

// These cards each count once as your turn ends, and have no rule of their own then.
func (f *Fight) ordinary(c Card) bool {
	k := f.kind(c)
	return (k.yours() || k.Item()) && !c.Bonus(f.Catalog) && !k.Has(Retain) && k.onWait == nil
}
