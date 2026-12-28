// Command budget adds up what every card does, and compares it with what it costs. prices.lua
// says what everything's worth. Name some cards to see how their points add up.
package main

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"knifedrop/budget"
	"knifedrop/session"
	"knifedrop/sim"
)

func main() {
	log.SetFlags(0)
	from := flag.String("prices", budget.File, "the file that says what everything's worth")
	flag.Parse()
	cat, err := session.LoadContent()
	if err != nil {
		log.Fatal(err)
	}
	p, err := budget.Read(cat, os.DirFS(filepath.Dir(*from)), filepath.Base(*from))
	if err != nil {
		log.Fatal(err)
	}
	if flag.NArg() == 0 {
		report(os.Stdout, p)
		return
	}
	for _, name := range flag.Args() {
		id := sim.CardID(name)
		if !id.Known(cat) || !budget.Counts(id.Kind(cat)) {
			log.Fatalf("there's no card of yours called %q. Use its id, such as flurry_of_blows", name)
		}
		explain(os.Stdout, p.Score(id), p.EachHit)
	}
}

// verdicts is the order they're shown in, with the ones to look at first.
var verdicts = []budget.Verdict{budget.Weak, budget.Strong, budget.Fine, budget.OnPurpose, budget.Unknown}

// report is every card, with the ones to look at first.
func report(to io.Writer, p *budget.Prices) {
	fmt.Fprintf(to, "Each exertion buys %g points. 1 point is 1 damage to 1 enemy.\n", p.EachExertion)
	groups := map[budget.Verdict][]budget.Score{}
	for _, s := range p.ScoreAll() {
		groups[s.Verdict] = append(groups[s.Verdict], s)
	}
	for _, v := range verdicts {
		if len(groups[v]) > 0 {
			table(to, v, groups[v])
		}
	}
	fmt.Fprintln(to, "\nTo see how a card's points add up, run: mise run budget -- flurry_of_blows")
}

func table(to io.Writer, v budget.Verdict, all []budget.Score) {
	slices.SortStableFunc(all, func(a, b budget.Score) int { return cmp.Compare(a.Percent(a.Points), b.Percent(b.Points)) })
	fmt.Fprintf(to, "\n%s (%d)\n", v, len(all))
	fmt.Fprintf(to, "  %-18s %4s %7s %7s %6s %10s\n", "Card", "Cost", "Points", "Budget", "Score", "With gear")
	for _, s := range all {
		row := fmt.Sprintf("  %-18s %4d %7.1f %7.1f %6s %10s   %s", s.Card.Name, s.Card.Cost, s.Points, s.Budget, shown(s), shownGeared(s), s.Note())
		fmt.Fprintln(to, strings.TrimRight(row, " "))
	}
}

func shown(s budget.Score) string {
	if len(s.Missing) > 0 {
		return "?"
	}
	return fmt.Sprintf("%.0f%%", s.Percent(s.Points))
}

func shownGeared(s budget.Score) string {
	if s.Hits == 0 || len(s.Missing) > 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", s.Percent(s.Geared))
}

// explain is how one card's points add up.
func explain(to io.Writer, s budget.Score, eachHit float64) {
	fmt.Fprintf(to, "%s, cost %d: %s\n", s.Card.Name, s.Card.Cost, s.Verdict)
	for _, part := range s.Parts {
		fmt.Fprintf(to, "  %6.1f  %s\n", part.Points, part.Says)
	}
	fmt.Fprintf(to, "  %6.1f  in all, on a budget of %.1f (%s)\n", s.Points, s.Budget, shown(s))
	if s.Hits > 0 {
		fmt.Fprintf(to, "  %6.1f  with gear that adds %g to each hit (%s)\n", s.Geared, eachHit, shownGeared(s))
	}
	if note := s.Note(); note != "" {
		fmt.Fprintf(to, "  %6s  %s\n", "", note)
	}
	fmt.Fprintln(to)
}
