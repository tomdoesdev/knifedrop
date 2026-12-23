// Package bot plays runs by itself, to show what a change to the rules does.
//
// It knows only what a player would. It plans one turn at a time, by trying
// moves with the real rules and judging how things stand afterwards.
package bot

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"knifedrop/sim"
)

// Style limits what a bot does, so its results can be compared with one that
// does everything.
type Style struct {
	Name            string
	NoRummage       bool
	NeverOverexerts bool
	OftenOverexerts bool // fills the bar whenever it can
	Idol            bool // takes the idol when it's offered
	NoTechniques    bool // refuses to learn any
	AnyTechnique    bool // learns one at random
}

var Styles = []Style{
	{Name: "Normal"},
	{Name: "Never rummages", NoRummage: true},
	{Name: "Never overexerts", NeverOverexerts: true},
	{Name: "Often overexerts", OftenOverexerts: true},
	{Name: "Takes the idol", Idol: true},
	{Name: "No techniques", NoTechniques: true},
	{Name: "Random techniques", AnyTechnique: true},
}

const beamWidth = 6 // how many half-finished turns to keep considering

type Bot struct {
	Style Style
	rng   *rand.Rand // for imagining, and never shared with the run
	plan  []step
}

type step struct {
	cmd  sim.Command
	hand []sim.Card // what it expected to be holding when it planned this
}

func New(style Style, seed uint64) *Bot {
	return &Bot{Style: style, rng: rand.New(rand.NewPCG(seed, 2))}
}

// Next picks a command that's allowed now.
func (b *Bot) Next(r *sim.Run) sim.Command {
	if r.Between() {
		return b.camp(r)
	}
	// Plan again if things didn't go as imagined, such as after drawing a card.
	if len(b.plan) == 0 || !slices.EqualFunc(b.plan[0].hand, r.Fight.Hand, sameKind) || r.Check(b.plan[0].cmd) != nil {
		b.plan = b.planTurn(r.Fight, r.Number == r.Fights())
	}
	c := b.plan[0].cmd
	b.plan = b.plan[1:]
	if c.Kind == sim.Rummage {
		b.plan = nil // what it would find wasn't really known
	}
	return c
}

// sameKind is all that matters to a plan. Which Slash you draw doesn't.
func sameKind(a, b sim.Card) bool { return a.ID == b.ID }

// camp eats when a ration wouldn't be wasted, and rests when it's strained. It
// holds out while it's fairly well, because resting is loud.
func (b *Bot) camp(r *sim.Run) sim.Command {
	try := func(k sim.CommandKind) (sim.Command, bool) {
		legal := r.Legal()
		i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == k })
		if i < 0 {
			return sim.Command{}, false
		}
		return legal[i], true
	}
	if c, ok := try(sim.TakeIdol); ok && b.Style.Idol {
		return c
	}
	if len(r.Offer) > 0 {
		return b.learn(r)
	}
	last := r.Number == r.Fights()-1
	hurt := r.Health*5 < r.MaxHealth()*4
	strained := r.Strains() > 1
	// It's resting anyway, or it'll never need the food again.
	if c, ok := try(sim.Eat); ok && (strained || last || hurt && len(r.Added) == r.Strains()) {
		return c
	}
	if c, ok := try(sim.Rest); ok && strained {
		return c
	}
	return sim.Command{Kind: sim.NextFight}
}

// lookFurther is what it's worth to turn down what you found, when there's more in
// your pack to see. It only plans one turn, so it can't work that out for itself.
const lookFurther = 5

type node struct {
	f     *sim.Fight
	plan  []step
	score float64 // if the turn ended here
	ended bool    // the last command won the fight, or overexerted
}

func (b *Bot) planTurn(f *sim.Fight, last bool) []step {
	best := b.bestTurn(f, last)
	if best.ended {
		return best.plan
	}
	return append(best.plan, step{sim.Command{Kind: sim.EndTurn}, best.f.Hand})
}

// bestTurn is a beam search: it builds up a turn one command at a time, keeping
// only the most promising few, and returns the best one it found.
func (b *Bot) bestTurn(f *sim.Fight, last bool) node {
	start := node{f: f.Imagine(b.rng.Uint64())}
	start.score = math.Inf(-1)
	if f.OnShow == 0 { // otherwise it has to choose something first
		start.score = b.endTurn(start.f, last)
	}
	best, beam := start, []node{start}
	for len(beam) > 0 {
		var next []node
		for _, n := range beam {
			for _, m := range b.moves(n, last) {
				if !m.ended {
					next = append(next, m)
				} else if m.score > best.score {
					best = m
				}
			}
		}
		slices.SortStableFunc(next, func(x, y node) int { return cmp.Compare(y.score, x.score) })
		// Playing the same cards in another order usually scores the same.
		next = slices.CompactFunc(next, func(x, y node) bool { return x.score == y.score })
		beam = next[:min(beamWidth, len(next))]
		if len(beam) > 0 && beam[0].score > best.score {
			best = beam[0]
		}
	}
	return best
}

// moves is everything worth doing next. Nothing can happen between rummaging and
// choosing an item, so the two count as one move.
func (b *Bot) moves(n node, last bool) []node {
	var all []node
	for _, c := range b.options(n.f) {
		m := b.after(n, c, last)
		if c.Kind != sim.Rummage {
			all = append(all, m)
			continue
		}
		for _, take := range b.options(m.f) {
			all = append(all, b.after(m, take, last))
		}
	}
	return all
}

