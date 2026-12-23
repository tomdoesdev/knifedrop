// Command play is the whole game in a terminal: the row of cards, the fights, and
// everything between. It reads commands from the keyboard or a pipe, so it's also how to try
// something without a screen.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"strings"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

func main() {
	log.SetFlags(0)
	var want headless.StartSetup
	flag.Uint64Var(&want.Seed, "seed", rand.Uint64N(1_000_000), "the same seed is always the same dungeon and the same luck")
	flag.StringVar(&want.Delve, "delve", "", "which dungeon, such as crown, chapel, or forge")
	flag.StringVar((*string)(&want.Adventurer), "as", "", "who to play, such as pip")
	flag.StringVar(&want.Weapon, "weapon", "", "such as hammer")
	flag.StringVar(&want.Offhand, "offhand", "", "such as torch")
	from := flag.String("from", "", "carry on from where a recording or scenario ends")
	again := flag.Bool("continue", false, "carry on with your last run in the terminal")
	dir := flag.String("dir", "runs/terminal", "where to record and save. It's not where the page saves, so they can't replace each other's runs")
	flag.Parse()
	if flag.NArg() > 0 {
		log.Fatalf("%q isn't an option. Commands are typed once it's running, or piped in", flag.Arg(0))
	}
	s, err := start(*dir, want, *from, *again)
	if s != nil && err != nil {
		screen{os.Stdout, player.Look(s.Run)}.draw() // how things stood when it went wrong
	}
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	info, err := os.Stdin.Stat()
	typed := err == nil && info.Mode()&os.ModeCharDevice != 0
	if err := play(s, os.Stdin, os.Stdout, !typed); err != nil {
		log.Fatal(err)
	}
}

func start(dir string, want headless.StartSetup, from string, again bool) (*headless.Session, error) {
	switch {
	case again:
		return headless.Continue(dir)
	case from != "":
		file, err := os.Open(from)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return headless.Replay(dir, from, file)
	}
	return headless.Start(dir, want.Seed, want.Choice)
}

// play reads commands until you quit or the run ends. With echo, it shows each one,
// because nobody saw it being typed.
func play(s *headless.Session, in io.Reader, out io.Writer, echo bool) error {
	fmt.Fprintf(out, "Seed %d, recorded in %s. Type help for what you can do.\n\n", s.Seed, s.File)
	tell(out, s.Opening)
	look := func() screen { return screen{out, player.Look(s.Run)} }
	look().draw()
	input := bufio.NewScanner(in)
	for s.Run.Outcome == sim.Ongoing {
		fmt.Fprint(out, "\n> ")
		if !input.Scan() {
			fmt.Fprintln(out)
			return input.Err()
		}
		text := strings.TrimSpace(input.Text())
		if echo {
			fmt.Fprintln(out, text)
		}
		switch text {
		case "", "look":
			look().draw()
			continue
		case "help":
			fmt.Fprint(out, help)
			continue
		case "deck":
			look().deck()
			continue
		case "piles":
			look().piles()
			continue
		case "quit":
			return nil
		}
		line, err := read(text)
		if err != nil {
			fmt.Fprintf(out, "%v.\n", err)
			continue
		}
		events, err := s.Play(line)
		tell(out, events)
		switch {
		case s.Crashed != nil:
			return s.Crashed
		case err != nil:
			fmt.Fprintf(out, "%v.\n", err)
		default:
			fmt.Fprintln(out)
			look().draw()
		}
	}
	return nil
}

func tell(out io.Writer, events []sim.Event) {
	for _, e := range events {
		fmt.Fprintf(out, "* %s\n", e)
	}
}
