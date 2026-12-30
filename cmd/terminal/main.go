// Command terminal plays a Core run with the same decisions as the window.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"

	"knifedrop/engine"
)

func main() {
	seed := flag.Uint64("seed", 7, "first deal")
	flag.Parse()
	p, err := engine.Load(os.DirFS("assets/core"))
	if err != nil {
		log.Fatal(err)
	}
	r, err := p.New(p.First(*seed))
	if err != nil {
		log.Fatal(err)
	}
	if err = play(r, os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

// Regenerate numbers from the exact current decision after every command.
func play(r *engine.Run, input io.Reader, out io.Writer) error {
	lines := bufio.NewScanner(input)
	for {
		v := r.View()
		show(out, v)
		if r.Finished() {
			return nil
		}
		choices := r.Choices()
		menu(out, v, choices)
		if !lines.Scan() || strings.TrimSpace(lines.Text()) == "q" {
			return lines.Err()
		}
		raw := strings.TrimSpace(lines.Text())
		submit(out, choose(r, choices, raw, out))
	}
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

func choose(r *engine.Run, choices []engine.Command, raw string, out io.Writer) error {
	num, preview := strings.CutPrefix(raw, "?")
	i, err := strconv.Atoi(num)
	if err != nil || i < 1 || i > len(choices) {
		return engine.ErrInvalid
	}
	c := choices[i-1]
	if preview {
		return forecast(out, r, c)
	}
	steps, err := r.Play(c)
	for _, step := range steps {
		fmt.Fprintf(out, "%s #%d → #%d (%d)\n", step.Kind, step.Source, step.Target, step.Amount)
	}
	return err
}

func forecast(out io.Writer, r *engine.Run, c engine.Command) error {
	f, err := r.Forecast(c)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Target loses %d. Kill %t. Break %t. ", f.Loss, f.Kill, f.Break)
	if f.Uncertain {
		fmt.Fprintln(out, "Incoming unknown.")
	} else {
		fmt.Fprintf(out, "Incoming %d. Lethal %t.\n", f.Incoming, f.Lethal)
	}
	return nil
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
	if v.Active.ID != 0 {
		fmt.Fprintln(out, v.Active.Text, v.Active.Benefit)
	}
}

func showFight(out io.Writer, b *engine.Combat) {
	fmt.Fprintf(out, "Turn %d · %d block\n", b.Turn, b.Block)
	for _, e := range b.Foes {
		fmt.Fprintf(out, "%s #%d · %d HP · %s (%d) in %d · %d to break\n", e.Name, e.ID, e.HP, e.Intent, e.Damage, e.Due, e.Break)
	}
	for _, c := range b.Hand {
		fmt.Fprintf(out, "%s #%d · %s · attack %d · block %d\n", c.Name, c.ID, c.Cost, c.Damage, c.Block)
	}
	for _, d := range b.Rolls {
		fmt.Fprintf(out, "%d %s (#%d) ", d.Value, d.Mark, d.ID)
	}
	fmt.Fprintln(out)
}
