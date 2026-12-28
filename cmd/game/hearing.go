package main

import (
	"log"
	"slices"

	"knifedrop/sim"
)

// cue is a sound to play. It's the name of a file in assets/sound, and after it, whatever to play
// if there isn't one. So anything new makes a sound, and can have its own later.
type cue []string

// hearing is what you've heard since the last tick.
type hearing struct {
	speaker *speaker // nothing, if it's silent
	cues    []cue
	tune    string // the music that's playing
	before  state
}

// state is what's in your hands, and in front of you. Picking things up and opening them makes a
// sound however you did it, so it's noticed here, and not wherever you could do it from.
type state struct {
	over    overlay
	depth   int
	holding bool
}

func (a *ui) state() state { return state{a.top(), len(a.panels), a.holding()} }

// hear plays a sound at the end of this tick.
func (a *ui) hear(names ...string) { a.cues = append(a.cues, names) }

// mostAtOnce is how many sounds can start together. Skipping to the end of a turn does everything
// that's left at once, and nobody wants to hear all of that.
const mostAtOnce = 5

// listen plays whatever's happened, and keeps the music going.
func (a *app) listen() {
	a.notice()
	cues := a.lately()
	a.cues = nil
	if a.speaker == nil {
		return
	}
	for _, c := range cues {
		a.speaker.play(c, volume(a.prefs.Sound))
	}
	a.tune = a.tuneNow()
	if err := a.speaker.score(a.tune, a.mix(), volume(a.prefs.Music)*musicLoud); err != nil {
		log.Printf("The music's stopped: %v", err)
		a.prefs.Music = 0 // only for now. It isn't saved
	}
}

// lately is the last few different sounds.
func (a *app) lately() []cue {
	var all []cue
	for _, c := range slices.Backward(a.cues) {
		same := slices.ContainsFunc(all, func(other cue) bool { return slices.Equal(c, other) })
		if !same && len(all) < mostAtOnce {
			all = append(all, c)
		}
	}
	return all
}

// notice is for things that you've picked up, put down, opened, or closed.
func (a *app) notice() {
	was, now := a.before, a.state()
	a.before = now
	switch {
	case now.over != was.over:
		a.hear(pick(now.depth < was.depth, "close", "open"))
	case now.holding && !was.holding:
		a.hear("lift")
	case was.holding && !now.holding && a.next == nil: // you didn't do anything with it
		a.hear("put_down")
	}
}

// mix is how loud each piece of music should be. It goes by the same threat as the eye at the top of
// the screen, so you never hear anything that you can't see.
func (a *app) mix() map[string]float64 {
	return a.kit.look.Dread().Mix(a.tune, float64(a.view.Threat))
}

// volume is how loud each of the choices in the settings is.
func volume(chosen int) float64 { return []float64{0, .35, .7, 1}[max(0, min(3, chosen))] }

// musicLoud leaves room for everything else to be louder.
const musicLoud = .55

// click is pressing something. If that didn't make a sound of its own, it's a tap.
func (a *ui) click(z *zone) {
	was, heard := a.state(), len(a.cues)
	z.do()
	if a.state() == was && len(a.cues) == heard && z.id != "stone" && z.id != "away" {
		a.hear("press")
	}
}

// tuneNow is the music for wherever you are. Walking and choosing don't have their own, so it
// doesn't keep changing between one fight and the next.
func (a *app) tuneNow() string {
	if a.session == nil {
		return "title"
	}
	switch a.scene.(type) {
	case *endingScene:
		return pick(a.view.Won, "escaped", "died")
	case *combatScene:
		return pick(a.tune == "keeper" || a.keeperHere(), "keeper", "fight")
	case *mapScene, *stairScene:
		return "stair"
	case *stopScene:
		return pick(a.camping(), "camp", "stair")
	}
	return pick(a.tune == "fight" || a.tune == "camp", a.tune, "stair")
}

func (a *app) camping() bool {
	m := a.view.Row.Map
	return stopSign(m.Stops[m.From].ID) == sim.SignCamping
}

func (a *app) keeperHere() bool {
	for _, e := range a.view.Enemies {
		if slices.ContainsFunc(a.catalog.Delves(), func(d sim.DelvePlan) bool { return string(d.Keeper) == string(e.ID) }) {
			return true
		}
	}
	return false
}

// ordered is what doing something sounds like, before anything's come of it. Most things aren't
// here, because what comes of them is louder.
var ordered = map[sim.CommandKind]string{
	sim.EndTurn: "end", sim.SelectSlot: "slide", sim.ReplaceSlot: "slide", sim.ForceSlot: "slide", sim.UndoPick: "undo", sim.CommitLine: "commit",
	sim.Equip: "equipped", sim.Unequip: "put_down", sim.TakePath: "path", sim.OpenUp: "found", sim.Imbue: "remembered", sim.Reroll: "slide",
}

// A defeat already has its own sound.
func (a *app) hearVictory(e sim.Event) {
	a.hearIf(e.Name == string(sim.Won), "won")
}

func sounds(name string) eventAction {
	return func(a *app, _ sim.Event) { a.hear(name) }
}

// louder is only for when there's more of something, and not for being told there's none.
func louder(name string) eventAction {
	return func(a *app, e sim.Event) { a.hearIf(e.Amount > 0, name) }
}

// hearIf keeps one-way transitions quiet on the way back, like a lamp going out.
func (a *ui) hearIf(yes bool, name string) {
	if yes {
		a.hear(name)
	}
}

// aLot is how much damage sounds like it.
const aLot = 8

// hearCard is a card's own sound, or how you move for it.
func (a *app) hearCard(id sim.CardID) {
	a.hear("cards/"+string(id), a.kit.look.Sound(a.clip(a.playing(id), 0)))
}

// hearVoice is whoever that was. Everyone who can be beaten has a sound of their own.
func (a *app) hearVoice(who sim.Subject) {
	if foe := a.foe(who); foe != nil {
		a.hear("people/" + string(foe.ID))
	}
}

// hearPrepared is an enemy doing something that isn't an attack. Some of them have their own sound.
func (a *app) hearPrepared(e sim.Event) {
	if foe := a.foe(e.Who); foe != nil {
		shows := a.kit.look.Shown(a.kit.look.Prepares(string(foe.ID)), 0)
		if effect, ok := a.kit.look.Effect(shows.Self); ok && effect.Sound != "" {
			return // you'll hear that instead
		}
	}
	a.hear("cast")
}

func (a *app) hearSwing(e sim.Event) {
	foe := a.foe(e.Who)
	shoots := foe != nil && len(foe.Signs) > 0 && hasSign(foe.Signs[0], sim.SignShooting)
	a.hear(pick(shoots, "shot", "swing"))
}

// hearBlow is an attack reaching you.
func (a *app) hearBlow(through int) {
	switch {
	case through == 0:
		a.hear("blocked")
	case through >= aLot:
		a.hear("hurt_hard")
	default:
		a.hear("hurt")
	}
}

// hearAura is someone getting an aura. It sounds good if that's good for you, whoever has it.
func (a *app) hearAura(e sim.Event, sign sim.Sign) {
	yours := e.Who == sim.You
	a.hear("auras/"+string(e.Aura), pick(sign.Good == yours, "boon", "curse"))
}
