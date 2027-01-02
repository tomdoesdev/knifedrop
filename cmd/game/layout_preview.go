package main

import (
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
	"knifedrop/engine/player"
)

// A preview holds only public example data and local navigation. It has
// no profile, run, or command dispatcher, even when launched with -dir.
type layoutPreview struct {
	index           int
	guides          bool
	problem, notice string
	title           string
	region, panel   dialog.Rect
	small           []dialog.Rect
}

type example struct {
	title    string
	panel    string
	view     engine.View
	controls []engine.Command
}

// Keep each identity distinct, especially when testing lookalike rewards.
func examples() []example {
	glove := engine.Item{ID: 1, Name: "Studded glove", Text: "After a direct hit, deal 2 more damage."}
	short := engine.Room{ID: 1, Prize: glove.Name, Benefit: glove.Text}
	long := engine.Room{ID: 1, Prize: "The lantern of the last watch", Benefit: "When a new fight begins, gain 2 block for each unused charge on your exploration items. An empty lantern still lights the path back to camp."}
	claim := []engine.Command{{Action: "claim", Source: 1}}
	cards := []engine.Card{}
	keep := []engine.Command{}
	for i := engine.ID(1); i <= 3; i++ {
		cards = append(cards, engine.Card{ID: i, Name: "Jab", Art: "jab", Cost: "any", Damage: 12})
		keep = append(keep, engine.Command{Action: "keep", Source: i})
	}
	offered, takes := slices.Clone(cards), slices.Clone(claim)
	for i := range offered {
		offered[i].ID = engine.ID(-i - 1)
		takes = append(takes, engine.Command{Action: "claim", Source: 1, Branch: i + 1})
	}
	bag := []engine.Item{glove, {ID: 2, Name: "Ember charm", Text: "Gain 2 block at the start of a fight."}, {ID: 3, Name: "Gilded compass", Text: "Find 1 extra coin in chests."}, {ID: 4, Name: long.Prize, Text: long.Benefit}}
	base := []example{
		{"Reward", "", engine.View{Decision: engine.Reward, Active: short}, claim},
		{"Long reward", "", engine.View{Decision: engine.Reward, Active: long}, claim},
		{"Card reward", "", engine.View{Decision: engine.Reward, Active: short, Offers: offered}, takes},
		{"Three matching offers", "", engine.View{Decision: engine.Pick, Offers: cards}, keep},
		{"Empty bag", "gear", engine.View{Decision: engine.Table}, nil},
		{"Full bag", "gear", engine.View{Decision: engine.Table, Gear: bag}, nil},
	}
	base = append(base, visitSamples(glove, cards)...)
	base = append(base, diceSamples()...)
	return append(base, collectionSamples(bag)...)
}

var (
	sampleGrow = player.Carving{Enchant: "Grow", EnchantID: "grow"}
	sampleWarm = player.Carving{Binding: "Warm"}
)

// Your dice, with every part that a die can have. One face and one die already
// have what you're placing, so there are places that you can't choose.
func sampleDice() []engine.Die {
	dice := make([]engine.Die, 4)
	for i := range dice {
		dice[i] = engine.Die{ID: engine.ID(i + 1), Name: "Bone die"}
		for f := range dice[i].Faces {
			dice[i].Faces[f] = engine.Roll{Die: dice[i].ID, Face: f + 1, Value: f + 1, Faces: [6]int{1, 2, 3, 4, 5, 6}}
		}
	}
	dice[1] = sampleWarm.Put(sampleGrow.Put(dice[1], 2), 0)
	dice[1].Explains = []engine.Condition{{Name: "Warm", Effects: []string{"When you roll it · Gain 1 block"}}, {Name: "Grow", Effects: []string{"Each turn you hold it · Add 1 to its number"}}}
	dice[2] = player.Carving{Mark: "Ember", MarkID: "ember"}.Put(sampleGrow.Put(dice[2], 6), 6)
	return dice
}

// SampleSpots is where a die can take Grow or Warm.
func sampleSpots(d engine.Die) (carve, bind []engine.Command) {
	for i, face := range d.Faces {
		if face.Enchant != sampleGrow.Enchant {
			carve = append(carve, engine.Command{Action: "carve", Source: d.ID, Branch: i + 1})
		}
	}
	if d.Binding != sampleWarm.Binding {
		bind = append(bind, engine.Command{Action: "bind", Source: d.ID})
	}
	return carve, bind
}

