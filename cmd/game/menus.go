package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/sim"
)

// prefs is how you like it. They're about the screen and the speakers, so they aren't part of a run.
type prefs struct {
	Shake bool `json:"shake"`
	Still bool `json:"still"` // as little moving as there can be
	Speed int  `json:"speed"` // 0 is slow, 1 is usual, and 2 is fast
	Full  bool `json:"full"`
	Sound int  `json:"sound"` // which of the volumes
	Music int  `json:"music"`
}

const prefsFile = "look.json"

// readPrefs is what you chose last time, if there was one.
func readPrefs(dir string) prefs {
	p := prefs{Shake: true, Speed: 1, Sound: 2, Music: 2}
	b, err := os.ReadFile(dir + "/" + prefsFile)
	if err != nil {
		return p
	}
	if err := json.Unmarshal(b, &p); err != nil {
		log.Printf("Your settings can't be read, so they're back to how they were: %v", err)
	}
	return p
}

func (a *ui) keepPrefs() {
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

type settingsPanel struct {
	*ui
	leave func()
	label string
}

func (a *app) openSettings() {
	a.letGo()
	if a.session != nil {
		a.push(&settingsPanel{ui: &a.ui, label: "Save and leave", leave: a.saveAndLeave})
		return
	}
	a.push(&settingsPanel{&a.ui, func() { a.quit = true }, "Close the game"})
}

// Retry the checkpoint rather than the action, which has already been
// applied to the run and its recording.
func (a *app) saveAndLeave() {
	if err := a.session.RetrySave(); err != nil {
		a.complain(err)
		panel := &saveFailure{ui: &a.ui, discard: a.toTitle}
		if a.session.CanSaveCopy() {
			panel.copyRun = func() { a.saveSeparateGame(panel) }
		}
		a.push(panel)
		return
	}
	a.toTitle()
}

func (a *app) saveSeparateGame(panel *saveFailure) {
	dir, err := a.session.SaveCopy()
	if err != nil {
		a.complain(err)
		return
	}
	log.Printf("Saved a separate game in %s", dir)
	panel.saved = filepath.Base(dir)
	panel.copyRun = nil
}

// Leave the live run intact on a failed retry. Escape returns to Settings.
type saveFailure struct {
	*ui
	discard, copyRun func()
	saved            string
}

func (a *saveFailure) draw(p pen) {
	a.panel(p, gridBox{310, 280, 1300, 520}, .85, 24, 20, a.pop)
	title, message, leave := "Changes are still unsaved", "Leaving will lose progress since the last successful save.", "Leave unsaved"
	if a.saved != "" {
		title, message, leave = "Copy saved in "+a.saved, "Continue still opens the shared game. The copy is in your saves folder.", "Leave"
	}
	p.write(bold, 46, 960, 385, bone, middle, title)
	p.write(plain, 30, 960, 466, bone, middle, message)
	if a.copyRun != nil {
		a.smallButton(p, "saveCopy", 960, 552, "Save a separate copy", a.copyRun, nil)
	}
	a.bigButton(p, "stay", 665, 674, "door", "Stay in game", true, a.pop)
	a.bigButton(p, "discard", 1255, 674, "door", leave, false, a.discard)
}
func (a *saveFailure) panelKeys() { a.onEnter("stay") }

func (a *settingsPanel) draw(p pen) {
	const x, y, w, h = 380.0, 150.0, 1160.0, 780.0
	a.panel(p, gridBox{x, y, w, h}, .82, 24, 20, a.pop)
	p.write(bold, 50, x+52, y+70, bone, left, "Settings")
	f := &a.prefs
	a.setting(p, 0, sim.SignOverexerts, "Screen shake", f.Shake, func() { f.Shake = !f.Shake })
	a.setting(p, 1, sim.SignRetreats, "Less movement", f.Still, func() { f.Still = !f.Still })
	a.setting(p, 2, "door", "Full screen", f.Full, func() { f.Full = !f.Full; ebiten.SetFullscreen(f.Full) })
	a.level(p, 3, sim.SignLater, "Fight speed", &f.Speed, "Slow", "Normal", "Fast")
	a.level(p, 4, "loud", "Sound", &f.Sound, "Off", "Quiet", "Normal", "Loud")
	a.level(p, 5, "drum", "Music", &f.Music, "Off", "Quiet", "Normal", "Loud")
	a.bigButton(p, "every", x+300, y+h-90, sim.SignAnyCard, "Every symbol", false, func() { a.push(&symbolsPanel{a.ui}) })
	a.bigButton(p, "leave", x+w-320, y+h-90, "door", a.label, false, a.leave)
}

func settingAt(i int) float64 { return 298 + float64(i)*86 }

func (a *settingsPanel) settingRow(p pen, y float64, means, name string) {
	p.box(432, y+42, 1056, 3, stone)
	p.symbol(means, 460, y, 46, a.kit.colour(means, onDark))
	p.write(label, 32, 516, y, bone, left, name)
}

func (a *settingsPanel) setting(p pen, i int, means, name string, on bool, change func()) {
	y, id := settingAt(i), fmt.Sprintf("setting%d", i)
	a.settingRow(p, y, means, name)
	p.arrowed(1356, y-24, 124, 48, 12, pick(on, lamp, pick(a.hot(id), fog, slate)))
	p.diamond(pick(on, 1450.0, 1386), y, 16, pick(on, ink, bone))
	a.zone(zone{id: id, x: 432, y: y - 43, w: 1056, h: 86, do: func() { change(); a.keepPrefs() }})
}

// level is a setting with a few steps, one of which is chosen.
func (a *settingsPanel) level(p pen, i int, means, name string, chosen *int, steps ...string) {
	y := settingAt(i)
	a.settingRow(p, y, means, name)
	for n, step := range steps {
		x, id := 1496-float64(len(steps)-n)*152, fmt.Sprintf("%s%d", strings.ToLower(name), n)
		on := *chosen == n
		p.arrowed(x, y-28, 140, 56, 13, pick(on, lamp, pick(a.hot(id), fog, slate)))
		p.write(label, 26, x+70, y, pick(on, ink, bone), middle, step)
		a.zone(zone{id: id, x: x, y: y - 28, w: 140, h: 56, do: func() { *chosen = n; a.keepPrefs() }})
	}
}

type symbolsPanel struct{ *ui }

func (a *symbolsPanel) draw(p pen) {
	a.veil(p, dusk)
	a.everywhere("away", a.pop)
	p.write(bold, 50, 60, 66, bone, left, "Every symbol")
	all := sim.Meanings()
	const across = 9
	rows := (len(all) + across - 1) / across
	for i, means := range all {
		x := 60 + 1800/across*(float64(i%across)+.5)
		y := 150 + (high-190)/float64(rows)*(float64(i/across)+.4)
		p.symbol(means, x, y, 54, a.kit.colour(means, onDark))
		p.fitted(label, 21, x, y+48, 190, faint(bone, .85), middle, sim.Sign{Means: means}.String(a.catalog))
	}
}

type deckPanel struct{ *runUI }

func (a *deckPanel) hidesScene() bool { return a.kit.opaque["halls/stone"] }

func (a *deckPanel) draw(p pen) {
	a.backdrop(p, "halls/stone", 8)
	a.everywhere("away", a.pop)
	cards := a.view.Deck
	across := 6
	for math.Ceil(float64(len(cards))/float64(across))*cardHigh*1.1*deckSize(across) > 900+2*a.spare() {
		across++
	}
	k := deckSize(across)
	for i, c := range cards {
		x := 56 + 1420/float64(across)*(float64(i%across)+.5)
		y := 118 - a.spare() + float64(i/across)*cardHigh*k*1.13
		a.gridCard(p, fmt.Sprintf("deck%d", i), deckFace(c), x, y, k, c.Count, about(c), nil)
	}
	a.pack(p)
	a.topBar(p)
}

func deckSize(across int) float64 { return min(1, 1420/float64(across)/(cardWide+26)) }

// pack is what you have equipped.
func (a *deckPanel) pack(p pen) {
	const x, w = 1510.0, 376.0
	y, h := 104-a.spare(), 860+2*a.spare()
	p.notched(x, y, w, h, 18, ink)
	p.symbol("bag", x+52, y+56, 44, bone)
	gear := a.view.Equipped
	p.write(bold, 34, x+88, y+55, bone, left, fmt.Sprint(len(gear)))
	at := y + 104
	for i, c := range gear {
		p.box(x+24, at, w-48, 94, stone)
		p.itemPicture(string(c.ID), x+72, at+47, 58)
		p.fitted(label, 24, x+118, at+28, w-150, bone, left, c.Name)
		if len(c.Signs) > 0 {
			p.fittedSigns(c.Signs[0], x+118, at+63, 29, w-150, left, onDark)
		}
		a.zone(zone{id: fmt.Sprintf("pack%d", i), x: x + 24, y: at, w: w - 48, h: 94, tip: saying(c.Name, c.Text)})
		at += 106
	}
	a.ownDice(p, x+24, y+h-90, w-48)
	p.signs(a.kinds(), x+34, y+h-50, 34, left, onDark)
}

// kinds is how many of your cards attack, and how many are bad.
func (a *deckPanel) kinds() sim.Signs {
	attacks, bad := 0, 0
	for _, c := range a.view.Deck {
		attacks += pick(c.Shape == sim.Attack, c.Count, 0)
		bad += pick(c.Negative, c.Count, 0)
	}
	line := sim.Signs{{Means: sim.SignAttackCard, N: attacks}}
	if bad > 0 {
		line = append(line, sim.Sign{Means: sim.SignBadCard, N: bad})
	}
	return line
}
