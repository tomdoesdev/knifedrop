package sim

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// levels reads one number for each level a card can reach, or nothing.
func (d *definition) levels(field string) Levels {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return Levels{}
	}
	var all Levels
	if t.Len() != len(all) {
		d.fail("%s needs a number for each of %d levels", field, len(all))
		return all
	}
	for i := range all {
		v, ok := t.RawGetInt(i + 1).(lua.LNumber)
		n, exact := whole(v)
		if !ok || !exact || n < 0 {
			d.fail("%s should be whole numbers, 0 or more", field)
		}
		all[i] = n
	}
	return all
}

func (in *interpreter) readDelveCard(d *definition) DelveCardKind {
	k := DelveCardKind{
		ID: DelveCardID(d.id), Name: d.text("name"), Kind: DelveKind(d.text("kind")), Tags: d.list("tags"), Grows: d.text("grows"), Nasty: d.flag("nasty"),
		Conducts: d.flag("conducts"), Becomes: DelveCardID(d.text("becomes")), Releases: DelveCardID(d.text("releases")), Offers: ids[DelveCardID](d.list("offers")),
		Hurts: d.levels("hurts"), Threat: d.levels("threat"), Strain: d.levels("strain"), Relief: d.levels("relief"), Heals: d.levels("heals"),
		Clears: d.levels("clears"), ByFire: d.number("by_fire", 1), Favour: d.levels("favour"), Keepsake: d.levels("keepsake"),
		Gold: d.levels("gold"), Items: d.levels("items"), Collars: d.levels("collars"), Matching: d.number("matching", 1),
		Noisy: d.flag("noisy"), Raises: d.number("raises", 1), Enriches: d.number("enriches", 1), Spoils: d.number("spoils", 1),
		On: d.list("on"), Many: d.flag("many"), Skips: d.flag("skips"), Lures: d.flag("lures"), Quiets: d.flag("quiets"), Stacks: d.levels("stacks"),
		InFight: ids[CardID](d.list("in_fight")), Merged: d.list("merged"), StandsFor: CardID(d.text("stands_for")),
	}
	d.need("kind")
	if !slices.Contains(delveKinds, k.Kind) {
		d.fail("there's no kind called %q", k.Kind)
	}
	if k.Grows != "" && k.Grows != growsByRound && k.Grows != growsByLevel {
		d.fail(`grows should be "round" or "level"`)
	}
	aura := func(field string, toYou bool) AuraID {
		a, _ := in.auraNamed(d, field, toYou)
		return a.ID
	}
	k.Aura, k.YouGet = aura("aura", true), aura("you_get", true)
	k.BesideMonsters, k.MonstersGet, k.LovesTreasure = aura("beside_monsters", false), aura("monsters_get", false), aura("loves_treasure", false)
	if k.Aura != "" && !in.auras[k.Aura].Outlasts() {
		d.fail("aura has to outlast a fight, because you aren't in one yet")
	}
	for _, pack := range d.lists("enemies") {
		k.Enemies = append(k.Enemies, ids[EnemyID](pack))
	}
	for _, g := range d.tables("gains", "gains") {
		g.need("aura")
		a, _ := in.auraNamed(g, "aura", false)
		k.Gains = append(k.Gains, Gain{Aura: a.ID, Leader: g.flag("leader")})
		g.finish()
	}
	k.checkContents(d)
	return k
}

// checkContents makes sure it only has what goes with its kind.
func (k DelveCardKind) checkContents(d *definition) {
	k.checkWho(d)
	switch {
	case (k.Kind == Tool) != (len(k.On) > 0):
		d.fail("on is for tools, and they need it")
	case len(k.InFight) > 1 && len(k.InFight) != TopLevel:
		d.fail("in_fight needs an item for each of %d levels, or only one", TopLevel)
	case k.Kind != Tool && len(k.InFight) > 0:
		d.fail("in_fight is for tools, because nothing else goes on your belt")
	case len(k.Merged) > MostMerged-1:
		d.fail("only %d can be merged", MostMerged)
	}
}

// checkWho makes sure that there's someone to fight, however big the group is, and that
// each level does something.
func (k DelveCardKind) checkWho(d *definition) {
	sizes, gains := 0, 0
	switch k.Kind {
	case Monsters:
		sizes, gains = TopSize, TopLevel-1
	case KeeperCard:
		sizes = 1
	}
	if len(k.Enemies) != sizes {
		d.fail("enemies needs %d lists for a %s, one for each size of group", sizes, k.Kind)
	}
	if len(k.Gains) != gains {
		d.fail("gains needs %d auras for a %s, one for each level after the first", gains, k.Kind)
	}
}

func (in *interpreter) readGround(d *definition) GroundKind {
	a, _ := in.auraNamed(d, "aura", true)
	g := GroundKind{ID: GroundID(d.id), Name: d.text("name"), Kind: d.text("kind"), Aura: a.ID, Hurts: d.levels("hurts"), Threat: d.levels("threat"), Heals: d.levels("heals"), Gold: d.levels("gold")}
	if g.Kind != Bane && g.Kind != Boon {
		d.fail(`kind should be "bane" or "boon"`)
	}
	fight, ok := in.auraNamed(d, "fight", true)
	if g.Fight = fight.ID; ok && fight.cards == nil {
		d.fail("fight needs an aura with cards")
	}
	return g
}

