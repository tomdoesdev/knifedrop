package main

import (
	"log"

	"knifedrop/engine"
	"knifedrop/session"
)

type sound struct {
	speaker *speaker
	soundBatch
	muted bool
}

func (a *stage) connect() {
	files, err := session.Assets("sound")
	if err != nil {
		log.Printf("No audio: %v", err)
		return
	}
	s, err := newSpeaker(files)
	if err != nil {
		log.Printf("No audio: %v", err)
		return
	}
	a.speaker = s
	s.stream.Play()
}

// Queue cues as the player sees each step so skipping never plays future hits.
func (a *stage) hear(id string) {
	if id != "" && a.speaker != nil {
		a.cues = append(a.cues, id)
	}
}

func (a *stage) listen() {
	if a.speaker == nil {
		return
	}
	s := a.speaker
	if s.fx.play(a.soundBatch, pick(a.muted, 0., .7)) {
		s.hush = 1
	}
	a.soundBatch = soundBatch{}
	s.bufferEffects()
	if err := s.score(a.track(), pick(a.muted, 0., .33)); err != nil {
		log.Printf("Music: %v", err)
		a.muted = true
	}
}

func (a *stage) track() string {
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
	"stow": "card", "unequip": "slide",
}

var cues = map[string]string{
	"turn": "card", "paid": "swing", "hit": "punch", "hurt": "hurt", "strike": "strike",
	"block": "block", "lasting": "block", "lose": "hurt", "break": "break", "roll": "move", "borrow": "move", "redraw": "discard",
	"aura": "cast", "cleanse": "discard", "grow": "cast", "split": "move", "shift": "move", "hold": "lift", "release": "move", "ability": "cast", "draw": "card", "later": "cast", "reveal": "found", "kept": "card",
}
