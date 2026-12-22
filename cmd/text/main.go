// Command text plays the prototype in the terminal.
//
// Every fight is saved in runs/, in the format the headless runner reads:
//
//	mise run headless runs/<file>
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"knifedrop/headless"
	"knifedrop/sim"
)

const help = `  play 2      play card 2 (add a square to aim it, such as: play 2 a1)
  clear 3 1   clear card 3 (Fumble or Daze) by discarding card 1, or several
  end         end your turn
  piles       see what's in your draw pile, discard pile, and graveyard
  quit        stop playing`

func main() {
	log.SetFlags(0)
	seed := flag.Uint64("seed", rand.Uint64N(1_000_000), "replays the same shuffles and enemy plans")
	flag.Parse()
	if err := run("runs", *seed, os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(dir string, seed uint64, in io.Reader, out io.Writer) error {
	record, err := newRecord(dir, seed)
	if err != nil {
		return err
	}
	defer record.Close()

	// Written out in full, so old recordings survive changes to the starting deck.
	setup := headless.Setup{
		Seed:      seed,
		Health:    sim.StartingHealth,
		MaxHealth: sim.StartingHealth,
		Deck:      sim.StartingDeck,
		Enemies:   []headless.EnemySetup{{ID: sim.Skeleton, At: sim.Square{}}},
	}
	f, err := headless.Start(setup)
	if err != nil {
		return err
	}
	save := json.NewEncoder(record)
	if err := save.Encode(headless.Line{Setup: &setup}); err != nil {
		return err
	}
	fmt.Fprintf(out, "Seed %d, saved to %s\n%s\n", seed, record.Name(), help)
	printFight(out, f)

	input := bufio.NewScanner(in)
	for f.Outcome == sim.Ongoing {
		fmt.Fprint(out, "> ")
		if !input.Scan() {
			fmt.Fprintln(out)
			return input.Err()
		}
		line := strings.TrimSpace(input.Text())
		switch line {
		case "":
			continue
		case "quit":
			return nil
		case "help":
			fmt.Fprintln(out, help)
			continue
		case "piles":
			printPiles(out, f)
			continue
		}
		c, err := parse(line, f)
		if err == nil {
			err = f.Check(c)
		}
		if err != nil {
			fmt.Fprintf(out, "Can't do that: %v. Type help for the commands.\n", err)
			continue
		}
		// Saved first, so if the command crashes the game, it's in the recording.
		if err := save.Encode(headless.Record(f, c)); err != nil {
			return err
		}
		events, err := f.Apply(c)
		if err != nil {
			return err
		}
		printEvents(out, f, events)
		if f.Outcome == sim.Ongoing {
			printFight(out, f)
		}
	}
	return nil
}

// newRecord never reuses a file, or replaying a run could wipe its own recording.
func newRecord(dir string, seed uint64) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	base := fmt.Sprintf("%s-seed-%d", time.Now().Format("2006-01-02-150405"), seed)
	for n := 1; ; n++ {
		name := base + ".jsonl"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.jsonl", base, n)
		}
		file, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if !errors.Is(err, os.ErrExist) {
			return file, err
		}
	}
}

func parse(line string, f *sim.Fight) (sim.Command, error) {
	words := strings.Fields(line)
	switch {
	case words[0] == "end" && len(words) == 1:
		return sim.Command{Kind: sim.EndTurn}, nil
	case words[0] == "play" && (len(words) == 2 || len(words) == 3):
		n, err := strconv.Atoi(words[1])
		if err != nil {
			return sim.Command{}, fmt.Errorf("%q isn't a card number", words[1])
		}
		c := sim.Command{Kind: sim.PlayCard, Index: n - 1}
		if len(words) == 3 {
			err := c.Target.UnmarshalText([]byte(words[2]))
			return c, err
		}
		if n < 1 || n > len(f.Hand) || !f.Hand[n-1].Card().Targeted {
			return c, nil // no target needed, or Apply will explain what's wrong
		}
		if len(f.Enemies) > 1 {
			return c, errors.New("that card needs a target, such as a1")
		}
		c.Target = f.Enemies[0].At
		return c, nil
	case words[0] == "clear" && len(words) >= 2:
		var cards []int
		for _, w := range words[1:] {
			n, err := strconv.Atoi(w)
			if err != nil {
				return sim.Command{}, fmt.Errorf("%q isn't a card number", w)
			}
			cards = append(cards, n-1)
		}
		return sim.Command{Kind: sim.ClearCard, Index: cards[0], Discard: cards[1:]}, nil
	}
	return sim.Command{}, fmt.Errorf("I don't understand %q", line)
}