func diceSamples() []example {
	dice := sampleDice()
	carve := []engine.Command{{Action: "decline"}}
	bind, borrow := slices.Clone(carve), []engine.Command{}
	combat := engine.Combat{LoanOpen: true}
	for i, d := range dice {
		faces, whole := sampleSpots(d)
		carve, bind = append(carve, faces...), append(bind, whole...)
		borrow = append(borrow, engine.Command{Action: "borrow", Source: d.ID})
		up := d.Faces[i]
		up.ID = 10 + d.ID
		combat.Rolls = append(combat.Rolls, up)
	}
	placing := func(c player.Carving, text string) engine.View {
		return engine.View{Decision: engine.Carve, Dice: dice, Active: engine.Room{ID: 7, Name: "A warm chest", Kind: "chest", Carving: c, Details: text}}
	}
	return []example{
		{"Carve a face", "", placing(sampleGrow, "Grow: Each turn you hold it · Add 1 to its number."), carve},
		{"Bind a die", "", placing(sampleWarm, "Warm: When you roll it · Gain 1 block."), bind},
		{"Your dice", "dice", engine.View{Decision: engine.Table, Dice: dice}, nil},
		{"Borrow a die", "loan", engine.View{Decision: engine.Fight, Dice: dice, Combat: &combat}, borrow},
	}
}

// Exercise both sides of the price boundary without needing a save.
func visitSamples(item engine.Item, cards []engine.Card) []example {
	rest := []engine.Command{{Action: "leave"}, {Action: "rest", Source: 4}}
	camp := engine.View{Decision: engine.Camp, Active: engine.Room{ID: 4, Name: "Camp", Kind: "camp"}, Heal: 16, Deck: cards}
	shop := engine.View{Decision: engine.Visit, Active: engine.Room{ID: 5, Name: "Trader", Kind: "shop", Price: 4, Prize: item.Name, Benefit: item.Text}, Coins: 1}
	event := engine.View{Decision: engine.Visit, Active: engine.Room{ID: 6, Name: "Buried ring", Kind: "bargain", MaxCost: 10, Prize: item.Name, Benefit: item.Text}, Threat: 2, MaxThreat: 3, NextDanger: "archers gain a second shot"}
	forget := []engine.Command{}
	for _, c := range cards {
		forget = append(forget, engine.Command{Action: "forget", Source: c.ID})
	}
	accept := []engine.Command{{Action: "leave"}, {Action: "accept", Source: 6}}
	capped, paid := event, shop
	capped.Threat = capped.MaxThreat
	paid.Coins = 6
	lesson := paid
	lesson.Offers = slices.Clone(cards[:1])
	lesson.Offers[0].ID = -1
	return []example{
		{"Camp", "", camp, append(rest, forget...)},
		{"Rest only", "", camp, rest},
		{"Shop with a card", "", lesson, []engine.Command{{Action: "leave"}, {Action: "buy", Source: 5}}},
		{"Short on coins", "", shop, []engine.Command{{Action: "leave"}}},
		{"Threat offer", "", event, accept},
		{"At maximum threat", "", capped, accept},
		{"Trader", "", paid, []engine.Command{{Action: "leave"}, {Action: "buy", Source: 5}}},
		{"Forget a card", "forgetting", camp, forget},
	}
}

