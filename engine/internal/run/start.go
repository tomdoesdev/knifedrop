package run

import (
	"maps"
	"slices"

	"knifedrop/engine/player"
)

// Starts returns independent, fresh builds. The profile supplies availability,
// never the previous run's deck or current position.
func (c *Content) Starts(seed uint64, unlocked []string) []Start {
	var starts []Start
	for _, chapter := range slices.Sorted(maps.Keys(c.p.Chapters)) {
		if chapter != c.First(seed).Chapter && !slices.Contains(unlocked, chapter) {
			continue
		}
		for _, class := range slices.Sorted(maps.Keys(c.p.Classes)) {
			starts = append(starts, Start{Seed: seed, Class: class, Chapter: chapter})
		}
	}
	return starts
}
func (c *Content) Title(start Start) string {
	return c.p.Classes[start.Class].Title + " · " + c.p.Chapters[start.Chapter].Name
}

// Inventories lets a client check its windows before a run starts.
func (c *Content) Inventories() []player.Inventory {
	var out []player.Inventory
	for _, class := range slices.Sorted(maps.Keys(c.p.Classes)) {
		if window := c.p.Classes[class].Inventory; window != "" {
			out = append(out, player.Inventory{Class: class, Window: window, Containers: containers(c.p, class)})
		}
	}
	return out
}
func (c *Content) Chapter(id string) string { return c.p.Chapters[id].Name }

// Unlock identifies a potential change. Only a live session may publish it.
func (r *Run) Unlock() string {
	if r.live.Decision != Victory {
		return ""
	}
	return r.content.p.Chapters[r.start.Chapter].Next
}
