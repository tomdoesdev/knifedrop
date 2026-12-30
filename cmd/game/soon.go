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
func (a *ui) soonAt(s scene) {
	clear(a.kit.wanted)
	a.kit.prepare("halls/title", "halls/cell", "halls/passage", "cell/gate", "stops/lamp")
	a.kit.prepare(a.kit.parts("stranger")...)
	for _, one := range a.catalog.Adventurers() {
		a.kit.prepare(a.kit.parts(string(one.ID))...)
	}
	if _, doors := s.(*doorScene); doors {
		a.soonDoors()
	}
}

// The escape animation gives the doors and keepers time to load.
// Don't reserve that memory while choosing a prisoner.
func (a *ui) soonDoors() {
	a.kit.prepare("halls/stone", "doors/lit")
	for _, d := range a.catalog.Delves() {
		a.kit.prepare("doors/" + d.ID)
		a.kit.prepare(a.kit.parts(string(d.Keeper))...)
		a.soonPreview(a.preview(d))
	}
}

// Load only the symbols actually used on a door.
func (a *ui) soonPreview(d entrance) {
	if d.Stacks != nil {
		for _, pile := range d.Stacks.Piles {
			a.kit.prepare("stacks/piles/" + pile.Art)
		}
	}
	for _, room := range d.rooms {
		a.kit.prepare("rooms/"+string(room.Kind(a.catalog).Kind), "board/"+string(room))
	}
}

// Standalone scenarios have no dungeon to supply the backdrop.
func hallName(row *player.Row) string {
	if row == nil {
		return "halls/crown"
	}
	return "halls/" + row.ID
}

// soon is for however things stand now.
func (a *app) soon(v player.View) {
	k := a.kit
	clear(k.wanted)
	k.prepare(k.parts(a.whoYouAre())...)
	if v.Ending != "" {
		k.soonEnding(v)
		return
	}
	k.prepare(hallName(v.Row))
	k.prepare("halls/stone", "halls/rays", "stops/lamp", "lamp/tank", "lamp/flame", "lamp/smoke")
	k.prepare(k.look.EffectPictures()...)
	// Keep the common fight controls ready while a room is being chosen.
	// Starting directly in a fight uses the same preparation.
	k.prepare("symbols/end_turn", "symbols/step", "symbols/draw", "symbols/drop", "symbols/swap", "symbols/hurt", "symbols/scroll")
	k.soonAuras(v.Auras)
	a.soonDealt(v.Deck)
	for _, c := range v.Hand {
		k.prepare(k.drawnOn(handFace(c))...)
		k.prepare(placedArt(c.ID))
	}
	for _, e := range v.Enemies {
		k.prepare(k.parts(string(e.ID))...)
		k.soonAuras(e.Auras)
		k.prepare(signArt(nil, e.Signs)...)
	}
	if v.Row != nil {
		a.soonOnBoard(v.Row)
	}
}

// Passive auras also check for a coin to decide whether to display it.
func (k *kit) soonAuras(auras []player.Aura) {
	for _, aura := range auras {
		k.prepare("coins/" + string(aura.ID))
	}
}

// signArt mirrors the symbols and status coins drawn on cards and plans.
func signArt(names []string, lines []sim.Signs) []string {
	for _, line := range lines {
		for _, sign := range line {
			names = append(names, pick(sign.Coin, "coins/", "symbols/")+sign.Means)
		}
	}
	return names
}

// The ending uses the adventurer and at most one opponent. Loading the
// board or deck again would pin the finished run's textures.
func (k *kit) soonEnding(v player.View) {
	if v.Won {
		k.prepare("halls/won")
		return
	}
	k.prepare("halls/title", "stops/lamp", "lamp/tank", "lamp/flame", "lamp/smoke")
	if len(v.Enemies) > 0 {
		k.prepare(k.parts(string(v.Enemies[0].ID))...)
	}
}

// Use one spare album slot per frame after visible art has loaded. Opening
// a large deck then needs only the missing faces. Never evict to prefetch.
func (a *runUI) warmDeck() {
	k := a.kit
	if a.deckIndex >= len(a.view.Deck) || a.view.Ending != "" || len(k.coming) > 0 || len(k.cards.pages) >= k.cards.most {
		return
	}
	k.cardImage(deckFace(a.view.Deck[a.deckIndex]), .25)
	a.deckIndex++
}

func (a *app) soonDealt(cards []player.DeckCard) {
	if len(cards) > 0 {
		a.kit.prepare("symbols/"+sim.SignStar, "symbols/"+sim.SignAttackCard, "symbols/loud", "symbols/bag")
	}
	for _, c := range cards {
		a.kit.prepare(a.kit.drawnOn(deckFace(c))...)
	}
}

func (a *app) soonOnBoard(r *player.Row) {
	a.soonDealt(r.Found)
	if r.Stacks != nil {
		a.kit.soonStacks(r.Stacks)
	}
	for _, c := range cardsOn(r) {
		if c != nil {
			a.kit.prepare(a.kit.roomArt(*c)...)
		}
	}
	if r.Visit != nil {
		a.kit.prepare("stops/" + string(r.Visit.ID))
	}
}

// roomArt is the pictures of a place on the grid, and whoever's in it.
func (k *kit) roomArt(c player.RowCard) []string {
	names := []string{"rooms/" + roomOf(c.Kind), "symbols/" + cardSign(c.ID, c.Kind)}
	switch {
	case c.Kind == sim.Stopping:
		names = append(names, "stops/"+string(c.ID))
	case !c.Hidden && len(c.Who) == 0:
		names = append(names, "board/"+string(c.ID))
	}
	for _, id := range c.Who {
		names = append(names, k.parts(string(id))...)
	}
	return names
}

// drawnOn is the pictures it takes to put a card together.
func (k *kit) drawnOn(f face) []string {
	frame := "frames/" + f.Frame
	names := []string{frame, frame + "-window", frame + "-shadow", f.Art}
	names = signArt(names, f.Lines)
	names = captionArt(names, f.Words)
	names = captionArt(names, f.Critical)
	for _, id := range f.Who {
		names = append(names, k.parts(string(id))...)
	}
	return names
}

// parts is the pictures someone's made of.
func (k *kit) parts(id string) []string {
	return k.partNames(k.puppet(id))
}

// Drawing and preloading share the same ordered list of asset paths.
func (k *kit) partNames(who *look.Puppet) []string {
	if names, ok := k.images[who]; ok {
		return names
	}
	names := make([]string, len(who.Parts))
	for i, part := range who.Parts {
		names[i] = partOf(who, part)
	}
	k.images[who] = names
	return names
}

func partOf(who *look.Puppet, part look.Part) string {
	return "people/" + who.ID + "/" + strings.TrimSuffix(part.File, ".png")
}

// Custom art shares the same asynchronous preparation as built-in symbols.
func captionArt(names []string, caption sim.Description) []string {
	for _, span := range caption {
		if span.Image != "" {
			names = append(names, span.Image)
		}
		if span.Icon != "" {
			names = append(names, "symbols/"+span.Icon)
		}
	}
	return names
}
