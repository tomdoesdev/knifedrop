package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// Show movement commands only for the active layout. Archived grid fixtures
// remain playable without teaching a new player retired controls.
func (s screen) help() {
	if s.v.Row != nil && s.v.Row.Stair != nil {
		fmt.Fprint(s.Writer, stairHelp)
	} else {
		fmt.Fprint(s.Writer, stackHelp)
	}
	fmt.Fprint(s.Writer, help)
}

// readStack accepts short pile numbers for a person and pile#copy references
// for a recording. The item is named by its authored ID, never by its effect.
func readStack(verb string, args []string) (headless.Line, error) {
	var l headless.Line
	if verb == "tool" && len(args) > 1 {
		l.Tool, args = strings.Join(args[:len(args)-1], "_"), args[len(args)-1:]
	}
	if len(args) != 1 || verb == "tool" && l.Tool == "" {
		return l, errors.New("type use 1, pass 1 or tool followed by its name and stack")
	}
	n, copyNum, err := stackTarget(args[0])
	l.Source = copyNum
	if verb == "pass" {
		l.Pass = n
	} else {
		l.Stack = n
	}
	return l, err
}

func stackTarget(text string) (int, int, error) {
	place, source, exact := strings.Cut(text, "#")
	n, err := strconv.Atoi(place)
	if err != nil || n < 1 || n > 3 {
		return 0, 0, errors.New("choose stack 1, 2 or 3")
	}
	if !exact {
		return n, 0, nil
	}
	id, err := strconv.Atoi(source)
	if err != nil || id < 1 {
		return 0, 0, errors.New("the copy number after # must be positive")
	}
	return n, id, nil
}

func stackWords(l headless.Line) []any {
	n, verb := l.Stack, []any{"use"}
	switch {
	case l.Pass != 0:
		n, verb = l.Pass, []any{"pass"}
	case l.Tool != "":
		verb = []any{"tool", l.Tool}
	}
	ref := strconv.Itoa(n)
	if l.Source != 0 {
		ref += fmt.Sprintf("#%d", l.Source)
	}
	return append(verb, ref)
}

// table keeps reward, shop and approach commands mutually exclusive. Only a
// genuine encounter decision can advance a pile.
func (s screen) table(row *player.Row) {
	switch row.Phase {
	case sim.Choosing:
		if s.v.Threat >= sim.FullThreat {
			s.say("After these rewards the Keeper will find you.")
		}
		s.found(row)
		s.loadout(false)
		return
	case sim.Visiting:
		s.visit(row.Visit, s.v.Memories)
	default:
		s.stackSummary(row)
	}
	s.loadout(true)
}

func (s screen) stackSummary(row *player.Row) {
	if row.Collars > 0 {
		s.say("Because of the collars you found, %s", s.catalog.Collared(row.Collars))
	}
	v := row.Stacks
	if v.Keeper != nil {
		s.say("Prepare your equipment and imbue cards before facing the Keeper.")
		s.stackCard("Keeper", v.Keeper)
		return
	}
	if row.Advice != "" {
		s.say("%s", row.Advice)
	}
	for i, p := range v.Piles {
		s.pile(i+1, p)
	}
	for _, tool := range v.Tools {
		s.tool(tool)
	}
}

// Include remembered details in the signs command without looking under a back.
func stackFaces(v *player.Stacks) []player.RowCard {
	var faces []player.RowCard
	for _, p := range v.Piles {
		if p.Top != nil {
			faces = append(faces, p.Top.RowCard)
		}
		if p.Below != nil {
			faces = append(faces, p.Below.RowCard)
		}
	}
	if v.Keeper != nil {
		faces = append(faces, v.Keeper.RowCard)
	}
	return faces
}

func (s screen) pile(n int, p player.Stack) {
	s.say("\n%d. %s · %d cards", n, p.Name, p.Depth)
	if p.Top != nil && p.Use != nil {
		s.stackCard(fmt.Sprintf("use %d", n), p.Top)
	}
	if p.Pass != nil {
		s.row(fmt.Sprintf("pass %d", n), "Give up "+p.Top.Name+" for this run")
	}
	if p.Below != nil {
		s.stackCard("Remembered below", p.Below)
	}
}

// stackCard never renders a fixed health cost. Combat still depends on what
// the player rolls, equips and plays.
func (s screen) stackCard(hint string, c *player.StackCard) {
	line := c.Name
	if c.Name != c.Label {
		line = c.Label + " · " + c.Name
	}
	if c.Danger > 0 {
		line += fmt.Sprintf(" · danger %d", c.Danger)
	}
	line += stackCost(c.Text, c.Threat, c.Merchant, c.Warning)
	s.row(hint, line)
	s.row("", c.Text)
	if c.Reward != "" {
		s.row("", c.Reward)
	}
	for _, why := range c.Why {
		s.row("", why)
	}
}

// The vault already advertises its full cost. Repeating that number as
// an extra charge would suggest it costs twice as much to open.
func stackCost(text string, threat int, merchant bool, warning string) string {
	var cost string
	if threat > 0 && !strings.Contains(text, fmt.Sprintf("gain %d threat", threat)) {
		cost = fmt.Sprintf(" · +%d threat", threat)
		if merchant {
			cost += " on first purchase"
		}
	}
	if warning != "" {
		cost += " · " + warning
	}
	return cost
}

// The legal pile list can differ by tool, for example when one card is known.
func (s screen) tool(t player.Tool) {
	var targets []string
	for i, c := range t.Targets {
		if c != nil {
			targets = append(targets, strconv.Itoa(i+1))
		}
	}
	hint := "(unavailable)"
	text := fmt.Sprintf("%s · %d/%d uses · %s", t.Name, t.Left, t.Max, t.Text)
	if len(targets) > 0 {
		hint = "tool " + t.ID + " " + targets[0]
		text += "  Valid stacks: " + strings.Join(targets, ", ")
	}
	s.row(hint, text)
}
