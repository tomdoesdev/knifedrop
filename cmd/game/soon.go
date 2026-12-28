package main

import (
	"strings"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// What's likely to be on the screen soon, so that its pictures can be read before then. It only
// knows what the player does. Leaving something out is never wrong, only slower.

// soonAt is for a screen that isn't part of a run, and the one after it.
func (a *app) soonAt(scene string) {
	a.kit.prepare("halls/title", "halls/cell", "halls/passage", "cell/gate", "halls/stone", "stops/lamp", "cell/ring", "cell/link")
	a.kit.prepare(a.kit.parts("stranger")...)
	for _, one := range sim.Adventurers() {
		a.kit.prepare(a.kit.parts(string(one.ID))...)
	}
	if scene == "title" {
		return
	}
	a.kit.prepare("doors/lit")
	for _, d := range sim.Delves() {
		a.kit.prepare("doors/" + d.ID)
		a.kit.prepare(a.kit.parts(string(d.Keeper))...)
	}
}

// soon is for however things stand now.
func (a *app) soon(v player.View) {
	k := a.kit
	k.prepare("halls/stone", "halls/rays", "stops/lamp")
	for _, c := range v.Deck {
		k.prepare(k.drawnOn(deckFace(c))...)
	}
	for _, c := range v.Hand {
		k.prepare(k.drawnOn(handFace(c))...)
		k.prepare(placedArt(c.ID))
	}
	for _, e := range v.Enemies {
		k.prepare(k.parts(string(e.ID))...)
	}
	if v.Row != nil {
		a.soonOnBoard(v.Row)
	}
}

func (a *app) soonDealt(cards []player.DeckCard) {
	for _, c := range cards {
		a.kit.prepare(a.kit.drawnOn(deckFace(c))...)
	}
}

func (a *app) soonOnBoard(r *player.Row) {
	a.kit.prepare("halls/"+r.ID, "map/cave")
	a.soonDealt(r.Found)
	for _, c := range cardsOn(r) {
		if c != nil {
			a.kit.prepare("rooms/" + string(c.Kind))
			a.kit.prepare(a.kit.drawnOn(rowFace(*c))...)
		}
	}
	a.soonAtStops(r)
}

// soonAtStops is whoever's on the map, and what's at the stops you could reach next.
func (a *app) soonAtStops(r *player.Row) {
	for _, s := range r.Map.Stops {
		if s.Elite != nil {
			a.kit.prepare(a.kit.parts(string(s.Elite.Leader))...)
		}
	}
	if r.Map.From < len(r.Map.Stops) {
		for _, to := range r.Map.Stops[r.Map.From].Paths {
			a.kit.prepare("stops/" + string(r.Map.Stops[to].ID))
		}
	}
	if r.Visit != nil {
		a.kit.prepare("stops/" + string(r.Visit.ID))
	}
}

// drawnOn is the pictures it takes to put a card together.
func (k *kit) drawnOn(f face) []string {
	frame := "frames/" + f.Frame
	names := []string{frame, frame + "-window", frame + "-shadow", f.Art}
	for _, id := range f.Who {
		names = append(names, k.parts(string(id))...)
	}
	return names
}

// parts is the pictures someone's made of.
func (k *kit) parts(id string) []string {
	who := k.puppet(id)
	names := make([]string, len(who.Parts))
	for i, part := range who.Parts {
		names[i] = partOf(who, part)
	}
	return names
}

func partOf(who *look.Puppet, part look.Part) string {
	return "people/" + who.ID + "/" + strings.TrimSuffix(part.File, ".png")
}