// Repeated cards and ingredients expose paging and identity errors.
func collectionSamples(bag []engine.Item) []example {
	deck := engine.View{Decision: engine.Table, Upgrades: 1}
	var upgrades []engine.Command
	for id := engine.ID(10); id < 19; id++ {
		card := engine.Card{ID: id, Name: "Jab", Art: "jab", Cost: "any", Damage: 12}
		heavy, quick := card, card
		heavy.Name, heavy.Damage = "Heavy Jab", 24
		quick.Name, quick.Cost = "Quick Jab", "free"
		card.Upgrades = []engine.Card{heavy, quick}
		deck.Deck = append(deck.Deck, card)
		for b := 1; b <= 2; b++ {
			upgrades = append(upgrades, engine.Command{Action: "upgrade", Source: id, Branch: b})
		}
	}
	forge := engine.View{Decision: engine.Visit, Active: engine.Room{ID: 5, Name: "Blacksmith", Kind: "smith"}, Gear: bag}
	commands := []engine.Command{{Action: "leave"}}
	for _, pair := range [][2]engine.ID{{1, 2}, {1, 3}, {2, 3}, {1, 4}} {
		forge.Merges = append(forge.Merges, player.Merge{Left: pair[0], Right: pair[1], Name: "Forged gauntlet", Text: "After a direct hit, deal 4 more damage."})
		commands = append(commands, engine.Command{Action: "combine", Source: pair[0], Target: pair[1]})
	}
	return []example{{"Deck", "deck", deck, upgrades}, {"Blacksmith", "", forge, commands}}
}

var samples = examples()

// The preview has every inventory window, whichever ones the classes use.
func (a *app) examples() []example {
	return append(slices.Clone(samples), inventorySamples(a.kit.dialogues)...)
}

// Switching examples resets hover and page state, leaving the skin intact.
func (a *app) sample(index int) {
	a.clear()
	s := a.layoutDemo
	all := a.examples()
	s.index = (index + len(all)) % len(all)
	item := all[s.index]
	s.title = fmt.Sprintf("%d/%d   %s", s.index+1, len(all), item.title)
	a.movesOf = a.sampleMoves
	a.view, a.choices, a.panel = item.view, item.controls, item.panel
	a.view.Hall, a.view.Art = "cell", "marta"
	a.view.Chapter, a.view.HP, a.view.MaxHP = "The Gaol", 28, 50
	a.forecasts = map[engine.Command]engine.Forecast{}
	for _, c := range a.choices {
		a.forecasts[c] = sampleForecast(c.Action, a.view)
	}
	s.notice = ""
}

// Example outcomes are fixtures, never a second resolver. A preview
// has neither the player's save nor an engine transaction to consult.
func sampleForecast(action string, v engine.View) engine.Forecast {
	switch action {
	case "buy":
		return engine.Forecast{Coins: 2}
	case "rest":
		return engine.Forecast{HP: 44}
	case "accept":
		if v.Threat == v.MaxThreat {
			return engine.Forecast{Threat: 3, HP: 28, MaxHP: 40}
		}
		return engine.Forecast{Threat: 3, HP: 28, MaxHP: 50}
	}
	return engine.Forecast{Incoming: 7}
}

// Validate every sheet before swapping the map. Keep the last good layout
// and its focus usable while an author fixes a typo on disk.
func (a *app) reloadLayouts(files fs.FS) {
	sheets, err := dialog.Load(files)
	if err == nil {
		err = checkInventories(a.content.Inventories(), sheets)
	}
	binds, wrong := binding.Load(files)
	if err = errors.Join(err, wrong); err != nil {
		a.layoutDemo.problem = err.Error()
		return
	}
	a.kit.dialogues, a.binds = sheets, binds
	a.moveFocus(zone{})
	a.reflowSample()
	a.layoutDemo.problem = ""
	a.layoutDemo.notice = "Reloaded"
}

// Keep the inspected copy and rebind its page even when the author
// changes the row count. The sample itself is independent of the skin.
func (a *app) reflowSample() {
	switch a.inspect.kind {
	case "forge":
		a.page = a.kit.dialogues["recipes"].PageOf(int(a.inspect.id))
	case "improve":
		i := slices.IndexFunc(a.view.Deck, func(card engine.Card) bool { return card.ID == a.inspect.id })
		a.page = a.kit.dialogues["deck"].PageOf(i)
	}
}

func (a *app) previewInput() error {
	place := pick(a.carry.id == 0, binding.Preview, a.where())
	switch act := a.wanted(place); {
	case act != "":
		return a.previewDo(act)
	case !a.bagPointer() && a.in.pressed:
		a.pointerClick(a.under())
	}
	return nil
}

