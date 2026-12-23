package bot

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"

	"knifedrop/headless"
	"knifedrop/sim"
)

const mostFights = 10 // in any run it plays

// Tally adds up what happened over many runs.
type Tally struct {
	Runs, Won, Hunted int
	Health            int // at the end, if you won
	WonFights         int
	Fights, Rounds    int
	Attention         int // at the end
	Strains           int // at the end
	Exhaustion        int // at the end
	Rests             int // with or without a ration
	Rations           int // eaten
	Learned           int // techniques
	Taken             int // items from the satchel
	Overexerted       int
	Quick             [6]int              // turns that used each quick action
	DiedIn            [mostFights + 1]int // by fight, from 1
}

func (t *Tally) add(o Tally) {
	t.Runs += o.Runs
	t.Won += o.Won
	t.Health += o.Health
	t.Hunted += o.Hunted
	t.WonFights += o.WonFights
	t.Fights += o.Fights
	t.Rounds += o.Rounds
	t.Attention += o.Attention
	t.Strains += o.Strains
	t.Rests += o.Rests
	t.Exhaustion += o.Exhaustion
	t.Rations += o.Rations
	t.Learned += o.Learned
	t.Taken += o.Taken
	t.Overexerted += o.Overexerted
	for i := range o.Quick {
		t.Quick[i] += o.Quick[i]
	}
	for i := range o.DiedIn {
		t.DiedIn[i] += o.DiedIn[i]
	}
}

// Quick actions, in the order the report lists them.
const (
	itemCard = iota
	belt
	ability
	rummage
	drop
	none
)

var quickNames = []string{itemCard: "Item card", belt: "Belt", ability: "Ability", rummage: "Rummage", drop: "Drop", none: "None"}

// Play plays one run to the end.
func Play(setup headless.RunSetup, style Style) (Tally, error) {
	r, _, err := headless.StartRun(setup)
	if err != nil {
		return Tally{}, err
	}
	b, t := New(style, setup.Seed), Tally{Runs: 1}
	quick := none // this turn's
	for commands := 0; r.Outcome == sim.Ongoing; commands++ {
		if commands > 20_000 {
			return t, fmt.Errorf("seed %d never ends", setup.Seed)
		}
		c, between := b.Next(r), r.Between()
		var card sim.Card
		if c.Kind == sim.PlayCard {
			card = r.Fight.Hand[c.Index]
		}
		events, err := r.Apply(c)
		if err != nil {
			return t, fmt.Errorf("seed %d: %w", setup.Seed, err)
		}
		switch c.Kind {
		case sim.PlayCard:
			if card.Kind().Item() {
				quick = itemCard
			}
		case sim.UseBelt:
			quick = belt
		case sim.UseAbility:
			quick = ability
		case sim.Rummage:
			quick = rummage
		case sim.DropItem:
			quick = drop
		case sim.TakeItem:
			t.Taken++
		case sim.Learn:
			t.Learned++
		case sim.Rest:
			t.Rests++
		case sim.Eat:
			t.Rests++
			t.Rations++
		}
		for _, e := range events {
			switch e.Kind {
			case sim.Overexerted:
				t.Overexerted++
			case sim.TurnStarted, sim.FightEnded:
				if !between { // that turn is over
					t.Quick[quick]++
				}
				quick = none
			}
			if e.Kind == sim.FightEnded {
				t.Fights++
				t.Rounds += e.Amount
				if e.Name == string(sim.Won) {
					t.WonFights++
				}
			}
		}
	}
	t.Attention, t.Strains, t.Exhaustion = r.Attention, r.Strains(), r.Exhaustion()
	switch {
	case r.Outcome == sim.Won:
		t.Won, t.Health = 1, r.Health
	case r.Attention >= sim.HuntAt:
		t.Hunted = 1
		fallthrough
	default:
		t.DiedIn[r.Number]++
	}
	return t, nil
}

// Build is a choice of adventurer and gear.
type Build struct {
	Name   string
	choice headless.Choice
	knows  sim.CardID // a technique they've learned already
}

func Builds() []Build {
	var builds []Build
	for _, a := range sim.Adventurers() {
		for _, w := range sim.Weapons() {
			for _, o := range sim.Offhands() {
				builds = append(builds, Build{
					fmt.Sprintf("%s, %s, %s", a.Name, strings.ToLower(w.Name), strings.ToLower(o.Name)),
					headless.Choice{Adventurer: a.ID, Weapon: w.ID, Offhand: o.ID}, "",
				})
			}
		}
	}
	return builds
}

// setup starts a run with what they know in place of a plain card.
func (b Build) setup(seed uint64) (headless.RunSetup, error) {
	s, err := b.choice.Setup(seed)
	class := b.choice.Adventurer.Kind().Class.Kind()
	for _, g := range s.Gear {
		kind, _ := sim.FindGear(g.ID)
		if !slices.Contains(class.Techniques(kind.Type), b.knows) {
			continue
		}
		plain := slices.IndexFunc(g.Cards, func(id sim.CardID) bool {
			return id != kind.Signature && !id.Kind().Negative() && slices.Contains(kind.Cards, id)
		})
		g.Cards[plain] = b.knows
	}
	return s, err
}

// Results has a tally for each build, then each style.
type Results [][]Tally

// PlayAll plays the same seeds with every build and style, so the differences
// between them aren't down to luck with the shuffles.
func PlayAll(builds []Build, styles []Style, runs int, seed uint64) (Results, error) {
	// Planning makes lots of tiny, short-lived copies. Collecting them less often
	// is several times faster, and still only takes a few hundred megabytes.
	defer debug.SetGCPercent(debug.SetGCPercent(1500))
	results := make(Results, len(builds))
	for i := range results {
		results[i] = make([]Tally, len(styles))
	}
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		first error
	)
	type job struct {
		build, style int
		seed         uint64
	}
	jobs := make(chan job)
	for range max(1, runtime.NumCPU()-1) { // leaving one for everything else
		wg.Go(func() {
			for j := range jobs {
				setup, err := builds[j.build].setup(j.seed)
				var t Tally
				if err == nil {
					t, err = Play(setup, styles[j.style])
				}
				mu.Lock()
				results[j.build][j.style].add(t)
				if first == nil {
					first = err
				}
				mu.Unlock()
			}
		})
	}
	for n := range runs {
		for b := range builds {
			for s := range styles {
				jobs <- job{b, s, seed + uint64(n)}
			}
		}
	}
	close(jobs)
	wg.Wait()
	return results, first
}
