package main

import (
	"fmt"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

// Show both the guaranteed price and the assumed-victory forecast. The
// order matters: a rest or a prize cannot save a player killed before it.
func (a *stairScene) stairReport(p pen) {
	s := a.spare()
	p.notched(1466, 84-s, 432, 836+2*s, 16, faint(ink, .91))
	a.atTop(p, a.stairRoute)
	a.atBottom(p, a.stairOutcome)
}

// stairRoute is where you'd go.
func (a *stairScene) stairRoute(p pen) {
	r := a.view.Row
	preview, scouting := a.stairAhead()
	p.write(bold, 38, 1682, 131, pale, middle, "Hollow Stair")
	p.fitted(label, 25, 1682, 182, 390, bone, middle, fmt.Sprintf("%s: %d of %d picked", r.Map.Stops[r.Map.To].Name, len(r.Stair.Picks), r.Floors))
	p.box(1494, 214, 376, 2, slate)
	title := pick(scouting, "With this pick", "Your route")
	p.write(bold, 29, 1494, 252, lamp, left, title)
	p.symbol(sim.SignThreat, 1790, 250, 33, rose)
	p.write(bold, 30, 1820, 250, rose, left, fmt.Sprintf("+%d", preview.Threat))
	a.stairSteps(p, preview)
}

// stairOutcome is how that would leave you, and setting off.
func (a *stairScene) stairOutcome(p pen) {
	preview, _ := a.stairAhead()
	p.box(1494, 702, 376, 2, slate)
	p.fitted(label, 24, 1682, 736, 388, bone, middle, fmt.Sprintf("Items %d    Health %+d", preview.Items, preview.Health))
	p.fitted(plain, 21, 1682, 777, 388, fog, middle, "If you win every fight. Fights can add threat.")
	a.stairHint(p, preview)
	a.stairButton(p, "undo", "Undo", 1466, 170, sim.UndoPick)
	a.stairButton(p, "go", "Start", 1652, 246, sim.CommitLine)
}

func (a *stairScene) stairHint(p pen, v player.Ahead) {
	r := a.view.Row
	text := "Pick a lit card. Point at one, or use the arrow keys, to see where it leads."
	switch {
	case v.Unknown:
		text = "Nobody can tell where this route leads."
	case v.Keeper:
		text = "Threat is full. You lose this route and fight the Keeper instead."
	case len(r.Stair.Picks) == r.Floors:
		text = "You can't change your route after you start. Press Enter to start."
	case a.carrying != 0:
		text = "Choose a marked card. To cancel, click the card in your hand again."
	case r.Stair.Guard != nil:
		text = "After the last row, you fight: " + r.Stair.Guard.Name + "."
	}
	p.fittedParagraph(24, 1682, 815, 376, 94, pick(v.Keeper, rose, pale), text)
}

func (a *stairScene) stairSteps(p pen, v player.Ahead) {
	if len(v.Route) == 0 {
		p.symbol("fang", 1682, 366, 65, lamp)
		p.fittedParagraph(27, 1682, 432, 351, 178, bone, "Enemy cards that come one after another fight you in pairs. If a pair matches, it gains a level.")
		return
	}
	gap := min(79., (407+2*a.spare())/float64(len(v.Route)))
	for i, step := range v.Route {
		y := 288 + gap*float64(i)
		title := player.StepLabel(step)
		detail, sign, tip := stepDetail(v, step, title)
		p.symbol(sign, 1510, y+gap*.35, min(31., gap*.6), pale)
		p.fitted(label, min(25., gap*.52), 1538, y+gap*.24, 335, bone, left, title)
		p.fitted(plain, min(21., gap*.41), 1538, y+gap*.69, 334, fog, left, detail)
		a.zone(zone{id: fmt.Sprintf("step%d", i), x: 1490, y: y, w: 390, h: gap, tip: tip})
	}
}

func arrival(f player.Clash) string {
	if f.Tired {
		return "tired"
	}
	return pick(f.Rested, "rested", "fresh")
}

// Resolve labels by the timeline place. A forced fight can share a row with
// its reward, so the row number alone is ambiguous.
func stepDetail(v player.Ahead, step sim.Passage, title string) (string, string, func() *tip) {
	if f := first(v.Fights, func(f player.Clash) bool { return f.From == step.Place }); f != nil {
		detail := fmt.Sprintf("Danger %d, %s", f.Danger, arrival(*f))
		return detail, "fang", saying(title, append([]string{detail, f.Who}, f.Why...)...)
	}
	detail, _, _ := strings.Cut(step.Effect, ". You catch")
	sign := kindSign(step.Kind)
	if z := first(v.Prizes, func(z player.Prize) bool { return z.Place == step.Place }); z != nil {
		detail, sign = strings.Join(z.Gives, ", "), "chest"
	}
	return detail, sign, saying(title, detail)
}

func (a *stairScene) stairButton(p pen, id, title string, x, w float64, kind sim.CommandKind) {
	z := zone{id: id, x: x, y: 942, w: w, h: 102}
	edge, on := stone, fog
	if c := a.offers(kind); c != nil && a.stair.slide == nil {
		z.do = func() { a.do(c.Command) }
		z.tip = saying(c.Name, c.Note, pick(kind == sim.UndoPick, "Or press Z", "Or press Enter"))
		edge, on = pick(a.hot(id), pale, lamp), ink
		if kind == sim.UndoPick {
			edge, on = pick(a.hot(id), slate, dusk), bone
		}
	}
	p.notched(x, z.y, w, z.h, 14, edge)
	p.write(bold, 35, x+w/2, z.y+50, on, middle, title)
	a.zone(z)
}
