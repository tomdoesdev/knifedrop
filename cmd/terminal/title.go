package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"knifedrop/engine"
	"knifedrop/session"
	"strconv"
	"strings"
)

var errPending = errors.New("move recorded, restart to retry saving")

func title(s *session.Slot, p *engine.Content, seed uint64, in io.Reader, out io.Writer) error {
	lines := bufio.NewScanner(in)
	starts := s.Starts(seed)
	fmt.Fprintln(out, "Knifedrop", s.Warning)
	showUnlock(s, out) // a win that was saved late
	for i, start := range starts {
		fmt.Fprintf(out, "%d. New · %s\n", i+1, p.Title(start))
	}
	if s.Run != nil && !s.Run.Finished() {
		fmt.Fprintln(out, "0. Continue")
	}
	if !lines.Scan() {
		return lines.Err()
	}
	if err := selectRun(s, starts, lines.Text()); err != nil {
		return err
	}
	err := loop(s.Run, lines, out, recorded(s))
	showUnlock(s, out)
	return err
}

func showUnlock(s *session.Slot, out io.Writer) {
	if s.Unlocked != "" {
		fmt.Fprintln(out, "Chapter unlocked ·", s.Unlocked)
	}
}

func recorded(s *session.Slot) decision {
	return func(c engine.Command) ([]engine.Step, error) {
		steps, err := s.Decide(c)
		if s.Dirty() {
			return steps, errors.Join(errPending, err)
		}
		return steps, err
	}
}
func selectRun(s *session.Slot, starts []engine.Start, raw string) error {
	i, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return err
	}
	if i == 0 && s.Run != nil && !s.Run.Finished() {
		return nil
	}
	if i < 1 || i > len(starts) {
		return engine.ErrInvalid
	}
	return s.Start(starts[i-1])
}

// Match the individual item labels in the numbered choices.
func showBelt(out io.Writer, v engine.View) {
	for _, tool := range v.Belt {
		if tool.ID != 0 {
			fmt.Fprintf(out, "%s #%d (%d/%d) · %s\n", tool.Name, tool.ID, tool.Remaining, tool.Charges, tool.Text)
		}
	}
}

func showTable(out io.Writer, v engine.View) {
	showBelt(out, v)
	if v.MaxThreat > 0 {
		fmt.Fprintf(out, "Threat %d/%d · %d coins · %s\n", v.Threat, v.MaxThreat, v.Coins, v.NextDanger)
	}
	showMerges(out, v.Merges)
	for _, room := range v.Stacks {
		if room.Danger != "" {
			fmt.Fprintln(out, room.Name, room.Danger)
		}
		if v.Active.ID != room.ID { // that one comes last, with the rest about it
			warn(out, room)
		}
	}
}

func showMerges(out io.Writer, list []engine.Merge) {
	for _, m := range list {
		note := ""
		if m.NoRoom {
			note = " · " + engine.NoRoom
		}
		fmt.Fprintf(out, "#%d + #%d → %s · %s%s\n", m.Left, m.Right, m.Name, m.Text, note)
	}
}