func (b *Bot) after(n node, c sim.Command, last bool) node {
	g := n.f.Copy(b.rng.Uint64())
	if _, err := g.Apply(c); err != nil {
		panic(err) // options only lists what's allowed
	}
	m := node{f: g, plan: append(slices.Clone(n.plan), step{c, n.f.Hand})}
	if g.Outcome != sim.Ongoing || g.Round != n.f.Round { // it won, or overexerted
		m.score, m.ended = b.score(g, last), true
	} else if g.OnShow == 0 {
		m.score = b.endTurn(g, last)
		if c.Kind == sim.TakeNothing && g.Passed < len(g.Bag) {
			m.score += lookFurther
		}
	}
	return m
}

// options are the commands worth thinking about, without ending the turn.
func (b *Bot) options(f *sim.Fight) []sim.Command {
	type choice struct {
		kind sim.CommandKind
		card sim.CardID
		at   sim.Square
		on   sim.Slot
		way  sim.Way
		find string
	}
	seen := map[choice]bool{}
	return slices.DeleteFunc(f.Legal(), func(c sim.Command) bool {
		what := choice{kind: c.Kind, at: c.Target, on: c.On, way: c.Way, find: fmt.Sprint(c.Find)}
		switch c.Kind {
		case sim.EndTurn, sim.ClearCard:
			return c.Kind == sim.EndTurn
		case sim.PlayCard:
			what.card = f.Hand[c.Index].ID
			if b.Style.NeverOverexerts && f.WouldOverexert(f.Hand[c.Index], c.Target) {
				return true
			}
		case sim.TakeItem:
			what.card = f.Found()[c.Index].ID
		case sim.Rummage:
			return b.Style.NoRummage
		case sim.UseBelt:
			what.card = f.Belt[c.Index].ID
		case sim.DropItem:
			what.card = c.Item
			if c.Item != sim.Idol {
				return true
			}
		}
		if seen[what] { // two of the same card are the same choice
			return true
		}
		seen[what] = true
		return false
	})
}

// endTurn judges how things would stand at the start of the next turn.
func (b *Bot) endTurn(f *sim.Fight, last bool) float64 {
	g := f.Copy(b.rng.Uint64())
	if _, err := g.Apply(sim.Command{Kind: sim.EndTurn}); err != nil {
		panic(err)
	}
	return b.score(g, last) + b.hopes(g, last)
}

// hopes is how much the best item in your hand would help on a new turn. Without
// it, rummaging would look like a waste, because what you find comes a turn later.
func (b *Bot) hopes(f *sim.Fight, last bool) float64 {
	isItem := func(card sim.Card) bool { return card.Kind().Item() }
	if f.Outcome != sim.Ongoing || !slices.ContainsFunc(f.Hand, isItem) {
		return 0
	}
	now, best := b.score(f, last), 0.0
	for _, c := range b.options(f) {
		if c.Kind != sim.PlayCard || !isItem(f.Hand[c.Index]) {
			continue
		}
		g := f.Copy(0)
		if _, err := g.Apply(c); err != nil {
			panic(err)
		}
		best = max(best, b.score(g, last)-now)
	}
	return best
}

// score says how good a position is, in roughly how much health it's worth.
// These weights are the bot's judgement, not rules of the game.
func (b *Bot) score(f *sim.Fight, last bool) float64 {
	if f.Outcome == sim.Lost {
		return -1000
	}
	s := float64(f.Health)
	if b.Style.OftenOverexerts {
		s += 20 * float64(f.Strains())
	}
	for _, e := range f.Enemies {
		s -= 4 + 0.45*float64(e.Health) + 0.35*float64(f.PlannedDamage(e))
	}
	// Damage that's still to come is worth a little less than damage now.
	s -= 0.9 * toCome(f, sim.You)
	for _, e := range f.Enemies {
		s += 0.35 * min(toCome(f, e.Subject()), float64(e.Health))
		for _, a := range f.Auras(e.Subject()) {
			s += 0.3 * float64(a.Adds(sim.DamageTaken))
		}
	}
	enemies := float64(len(f.Enemies))
	s -= 0.5 * float64(f.Exertion-f.Blocked) * min(1, enemies)
	if f.Winded {
		s -= 3 * enemies
	}
	if f.Nimble {
		s += 2
	}
	for _, card := range f.Discard {
		if card.Kind().Negative() {
			s-- // it'll be back
		}
	}
	left := 0.0
	for _, e := range f.Enemies {
		left += float64(e.Health)
	}
	s += 0.12 * left * float64(len(f.Applied))
	if last {
		return s // there's nothing to save for
	}
	s -= 0.3 * float64(f.Attention)
	for _, card := range slices.Concat(f.Hand, f.Draw, f.Discard) {
		if card.ID == sim.WellRested {
			s += 5 // it'll be just as good in the next fight
		}
	}
	s -= 5 * float64(f.Strains()) // they'll be in the next fight too
	for _, card := range f.Graveyard {
		if card.Kind().Item() {
			s -= 3
		}
	}
	return s
}

// toCome is how much health someone's auras will still cost them.
func toCome(f *sim.Fight, who sim.Subject) float64 {
	n := 0
	for _, a := range f.Auras(who) {
		n += a.DamageATurn() * a.Left
	}
	return float64(n)
}
