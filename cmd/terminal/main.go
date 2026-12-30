// Command terminal plays a Core run with the same decisions as the window.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"

	"knifedrop/engine"
	"knifedrop/session/core"
)

func main() {
	seed := flag.Uint64("seed", 7, "first deal")
	dir := flag.String("dir", "runs/core-v4", "Core player profile")
	flag.Parse()
	p, err := engine.Load(os.DirFS("assets/core"))
	if err != nil {
		log.Fatal(err)
	}
	slot, err := core.Open(*dir, p)
	if err != nil {
		log.Fatal(err)
	}
	if err = title(slot, p, *seed, os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

// Regenerate numbers from the exact current decision after every command.
func play(r *engine.Run, input io.Reader, out io.Writer) error {
	return loop(r, bufio.NewScanner(input), out, r.Play)
}

type decision func(engine.Command) ([]engine.Step, error)

func loop(r *engine.Run, lines *bufio.Scanner, out io.Writer, decide decision) error {
	for {
		v := r.View()
		show(out, v)
		if r.Finished() {
			return nil
		}
		choices := r.Choices()
		menu(out, v, choices)
		if stopped(lines) {
			return lines.Err()
		}
		raw := strings.TrimSpace(lines.Text())
		err := choose(r, choices, raw, out, decide)
		if errors.Is(err, errPending) {
			return err
		}
		submit(out, err)
	}
}

func stopped(lines *bufio.Scanner) bool {
	return !lines.Scan() || strings.TrimSpace(lines.Text()) == "q"
}

// Invalid input leaves the current decision available.
func submit(out io.Writer, err error) {
	if err != nil {
		fmt.Fprintln(out, err)
	}
}

func menu(out io.Writer, v engine.View, choices []engine.Command) {
	for i, label := range engine.Labels(v, choices) {
		fmt.Fprintf(out, "%d. %s\n", i+1, label)
	}
	fmt.Fprintln(out, "Choose a number, ?number to preview or q to stop.")
}

func choose(r *engine.Run, choices []engine.Command, raw string, out io.Writer, decide decision) error {
	num, preview := strings.CutPrefix(raw, "?")
	i, err := strconv.Atoi(num)
	if err != nil || i < 1 || i > len(choices) {
		return engine.ErrInvalid
	}
	c := choices[i-1]
	if preview {
		return forecast(out, r, c)
	}
	steps, err := decide(c)
	for _, step := range steps {
		fmt.Fprintf(out, "%s #%d → #%d (%d)\n", step.Kind, step.Source, step.Target, step.Amount)
		for _, p := range step.Parts {
			fmt.Fprintf(out, "  %+d %s #%d\n", p.Amount, p.Reason, p.Source)
		}
	}
	return err
}

func forecast(out io.Writer, r *engine.Run, c engine.Command) error {
	f, err := r.Forecast(c)
	if err != nil && !f.Uncertain {
		return err
	}
	if !f.UnknownTarget {
		showImpact(out, f)
	} else {
		fmt.Fprintln(out, "Target outcome unknown.")
	}
	if f.Uncertain {
		fmt.Fprintln(out, "Incoming unknown.")
	} else {
		fmt.Fprintf(out, "Incoming %d. Lethal %t.\n", f.Incoming, f.Lethal)
	}
	return err
}

func showImpact(out io.Writer, f engine.Forecast) {
	fmt.Fprintf(out, "Target loses %d. Kill %t. Break %t. ", f.Loss, f.Kill, f.Break)
	if f.Interrupted {
		fmt.Fprint(out, "Interrupted. ")
	}
	if f.Delay > 0 {
		fmt.Fprintf(out, "Delay %d. ", f.Delay)
	}
	for i, id := range f.Released {
		if id != 0 {
			fmt.Fprintf(out, "Rank %d guard ends. ", i+1)
		}
	}
}

func show(out io.Writer, v engine.View) {
	fmt.Fprintf(out, "\n%s · Phase %d · %d/%d HP · %d upgrades · %s\n", v.Chapter, v.Phase, v.HP, v.MaxHP, v.Upgrades, v.Decision)
	if v.Combat != nil {
		showFight(out, v.Combat)
	}
	for i, room := range v.Below {
		if room.ID != 0 {
			fmt.Fprintf(out, "Under %d: %s\n", i+1, room.Name)
		}
	}
	showTable(out, v)
	if v.Active.ID != 0 {
		fmt.Fprintln(out, v.Active.Text, v.Active.Prize, v.Active.Benefit, engine.Terms(v))
	}
}

func showFight(out io.Writer, b *engine.Combat) {
	fmt.Fprintf(out, "Turn %d · %d block\n", b.Turn, b.Block)
	for _, e := range b.Foes {
		fmt.Fprintf(out, "%s #%d · %d HP · %s (%d) in %d · %d to break\n", e.Name, e.ID, e.HP, engine.Intent(e), e.Damage, e.Due, e.Break)
	}
	for _, c := range b.Hand {
		fmt.Fprintf(out, "%s #%d · %s · attack %d · block %d\n", c.Name, c.ID, c.Cost, c.Damage, c.Block)
	}
	for _, d := range b.Rolls {
		fmt.Fprintf(out, "%d %s (#%d) ", d.Value, d.Mark, d.ID)
	}
	fmt.Fprintln(out)
}
