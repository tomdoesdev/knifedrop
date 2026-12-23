package main

import (
	"fmt"
	"strings"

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
	Camp        []campChoice    `json:"camp"`        // what you can do between fights
	GoesOn      bool            `json:"goesOn"`      // send the same line again to keep going
	CanContinue bool            `json:"canContinue"` // there's a saved run to go back to
	Choice      headless.Choice `json:"choice"`      // what this run was started with
	options
}

// options is everything you can choose from before a run.
type options struct {
	Fights      []option `json:"fights"`
	Adventurers []option `json:"adventurers"`
	Weapons     []option `json:"weapons"`
	Offhands    []option `json:"offhands"`
}

// campChoice is a button, and the line it sends.
type campChoice struct {
	Name string        `json:"name"`
	Note string        `json:"note"`
	Key  string        `json:"key"`
	Line headless.Line `json:"line"`
}

type option struct {
	ID   any    `json:"id"`
	Name string `json:"name"`
}

func (s *server) view() view {
	v := view{
		View: player.Look(s.session.Run),
		Seed: s.session.Seed, File: s.session.File, Log: append([]string{}, s.log...), News: s.news, Hits: append([]hitView{}, s.hits...),
		Camp: []campChoice{}, Choice: s.session.Choice, options: allOptions(), CanContinue: s.canContinue(), GoesOn: s.goesOn,
	}
	v.Over = v.Over || s.session.Crashed != nil
	taken := map[string]bool{}
	for _, c := range v.Choices {
		key := choiceKeys[c.Command.Kind]
		if c.Leaves {
			key = "<" // so holding Enter can't end the run
		}
		if taken[key] {
			key = "" // it takes, or eats, the first thing on the list
		}
		taken[key] = true
		v.Camp = append(v.Camp, campChoice{Name: c.Name, Note: c.Note, Key: key, Line: headless.Record(s.session.Run, c.Command)})
	}
	return v
}

// choiceKeys are the keys that do each thing, so the page can show them.
var choiceKeys = map[sim.CommandKind]string{
	sim.BashDoor: "b", sim.PickUp: "g", sim.Pray: "p", sim.UseStairs: "Enter", sim.Wait: ".",
	sim.Rest: "r", sim.Eat: "f", sim.TakeIdol: "g", sim.NextFight: "Enter",
	sim.WalkOn: "Enter", sim.GoDown: "Enter",
}

func allOptions() options {
	o := options{
		Fights:      []option{},
		Adventurers: list(sim.Adventurers(), func(a sim.Adventurer) option { return option{a.ID, a.Name + ", " + a.Class.Kind().Name} }),
		Weapons:     list(sim.Weapons(), gearOption),
		Offhands:    list(sim.Offhands(), gearOption),
	}
	for i, k := range sim.Delves() {
		o.Fights = append(o.Fights, option{headless.PracticeFight() + len(sim.Dungeons()) + i + 1, "The row: " + k.Name + ". " + k.Text})
	}
	for i, k := range sim.Dungeons() {
		o.Fights = append(o.Fights, option{headless.PracticeFight() + i + 1, "Explore: " + k.Name})
	}
	o.Fights = append(o.Fights, option{0, fmt.Sprintf("%d fights in a row", len(sim.Encounters()))})
	for i, e := range sim.Encounters() {
		o.Fights = append(o.Fights, option{i + 1, describe(e)})
	}
	o.Fights = append(o.Fights, option{headless.PracticeFight(), describe(sim.Practice())})
	return o
}

// list is never nil, because the page needs a list even if it's empty.
func list[From any](from []From, show func(From) option) []option {
	shown := make([]option, 0, len(from))
	for _, each := range from {
		shown = append(shown, show(each))
	}
	return shown
}

func gearOption(g sim.GearKind) option { return option{g.ID, g.Name} }

func describe(e sim.Encounter) string {
	var names []string
	for _, enemy := range e.Enemies {
		names = append(names, enemy.Name())
	}
	return e.Name + ": " + strings.Join(names, ", ")
}
