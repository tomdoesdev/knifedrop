// Command text plays the prototype in the terminal.
//
// Every fight is saved in runs/, in the format the headless runner reads:
//
//	mise run headless runs/<file>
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
	"slices"
	"strconv"
	"strings"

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
	setup, err := headless.Choice{Fight: len(sim.Encounters) + 1, Adventurer: sim.Adventurers[0].ID, Weapon: "rusty_sword", Offhand: "shield"}.Setup(seed)
	if err != nil {
		return err
	}
	setup.Adventurer, setup.Satchel, setup.Belt, setup.Baggage = "", nil, nil, nil // these need the web page
	session, err := headless.NewSession(dir, setup)
	if err != nil {
		return err
	}
	defer session.Close()
	f := session.Run.Fight
	fmt.Fprintf(out, "Seed %d, saved to %s\n%s\n", seed, session.File, help)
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
		var events []sim.Event
		if err == nil {
			events, err = session.Do(c)
		}
		if err != nil {
			fmt.Fprintf(out, "Can't do that: %v. Type help for the commands.\n", err)
			continue
		}
		for _, e := range events {
			fmt.Fprintln(out, e)
		}
		if f.Outcome == sim.Ongoing {
			printFight(out, f)
		}
	}
	return nil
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
		if n < 1 || n > len(f.Hand) || !f.Hand[n-1].Kind().Targeted {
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
		f.Round, f.Health, f.MaxHealth(), f.Block, len(f.Draw), len(f.Discard))
	full := min(f.Exertion, sim.BarSize)
	fmt.Fprintf(out, "Exertion [%s%s] %d/%d", strings.Repeat("#", full), strings.Repeat(".", sim.BarSize-full), f.Exertion, sim.BarSize)
	if f.Overexertion() > 0 {
		fmt.Fprintf(out, "   Overexertion %d", f.Overexertion())
	}
	if f.Winded {
		fmt.Fprint(out, "\nYou're catching your breath. All you can do is end your turn.")
	}
	fmt.Fprint(out, "\n\n")
	for _, e := range f.Enemies {
		fmt.Fprintf(out, "  %s  %s, %d health. Next: %s\n", e.At, e.Name(), e.Health, f.Plan(e))
	}
	fmt.Fprintln(out)
	for i, held := range f.Hand {
		card := held.Kind()
		cost, warning := strconv.Itoa(card.Cost), ""
		if card.Play == nil {
			cost = "-"
		} else if f.WouldOverexert(held, sim.Square{}) {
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

func names(pile []sim.Card) string {
	var ns []string
	for _, card := range pile {
		ns = append(ns, card.Kind().Name)
	}
	slices.Sort(ns)
	return strings.Join(ns, ", ")
}
