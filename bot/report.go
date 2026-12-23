package bot

import (
	"fmt"
	"io"
	"math"
	"strings"
	"text/tabwriter"

	"knifedrop/sim"
)

// Print writes the report.
func (r Results) Print(out io.Writer, builds []Build, styles []Style) {
	runs := r[0][0].Runs
	totals := make([]Tally, len(styles))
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
	for _, s := range styles {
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
		"Rests", "Rations eaten", "Techniques learned", "Attention at the end", "Strain at the end", "Exhaustion at the end"},
		func(_ string, styles []Tally) []string {
			t := styles[0]
			return []string{each(t.Rounds, t.Fights), each(t.Taken, t.Fights), each(t.Overexerted, t.Fights),
				each(t.Rests, t.Runs), each(t.Rations, t.Runs), each(t.Learned, t.Runs), each(t.Attention, t.Runs), each(t.Strains, t.Runs), each(t.Exhaustion, t.Runs)}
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
	var fights []string
	for _, e := range sim.Encounters() {
		fights = append(fights, e.Name)
	}
	table("WHERE RUNS END, playing normally", append(fights, "Cleared", "Full attention"),
		func(_ string, styles []Tally) []string {
			t := styles[0]
			var cells []string
			for _, n := range t.DiedIn[1 : len(fights)+1] {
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
