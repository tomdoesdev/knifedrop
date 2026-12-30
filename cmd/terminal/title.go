package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"knifedrop/engine"
	"knifedrop/session/core"
	"strconv"
	"strings"
)

var errPending = errors.New("move recorded, restart to retry saving")

func title(s *core.Slot, p *engine.Content, seed uint64, in io.Reader, out io.Writer) error {
	lines := bufio.NewScanner(in)
	starts := s.Starts(seed)
	fmt.Fprintln(out, "Knifedrop", s.Warning)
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
	if s.Unlocked != "" {
		fmt.Fprintln(out, "Chapter unlocked ·", s.Unlocked)
	}
	return err
}

func recorded(s *core.Slot) decision {
	return func(c engine.Command) ([]engine.Step, error) {
		steps, err := s.Decide(c)
		if s.Dirty() {
			return steps, errors.Join(errPending, err)
		}
		return steps, err
	}
}
func selectRun(s *core.Slot, starts []engine.Start, raw string) error {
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
func showTable(out io.Writer, v engine.View) {
	if v.MaxThreat > 0 {
		fmt.Fprintf(out, "Threat %d/%d · %d coins · %s\n", v.Threat, v.MaxThreat, v.Coins, v.NextDanger)
	}
	for _, m := range v.Merges {
		fmt.Fprintf(out, "#%d + #%d → %s · %s\n", m.Left, m.Right, m.Name, m.Text)
	}
	for _, room := range v.Stacks {
		if room.Danger != "" {
			fmt.Fprintln(out, room.Name, room.Danger)
		}
	}
}
