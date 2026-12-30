package sim

import (
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// levels reads one number for each level a card can reach, or nothing.
func (d *definition) levels(field string) Levels {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return Levels{}
	}
	d.checkList(t, field)
	var all Levels
	if t.Len() != len(all) {
		d.fail("%s needs a number for each of %d levels", field, len(all))
		return all
	}
	for i := range all {
		n, ok := whole(t.RawGetInt(i + 1))
		d.reject(!ok || n < 0, "%s should be whole numbers, 0 or more", field)
		all[i] = n
	}
	return all
}

func (in *interpreter) readDelveCard(d *definition) DelveCardKind {
	k := DelveCardKind{
		Art: stackArt(d), tiers: readPrizeTiers(d),
		FromRow: d.number("from_row", 1), ID: DelveCardID(d.id), Name: d.text("name"), Kind: DelveKind(d.text("kind")), Hidden: d.flag("hidden"), Elite: d.flag("elite"), Becomes: DelveCardID(d.text("becomes")), Says: d.text("text"), own: d.signsIn("signs"),
		gains: in.readGains(d),
		Items: d.levels("items"), Collars: d.levels("collars"),
		StandsFor: CardID(d.text("stands_for")), Classes: ids[ClassID](d.list("classes")), debug: d.debug,
	}
	// Build the reverse mapping in declaration order. Two board results
	// for one standing card would make replays depend on map iteration.
	if id := k.StandsFor; id != "" {
		if in.standingCards == nil {
			in.standingCards = map[CardID]DelveCardID{}
		}
		if prior, ok := in.standingCards[id]; ok {
			d.fail("stands_for %q already belongs to %q", id, prior)
		}
		in.standingCards[id] = k.ID
	}
	d.need("kind")
	d.reject(!slices.Contains(delveKinds, k.Kind), "there's no kind called %q", k.Kind)
	d.reject(k.Kind == Stopping, "use delve_stop for a stop")
	in.readMoments(d, &k)
	if teams := d.lists("enemies"); len(teams) > 0 {
		d.reject(k.Kind != KeeperCard || len(teams) != 1 || len(teams[0]) != keeperSize, "enemies needs a single Keeper team of %d", keeperSize)
		k.KeeperTeam = ids[EnemyID](teams[0])
	}
	k.readTeams(d)
	k.checkContents(d)
	return k
}

// readTeams bounds each themed encounter before rank placement.
func (k *DelveCardKind) readTeams(d *definition) {
	for _, team := range d.lists("teams") {
		d.reject(len(team) < 2 || len(team) > 3, "teams need two or three enemies")
		k.Teams = append(k.Teams, ids[EnemyID](team))
	}
}

// readMoments reads a card's hooks: what happens at each moment, as a list or a function.
func (in *interpreter) readMoments(d *definition, k *DelveCardKind) {
	k.onStack = in.readHappenings(d, "on_stack")
	k.onReach, k.onPast = in.readHappenings(d, "on_reach"), in.readHappenings(d, "on_past")
	k.onHeld = in.readRowList(d, "on_held", rowDeed.notToACard)
	k.onDescend = in.readRowList(d, "on_descend", rowDeed.notToACard)
	k.onNextFight = in.readRowList(d, "on_next_fight", func(r rowDeed) bool { return r.name != "apply" })
	k.onClaim, k.appears = in.callback(d, "on_claim"), in.callback(d, "appears")
}

// checkContents makes sure it only has what goes with its kind.
func (k DelveCardKind) checkContents(d *definition) {
	d.reject(k.onStack != nil && k.Kind != Happening, "on_stack is only for an event")
	d.reject(len(k.tiers) > 0 && k.Kind != Prize, "tiers are only for a prize")
	k.checkWho(d)
	d.reject((k.Kind == Prize) != (k.onClaim != nil), "on_claim is for prizes, and they need it")
	d.reject((k.onClaim != nil) != (k.Says != ""), "text is for prizes, and they need it, because a function can't be described. Everything else is written from what it does")
	d.reject(k.Kind != Monsters && (k.appears != nil || k.Classes != nil), "appears and classes are for monsters")
	d.reject(k.onReach != nil && k.fights(), "on_reach isn't for a %s, because you never reach one without a fight", k.Kind)
	d.reject(k.onNextFight != nil && k.StandsFor == "", "on_next_fight needs stands_for")
}