func (a *app) previewDo(act binding.Action) error {
	s := a.layoutDemo
	switch act {
	case binding.Back:
		return a.leavePreview()
	case binding.Cancel:
		a.carry = bagHand{}
	case binding.NextSample:
		a.sample(s.index + 1)
	case binding.PreviousSample:
		a.sample(s.index - 1)
	case binding.Guides:
		s.guides = !s.guides
	case binding.Reload:
		a.reloadLayouts(a.kit.files)
	default:
		if !a.bagDo(act) {
			a.dialogueDo(act)
		}
	}
	return nil
}

// Back out of a comparison first, matching the live keyboard path.
func (a *app) leavePreview() error {
	if a.carry.id != 0 {
		a.cancel()
		return nil
	}
	if a.inspect.kind != "" {
		a.backToList()
		return nil
	}
	return ebiten.Termination
}

// Use the normal renderer and local navigation. Other clicks only identify
// which action or copy the author selected.
func (a *app) showSample(p pen) {
	s := a.layoutDemo
	s.small = s.small[:0]
	if a.panel != "" {
		a.backdrop(p.stretched(1, 1+a.extra/high), "halls/"+a.view.Hall, 8)
		a.overlay(p)
	} else {
		a.screen(p)
	}
	if s.guides {
		s.outlines(p, a.zones)
	}
	s.toolbar(p, a.previewKeys(), a.binds.Label(binding.Preview, binding.Guides))
}

// Show which action would fire without touching a player session.
func (s *layoutPreview) describe(z zone) {
	if z.kind == "" || z.kind == "disabled" {
		return
	}
	s.notice = fmt.Sprintf("Preview · %s", z.kind)
	if z.id != 0 {
		s.notice += fmt.Sprintf("   #%d", z.id)
	}
}

func (a *screens) previewKeys() string {
	key := func(act binding.Action) string { return a.binds.Label(binding.Preview, act) }
	return fmt.Sprintf("%s / %s   Sample     %s   Reload     %s   Guides     %s   Focus     %s   Exit", key(binding.PreviousSample),
		key(binding.NextSample), key(binding.Reload), key(binding.Guides), key(binding.Next), key(binding.Back))
}

func (s *layoutPreview) toolbar(p pen, keys, guides string) {
	p.box(0, 0, wide, headerHeight, ink)
	p.fitted(label, 29, 30, 31, 445, cream, left, s.title)
	p.fitted(label, 26, wide-30, 31, 868, bone, right, keys)
	msg := s.notice
	if len(s.small) > 0 {
		msg = fmt.Sprintf("Small text · %d   /   %s for guides", len(s.small), guides)
	}
	p.fitted(label, 25, 755, 31, 500, pick(len(s.small) > 0, rose, aqua), middle, msg)
	if s.problem != "" {
		p.box(0, headerHeight, wide, 96, ink)
		p.fittedParagraph(28, wide/2, headerHeight+4, wide-48, 88, rose, "Reload failed · "+strings.Join(strings.Fields(s.problem), " "))
	}
}

// Report logical text size after both line fitting and whole-panel scaling.
func (s *layoutPreview) checkSize(p pen, c dialog.Cell, size float64, pixels int) {
	unit := wide / float64(pixels)
	x, y := p.m.Apply(-c.W/2, -c.H/2)
	end, bottom := p.m.Apply(c.W/2, c.H/2)
	if size*(end-x)*unit/c.W < 22 {
		s.small = append(s.small, dialog.Rect{X: x * unit, Y: y * unit, W: (end - x) * unit, H: (bottom - y) * unit})
	}
}

func (s *layoutPreview) outlines(p pen, zones []zone) {
	guideBox(p, s.region, aqua)
	guideBox(p, s.panel, candle)
	for _, z := range zones {
		guideBox(p, dialog.Rect{X: z.x, Y: z.y, W: z.w, H: z.h}, green)
	}
	for _, r := range s.small {
		guideBox(p, r, red)
	}
}

func guideBox(p pen, r dialog.Rect, c color.RGBA) {
	p.box(r.X, r.Y, r.W, 2, c)
	p.box(r.X, r.Y+r.H-2, r.W, 2, c)
	p.box(r.X, r.Y, 2, r.H, c)
	p.box(r.X+r.W-2, r.Y, 2, r.H, c)
}
