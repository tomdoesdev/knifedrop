// Command play is the whole game in a terminal: the board, the fights, and
// everything between. It reads commands from the keyboard or a pipe, so it's also how to try
// something without a screen.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"strings"

	"knifedrop/headless"
	"knifedrop/session"
	"knifedrop/sim"
)

func main() {
	log.SetFlags(0)
	var want headless.StartSetup
	flag.Uint64Var(&want.Seed, "seed", rand.Uint64N(1_000_000), "the same seed is always the same dungeon and the same luck")
	flag.StringVar(&want.Delve, "delve", "", "which dungeon, such as crown, chapel, or forge")
	flag.StringVar((*string)(&want.Adventurer), "as", "", "who to play, such as pip")
	from := flag.String("from", "", "carry on from where a recording or scenario ends")
	again := flag.Bool("continue", false, "carry on with your last run in the terminal")
	with := flag.String("with", "", "a folder of Lua to add, to try something that isn't in the game, such as prototypes/dice")
	dir := flag.String("dir", "runs/terminal", "where to record and save. It's not where the real game saves, so they can't replace each other's runs")
	flag.Parse()
	if flag.NArg() > 0 {
		log.Fatalf("%q isn't an option. Commands are typed once it's running, or piped in", flag.Arg(0))
	}
	catalog, err := contentFor(*from, *with)
	if err != nil {
		log.Fatal(err)
	}
	s, err := start(catalog, *dir, want, *from, *again)
	if s != nil && err != nil {
		look(s, os.Stdout).draw() // how things stood when it went wrong
	}
	if err != nil {
		log.Fatal(err)
	}
	info, err := os.Stdin.Stat()
	typed := err == nil && info.Mode()&os.ModeCharDevice != 0
	err = play(s, os.Stdin, os.Stdout, !typed)
	if err := errors.Join(err, finish(s)); err != nil {
		log.Fatal(err)
	}
}

func contentFor(from, with string) (*sim.Catalog, error) {
	if with != "" {
		return session.LoadContentWith(with)
	}
	return session.LoadContentFor(from)
}

// Piped input has no confirmation dialog. Preserve a separate checkpoint
// on conflict and return a failure so callers know Continue was unchanged.
func finish(s *session.Session) error {
	retry := s.RetrySave()
	if retry != nil && s.CanSaveCopy() {
		if dir, copyErr := s.SaveCopy(); copyErr == nil {
			log.Printf("To resume the separate copy, use -continue -dir %q", dir)
		} else {
			retry = errors.Join(retry, copyErr)
		}
	}
	return errors.Join(retry, s.Close())
}

func start(catalog *sim.Catalog, dir string, want headless.StartSetup, from string, again bool) (*session.Session, error) {
	switch {
	case again:
		return session.Continue(catalog, dir)
	case from != "":
		b, err := os.ReadFile(from)
		if err != nil {
			return nil, err
		}
		return session.Replay(catalog, dir, from, bytes.NewReader(b))
	}
	return session.Start(catalog, dir, want.Seed, want.Choice)
}

// play reads commands until you quit or the run ends. With echo, it shows each one,
// because nobody saw it being typed.
func play(s *session.Session, in io.Reader, out io.Writer, echo bool) error {
	fmt.Fprintf(out, "Seed %d, recorded in %s. Type help to see what you can do.\n\n", s.Seed, s.File)
	tell(out, s.Opening)
	look(s, out).draw()
	input := bufio.NewScanner(in)
	for s.Ongoing() {
		text, ok := ask(input, out, echo)
		if !ok {
			return input.Err()
		}
		if err := answer(s, out, text); err != nil {
			return err
		}
	}
	return nil
}

func look(s *session.Session, out io.Writer) screen { return screen{out, s.View(), s.Catalog()} }

// ask waits for a command. It returns false if there aren't any more, or you quit.
func ask(input *bufio.Scanner, out io.Writer, echo bool) (string, bool) {
	fmt.Fprint(out, "\n> ")
	if !input.Scan() {
		fmt.Fprintln(out)
		return "", false
	}
	text := strings.TrimSpace(input.Text())
	if echo {
		fmt.Fprintln(out, text)
	}
	return text, text != "quit"
}

// answer shows you what you asked to see, or does what you typed.
func answer(s *session.Session, out io.Writer, text string) error {
	switch text {
	case "", "look":
		look(s, out).draw()
	case "help":
		fmt.Fprint(out, help)
	case "help cheat":
		fmt.Fprint(out, cheatHelp)
	case "classes":
		look(s, out).classes()
	case "deck":
		look(s, out).deck()
	case "piles":
		look(s, out).piles()
	case "log":
		look(s, out).log()
	case "signs":
		look(s, out).signs()
	case "level":
		look(s, out).showLevel()
	default:
		if action, ok := strings.CutPrefix(text, "scout "); ok {
			look(s, out).scout(s, action)
			return nil
		}
		if at, ok := inspects(text); ok {
			look(s, out).inspect(at)
			return nil
		}
		return do(s, out, text)
	}
	return nil
}

// inspects is whether you asked to look closely at an enemy, and where. Without a rank, it's
// everyone.
func inspects(text string) (at string, ok bool) {
	word, at, _ := strings.Cut(strings.ToLower(text), " ")
	return strings.TrimSpace(at), word == "inspect"
}

// do only returns an error if the game can't go on.
func do(s *session.Session, out io.Writer, text string) error {
	line, err := read(text)
	if err != nil {
		fmt.Fprintf(out, "%v.\n", err)
		return nil
	}
	events, err := s.Play(line)
	tell(out, events)
	switch {
	case s.Crashed != nil:
		return s.Crashed
	case err != nil:
		fmt.Fprintf(out, "%v.\n", err)
	}
	if err == nil || errors.Is(err, session.ErrUnsaved) {
		fmt.Fprintln(out)
		look(s, out).draw()
	}
	return nil
}

func tell(out io.Writer, events []sim.Event) {
	for _, e := range events {
		fmt.Fprintf(out, "* %s\n", e)
	}
}
