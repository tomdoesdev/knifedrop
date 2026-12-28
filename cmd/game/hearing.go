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
	noises  map[sim.EventKind]func(*app, sim.Event)
	cues    []cue
	tune    string // the music that's playing
	before  state
}

// state is what's in your hands, and in front of you. Picking things up and opening them makes a
// sound however you did it, so it's noticed here, and not wherever you could do it from.
type state struct {
	over    string
	holding bool
}

func (a *app) state() state { return state{a.over, a.holding()} }

// hear plays a sound at the end of this tick.
func (a *app) hear(names ...string) { a.cues = append(a.cues, names) }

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
	if err := a.speaker.score(a.tune, volume(a.prefs.Music)*musicLoud); err != nil {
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
		a.hear(pick(now.over == "", "close", "open"))
	case now.holding && !was.holding:
		a.hear("lift")
	case was.holding && !now.holding && a.next == nil: // you didn't do anything with it
		a.hear("put_down")
	}
}

// volume is how loud each of the choices in the settings is.
func volume(chosen int) float64 { return []float64{0, .35, .7, 1}[max(0, min(3, chosen))] }

// musicLoud leaves room for everything else to be louder.
const musicLoud = .55

// click is pressing something. If that didn't make a sound of its own, it's a tap.
func (a *app) click(z *zone) {
	was, heard := a.state(), len(a.cues)
	z.do()
	if a.state() == was && len(a.cues) == heard && z.id != "stone" && z.id != "away" {
		a.hear("press")
	}
}

// tuneNow is the music for wherever you are. Walking and choosing don't have their own, so it
// doesn't keep changing between one fight and the next.
func (a *app) tuneNow() string {
	if a.scene != "run" {
		return "title"
	}
	switch where := a.where(); where {
	case "end":
		return pick(a.view.Won, "escaped", "died")
	case "fight":
		return pick(a.tune == "keeper" || a.keeperHere(), "keeper", "fight")
	case string(sim.Routing), string(sim.Placing):
		return "stair"
	case "stop":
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
		if slices.ContainsFunc(sim.Delves(), func(d sim.DelvePlan) bool { return string(d.Keeper) == string(e.ID) }) {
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

// makingNoise is the sound of each thing that can happen. It starts at the same moment as what you
// see, so if it has to wait for a fist to land, that's in events.go.
func makingNoise() map[sim.EventKind]func(*app, sim.Event) {
	return map[sim.EventKind]func(*app, sim.Event){
		sim.CardPlayed:    func(a *app, e sim.Event) { a.hear("card"); a.hearCard(e.Card.ID) },
		sim.ItemUsed:      sounds("equipped"),
		sim.AbilityUsed:   sounds("rest"),
		sim.CardCleared:   sounds("discard"),
		sim.HandDiscarded: sounds("discard"), sim.CardFaded: sounds("discard"),
		sim.CardEarned:  sounds("earned"),
		sim.CardAdded:   sounds("bad_card"),
		sim.Overexerted: sounds("overexert"),
		sim.PipsLocked:  sounds("locked"),

		sim.EnemyHurt:     func(a *app, e sim.Event) { a.hear(pick(e.Amount >= aLot, "hit_hard", "hit")) },
		sim.AuraHurt:      func(a *app, e sim.Event) { a.hear("types/"+string(e.Type), pick(e.Who == sim.You, "hurt", "hit")) },
		sim.EnemyDied:     func(a *app, e sim.Event) { a.hear("killed"); a.hearVoice(e.Who) },
		sim.EnemyBroken:   sounds("break"),
		sim.EnemyDelayed:  sounds("delayed"),
		sim.EnemyLostTurn: sounds("stunned"),
		sim.EnemyMissed:   sounds("miss"),
		sim.EnemyPrepared: (*app).hearPrepared,
		sim.EnemyWoundUp:  sounds("wind_up"),
		sim.EnemyHealed:   sounds("healed"),
		sim.EnemyPushed:   sounds("move"),
		sim.EnemyDragged:  sounds("move"),
		sim.EnemyMoved:    sounds("move"),
		sim.EnemyJoined:   sounds("joined"),
		sim.EnemyRose:     sounds("joined"),
		sim.HitStopped:    sounds("blocked"),
		sim.AuraRefused:   sounds("no"),

		sim.PlayerAttacked: (*app).hearSwing,
		sim.AttackDodged:   (*app).hearSwing,

		sim.BlockGained:     sounds("guard"),
		sim.BlockKept:       sounds("guard"),
		sim.Healed:          sounds("healed"),
		sim.ExertionLowered: sounds("breath"),
		sim.StrikeLanded:    sounds("strike"),
		sim.CardPlaced:      sounds("placed"),
		sim.PlacedMoved:     sounds("placed"),
		sim.PlacedLost:      sounds("killed"),
		sim.TurnStarted:     sounds("turn"),

		sim.FightStarted: sounds("fight"),
		sim.FightEnded: func(a *app, e sim.Event) {
			if e.Name == string(sim.Won) {
				a.hear("won")
			}
		},
		sim.KeeperMet:     sounds("keeper"),
		sim.ThreatRose:    sounds("noticed"),
		sim.ThreatChanged: louder("threat"),
		sim.NoiseMade:     louder("threat"),

		sim.CardsOffered:     sounds("memory"),
		sim.CardChosen:       sounds("card"),
		sim.SpareKept:        sounds("card"),
		sim.FragmentsOffered: sounds("remembered"),
		sim.FragmentFound:    sounds("memory"),
		sim.NewClass:         sounds("remembered"),
		sim.MemoriesGained:   sounds("memories"),
		sim.MemoriesSpent:    sounds("treasure"),
		sim.CardStarred:      sounds("earned"),
		sim.CardForgotten:    sounds("discard"),
		sim.ImbueSlotGained:  sounds("equipped"),
		sim.Rested:           sounds("rested"),
		sim.ItemFound:        sounds("found"),
		sim.SlotGained:       sounds("equipped"),
		sim.TreasureGathered: sounds("treasure"),
		sim.CollarFound:      sounds("treasure"),
		sim.StrainGained:     sounds("bad_card"),
		sim.StrainRested:     sounds("breath"),
		sim.Wounded:          sounds("hurt"),
	}
}

func sounds(name string) func(*app, sim.Event) {
	return func(a *app, _ sim.Event) { a.hear(name) }
}

// louder is only for when there's more of something, and not for being told there's none.
func louder(name string) func(*app, sim.Event) {
	return func(a *app, e sim.Event) {
		if e.Amount > 0 {
			a.hear(name)
		}
	}
}

// hearChain is someone in the cell getting up. Sitting back down is quiet, because someone else gets
// up at the same time.
func (a *app) hearChain(up bool) {
	if up {
		a.hear("chain")
	}
}

// hearLamp is a lamp in the cell coming on. It goes out without a sound.
func (a *app) hearLamp(lit bool) {
	if lit {
		a.hear("lantern")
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
