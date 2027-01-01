package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"knifedrop/engine"
)

// The inventory lists one item's moves at a time. All of them together would
// bury the choices that take the player forward.
type bag struct {
	run    *engine.Run
	lines  *bufio.Scanner
	out    io.Writer
	decide decision
}

func (b bag) answer(v engine.View, choices []engine.Command, raw string) error {
	if raw == "i" && len(v.Containers) > 0 && v.Combat == nil {
		return b.open()
	}
	return choose(b.run, choices, raw, b.out, b.decide)
}

func (b bag) open() error {
	for {
		v := b.run.View()
		showBag(b.out, v)
		fmt.Fprintln(b.out, "Choose an item's number to move it, or b to go back.")
		i, ok := b.number(len(v.Gear))
		if !ok {
			return nil
		}
		if err := b.move(v, v.Gear[i]); err != nil {
			return err
		}
	}
}

func (b bag) move(v engine.View, item engine.Item) error {
	moves := b.run.Moves(item.ID)
	for i, label := range engine.Labels(v, moves) {
		fmt.Fprintf(b.out, "%d. %s\n", i+1, label)
	}
	fmt.Fprintf(b.out, "Where should %s go? Choose a number, or b to go back.\n", item.Name)
	i, ok := b.number(len(moves))
	if !ok {
		return nil
	}
	_, err := b.decide(moves[i])
	return err
}

// Number counts from zero. Anything but a number on the list goes back.
func (b bag) number(count int) (int, bool) {
	if !b.lines.Scan() {
		return 0, false
	}
	i, err := strconv.Atoi(strings.TrimSpace(b.lines.Text()))
	return i - 1, err == nil && i >= 1 && i <= count
}

func letter(i int) string { return string(rune('A' + i%26)) }

func showBag(out io.Writer, v engine.View) {
	for _, box := range v.Containers {
		fmt.Fprintf(out, "%s\n%s", box.Name, inside(v, box))
	}
	for i, item := range v.Gear {
		note := ""
		if item.Place.Container == "" {
			note = " · In your backpack, so it does nothing"
		}
		fmt.Fprintf(out, "%d. %s %s · %s%s\n", i+1, letter(i), item.Name, item.Text, note)
	}
}

func inside(v engine.View, box engine.Container) string {
	if box.Slot {
		return "  " + inSlot(v, box) + "\n"
	}
	text := ""
	for _, row := range drawGrid(v, box) {
		text += "  " + strings.Join(row, " ") + "\n"
	}
	return text
}

func inSlot(v engine.View, box engine.Container) string {
	for i, item := range v.Gear {
		if item.Place.Container == box.Key {
			return letter(i) + " " + item.Name
		}
	}
	return "Empty"
}

// A dot is a free cell. A blank is a gap in the grid.
func drawGrid(v engine.View, box engine.Container) [][]string {
	grid := make([][]string, box.Rows)
	for y := range grid {
		grid[y] = strings.Split(strings.Repeat(" ", box.Columns), "")
	}
	for _, c := range box.Cells {
		grid[c.Y][c.X] = "."
	}
	for i, item := range v.Gear {
		if item.Place.Container != box.Key {
			continue
		}
		for _, c := range item.Cells() {
			grid[c.Y][c.X] = letter(i)
		}
	}
	return grid
}
