// Command terminal plays a run with the same decisions as the window.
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
	"knifedrop/session"
)

func main() {
	seed := flag.Uint64("seed", 7, "first deal")
	dir := flag.String("dir", session.Home(), "where to save")
	flag.Parse()
	files, err := session.Assets("core")
	if err != nil {
		log.Fatal(err)
	}
	p, err := engine.Load(files)
	if err != nil {
		log.Fatal(err)
	}
	slot, err := session.Open(*dir, p)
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
		showStakes(out, r, v)
		if r.Finished() {
			return nil
		}
		choices := r.Choices()
		menu(out, v, choices)
		if stopped(lines) {
			return lines.Err()
		}
		b := bag{r, lines, out, decide}
		err := b.answer(v, choices, strings.TrimSpace(lines.Text()))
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
	if len(v.Containers) > 0 && v.Combat == nil {
		fmt.Fprintln(out, "i. Inventory")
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
		report(out, step.Event)
	}
	return err
}

func report(out io.Writer, e engine.Event) {
	fmt.Fprintf(out, "%s #%d → #%d (%d)\n", e.Kind, e.Source, e.Target, e.Amount)
	if text := engine.Happened(e); text != "" {
		fmt.Fprintln(out, "  "+text)
	}
	for _, p := range e.Parts {
		fmt.Fprintf(out, "  %+d %s #%d\n", p.Amount, p.Reason, p.Source)
	}
}

func forecast(out io.Writer, r *engine.Run, c engine.Command) error {
	f, err := r.Forecast(c)
	if err != nil && !f.Uncertain {
		return err
	}
	if r.View().Combat == nil {
		fmt.Fprintf(out, "%d coins · %d/%d HP · %d threat\n", f.Coins, f.HP, f.MaxHP, f.Threat)
		return err
	}
	if f.UnknownTarget {
		fmt.Fprintln(out, "Target outcome unknown.")
	} else {
		showImpact(out, r.View().Combat, f)
	}
	fmt.Fprintln(out, engine.Incoming(f))
	return err
}

// Name every enemy that the play reaches, and not only the one it's aimed at.
func showImpact(out io.Writer, b *engine.Combat, f engine.Forecast) {
	for _, e := range b.Foes {
		if text := engine.DescribeOutcome(f.Foe(e.ID)); text != "" {
			fmt.Fprintf(out, "%s #%d · %s\n", e.Name, e.ID, text)
		}
	}
	for i, id := range f.Released {
		if id != 0 {
			fmt.Fprintf(out, "Rank %d guard ends.\n", i+1)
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
			fmt.Fprintf(out, "Under %d: %s\n", i+1, strings.TrimSpace(room.Name+" "+room.Danger))
			warn(out, room)
		}
	}
	showTable(out, v)
	if v.Active.ID != 0 {
		fmt.Fprintln(out, v.Active.Text, v.Active.Prize, v.Active.Benefit, v.Active.Details, engine.Terms(v))
	}
	warn(out, v.Active)
}

// Say it wherever the room shows, because that's where the player decides.
func warn(out io.Writer, room engine.Room) {
	if room.NoRoom {
		fmt.Fprintln(out, room.Name+": "+engine.NoRoom)
	}
}

func showFight(out io.Writer, b *engine.Combat) {
	fmt.Fprintln(out, strings.TrimSuffix(fmt.Sprintf("Turn %d · %s", b.Turn, engine.Shield(b.Block, b.Lasting)), " · "))
	showConditions(out, b.Auras)
	for _, e := range b.Foes {
		showFoe(out, e)
	}
	for _, c := range b.Hand {
		describe(out, c)
	}
	fmt.Fprintf(out, "Draw pile %d · Discard pile %d%s · %d dice next turn\n", b.Draw, b.Discard, gone(b), b.NextDice)
	for _, d := range b.Rolls {
		fmt.Fprintf(out, "%d %s (#%d) ", d.Value, d.Mark, d.ID)
	}
	fmt.Fprintln(out)
	for _, d := range b.Pool {
		showDie(out, d, b.Rolls)
	}
}

// Most dice only have numbers. Name the rolls of one that does more, because
// two dice with the same name each keep their own count.
func showDie(out io.Writer, d engine.Die, rolls []engine.Roll) {
	if len(d.Effects) == 0 {
		return
	}
	name := d.Name
	for _, r := range rolls {
		if r.Die == d.ID {
			name += fmt.Sprintf(" (#%d)", r.ID)
		}
	}
	if why := engine.DieOut(d); why != "" {
		name += " · " + why
	}
	fmt.Fprintln(out, name)
	for _, line := range d.Effects {
		fmt.Fprintln(out, "  "+line)
	}
	showConditions(out, d.Explains)
}

// Most fights have no card that goes away.
func gone(b *engine.Combat) string {
	if b.Gone == 0 {
		return ""
	}
	return fmt.Sprintf(" · Gone %d", b.Gone)
}

// Plan is the move that an enemy prepares, and how close it is. Damage can't
// break every move.
func plan(e engine.Enemy) string {
	text := fmt.Sprintf("%s (%d) in %d", engine.Intent(e), e.Damage, e.Due)
	if e.Due == 0 {
		text = engine.Intent(e) + " now"
	}
	if stop := engine.Breaks(e); stop != "" {
		text += " · " + stop
	}
	return text
}

// An enemy's effects are never a surprise, so list them before you choose.
func showFoe(out io.Writer, e engine.Enemy) {
	fmt.Fprintf(out, "%s #%d · %d HP · %s\n", e.Name, e.ID, e.HP, plan(e))
	if e.HP == 0 {
		return
	}
	for _, line := range engine.Parts(e) {
		fmt.Fprintln(out, "  "+line)
	}
	if text := engine.Shield(e.Block, e.Lasting); text != "" {
		fmt.Fprintln(out, "  "+text)
	}
	for _, line := range append(engine.Openings(e), e.Effects...) {
		fmt.Fprintln(out, "  "+line)
	}
	showConditions(out, e.Auras)
	if len(e.Explains) > 0 {
		fmt.Fprintln(out, "  This move gives:")
		showConditions(out, e.Explains)
	}
}

func showConditions(out io.Writer, list []engine.Condition) {
	for _, c := range list {
		fmt.Fprintln(out, "  "+engine.DescribeCondition(c))
		for _, line := range c.Effects {
			fmt.Fprintln(out, "    "+line)
		}
	}
}
