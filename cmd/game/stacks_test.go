package main

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/sim"
)

// Exercise the real session and hit zones together. This deal leaves a
// choice of peeking, buying, or fighting without touching either other pile.
func stackTable(t *testing.T) controls {
	t.Helper()
	c := newBoard(t, headless.Bringing{
		Classes: headless.Classes{Class: "debug_flipper"}, Adventurer: "debug_roller", Health: 27, Memories: 24, Threat: 38,
	}, headless.DelveSetup{ID: "debug_dungeon", Stacks: [][]string{{"debug_market", "debug_corner", "debug_robbers"}, {"debug_pack", "debug_chest"}, {"debug_vault"}}})
	c.frame(t, input{})
	return c
}

// A click on the old Pass target must reveal the second card without
// losing the first. Opening its reminder must be a local action.
func TestStackTargetingAndReview(t *testing.T) {
	c := stackTable(t)
	x, y := c.button(t, "pass1", true)
	c.click(t, "tool1")
	check.FatalIf(t, c.ptr.named("pass1") != nil, "targeting left a pass action")
	c.key(t, ebiten.KeyX)
	c.frame(t, input{x: x, y: y, pressed: true})
	c.frame(t, input{x: x, y: y, released: true})
	c.settle(t)
	p := c.view.Row.Stacks.Piles[0]
	check.FatalIf(t, p.Top.ID != "debug_market" || p.Below == nil || p.Below.ID != "debug_corner", "wrong pair after peek: %+v", p)
	check.FatalIf(t, c.view.Threat != 38 || c.view.Health != 27 || c.ptr.named("stack1") != nil, "peek changed resources or left a clickable card")
	c.key(t, ebiten.KeyEscape)
	c.button(t, "tool1", false)
	c.click(t, "below1")
	c.key(t, ebiten.KeyEnter)
	c.button(t, "stack1", true)
	check.FatalIf(t, c.view.Row.Stacks.Tools[1].Left != 1, "review spent a charge")
}

// A key can switch modes between mouse-down and mouse-up. Neither
// direction may redirect that release to the new meaning of the zone.
func TestStackPressCannotCrossModes(t *testing.T) {
	c := stackTable(t)
	x, y := c.button(t, "stack2", true)
	for _, key := range []ebiten.Key{ebiten.KeyL, ebiten.KeyEscape} {
		c.frame(t, input{x: x, y: y, pressed: true})
		c.key(t, key)
		c.frame(t, input{x: x, y: y, released: true})
		check.FatalIf(t, c.next != nil || c.view.Row.Stacks.Tools[0].Left != 1 || c.view.Row.Phase != sim.Browsing, "a stale press spent an item or started a fight")
	}
	c.button(t, "pass1", true)
}

// The held store's stock and the first-purchase charge survive being
// covered, then brought back by actually using the healing card.
func TestStackStoreAndSwap(t *testing.T) {
	c := stackTable(t)
	c.key(t, ebiten.Key1)
	c.settle(t)
	c.key(t, ebiten.Key1)
	c.settle(t)
	before := c.view.Row.Visit.Offers[0]
	check.FatalIf(t, !before.Sold || c.view.Threat != 39, "purchase did not settle: %+v", before)
	c.key(t, ebiten.KeyEnter)
	c.settle(t)
	c.key(t, ebiten.KeyH)
	c.key(t, ebiten.Key1)
	c.settle(t)
	c.button(t, "stack1", false)
	c.button(t, "stack2", true)
	c.button(t, "tool2", false)
	c.now += 300
	c.frame(t, input{})
	p := c.view.Row.Stacks.Piles[0]
	check.FatalIf(t, p.Top.ID != "debug_corner" || p.Below == nil || p.Below.ID != "debug_market", "wrong pair after swap: %+v", p)
	c.click(t, "stack1")
	c.settle(t)
	check.FatalIf(t, c.view.Health != 33 || c.view.Threat != 40 || !strings.Contains(c.scene.(*stackScene).message, "+6 health"), "missing healing result: health=%d, threat=%d, message=%q", c.view.Health, c.view.Threat, c.scene.(*stackScene).message)
	c.now += 300
	c.frame(t, input{})
	c.click(t, "stack1")
	c.settle(t)
	after := c.view.Row.Visit.Offers[0]
	check.FatalIf(t, !after.Sold || after.Name != before.Name || c.view.Row.Visit.Threat != 0, "the same shop forgot an earlier transaction")
	c.button(t, "offer0", false)
	c.key(t, ebiten.Key1)
	check.FatalIf(t, c.next != nil, "a sold offer still responded to a shortcut")
}

