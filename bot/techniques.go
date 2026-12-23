package bot

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"knifedrop/sim"
)

// CompareTechniques plays the same runs with each technique already learned, and
// no others, so its win rate isn't down to who was offered it, or when.
func CompareTechniques(out io.Writer, runs int, seed uint64) error {
	type row struct {
		who, gear, knows string
	}
	var (
		rows   []row
		builds []Build // two for each row, with each thing you could hold in your other hand
	)
	for _, a := range sim.Adventurers() {
		for _, slot := range [][]sim.GearKind{sim.Weapons(), sim.Offhands()} {
			for _, g := range slot {
				techniques := a.Class.Kind().Techniques(g.Type)
				for _, knows := range append([]sim.CardID{""}, techniques...) {
					name := "nothing yet"
					if knows != "" {
						name = knows.Kind().Name
					}
					rows = append(rows, row{a.Name, strings.ToLower(g.Name), name})
					for _, b := range Builds() {
						if b.choice.Adventurer == a.ID && (b.choice.Weapon == g.ID || b.choice.Offhand == g.ID) {
							b.knows = knows
							builds = append(builds, b)
						}
					}
				}
			}
		}
	}
	results, err := PlayAll(builds, []Style{{NoTechniques: true}}, runs, seed)
	if err != nil {
		return err
	}
	each := len(builds) / len(rows)
	fmt.Fprintf(out, "\nTECHNIQUES, each learned before the run, with no others. Give or take %.0f%%.\n\n", margin(runs*each))
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "\t\t\tCleared\tHealth left")
	for i, r := range rows {
		var t Tally
		for _, styles := range results[i*each : (i+1)*each] {
			t.add(styles[0])
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%.0f\n", r.who, r.gear, r.knows, percent(t.Won, t.Runs), float64(t.Health)/float64(max(t.Won, 1)))
	}
	return w.Flush()
}
