package main

import "image/color"

// Every colour the game draws with. The colour of each meaning is in assets/look/look.json, and effects
// have their own in assets/look/moves. Nothing else says a colour by its number.

// The dark, from the darkest up.
var (
	ink    = hex("#0b090c") // the edge round everything
	dusk   = hex("#151113")
	stone  = hex("#231e1c")
	slate  = hex("#4a4238") // what the mouse is over
	shadow = hex("#4d463c") // the edge of a panel
	ridge  = hex("#5b554b") // the edge of a button, where the floor's dark
	fog    = hex("#8f8875") // what you can't use
	steel  = hex("#8f8a8c")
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
	blood  = hex("#b32a1b")
	red    = hex("#e4513a")
	rose   = hex("#e58a76")
	blue   = hex("#6cb0e2")
	green  = hex("#86ae58")
	violet = hex("#c274e6")
)

// A fight.
var (
	dull       = hex("#37332f") // a flag for something that won't hurt you
	dullWords  = hex("#a89e86")
	losing     = hex("#ff7a62") // health you're about to lose
	aqua       = hex("#8cc6c6") // a turn that's still to come, and anything imbued
	rankFloor  = hex("#1b1714") // a rank that nothing's happening to
	healthLost = hex("#2a1c19")
	healthFoe  = hex("#d2402c")
	flash      = hex("#bff4f7") // lightning
	coinBad    = hex("#ffd9d0")
	coinGood   = hex("#dcefff")
)

// The panel with your things in it.
var panelLine = hex("#322f2b") // the inner line

// A coloured ribbon binds an encounter's title, frame and action together.
var (
	fightRibbon = hex("#7c271d")
	eliteRibbon = hex("#573578")
	shopRibbon  = hex("#75441d")
	eventRibbon = hex("#255544")
	prizeRibbon = hex("#24546b")
	stackInk    = hex("#141018")
	stackPurple = hex("#dba4ff")
)

// Exertion.
var (
	amber    = hex("#e0a236")
	oil      = hex("#c98419") // what you have left
	oilGoing = hex("#5d3f16") // what the card you're holding would use
	oilLight = hex("#ffe2a0")
	oilOver  = hex("#8c2317") // the same, if it would overexert you
	glass    = hex("#17141a")
	lockIron = hex("#4a4540") // over what's locked
	lockEdge = hex("#77705f")
)

// Dice, and where they go.
var (
	boneShine  = hex("#f0e2bb") // the edge of a cut
	boneLight  = hex("#d9c89c") // by the lamp, and then further away
	boneWarm   = hex("#bfaa7c")
	boneDim    = hex("#94805a")
	boneDark   = hex("#64523d")
	boneBlack  = hex("#40332a")
	trayFloor  = hex("#19130f")
	socketDark = hex("#1b1512")
)

// A card, under its picture.
var (
	cardWords = hex("#cfc3a3")
	cardFace  = hex("#14110f") // the same as in docs/look/bake/page.js
	cardRing  = hex("#6d6656")
	cardDot   = hex("#6d6656")
	cardLine  = hex("#4d463c")
	cardBoost = hex("#3a2658") // behind anything that's better than usual
	starLit   = hex("#f0dca8")
	starUnlit = hex("#5b554b")
)

// The box that explains something.
var (
	tipFace  = hex("#14110f")
	tipEdge  = hex("#6d6656")
	tipWords = hex("#cfc3a3")
	tipQuiet = hex("#8f8875")
	tipFold  = hex("#4d463c") // between its columns
)

// Memory fragments.
var (
	shard       = hex("#bfe9f2")
	shardBright = hex("#e6fbfd")
	shardDeep   = hex("#1d5a63")
)

// The map. Lamplight is where you can go, red is an elite, and everything else is bare stone.
var ()
