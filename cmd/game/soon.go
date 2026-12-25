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
	a.kit.prepare("halls/title", "halls/stone", "stops/lamp")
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
	if v.Undecided {
		a.soonRemembered(v.Trees)
	}
	if v.Row != nil {
		a.soonOnBoard(v.Row)
	}
}

func (a *app) soonRemembered(trees []player.Tree) {
	for _, t := range trees {
		if !t.Open {
			continue
		}
		for _, one := range t.Keystones {
			a.soonDealt(one.Cards)
		}
	}
}

func (a *app) soonDealt(cards []player.DeckCard) {
	for _, c := range cards {
		a.kit.prepare(a.kit.drawnOn(deckFace(c))...)
	}
}

func (a *app) soonOnBoard(r *player.Row) {
	a.kit.prepare("halls/"+r.ID, "map/cave", "rooms/empty", "rooms/wall", "rooms/broken")
	a.soonDealt(r.Found)
	for _, c := range cardsOn(r) {
		if c != nil {
			a.kit.prepare("rooms/" + string(c.Kind))
			a.kit.prepare(a.kit.drawnOn(rowFace(*c))...)
		}
	}
	if m := r.Map; m.To < len(m.Stops) {
		a.kit.prepare("stops/" + string(m.Stops[m.To].ID))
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