// A monster needs a team at every alert tier. Higher tiers reuse the last
// team if there are fewer teams than tiers. Keepers always have two escorts.
func (k DelveCardKind) checkWho(d *definition) {
	known := k.Kind == Monsters && !k.Hidden
	gains := countIf(known, TopLevel-1)
	d.reject(k.Hidden && (k.Kind != Monsters || k.Classes != nil || k.Becomes != ""), "hidden is for a monster that turns into another one, so it can't have classes or becomes")
	d.reject(k.Elite && !k.Hidden, "elite is for a hidden one. Give any other elite its classes")
	d.reject((len(k.Teams) > 0) != known, "a monster needs teams and only monsters have them, unless it's hidden")
	d.reject(k.Kind == KeeperCard && len(k.KeeperTeam) == 0, "a Keeper needs enemies")
	d.reject(len(k.gains) != gains, "gains needs %d lists for a %s, one for each level after the first", gains, k.Kind)
}

func (in *interpreter) readPair(d *definition) Pair {
	d.need("cards", "on", "gives")
	p := Pair{id: d.id, Name: d.text("name"), Cards: ids[DelveCardID](d.list("cards")), On: DelveCardID(d.text("on"))}
	grants := in.readRowList(d, "gives", func(r rowDeed) bool { return r.on != theyHave || r.leader })
	d.reject(len(grants) != 1, "gives needs exactly one apply grant")
	if len(grants) == 1 {
		r := grants[0]
		d.reject(r.n.At(1) == 0, "gives needs a positive grant at level 1")
		p.Gives = r.gives(r.n.At(1), p.Name)
	}
	d.reject(len(p.Cards) != 2 || !slices.Contains(p.Cards, p.On), "cards should be two, and on should be one of them")
	return p
}

// readLoot reads what equipment there is, and how you make it better.
func readLoot(d *definition) Loot {
	var l Loot
	if t := d.record("equipment"); t != nil {
		t.need("finds", "choices", "owned", "copies", "salvage")
		l = Loot{Finds: ids[CardID](t.list("finds")), Choices: t.number("choices", 1), Owned: t.number("owned", 0), Copies: t.number("copies", 2), Salvage: t.number("salvage", 0)}
		t.finish()
	}
	return l
}

func (in *interpreter) readDelve(d *definition) DelvePlan {
	d.need("text", "keeper", "equipment", "levels", "on_win", "on_notice")
	p := DelvePlan{ID: d.id, Name: d.text("name"), Text: d.text("text"), Keeper: DelveCardID(d.text("keeper")),
		Stacks: readStackPlan(d.record("stacks")),
		Loot:   readLoot(d), Fights: in.readFights(d), Early: readEarly(d), debug: d.debug, onWin: in.callback(d, "on_win"), onNotice: in.callback(d, "on_notice")}
	for _, level := range d.records("levels", "level") {
		p.Levels = append(p.Levels, readDelveLevel(level, p.Stacks != nil))
	}
	if p.Stacks != nil {
		d.reject(slices.ContainsFunc(p.Levels, func(l DelveLevel) bool {
			return (len(l.Deck) == 0) != (len(p.Levels[0].Deck) == 0)
		}), "either all levels include a legacy deck and grids or none do")
	}
	return p
}

// A stack-only dungeon needs encounters, but no unused grid geometry.
// Dual-mode content still supplies a complete legacy deck on every level.
func readDelveLevel(level *definition, stacks bool) DelveLevel {
	read := DelveLevel{Meets: ids[DelveCardID](level.list("meets"))}
	if !stacks || level.has("grids") || level.has("deck") {
		level.need("deck", "grids")
		read.Deck = ids[DelveCardID](level.list("deck"))
		if g := level.record("grids"); g != nil {
			read.Grids = readGridPlan(g)
			g.finish()
		}
	}
	if stacks && level.has("led_by") {
		level.reject(len(read.Grids.LedBy) > 0, "declare led_by only once per level")
		read.Grids.LedBy = ids[DelveCardID](level.list("led_by"))
	}
	level.finish()
	return read
}

