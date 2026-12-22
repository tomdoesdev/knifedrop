// Command text plays the prototype in the terminal.
//
// Everything you type is saved in runs/, so a fight can be replayed:
//
//	mise run play -- -seed 42 < runs/<file>
package main

import (
	"bufio"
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

	"knifedrop/sim"
)

const help = `  play 2      play card 2 (add a square to aim it, such as: play 2 a1)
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

	enemies := []sim.Enemy{sim.NewEnemy(sim.Skeleton, sim.Square{})}
	f, events := sim.NewFight(seed, sim.StartingDeck, sim.StartingHealth, sim.StartingHealth, enemies)
	fmt.Fprintf(out, "Seed %d, saved to %s\n%s\n", seed, record.Name(), help)
	printEvents(out, f, events)
	printFight(out, f)

	input := bufio.NewScanner(in)
	for f.Outcome == sim.Ongoing {
		fmt.Fprint(out, "> ")
		if !input.Scan() {
			fmt.Fprintln(out)
			return input.Err()
		}
		line := strings.TrimSpace(input.Text())
		if _, err := fmt.Fprintln(record, line); err != nil {
			return err
		}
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
			events, err = f.Apply(c)
		}
		if err != nil {
			fmt.Fprintf(out, "Can't do that: %v. Type help for the commands.\n", err)
			continue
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
		name := base + ".txt"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.txt", base, n)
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
			c.Target, err = parseSquare(words[2])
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
	}
	return sim.Command{}, fmt.Errorf("I don't understand %q", line)
}

// Columns are letters and rows are numbers, with row 1 at the front.
func parseSquare(s string) (sim.Square, error) {
	if len(s) != 2 || s[0] < 'a' || s[0] > 'c' || s[1] < '1' || s[1] > '3' {
		return sim.Square{}, fmt.Errorf("%q isn't a square, such as a1", s)
	}
	return sim.Square{Col: int(s[0] - 'a'), Row: int(s[1] - '1')}, nil
}

func squareName(s sim.Square) string { return fmt.Sprintf("%c%d", 'a'+s.Col, s.Row+1) }

func printFight(out io.Writer, f *sim.Fight) {
	fmt.Fprintf(out, "\nRound %d   Health %d/%d   Block %d   Draw %d   Discard %d\n\n",
		f.Round, f.Health, f.MaxHealth, f.Block, len(f.Draw), len(f.Discard))
	for _, e := range f.Enemies {
		plan := fmt.Sprintf("%d damage", e.Next().Damage)
		if e.Next().Daze {
			plan += " and a Daze"
		}
		fmt.Fprintf(out, "  %s  %s, %d health. Next: %s\n", squareName(e.At), e.Name(), e.Health, plan)
	}
	fmt.Fprintln(out)
	for i, id := range f.Hand {
		fmt.Fprintf(out, "  %d  %-7s %s\n", i+1, id.Card().Name, id.Card().Text)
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
