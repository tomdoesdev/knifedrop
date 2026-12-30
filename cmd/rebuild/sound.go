package main

import (
	"log"
	"os"

	"knifedrop/engine"
)

// Keep cmd/game's continuous mixer and fades. Cues follow presentation
// steps, not simulation time, so a skip cannot play a burst of future hits.
type cue []string

const mostAtOnce = 5

type sound struct {
	speaker *speaker
	soundBatch
	muted bool
}

func (a *app) connect() {
	s, err := newSpeaker(os.DirFS("assets/sound"), a.kit.look.Dread().Settles)
	if err != nil {
		log.Printf("No audio: %v", err)
		return
	}
	a.speaker = s
	s.stream.Play()
}

func (a *app) hear(id string) {
	if id != "" && a.speaker != nil {
		a.cues = append(a.cues, cue{id})
	}
}

func (a *app) listen() {
	if a.speaker == nil {
		return
	}
	s := a.speaker
	if s.fx.play(a.soundBatch, pick(a.muted, 0., .7)) {
		s.hush = 1
	}
	a.soundBatch = soundBatch{}
	s.bufferEffects()
	tune := a.track()
	if err := s.score(tune, map[string]float64{tune: 1}, pick(a.muted, 0., .33)); err != nil {
		log.Printf("Music: %v", err)
		a.muted = true
	}
}

func (a *app) track() string {
	switch a.view.Decision {
	case "":
		return "title"
	case engine.Camp:
		return "camp"
	case engine.Fight, engine.Pick:
		return pick(a.view.Active.Kind == "boss", "keeper", "fight")
	case engine.Victory:
		return "escaped"
	case engine.Defeat:
		return "died"
	default:
		return "dungeon"
	}
}

var commands = map[string]string{
	"claim": "earned", "peek": "lantern", "swap": "slide", "upgrade": "remembered",
	"rest": "rested", "enter": "open", "forget": "discard",
}

var cues = map[string]string{
	"turn": "card", "paid": "swing", "hit": "punch", "hurt": "hurt", "strike": "strike",
	"block": "block", "break": "break", "roll": "move", "borrow": "move", "redraw": "discard",
	"ability": "cast", "reveal": "found", "kept": "card",
}
