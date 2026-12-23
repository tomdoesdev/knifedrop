package main

import (
	"strconv"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// view is everything the page needs: what the player knows, and a little about
// the page itself.
type view struct {
	player.View
	Seed        uint64          `json:"seed"`
	File        string          `json:"file"`
	Log         []string        `json:"log"`
	News        int             `json:"news"`        // how many of the log's lines are from the last thing you did
	Hits        []hitView       `json:"hits"`        // what to show from it
	Choices     []choice        `json:"choices"`     // what you can do between fights
	CanContinue bool            `json:"canContinue"` // the game broke, but there's a save to go back to
	Choice      headless.Choice `json:"choice"`      // what this run was started with
	options
}

// options is everything you can choose from before a run.
type options struct {
	Delves      []option `json:"delves"`
	Adventurers []option `json:"adventurers"`
	Weapons     []option `json:"weapons"`
	Offhands    []option `json:"offhands"`
}

// choice is a button, and the line it sends.
type choice struct {
	Name string        `json:"name"`
	Note string        `json:"note"`
	Key  string        `json:"key"`
	Line headless.Line `json:"line"`
}

type option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Text string `json:"text"`
}

func (s *server) view() view {
	v := view{
		View: player.Look(s.session.Run),
		Seed: s.session.Seed, File: s.session.File, Log: append([]string{}, s.log...), News: s.news, Hits: append([]hitView{}, s.hits...),
		Choices: []choice{}, Choice: s.session.Choice, options: allOptions(), CanContinue: s.canContinue(),
	}
	v.Over = v.Over || s.session.Crashed != nil
	taken, paths := map[string]bool{}, 0
	for _, c := range v.View.Choices {
		key := choiceKeys[c.Command.Kind]
		if c.Command.Kind == sim.TakePath {
			paths++
			key = strconv.Itoa(paths)
		}
		if taken[key] {
			key = "" // it eats the first thing on the list
		}
		taken[key] = true
		v.Choices = append(v.Choices, choice{Name: c.Name, Note: c.Note, Key: key, Line: headless.Record(s.session.Run, c.Command)})
	}
	return v
}

// choiceKeys are the keys that do each thing, so the page can show them.
var choiceKeys = map[sim.CommandKind]string{
	sim.Rest: "r", sim.Eat: "f", sim.WalkOn: "Enter", sim.OpenUp: "o",
}

func allOptions() options {
	return options{
		Delves:      list(sim.Delves(), func(d sim.DelvePlan) option { return option{d.ID, d.Name, d.Text} }),
		Adventurers: list(sim.Adventurers(), func(a sim.Adventurer) option { return option{string(a.ID), a.Name, a.Class.Kind().Name} }),
		Weapons:     list(sim.Weapons(), gearOption),
		Offhands:    list(sim.Offhands(), gearOption),
	}
}

// list is never nil, because the page needs a list even if it's empty.
func list[From any](from []From, show func(From) option) []option {
	shown := make([]option, 0, len(from))
	for _, each := range from {
		shown = append(shown, show(each))
	}
	return shown
}

func gearOption(g sim.GearKind) option { return option{ID: g.ID, Name: g.Name} }
