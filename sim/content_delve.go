package sim

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// Delves is every dungeon you can explore as a row of cards.
func Delves() []DelvePlan { return loaded.delves }

// DelveCards is every card there is, in order of its ID.
func DelveCards() []DelveCardKind {
	return slices.SortedFunc(maps.Values(loaded.delveCards), func(a, b DelveCardKind) int { return cmp.Compare(a.ID, b.ID) })
}

// Grounds is everything there could be in the background.
func Grounds() []GroundKind {
	return slices.SortedFunc(maps.Values(loaded.grounds), func(a, b GroundKind) int { return cmp.Compare(a.ID, b.ID) })
}

func (id DelveCardID) Kind() DelveCardKind { return lookup(loaded.delveCards, id, "delve card") }

func (id DelveCardID) Known() bool { _, ok := loaded.delveCards[id]; return ok }

func (id GroundID) Kind() GroundKind { return lookup(loaded.grounds, id, "delve ground") }

func (id GroundID) Known() bool { _, ok := loaded.grounds[id]; return ok }

// FindDelve looks up a dungeon by its ID.
func FindDelve(id string) (DelvePlan, bool) {
	i := slices.IndexFunc(loaded.delves, func(p DelvePlan) bool { return p.ID == id })
	if i < 0 {
		return DelvePlan{}, false
	}
	return loaded.delves[i], true
}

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
		Clears: d.levels("clears"), ByFire: d.number("by_fire", 1), Favour: d.levels("favour"),
		Gold: d.levels("gold"), Items: d.levels("items"), Collars: d.levels("collars"), Matching: d.number("matching", 1),
		Noisy: d.flag("noisy"), Raises: d.number("raises", 1), Enriches: d.number("enriches", 1), Spoils: d.number("spoils", 1),
		On: d.list("on"), Lost: d.flag("lost"), Many: d.flag("many"), Skips: d.flag("skips"), Lures: d.flag("lures"), Quiets: d.flag("quiets"), Stacks: d.levels("stacks"),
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
	for _, m := range d.tables("merged", "merged") {
		m.need("name", "aura")
		a, _ := in.auraNamed(m, "aura", false)
		k.Merged = append(k.Merged, Merge{Name: m.text("name"), Aura: a.ID, Stacks: max(1, m.number("stacks", 1)), JoinedBy: ids[EnemyID](m.list("joined_by"))})
		m.finish()
	}
	k.checkContents(d)
	return k
}

// checkContents makes sure it only has what goes with its kind.
func (k DelveCardKind) checkContents(d *definition) {
	switch fights := k.Kind == Monsters || k.Kind == KeeperCard; {
	case fights != (len(k.Enemies) > 0):
		d.fail("enemies is for monsters and keepers, and they need it")
	case len(k.Enemies) > 1 && len(k.Enemies) != TopLevel:
		d.fail("enemies needs a list for each of %d levels, or only one", TopLevel)
	case (k.Kind == Tool) != (len(k.On) > 0):
		d.fail("on is for tools, and they need it")
	case len(k.Merged) > MostMerged-1:
		d.fail("only %d can be merged", MostMerged)
	}
}

func (in *interpreter) readGround(d *definition) GroundKind {
	a, _ := in.auraNamed(d, "aura", true)
	g := GroundKind{ID: GroundID(d.id), Name: d.text("name"), Kind: d.text("kind"), Aura: a.ID, Threat: d.levels("threat"), Heals: d.levels("heals"), Gold: d.levels("gold")}
	if g.Kind != Bane && g.Kind != Boon {
		d.fail(`kind should be "bane" or "boon"`)
	}
	return g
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
	d.need("text", "keeper", "nasty", "pack", "belt", "finds", "levels")
	p := DelvePlan{ID: d.id, Name: d.text("name"), Text: d.text("text"), Keeper: DelveCardID(d.text("keeper")), Nasty: ids[DelveCardID](d.list("nasty")),
		Pack: ids[DelveCardID](d.list("pack")), Belt: ids[DelveCardID](d.list("belt")), Finds: ids[CardID](d.list("finds"))}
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
	if err := in.haveDelveCards(keyCard); err != nil {
		return in.wrong("delve_card", string(keyCard), ": %v", err)
	}
	return nil
}

func (c content) checkDelveCard(k DelveCardKind) error {
	if err := c.haveDelveCards(append(slices.Clone(k.Offers), k.Becomes, k.Releases)...); err != nil {
		return err
	}
	enemies := slices.Concat(k.Enemies...)
	for _, m := range k.Merged {
		enemies = append(enemies, m.JoinedBy...)
	}
	for _, e := range enemies {
		if _, ok := c.enemies[e]; !ok {
			return fmt.Errorf("there's no enemy called %q", e)
		}
	}
	return nil
}

func (c content) checkDelve(p DelvePlan) error {
	if err := c.haveDelveCards(slices.Concat(p.Nasty, p.Pack, p.Belt, []DelveCardID{p.Keeper})...); err != nil {
		return err
	}
	if c.delveCards[p.Keeper].Kind != KeeperCard {
		return fmt.Errorf("%q isn't a keeper", p.Keeper)
	}
	if len(p.Belt) > BeltSlots || slices.ContainsFunc(p.Belt, func(id DelveCardID) bool { return c.delveCards[id].Kind != Tool }) {
		return fmt.Errorf("a belt holds up to %d tools", BeltSlots)
	}
	for i, level := range p.Levels {
		if err := c.haveDelveCards(slices.Concat(level.Deck, level.Fixtures)...); err != nil {
			return fmt.Errorf("level %d: %w", i+1, err)
		}
	}
	return c.haveItems(p.Finds)
}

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
