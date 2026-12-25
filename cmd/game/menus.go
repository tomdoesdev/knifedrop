package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// prefs is how you like it. They're about the screen, so they aren't part of a run.
type prefs struct {
	Shake bool `json:"shake"`
	Still bool `json:"still"` // as little moving as there can be
	Speed int  `json:"speed"` // 0 is slow, 1 is usual, and 2 is fast
	Full  bool `json:"full"`
}

const prefsFile = "look.json"

// readPrefs is what you chose last time, if there was one.
func readPrefs(dir string) prefs {
	p := prefs{Shake: true, Speed: 1}
	b, err := os.ReadFile(dir + "/" + prefsFile)
	if err != nil {
		return p
	}
	if err := json.Unmarshal(b, &p); err != nil {
		log.Printf("Your settings can't be read, so they're back to how they were: %v", err)
	}
	return p
}

func (a *app) keepPrefs() {
	b, err := json.Marshal(a.prefs)
	if err == nil {
		err = os.MkdirAll(a.dir, 0o750)
	}
	if err == nil {
		err = os.WriteFile(a.path(prefsFile), b, 0o600)
	}
	if err != nil {
		log.Printf("Your settings couldn't be saved: %v", err)
	}
}

func (p prefs) pace() float64 { return []float64{.65, 1, 1.7}[max(0, min(2, p.Speed))] }

// settings is how it looks and moves, and the way out.
func (a *app) settings(p pen) {
	p.box(0, 0, wide, high, faint(ink, .82))
	a.zone(zone{id: "away", w: wide, h: high, do: a.back})
	const x, y, w, h = 380.0, 150.0, 1160.0, 780.0
	p.notched(x-6, y-6, w+12, h+12, 24, hex("#2a2140"))
	p.notched(x, y, w, h, 20, ink)
	a.zone(zone{id: "panel", x: x, y: y, w: w, h: h})
	p.write(bold, 50, x+52, y+70, bone, left, "Settings")
	f := &a.prefs
	a.setting(p, 0, sim.SignOverexerts, "Screen shake", f.Shake, func() { f.Shake = !f.Shake })
	a.setting(p, 1, sim.SignRetreats, "Less movement", f.Still, func() { f.Still = !f.Still })
	a.setting(p, 2, "door", "Full screen", f.Full, func() { f.Full = !f.Full; ebiten.SetFullscreen(f.Full) })
	a.speed(p)
	a.bigButton(p, "every", x+300, y+h-90, sim.SignAnyCard, "Every symbol", false, a.opens("symbols"))
	if a.scene == "run" {
		a.bigButton(p, "leave", x+w-320, y+h-90, "door", "Save and leave", false, a.leave)
		return
	}
	a.bigButton(p, "leave", x+w-320, y+h-90, "door", "Close the game", false, func() { a.quit = true })
}

// leave goes back to the start. The run's already been saved.
func (a *app) leave() {
	a.turn(func() {
		if err := a.close(); err != nil {
			log.Printf("The recording might not be complete: %v", err)
		}
		a.session, a.scene, a.over = nil, "title", ""
	})
}

func settingAt(i int) float64 { return 300 + float64(i)*104 }

func (a *app) setting(p pen, i int, means, name string, on bool, change func()) {
	y, id := settingAt(i), fmt.Sprintf("setting%d", i)
	p.box(432, y+50, 1056, 3, hex("#2f2850"))
	p.symbol(means, 460, y, 46, a.kit.colour(means, onDark))
	p.write(label, 32, 516, y, bone, left, name)
	p.arrowed(1356, y-24, 124, 48, 12, pick(on, lamp, pick(a.hot(id), fog, slate)))
	p.diamond(pick(on, 1450.0, 1386), y, 16, pick(on, ink, bone))
	a.zone(zone{id: id, x: 432, y: y - 50, w: 1056, h: 100, do: func() { change(); a.keepPrefs() }})
}

