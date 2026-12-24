package sim

import (
	"cmp"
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
		onReach: in.readRowList(d, "on_reach", rowDeed.neverHappens), onPast: in.readRowList(d, "on_past", rowDeed.neverHappens),
		onFight: in.readRowList(d, "on_fight", rowDeed.neverStarts), whileOn: in.readRowList(d, "while_on", rowDeed.notAPower),
		beside: in.readNearby(d, "beside", noUseBeside), gains: in.readGains(d),
		Gold: d.levels("gold"), Items: d.levels("items"), Collars: d.levels("collars"), Pays: d.levels("pays"),
		On: d.list("on"), Many: d.flag("many"),
		InFight: ids[CardID](d.list("in_fight")), Merged: d.list("merged"), StandsFor: CardID(d.text("stands_for")),
	}
	d.need("kind")
	if !slices.Contains(delveKinds, k.Kind) {
		d.fail("there's no kind called %q", k.Kind)
	}
	if k.Grows != "" && k.Grows != growsByRound && k.Grows != growsByLevel {
		d.fail(`grows should be "round" or "level"`)
	}
	k.forEach = in.readNearby(d, "for_each_beside", func(_ string, r rowDeed) bool { return k.noUseForEach(r) })
	for _, pack := range d.lists("enemies") {
		k.Enemies = append(k.Enemies, ids[EnemyID](pack))
	}
	k.checkContents(d)
	return k
}

// checkContents makes sure it only has what goes with its kind.
func (k DelveCardKind) checkContents(d *definition) {
	k.checkWho(d)
	k.checkLists(d)
	switch {
	case (k.Kind == Tool) != (len(k.On) > 0):
		d.fail("on is for tools, and they need it")
	case len(k.InFight) > 1 && len(k.InFight) != TopLevel:
		d.fail("in_fight needs an item for each of %d levels, or only one", TopLevel)
	case k.Kind != Tool && len(k.InFight) > 0:
		d.fail("in_fight is for tools, because nothing else goes on your belt")
	case k.onReach != nil && (k.Kind == Tool || k.fights()):
		d.fail("on_reach isn't for a %s, because you never reach one without a fight", k.Kind)
	case len(k.Merged) > MostMerged-1:
		d.fail("only %d can be merged", MostMerged)
	}
}

// checkLists makes sure that there's a time when each of its lists could happen.
func (k DelveCardKind) checkLists(d *definition) {
	inTheRow := k.beside != nil || k.forEach != nil
	toolOnly := k.whileOn != nil || k.onFight != nil && k.Kind != Terrain
	switch {
	case (k.Kind == Prize) != (k.Pays != Levels{}):
		d.fail("pays is for prizes, and they need it")
	case k.Kind == Terrain && k.onFight == nil:
		d.fail("terrain needs on_fight")
	case k.Kind != Tool && toolOnly:
		d.fail("while_on and on_fight are for tools, but terrain can also use on_fight")
	case k.Kind == Tool && inTheRow:
		d.fail("beside and for_each_beside aren't for tools, because they're never in the row")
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
	if len(k.gains) != gains {
		d.fail("gains needs %d lists for a %s, one for each level after the first", gains, k.Kind)
	}
}

func (in *interpreter) readGround(d *definition) GroundKind {
	g := GroundKind{ID: GroundID(d.id), Name: d.text("name"), Kind: d.text("kind"), Gold: d.levels("gold"),
		onTread: in.readRowList(d, "on_tread", rowDeed.neverHappens), onFight: in.readRowList(d, "on_fight", rowDeed.neverStarts)}
	if g.Kind != Bane && g.Kind != Boon {
		d.fail(`kind should be "bane" or "boon"`)
	}
	if slices.ContainsFunc(g.onFight, func(r rowDeed) bool { return !r.yours || in.auras[r.aura].cards == nil }) {
		d.fail("on_fight can only gain an aura with cards, because a place only changes a fight by what's in your deck")
	}
	return g
}

func (in *interpreter) readStop(d *definition) StopKind {
	k := StopKind{ID: StopID(d.id), Name: d.text("name"), Rest: d.flag("rest"), Down: d.flag("down"), Guard: DelveCardID(d.text("guard")),
		onArrive: in.readFinds(d, "on_arrive", false), onOpen: in.readFinds(d, "on_open", true),
		Quiet: d.flag("quiet"), Banes: d.number("banes", 1), Boons: d.number("boons", 1)}
	if k.opens() && k.finds(k.onOpen, 1) == "" {
		d.fail("on_open needs something to find")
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
	d.need("text", "keeper", "nasty", "finds", "levels")
	p := DelvePlan{ID: d.id, Board: Board{Wide: cmp.Or(d.number("wide", 2), Places), Floors: cmp.Or(d.number("floors", 1), 1)}, BuildFights: d.flag("build_fights"), TerrainGrows: d.flag("terrain_grows"), Name: d.text("name"), Text: d.text("text"), Keeper: DelveCardID(d.text("keeper")), Nasty: ids[DelveCardID](d.list("nasty")),
		Pack: ids[DelveCardID](d.list("pack")), Finds: ids[DelveCardID](d.list("finds"))}
	for _, level := range d.tables("levels", "level") {
		level.need("deck")
		if level.has("fixed") || level.has("fixtures") {
			level.need("fixed", "fixtures")
		}
		if level.has("added") || level.has("adds") {
			level.need("added", "adds")
		}
		p.Levels = append(p.Levels, DelveLevel{Fixed: level.number("fixed", 1), Fixtures: ids[DelveCardID](level.list("fixtures")), Deck: ids[DelveCardID](level.list("deck")),
			Added: level.number("added", 1), Adds: ids[DelveCardID](level.list("adds"))})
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
	if near, ok := find(slices.Concat(k.beside, k.forEach), func(n nearby) bool { return !c.inTheRow(n.who) }); ok {
		return fmt.Errorf("there's nothing called %q to be beside", near.who)
	}
	if k.StandsFor != "" && c.cards[k.StandsFor].stands == nil {
		return fmt.Errorf("%q isn't a card that stands in the line", k.StandsFor)
	}
	return c.haveItems(k.InFight)
}

// inTheRow is whether any card could match a kind, a tag, or an ID.
func (c content) inTheRow(who string) bool {
	if slices.Contains(append([]string{fire, water}, kindNames()...), who) {
		return true
	}
	for _, k := range c.delveCards {
		if k.has(who) {
			return true
		}
	}
	return false
}

func kindNames() []string {
	var all []string
	for _, k := range delveKinds {
		all = append(all, string(k))
	}
	return all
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
	cards := slices.Concat(level.Deck, level.Fixtures, level.Adds)
	if err := c.haveDelveCards(cards...); err != nil {
		return err
	}
	if i := slices.IndexFunc(cards, c.isTool); i >= 0 {
		return fmt.Errorf("%q is a tool, so it can't go in the deck", cards[i])
	}
	if i := slices.IndexFunc(level.Adds, func(id DelveCardID) bool { return c.delveCards[id].Kind != Monsters }); i >= 0 {
		return fmt.Errorf("a dungeon only adds monsters, and %q isn't one", level.Adds[i])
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