func printFight(out io.Writer, f *sim.Fight) {
	fmt.Fprintf(out, "\nRound %d   Health %d/%d   Block %d   Draw %d   Discard %d\n",
		f.Round, f.Health, f.MaxHealth, f.Block, len(f.Draw), len(f.Discard))
	full := min(f.Exertion, sim.BarSize)
	fmt.Fprintf(out, "Exertion [%s%s] %d/%d", strings.Repeat("#", full), strings.Repeat(".", sim.BarSize-full), f.Exertion, sim.BarSize)
	if f.Overexertion > 0 {
		fmt.Fprintf(out, "   Overexertion %d", f.Overexertion)
	}
	if f.Winded {
		fmt.Fprint(out, "\nYou're catching your breath. All you can do is end your turn.")
	}
	fmt.Fprint(out, "\n\n")
	for _, e := range f.Enemies {
		plan := fmt.Sprintf("%d damage", f.PlannedDamage(e))
		if e.Next().Daze {
			plan += " and a Daze"
		}
		fmt.Fprintf(out, "  %s  %s, %d health. Next: %s\n", e.At, e.Name(), e.Health, plan)
	}
	fmt.Fprintln(out)
	for i, id := range f.Hand {
		card := id.Card()
		cost, warning := strconv.Itoa(card.Cost), ""
		if card.Play == nil {
			cost = "-"
		} else if f.Exertion+card.Cost >= sim.BarSize {
			warning = "  (overexerts you)"
		}
		fmt.Fprintf(out, "  %d  %-7s %s  %s%s\n", i+1, card.Name, cost, card.Text, warning)
	}
}

func printPiles(out io.Writer, f *sim.Fight) {
	// The draw pile is sorted, so looking at it doesn't give away the order.
	fmt.Fprintf(out, "  Draw:      %s\n  Discard:   %s\n  Graveyard: %s\n",
		names(f.Draw), names(f.Discard), names(f.Graveyard))
}

func names(pile []sim.CardID) string {
	var ns []string
	for _, id := range pile {
		ns = append(ns, id.Card().Name)
	}
	slices.Sort(ns)
	return strings.Join(ns, ", ")
}

func printEvents(out io.Writer, f *sim.Fight, events []sim.Event) {
	for _, e := range events {
		switch e.Kind {
		case sim.TurnStarted:
			// printFight shows the round
		case sim.CardPlayed:
			fmt.Fprintf(out, "You play %s.\n", e.Name)
		case sim.CardCleared:
			fmt.Fprintf(out, "You clear the %s.\n", e.Name)
		case sim.Overexerted:
			fmt.Fprintln(out, "You overexert yourself! Enemies will hit harder for the rest of the fight.")
		case sim.BlockGained:
			fmt.Fprintf(out, "  You gain %d block.\n", e.Amount)
		case sim.EnemyHurt:
			fmt.Fprintf(out, "  The %s takes %d damage.\n", e.Name, e.Amount)
		case sim.EnemyDied:
			fmt.Fprintf(out, "  The %s falls apart.\n", e.Name)
		case sim.PlayerAttacked:
			fmt.Fprintf(out, "The %s attacks: you take %d damage and block %d.\n", e.Name, e.Amount, e.Blocked)
		case sim.CardAdded:
			fmt.Fprintf(out, "  A %s goes into your discard pile.\n", e.Name)
		case sim.Reshuffled:
			fmt.Fprintln(out, "You shuffle your discard pile into your draw pile.")
		case sim.FightEnded:
			if f.Outcome == sim.Won {
				fmt.Fprintf(out, "\nYou won in round %d with %d health left.\n", f.Round, f.Health)
			} else {
				fmt.Fprintf(out, "\nYou died in round %d.\n", f.Round)
			}
		default:
			fmt.Fprintf(out, "(unknown event %+v)\n", e)
		}
	}
}