func (a *app) speed(p pen) {
	y := settingAt(3)
	p.symbol(sim.SignLater, 460, y, 46, a.kit.colour(sim.SignLater, onDark))
	p.write(label, 32, 516, y, bone, left, "Fight speed")
	for i, name := range []string{"Slow", "Usual", "Fast"} {
		x, id := 1040+float64(i)*152, fmt.Sprintf("speed%d", i)
		on := a.prefs.Speed == i
		p.arrowed(x, y-28, 140, 56, 13, pick(on, lamp, pick(a.hot(id), fog, slate)))
		p.write(label, 26, x+70, y, pick(on, ink, bone), middle, name)
		a.zone(zone{id: id, x: x, y: y - 28, w: 140, h: 56, do: func() { a.prefs.Speed = i; a.keepPrefs() }})
	}
}

// symbols is what every one of them means.
func (a *app) symbols(p pen) {
	p.box(0, 0, wide, high, dusk)
	a.zone(zone{id: "away", w: wide, h: high, do: a.back})
	p.write(bold, 50, 60, 66, bone, left, "Every symbol")
	all := sim.Meanings()
	const across = 9
	rows := (len(all) + across - 1) / across
	for i, means := range all {
		x := 60 + 1800/across*(float64(i%across)+.5)
		y := 150 + (high-190)/float64(rows)*(float64(i/across)+.4)
		p.symbol(means, x, y, 54, a.kit.colour(means, onDark))
		p.fitted(label, 21, x, y+48, 190, faint(bone, .85), middle, sim.Sign{Means: means}.String())
	}
}

// deck is every card you have, and what's on your belt.
func (a *app) deck(p pen) {
	p.picture(a.kit.picture("halls/stone"), -8, -8, wide+16, high+16)
	a.zone(zone{id: "away", w: wide, h: high, do: a.back})
	cards := a.view.Deck
	across := 6
	for math.Ceil(float64(len(cards))/float64(across))*cardHigh*1.1*deckSize(across) > 900 {
		across++
	}
	k := deckSize(across)
	for i, c := range cards {
		x := 56 + 1420/float64(across)*(float64(i%across)+.5)
		y := 118 + float64(i/across)*cardHigh*k*1.13
		t := inWords(c.Name, c.Text, c.Reaches)
		t.rows = append(t.rows, tipRow{text: "From: " + c.From})
		a.gridCard(p, fmt.Sprintf("deck%d", i), deckFace(c), x, y, k, c.Count, t, nil)
	}
	a.pack(p)
	a.topBar(p)
}

func deckSize(across int) float64 { return min(1, 1420/float64(across)/(cardWide+26)) }

// pack is everything you've got that isn't a card.
func (a *app) pack(p pen) {
	const x, y, w, h = 1510.0, 104.0, 376.0, 860.0
	p.notched(x, y, w, h, 18, ink)
	p.symbol("bag", x+52, y+56, 44, bone)
	belt := a.beltNow()
	p.write(bold, 34, x+88, y+55, bone, left, fmt.Sprint(len(belt)))
	at := y + 104
	for i, c := range belt {
		p.box(x+24, at, w-48, 94, hex("#2f2850"))
		p.itemPicture(string(c.ID), x+72, at+47, 58)
		p.fitted(label, 24, x+118, at+28, w-150, bone, left, c.Name)
		if len(c.Signs) > 0 {
			p.fittedSigns(c.Signs[0], x+118, at+63, 29, w-150, left, onDark)
		}
		a.zone(zone{id: fmt.Sprintf("pack%d", i), x: x + 24, y: at, w: w - 48, h: 94, tip: says(c.Name, c.Text)})
		at += 106
	}
	p.signs(a.kinds(), x+34, y+h-50, 34, left, onDark)
}

func (a *app) beltNow() []player.RowCard {
	var all []player.RowCard
	if a.view.Row == nil {
		return all
	}
	for _, c := range a.view.Row.Belt {
		if c != nil {
			all = append(all, *c)
		}
	}
	return all
}

// kinds is how many of your cards attack, and how many are bad.
func (a *app) kinds() sim.Signs {
	attacks, bad := 0, 0
	for _, c := range a.view.Deck {
		attacks += pick(slices.Contains([]sim.Shape{sim.Attack}, c.Shape), c.Count, 0)
		bad += pick(c.Negative, c.Count, 0)
	}
	line := sim.Signs{{Means: sim.SignAttackCard, N: attacks}}
	if bad > 0 {
		line = append(line, sim.Sign{Means: sim.SignBadCard, N: bad})
	}
	return line
}
