// Package trial plays test fights by itself, with the game's own rules, to see how good a deck is.
//
// It isn't a clever player. It tries every move on a copy of the fight, lets the enemies act, and
// makes whichever move leaves it best off. It can't see what it'll draw. So it's good for
// comparing decks, and it won't find a plan that takes more than a turn.
package trial

import (
	"fmt"
	"math"
	"math/rand/v2"

	"knifedrop/budget"
	"knifedrop/sim"
)

const (
	each  = 60 // how many times to play each fight
	after = 30 // rounds, after which nobody's going to win

)

// Fight is how a deck does against one group of enemies.
type Fight struct {
	Name  string  `json:"name"`
	Lost  float64 `json:"lost"`  // health, on average
	Wins  float64 `json:"wins"`  // in percent, with only the health you start a run with
	Turns float64 `json:"turns"` // on average
}

// Result is how a deck does against all of them.
type Result struct {
	Fight
	Fights []Fight   `json:"fights"`
	lost   []float64 // in every single fight, so 2 decks can be compared
}

// played is one fight.
type played struct {
	lost  int
	turns int
	won   bool
}

// Play tests a deck. The same deck always gets the same result.
func Play(d budget.Deck, fights []budget.Fight, p *budget.Prices) (*Result, error) {
	if err := d.Check(p.Catalog); err != nil {
		return nil, err
	}
	r := &Result{Fight: Fight{Name: "All of them"}}
	for _, group := range fights {
		f := Fight{Name: group.Name}
		for seed := range uint64(each) {
			one := player{p, rand.New(rand.NewPCG(seed, 1))}.play(start(p.Catalog, seed, d, group))
			f.add(one, each)
			r.add(one, each*len(fights))
			r.lost = append(r.lost, float64(one.lost))
		}
		r.Fights = append(r.Fights, f)
	}
	return r, nil
}

func (f *Fight) add(one played, of int) {
	f.Lost += float64(one.lost) / float64(of)
	f.Turns += float64(one.turns) / float64(of)
	if one.won {
		f.Wins += 100 / float64(of)
	}
}

func start(cat *sim.Catalog, seed uint64, d budget.Deck, group budget.Fight) *sim.Fight {
	var enemies []sim.Enemy
	for _, foe := range group.Enemies {
		enemies = append(enemies, cat.NewEnemy(foe.ID, sim.Rank(foe.Rank-1)))
	}
	// Current and maximum health are inputs to card rules. Simulate the
	// real starting pool rather than inferring wins from excess health.
	f, _ := cat.NewFight(seed, sim.Setup{
		Adventurer: d.Adventurer, Class: d.EffectiveClass(cat), Deck: d.Cards, Health: sim.StartingHealth, MaxHealth: sim.StartingHealth,
	}, enemies)
	return f
}

// player chooses moves. It has luck of its own, so it can't find out what the fight's will be.
type player struct {
	prices *budget.Prices
	luck   *rand.Rand
}

func (p player) play(f *sim.Fight) played {
	health := sim.StartingHealth
	for f.Outcome == sim.Ongoing && f.Round <= after {
		if _, err := f.Apply(p.choose(f)); err != nil {
			panic(fmt.Sprintf("the rules said a move was allowed, and then that it wasn't: %v", err))
		}
	}
	lost := health - f.Health
	return played{lost, f.Round, f.Outcome == sim.Won}
}

func (p player) choose(f *sim.Fight) sim.Command {
	best, most := sim.Command{Kind: sim.EndTurn}, math.Inf(-1)
	for _, c := range f.Legal() {
		if c.Kind == sim.Redraw { // it ends its turn after each move it tries, so it can't tell what a redraw is worth
			continue
		}
		if worth := p.try(f, c); worth > most {
			best, most = c, worth
		}
	}
	return best
}

// try makes a move on a copy, and then lets the enemies act.
func (p player) try(f *sim.Fight, c sim.Command) float64 {
	g := f.Copy(p.luck.Uint64())
	p.luck.Shuffle(len(g.Draw), func(i, j int) { g.Draw[i], g.Draw[j] = g.Draw[j], g.Draw[i] })
	if _, err := g.Apply(c); err != nil {
		return math.Inf(-1)
	}
	if g.Outcome == sim.Ongoing && g.Round == f.Round {
		_, _ = g.Apply(sim.Command{Kind: sim.EndTurn}) // it's always allowed when there's nothing to discard
	}
	return p.worth(g)
}

// These are how much the player cares about each thing, next to 1 of its own health.
const (
	winning     = 1000.0
	theirHealth = .8
	oneFewer    = 4.0 // enemies
	usedUp      = .3  // each exertion it won't have next turn
	locked      = 2.0 // each exertion that's locked
	notPriced   = 1.0 // an aura that has no price yet
	mostTurns   = 3   // that it expects an aura to matter for
)

// worth is how good things look, once the enemies have acted.
func (p player) worth(f *sim.Fight) float64 {
	n := float64(f.Health) - usedUp*float64(f.Exertion) - locked*float64(f.Locked)
	switch f.Outcome {
	case sim.Won:
		return winning + n
	case sim.Lost:
		return -winning
	}
	n += p.auras(f, sim.You)
	for _, e := range f.Enemies {
		n -= theirHealth*float64(e.Health) + oneFewer + p.auras(f, e.Subject())
	}
	for _, placed := range f.Placed {
		n += theirHealth * p.prices.Score(placed.Card).Points
	}
	return n
}

// auras is what someone's are worth to them, using the same prices as the cards.
func (p player) auras(f *sim.Fight, who sim.Subject) float64 {
	total := 0.0
	for _, a := range f.Auras(who) {
		points, ok := p.prices.Aura(a.ID)
		if !ok {
			points = notPriced
		}
		points *= theirHealth * float64(max(1, a.Stacks)*max(1, min(a.Left, mostTurns)))
		if a.ID.Kind(f.Catalog).Sign(1, sim.Term{}).Good {
			total += points
		} else {
			total -= points
		}
	}
	return total
}

// Difference is how much less health one deck loses than another.
type Difference struct {
	Saves float64 `json:"saves"` // in each fight, on average. It's negative if it loses more
	Sure  bool    `json:"sure"`  // it isn't only luck
}

const (
	surely   = 2.0 // standard errors
	noticing = .5  // health. Nobody would notice less
)

// Against compares 2 decks fight by fight, because the same shuffles make it a fairer test.
func (r *Result) Against(other *Result) Difference {
	n := float64(len(r.lost))
	sum, squares := 0.0, 0.0
	for i, lost := range r.lost {
		saved := other.lost[i] - lost
		sum += saved
		squares += saved * saved
	}
	mean := sum / n
	luck := math.Sqrt(max(0, squares/n-mean*mean) / n)
	return Difference{mean, math.Abs(mean) >= noticing && math.Abs(mean) > surely*luck}
}
