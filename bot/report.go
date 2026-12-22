package bot

import (
	"fmt"
	"io"
	"math"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"text/tabwriter"

	"knifedrop/headless"
	"knifedrop/sim"
)

// Quick actions, in the order the report lists them.
var quickNames = []string{"Item card", "Belt", "Ability", "Rummage", "Drop", "None"}

// Tally adds up what happened over many runs.
type Tally struct {
	Runs, Won, Hunted int
	WonFights         int
	Fights, Rounds    int
	Attention         int // at the end
	Fatigue           int // at the end
	Rations           int // eaten
	Taken             int // items from the satchel
	Overexerted       int
	Quick             [6]int // turns that used each of quickNames
	DiedIn            [6]int // by fight, from 1
}

func (t *Tally) add(o Tally) {
	t.Runs += o.Runs
	t.Won += o.Won
	t.Hunted += o.Hunted
	t.WonFights += o.WonFights
	t.Fights += o.Fights
	t.Rounds += o.Rounds
	t.Attention += o.Attention
	t.Fatigue += o.Fatigue
	t.Rations += o.Rations
	t.Taken += o.Taken
	t.Overexerted += o.Overexerted
	for i := range o.Quick {
		t.Quick[i] += o.Quick[i]
		t.DiedIn[i] += o.DiedIn[i]
	}
}

// Play plays one run to the end.
func Play(setup headless.RunSetup, style Style) (Tally, error) {
	r, _, err := headless.StartRun(setup)
	if err != nil {
		return Tally{}, err
	}
	b, t := New(style, setup.Seed), Tally{Runs: 1}
	quick := len(quickNames) - 1 // this turn's, which starts as none
	for commands := 0; r.Outcome == sim.Ongoing; commands++ {
		if commands > 20_000 {
			return t, fmt.Errorf("seed %d never ends", setup.Seed)
		}
		c, between := b.Next(r), r.Between()
		var card sim.CardID
		if c.Kind == sim.PlayCard {
			card = r.Fight.Hand[c.Index]
		}
		events, err := r.Apply(c)
		if err != nil {
			return t, fmt.Errorf("seed %d: %w", setup.Seed, err)
		}
		switch c.Kind {
		case sim.PlayCard:
			if card.Card().Item() {
				quick = 0
			}
		case sim.UseBelt:
			quick = 1
		case sim.UseAbility:
			quick = 2
		case sim.Rummage:
			quick = 3
		case sim.DropItem:
			quick = 4
		case sim.TakeItem:
			t.Taken++
		case sim.EatToHeal, sim.EatForFatigue:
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
				quick = len(quickNames) - 1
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
	t.Attention, t.Fatigue = r.Attention, r.Fatigue
	switch {
	case r.Outcome == sim.Won:
		t.Won = 1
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
}

func Builds() []Build {
	var builds []Build
	for _, a := range sim.Adventurers {
		for _, w := range sim.Weapons {
			for _, o := range sim.Offhands {
				builds = append(builds, Build{
					fmt.Sprintf("%s, %s, %s", a.Name, strings.ToLower(w.Name), strings.ToLower(o.Name)),
					headless.Choice{Adventurer: a.ID, Weapon: w.ID, Offhand: o.ID},
				})
			}
		}
	}
	return builds
}

// Results has a tally for each build, then each style.
type Results [][]Tally

// PlayAll plays the same seeds with every build and style, so the differences
// between them aren't down to luck with the shuffles.
func PlayAll(builds []Build, runs int, seed uint64) (Results, error) {
	// Planning makes lots of tiny, short-lived copies. Collecting them less often
	// is several times faster, and still only takes a few hundred megabytes.
	defer debug.SetGCPercent(debug.SetGCPercent(1500))
	results := make(Results, len(builds))
	for i := range results {
		results[i] = make([]Tally, len(Styles))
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
				setup, err := builds[j.build].choice.Setup(j.seed)
				var t Tally
				if err == nil {
					t, err = Play(setup, Styles[j.style])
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
			for s := range Styles {
				jobs <- job{b, s, seed + uint64(n)}
			}
		}
	}
	close(jobs)
	wg.Wait()
	return results, first
}

// Print writes the report.
func (r Results) Print(out io.Writer, builds []Build) {
	runs := r[0][0].Runs
	totals := make([]Tally, len(Styles))
	for _, styles := range r {
		for s, t := range styles {
			totals[s].add(t)
		}
	}
	table := func(title string, header []string, row func(name string, styles []Tally) []string) {
		fmt.Fprintf(out, "\n%s\n\n", title)
		w := tabwriter.NewWriter(out, 0, 0, 2, ' ', tabwriter.AlignRight)
		fmt.Fprintf(w, "%s\t%s\t\n", "", strings.Join(header, "\t"))
		for b, styles := range r {
			fmt.Fprintf(w, "%s\t%s\t\n", builds[b].Name, strings.Join(row(builds[b].Name, styles), "\t"))
		}
		fmt.Fprintf(w, "%s\t%s\t\n", "All", strings.Join(row("All", totals), "\t"))
		w.Flush()
	}

	var names []string
	for _, s := range Styles {
		names = append(names, s.Name)
	}
	// Half the width of a 95% range, for a win rate near the middle.
	table(fmt.Sprintf("RUNS CLEARED, out of %d each. Give or take %.0f%% for one build, or %.0f%% for all of them.",
		runs, margin(runs), margin(totals[0].Runs)), names,
		func(_ string, styles []Tally) []string {
			var cells []string
			for _, t := range styles {
				cells = append(cells, percent(t.Won, t.Runs))
			}
			return cells
		})
	table("HOW IT WENT, playing normally", []string{"Rounds a fight", "Items taken a fight", "Overexerted a fight",
		"Rations eaten", "Attention at the end", "Fatigue at the end"},
		func(_ string, styles []Tally) []string {
			t := styles[0]
			return []string{each(t.Rounds, t.Fights), each(t.Taken, t.Fights), each(t.Overexerted, t.Fights),
				each(t.Rations, t.Runs), each(t.Attention, t.Runs), each(t.Fatigue, t.Runs)}
		})
	table("QUICK ACTIONS, by share of turns, playing normally", quickNames,
		func(_ string, styles []Tally) []string {
			t, turns := styles[0], 0
			for _, n := range t.Quick {
				turns += n
			}
			var cells []string
			for _, n := range t.Quick {
				cells = append(cells, percent(n, turns))
			}
			return cells
		})
	table("WHERE RUNS END, playing normally", []string{"Fight 1", "Fight 2", "Fight 3", "Fight 4", "Fight 5", "Cleared", "Full attention"},
		func(_ string, styles []Tally) []string {
			t := styles[0]
			var cells []string
			for _, n := range t.DiedIn[1:] {
				cells = append(cells, percent(n, t.Runs))
			}
			return append(cells, percent(t.Won, t.Runs), percent(t.Hunted, t.Runs))
		})
}

func margin(n int) float64 { return 100 * 1.96 * math.Sqrt(.25/float64(n)) }

func percent(n, of int) string {
	if of == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(n)/float64(of))
}

func each(n, of int) string {
	if of == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f", float64(n)/float64(of))
}