func (c content) checkDelveCard(k DelveCardKind) error {
	if err := c.haveDelveCards(k.Becomes); err != nil {
		return err
	}
	if id, stray := find(k.Classes, func(id ClassID) bool { _, ok := c.class(id); return !ok }); stray {
		return fmt.Errorf("there's no class called %q", id)
	}
	fighters := slices.Concat(k.KeeperTeam, slices.Concat(k.Teams...))
	if e, stray := find(fighters, func(e EnemyID) bool { _, ok := c.enemies[e]; return !ok }); stray {
		return fmt.Errorf("there's no enemy called %q", e)
	}
	return invalidIf(k.StandsFor != "" && c.cards[k.StandsFor].stands == nil, "%q isn't a card that stands in the line", k.StandsFor)
}

func (c content) checkDelve(p DelvePlan) error {
	if err := c.haveDelveCards(p.Keeper); err != nil {
		return err
	}
	if c.delveCards[p.Keeper].Kind != KeeperCard {
		return fmt.Errorf("%q isn't a keeper", p.Keeper)
	}
	if len(c.delveCards[p.Keeper].KeeperTeam)+StairHand > mostRanked {
		return fmt.Errorf("keeper %q leaves no space for forced enemies", p.Keeper)
	}
	return c.checkLevels(p)
}

func (c content) checkLevels(p DelvePlan) error {
	if len(p.Loot.Finds) == 0 {
		return fmt.Errorf("no equipment to find")
	}
	if err := c.haveItems(p.Loot.Finds); err != nil {
		return err
	}
	for i, level := range p.Levels {
		if err := c.haveDelveCards(level.Deck...); err != nil {
			return fmt.Errorf("level %d: %w", i+1, err)
		}
		if err := c.checkGrids(level.Grids); err != nil {
			return fmt.Errorf("level %d's grids: %w", i+1, err)
		}
	}
	return c.checkEncounters(p)
}

// An appearance hook borrows a ready interpreter. Running this during
// interpreter construction would recursively build another interpreter.
func (c content) checkStairs() error {
	for _, p := range c.delves {
		if err := c.checkStacks(p); err != nil {
			return fmt.Errorf("%s: %w", p.ID, err)
		}
		if err := c.checkAllMeet(p); err != nil {
			return fmt.Errorf("%s: %w", p.ID, err)
		}
		if err := c.checkStairDecks(p); err != nil {
			return err
		}
	}
	return nil
}

func (c content) checkStairDecks(p DelvePlan) error {
	for level, pack := range p.Levels {
		if p.Stacks != nil && len(pack.Deck) == 0 {
			continue
		}
		if err := c.checkStairDeck(pack.Deck); err != nil {
			return fmt.Errorf("%s, level %d: %w", p.ID, level+1, err)
		}
	}
	return nil
}

// checkStairDeck proves refills can supply the first row and each hand kind
// at every alert tier. No deal relies on a lucky reroll.
func (c content) checkStairDeck(deck []DelveCardID) error {
	for _, id := range deck {
		if !c.delveCards[id].dealable() {
			return fmt.Errorf("cannot deal %q on the stair", id)
		}
	}
	for alert := 0; alert <= mostSeen; alert++ {
		if err := c.checkSupply(deck, alert); err != nil {
			return err
		}
	}
	return nil
}

// checkSupply needs an ordinary fight that can be on any row, and something for your hand that isn't one.
func (c content) checkSupply(deck []DelveCardID, alert int) error {
	has := func(want func(DelveCardKind) bool) bool {
		return slices.ContainsFunc(deck, func(id DelveCardID) bool { k := c.delveCards[id]; return k.Appears(alert) && want(k) })
	}
	if !has(func(k DelveCardKind) bool { return k.fits(1) }) {
		return fmt.Errorf("missing an ordinary monster for the first row at alert %d", alert)
	}
	return invalidIf(!has(func(k DelveCardKind) bool { return k.Kind != Monsters && !k.anchored() }), "missing a non-monster at alert %d", alert)
}

// haveDelveCards says which card is missing, if any are. One that was left out
// isn't missing.
func (c content) haveDelveCards(ids ...DelveCardID) error {
	id, missing := lacking(ids, func(id DelveCardID) bool { _, ok := c.delveCards[id]; return id == "" || ok })
	return invalidIf(missing, "there's no delve card called %q", id)
}
