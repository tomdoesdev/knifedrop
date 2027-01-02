package main

import "image/color"

// Every colour the game draws with. The colour of each meaning is in assets/look/look.json, and effects
// have their own in assets/look/moves. A few shades that only one drawing needs are beside it.

// The dark, from the darkest up.
var (
	ink   = hex("#0b090c") // the edge round everything
	slate = hex("#4a4238") // what the mouse is over
	ridge = hex("#5b554b") // the edge of a button, where the floor's dark
	fog   = hex("#8f8875") // what you can't use
	steel = hex("#8f8a8c")
)

// Light, and what you read by it.
var (
	white  = color.RGBA{255, 255, 255, 255}
	cream  = hex("#fff3d8")
	bone   = hex("#e6d9b8")
	pale   = hex("#f0dca8")
	candle = hex("#ffcf7a")
	lamp   = hex("#e0a236")
	ember  = hex("#ff9c4a")
)

// Harm, help and threat.
var (
	blue   = hex("#6cb0e2")
	blood  = hex("#b32a1b")
	red    = hex("#e4513a")
	rose   = hex("#e58a76")
	green  = hex("#86ae58")
	violet = hex("#c274e6")
)

// A fight.
var (
	losing     = hex("#ff7a62") // health you're about to lose
	aqua       = hex("#8cc6c6") // a turn that's still to come, and anything imbued
	rankFloor  = hex("#1b1714") // a rank that nothing's happening to
	healthLost = hex("#2a1c19")
	healthRisk = hex("#ffdc40") // The whole interval between current and forecast health.
	healthFoe  = hex("#d2402c")
	coinGood   = hex("#dcefff")
)

// A coloured ribbon binds an encounter's title, frame and action together.
var (
	fightRibbon = hex("#7c271d")
	eliteRibbon = hex("#573578")
	shopRibbon  = hex("#75441d")
	eventRibbon = hex("#255544")
	eventGlow   = hex("#4cdf92")
	prizeRibbon = hex("#24546b")
	prizeGlow   = hex("#43abff")
	stackInk    = hex("#141018")
	stackPurple = hex("#dba4ff")
)

// The colours that a panel's theme or a mark can ask for by name, so the Lua
// files never need a number.
var accents = map[string]color.RGBA{"gold": candle, "teal": aqua, "ember": ember, "violet": stackPurple}

// Dice, and where they go.
var (
	boneShine = hex("#f0e2bb") // the edge of a cut
	boneLight = hex("#d9c89c") // by the lamp, and then further away
	boneWarm  = hex("#bfaa7c")
	boneDim   = hex("#94805a")
	boneDark  = hex("#64523d")
	boneBlack = hex("#40332a")
	trayFloor = hex("#19130f")
)

// A card, under its picture.
var (
	attackBand  = hex("#ab2d20")
	attackRim   = hex("#ed7853")
	defenseBand = hex("#155d95")
	defenseRim  = hex("#63b4ec")
	cardFace    = hex("#14110f") // the same as in docs/look/bake/page.js
)
