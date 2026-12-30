package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

// Always address the original slot. This keeps a typed command unambiguous
// after the chosen card has moved into the middle.
func readSlot(verb string, words []string) (headless.Line, error) {
	n, err := strconv.Atoi(words[len(words)-1])
	if err == nil && n > 0 {
		switch {
		case verb == "select" && len(words) == 1:
			return headless.Line{Select: n}, nil
		case verb == "swap" && len(words) == 2:
			return headless.Line{Swap: headless.CardRef(words[0]), In: n}, nil
		case verb == "force" && len(words) == 2:
			return headless.Line{Force: headless.CardRef(words[0]), In: n}, nil
		}
	}
	return headless.Line{}, errors.New("type select, swap, or force, and then what to use, such as: select 2")
}

// A scout never passes through Session.Do, so looking leaves no save or log entry.
func (s screen) scout(game *session.Session, action string) {
	l, err := read(action)
	if err != nil || l.Select == 0 && l.Swap == "" && l.Force == "" {
		s.say("Try scout select 2, scout swap quiet_corner 2 or scout force rats 9")
		return
	}
	c, err := game.Resolve(l)
	if err != nil {
		s.say("%v", err)
		return
	}
	s.say("%s   %s", action, s.v.Row.Places[c.Place-1].Card.Text)
	s.ahead(game.Scout(c))
}

// Draw the unchosen rows above the line. The command list doubles as a
// keyboard-accessible explanation of every available fork.
func (s screen) stair(v *player.Row, name func(player.RowCard) string) {
	if v.Phase != sim.Placing {
		s.say("Your route: %s", onTheWay(v))
		return
	}
	for _, c := range v.Stair.Ends {
		s.say("After the last row: %s", describe(c))
	}
	s.say("\n%*s", v.Wide*10+3, "STAIRS")
	for i := v.Floors - 1; i >= 0; i-- {
		s.stairRow(v, i)
		s.pathsBelow(v, i)
	}
	s.say("%*s", v.Wide*10+1, "YOU")
	s.say("You can pick the cards marked >. To see what a command would do first, type scout before it.")
	for _, cmd := range v.Stair.Actions {
		to := "stairs"
		if next := v.Stair.Links[cmd.Place-1]; len(next) > 0 {
			to = fmt.Sprint(next)
		}
		s.row(slotVerb(v, cmd, name), fmt.Sprintf("%s  -> %s", v.Places[cmd.Place-1].Card.Name, to))
	}
}

// squareWide is how much of a line each square takes up.
const squareWide = 20

// pathsBelow draws the ways up to a row, unless you've already picked one.
func (s screen) pathsBelow(v *player.Row, row int) {
	if row > len(v.Stair.Picks) {
		s.say("%s", paths(v, row-1))
	}
}

// paths draws the ways up from one row to the next.
func paths(v *player.Row, row int) string {
	line := []byte(strings.Repeat(" ", v.Wide*squareWide))
	for i := row * v.Wide; i < (row+1)*v.Wide; i++ {
		at := i%v.Wide*squareWide + squareWide/3
		for _, to := range v.Stair.Links[i] {
			switch to - 1 - i - v.Wide {
			case -1:
				line[at-squareWide/2] = '\\'
			case 0:
				line[at] = '|'
			case 1:
				line[at+squareWide/2] = '/'
			}
		}
	}
	return strings.TrimRight(string(line), " ")
}

// onTheWay is your route from start to finish, with where you are in it.
func onTheWay(v *player.Row) string {
	steps := []string{"start"}
	at := 0
	for i, step := range v.Stair.Journey {
		steps = append(steps, player.StepLabel(step))
		if step.Place <= v.At {
			at = i + 1
		}
	}
	steps[at] = "[you: " + steps[at] + "]"
	return strings.Join(steps, " > ")
}

// Highlight the original picks without showing retired alternatives.
func (s screen) stairRow(v *player.Row, row int) {
	if row < len(v.Stair.Picks) {
		n := v.Stair.Picks[row].Place
		text := inShort(n, v.Places[n-1].Card)
		if e := v.Stair.Extras[row]; e != nil {
			text += " + " + e.Name + " (forced)"
		}
		s.say("%*s", v.Wide*10+len(text)/2, text)
		return
	}
	var line strings.Builder
	for j := range v.Wide {
		fmt.Fprintf(&line, "%-*s", squareWide, square(v, row*v.Wide+j))
	}
	s.say("%s", strings.TrimRight(line.String(), " "))
}

// square is one place on the grid, or nothing if no path goes through it.
func square(v *player.Row, i int) string {
	if v.Places[i].Card == nil {
		return ""
	}
	mark := " "
	if _, ok := v.Stair.Action(i+1, 0); ok {
		mark = ">"
	}
	return mark + inShort(i+1, v.Places[i].Card)
}

func slotVerb(v *player.Row, c sim.Command, name func(player.RowCard) string) string {
	for _, h := range v.Hand {
		if h.Num == c.Num {
			verb := "swap"
			if c.Kind == sim.ForceSlot {
				verb = "force"
			}
			return fmt.Sprintf("%s %s %d", verb, name(h), c.Place)
		}
	}
	return fmt.Sprintf("select %d", c.Place)
}