// A swapped enemy is still there and an invalid target, switching items,
// cancelling, or opening the deck never spends either charge.
func TestStackCancelAndBlindEnemySwap(t *testing.T) {
	c := stackTable(t)
	check.FatalIf(t, c.ptr.named("pass2") != nil, "enemy has a pass action")
	c.key(t, ebiten.KeyL)
	c.click(t, "tool2")
	c.click(t, "cancel")
	c.key(t, ebiten.KeyH)
	c.key(t, ebiten.KeyEscape)
	c.key(t, ebiten.KeyL)
	c.key(t, ebiten.KeyD)
	c.key(t, ebiten.KeyEscape)
	c.button(t, "pass1", true)
	c.button(t, "tool1", true)
	c.button(t, "tool2", true)
	c.key(t, ebiten.KeyH)
	c.click(t, "stack2")
	c.settle(t)
	p := c.view.Row.Stacks.Piles
	check.FatalIf(t, p[1].Top.ID != "debug_chest" || p[1].Below == nil || p[1].Below.ID != "debug_pack", "blind swap lost the enemy")
	check.FatalIf(t, p[0].Below != nil || p[2].Below != nil || c.view.Row.Stacks.Tools[0].Left != 1, "swap touched another pile or item")
	c.now += 300
	c.frame(t, input{})
	c.key(t, ebiten.KeyL)
	c.button(t, "stack2", false)
	c.key(t, ebiten.Key2)
	c.click(t, "cancel")
	c.button(t, "tool1", true)
	c.click(t, "pass2")
	c.settle(t)
	check.FatalIf(t, c.view.Row.Stacks.Piles[1].Top.ID != "debug_pack" || c.ptr.named("pass2") != nil, "the held enemy could be skipped")
}

// The visit can cap threat but must still offer both pieces of equipment
// before the unavoidable approach. Enter then starts real combat.
func TestStackVaultToKeeper(t *testing.T) {
	c := newBoard(t, headless.Bringing{Classes: headless.Classes{Class: "debug_first"}, Adventurer: "debug_marta", Threat: 94}, headless.DelveSetup{ID: "debug_dungeon", Stacks: [][]string{{"debug_vault"}, {"debug_hounds"}, {"debug_elite"}}})
	c.frame(t, input{})
	vault := c.view.Row.Stacks.Piles[0].Top
	check.FatalIf(t, vault.Threat != 10 || vault.Warning == "", "the player was not warned before visiting")
	c.click(t, "stack1")
	c.settle(t)
	c.click(t, "offer0")
	for range 2 {
		c.settle(t)
		c.click(t, "skip")
	}
	c.settle(t)
	check.FatalIf(t, c.view.Threat != 100 || c.view.Row.Phase != sim.Approaching || c.ptr.named("tool1") != nil, "no safe Keeper approach")
	c.key(t, ebiten.KeyE)
	c.click(t, "done")
	c.key(t, ebiten.KeyEnter)
	c.settle(t)
	check.FatalIf(t, !c.fighting() || len(c.view.Enemies) != 3 || c.view.Enemies[0].ID != "debug_ogre", "the Keeper fight did not start")
}

// At the threat limit a die choice must take effect before the Keeper
// interrupts. The player gets no opportunity to use another stack.
func TestStackEnchantBeforeKeeper(t *testing.T) {
	c := newBoard(t, headless.Bringing{
		Classes: headless.Classes{Class: "debug_flipper"}, Adventurer: "debug_roller", Threat: 99,
	}, headless.DelveSetup{ID: "debug_dungeon", Stacks: [][]string{{"debug_carver"}, {"debug_pack"}, {"debug_market"}}})
	c.frame(t, input{})
	c.click(t, "stack1")
	c.settle(t)
	c.click(t, "offer0")
	c.click(t, "die4")
	c.click(t, "confirm")
	c.settle(t)
	check.FatalIf(t, len(c.view.OwnDice[3].Marks) != 1, "missing enchantment on the fourth die: %+v", c.view.OwnDice)
	check.FatalIf(t, c.view.Threat != 100 || c.view.Row.Phase != sim.Approaching || c.ptr.named("stack3") != nil, "expected the Keeper after enchanting")
}

// This is a presentation-only change to the public frame. New labels,
// unknown art or omitted equipment must not change the input rules.
func TestStackAppearanceFallbacks(t *testing.T) {
	c := stackTable(t)
	s := c.view.Row.Stacks
	s.Piles[0].Art, s.Piles[0].Top.Art = "missing_pile", "missing_encounter"
	s.Tools[1].Art, s.Tools[1].Name, s.Tools[1].ID = "missing_tool", "Grapple", "grapple"
	s.Tools[0], s.Tools[1] = s.Tools[1], s.Tools[0]
	c.soon(c.view)
	c.frame(t, input{})
	c.key(t, ebiten.KeyH)
	check.FatalIf(t, c.scene.(*stackScene).equipment() != &s.Tools[0], "shortcut followed position instead of effect")
	c.key(t, ebiten.KeyEscape)
	s.Tools = s.Tools[:1]
	c.frame(t, input{})
	c.key(t, ebiten.KeyL)
	check.FatalIf(t, c.holding() || c.ptr.named("tool2") != nil, "an omitted tool remained accessible")
	c.click(t, "tool1")
	c.key(t, ebiten.KeyEscape)
	s.Tools = nil
	c.frame(t, input{})
	c.key(t, ebiten.KeyH)
	c.button(t, "stack1", true)
	check.FatalIf(t, c.holding() || c.ptr.named("tool1") != nil, "empty loadout still offered an item")
	duplicate := []player.Tool{{Effect: "peek"}, {Effect: "peek"}}
	check.FatalIf(t, toolKey(duplicate, 0) == toolKey(duplicate, 1), "tools with the same effect shared a key")
}