func readStop(d *definition) StopKind {
	k := StopKind{ID: StopID(d.id), Name: d.text("name"), Rest: d.flag("rest"), Down: d.flag("down"), Guard: DelveCardID(d.text("guard")),
		Threat: d.levels("threat"), Gold: d.levels("gold"), Items: d.levels("items"),
		Quiet: d.flag("quiet"), Banes: d.number("banes", 1), Boons: d.number("boons", 1)}
	if k.opens() && k.found(1) == "" {
		d.fail("threat is for opening it, so there has to be something in it")
	}
	return k
}

func (in *interpreter) readPair(d *definition) Pair {
	d.need("cards", "on", "aura")
	a, _ := in.auraNamed(d, "aura", false)
	p := Pair{Name: d.text("name"), Cards: ids[DelveCardID](d.list("cards")), On: DelveCardID(d.text("on")), Aura: a.ID}
	if len(p.Cards) != 2 || !slices.Contains(p.Cards, p.On) {
		d.fail("cards should be two, and on should be one of them")
	}
	return p
}

func readDelve(d *definition) DelvePlan {
	d.need("text", "keeper", "nasty", "pack", "finds", "levels")
	p := DelvePlan{ID: d.id, Name: d.text("name"), Text: d.text("text"), Keeper: DelveCardID(d.text("keeper")), Nasty: ids[DelveCardID](d.list("nasty")),
		Pack: ids[DelveCardID](d.list("pack")), Finds: ids[DelveCardID](d.list("finds"))}
	for _, level := range d.tables("levels", "level") {
		level.need("fixed", "fixtures", "deck")
		p.Levels = append(p.Levels, DelveLevel{Fixed: level.number("fixed", 1), Fixtures: ids[DelveCardID](level.list("fixtures")), Deck: ids[DelveCardID](level.list("deck"))})
		level.finish()
	}
	return p
}

// checkDelveCards makes sure that everything the row's cards mention exists.
func (in *interpreter) checkDelveCards() error {
	for _, id := range slices.Sorted(maps.Keys(in.delveCards)) {
		if err := in.checkDelveCard(in.delveCards[id]); err != nil {
			return in.wrong("delve_card", string(id), ": %v", err)
		}
	}
	return nil
}

// checkDelves does the same for the dungeons.
func (in *interpreter) checkDelves() error {
	for _, p := range in.delves {
		if err := in.checkDelve(p); err != nil {
			return in.wrong("delve", p.ID, ": %v", err)
		}
	}
	if len(in.delves) == 0 {
		return nil
	}
	return in.checkStops()
}

// checkStops makes sure there's enough to draw a map with.
func (in *interpreter) checkStops() error {
	down, rest := 0, 0
	for id, k := range in.stops {
		if err := in.haveDelveCards(k.Guard); err != nil {
			return in.wrong("delve_stop", string(id), ": %v", err)
		}
		down += oneIf(k.Down)
		rest += oneIf(k.Rest)
	}
	if down != 1 || rest == 0 || len(in.stops) < 3 {
		return errors.New("a map needs one delve_stop that goes down, and at least two others, with somewhere to rest")
	}
	return nil
}

func oneIf(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

func (c content) checkDelveCard(k DelveCardKind) error {
	if err := c.haveDelveCards(append(slices.Clone(k.Offers), k.Becomes, k.Releases)...); err != nil {
		return err
	}
	for _, e := range slices.Concat(k.Enemies...) {
		if _, ok := c.enemies[e]; !ok {
			return fmt.Errorf("there's no enemy called %q", e)
		}
	}
	if k.StandsFor != "" && c.cards[k.StandsFor].stands == nil {
		return fmt.Errorf("%q isn't a card that stands in the line", k.StandsFor)
	}
	return c.haveItems(k.InFight)
}

func (c content) checkDelve(p DelvePlan) error {
	if err := c.haveDelveCards(slices.Concat(p.Nasty, p.Pack, p.Finds, []DelveCardID{p.Keeper})...); err != nil {
		return err
	}
	if c.delveCards[p.Keeper].Kind != KeeperCard {
		return fmt.Errorf("%q isn't a keeper", p.Keeper)
	}
	if i := slices.IndexFunc(p.Finds, func(id DelveCardID) bool { return !c.isTool(id) }); i >= 0 {
		return fmt.Errorf("you can only find tools, and %q isn't one", p.Finds[i])
	}
	if i := slices.IndexFunc(p.Pack, c.isTool); i >= 0 {
		return fmt.Errorf("%q is a tool, so it can't go in the deck", p.Pack[i])
	}
	for i, level := range p.Levels {
		if err := c.checkLevel(level); err != nil {
			return fmt.Errorf("level %d: %w", i+1, err)
		}
	}
	return nil
}

func (c content) checkLevel(level DelveLevel) error {
	cards := slices.Concat(level.Deck, level.Fixtures)
	if err := c.haveDelveCards(cards...); err != nil {
		return err
	}
	if i := slices.IndexFunc(cards, c.isTool); i >= 0 {
		return fmt.Errorf("%q is a tool, so it can't go in the deck", cards[i])
	}
	return nil
}

func (c content) isTool(id DelveCardID) bool { return c.delveCards[id].Kind == Tool }

// haveDelveCards says which card is missing, if any are. One that was left out
// isn't missing.
func (c content) haveDelveCards(ids ...DelveCardID) error {
	for _, id := range ids {
		if _, ok := c.delveCards[id]; !ok && id != "" {
			return fmt.Errorf("there's no delve card called %q", id)
		}
	}
	return nil
}
