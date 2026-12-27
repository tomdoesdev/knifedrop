package sim

import (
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
		Opens: DelveKind(d.text("opens")), ID: DelveCardID(d.id), Name: d.text("name"), Kind: DelveKind(d.text("kind")), Tags: d.list("tags"), Becomes: DelveCardID(d.text("becomes")), Says: d.text("text"), own: d.signsIn("signs"),
		beside: in.readNearby(d, "beside", noUseBeside), gains: in.readGains(d),
		Items: d.levels("items"), Collars: d.levels("collars"),
		Merged: d.list("merged"), StandsFor: CardID(d.text("stands_for")), Classes: ids[ClassID](d.list("classes")), debug: d.debug,
	}
	d.need("kind")
	if !slices.Contains(delveKinds, k.Kind) {
		d.fail("there's no kind called %q", k.Kind)
	}
	in.readMoments(d, &k)
	k.room.onUnmet = in.readUnmet(d)
	k.Gamble = in.readGamble(d)
	k.forEach = in.readNearby(d, "for_each_beside", func(_ string, r rowDeed) bool { return k.noUseForEach(r) })
	for _, pack := range d.lists("enemies") {
		k.Bands = append(k.Bands, ids[EnemyID](pack))
	}
	k.readTeams(d)
	k.checkContents(d)
	return k
}

// readTeams bounds each themed encounter before rank placement.
func (k *DelveCardKind) readTeams(d *definition) {
	for _, team := range d.lists("teams") {
		if len(team) < 2 || len(team) > 3 {
			d.fail("teams need two or three enemies")
		}
		k.Teams = append(k.Teams, ids[EnemyID](team))
	}
	if k.Opens != "" && !slices.Contains(delveKinds, k.Opens) {
		d.fail("unknown onward kind %q", k.Opens)
	}

}

// readMoments reads a card's hooks: what happens at each moment, as a list or a function.
func (in *interpreter) readMoments(d *definition, k *DelveCardKind) {
	k.onReach, k.onPast = in.readHappenings(d, "on_reach"), in.readHappenings(d, "on_past")
	k.onHeld = in.readRowList(d, "on_held", rowDeed.notToACard)
	k.onDescend = in.readRowList(d, "on_descend", rowDeed.notToACard)
	k.onWon = in.readRowList(d, "on_won", rowDeed.notToACard)
	k.onGiven = in.readRowList(d, "on_given", rowDeed.notToACard)
	k.onFight = in.readRowList(d, "on_fight", rowDeed.neverStarts)
	k.onClaim, k.appears = in.callback(d, "on_claim"), in.callback(d, "appears")
	for _, c := range d.tables("challenge", "challenge") {
		c.need("text", "kept", "on_kept", "on_broken")
		k.Challenge = &Challenge{Text: c.text("text"), kept: in.callback(c, "kept"), onKept: in.readHappenings(c, "on_kept"), onBroken: in.readHappenings(c, "on_broken")}
		c.finish()
	}
}

// checkContents makes sure it only has what goes with its kind.
func (k DelveCardKind) checkContents(d *definition) {
	k.checkWho(d)
	k.checkLists(d)
	switch {
	case k.Kind != Monsters && (k.appears != nil || k.Classes != nil):
		d.fail("appears and classes are for monsters")
	case k.onReach != nil && k.fights():
		d.fail("on_reach isn't for a %s, because you never reach one without a fight", k.Kind)
	case len(k.Merged) > MostMerged-1:
		d.fail("only %d can be merged", MostMerged)
	}
}

// checkLists makes sure that there's a time when each of its lists could happen.
func (k DelveCardKind) checkLists(d *definition) {
	k.checkPrize(d)
	k.checkTerrain(d)
	k.checkRoom(d)
	k.checkEvent(d)
	if k.onFight != nil && k.Kind != Terrain {
		d.fail("on_fight is for terrain")
	}
}

func (k DelveCardKind) checkRoom(d *definition) {
	if k.Kind != KeeperCard && k.room.asks() {
		d.fail("on_unmet is for a Keeper, or a stop on the map")
	}
}

func (k DelveCardKind) checkEvent(d *definition) {
	if k.Kind != Happening && (k.Gamble != nil || k.onGiven != nil) {
		d.fail("gamble and on_given are for events")
	}
}

// readGamble reads what could come of trying it.
func (in *interpreter) readGamble(d *definition) *Gamble {
	for _, g := range d.tables("gamble", "gamble") {
		g.need("likes", "on_well", "on_badly")
		read := &Gamble{likes: g.text("likes"), onWell: in.readHappenings(g, "on_well"), onBadly: in.readHappenings(g, "on_badly")}
		g.finish()
		return read
	}
	return nil
}

func (k DelveCardKind) checkPrize(d *definition) {
	if (k.Kind == Prize) != (k.onClaim != nil) {
		d.fail("on_claim is for prizes, and they need it")
	}
	if (k.onClaim != nil) != (k.Says != "") {
		d.fail("text is for prizes, and they need it, because a function can't be described. Everything else is written from what it does")
	}
}

func (k DelveCardKind) checkTerrain(d *definition) {
	if k.Kind == Terrain && k.onFight == nil {
		d.fail("terrain needs on_fight")
	}
	if k.Kind != Terrain && (k.onWon != nil || k.Challenge != nil) {
		d.fail("on_won and challenge are for terrain")
	}
}

// checkWho makes sure that there's someone to fight, however big the group is, and that
// each level does something.
func (k DelveCardKind) checkWho(d *definition) {
	most, gains := 0, 0
	switch k.Kind {
	case Monsters:
		most, gains = smallest-1+TopSize, TopLevel-1
	case KeeperCard:
		most = smallest
	}
	k.checkBands(d, most)
	if len(k.gains) != gains {
		d.fail("gains needs %d lists for a %s, one for each level after the first", gains, k.Kind)
	}
}

// checkBands makes sure every list has enough people in it for the biggest group.
func (k DelveCardKind) checkBands(d *definition, most int) {
	if (len(k.Bands) > 0) != k.fights() {
		d.fail("enemies is for a monster or a keeper, and they need it")
	}
	if slices.ContainsFunc(k.Bands, func(band []EnemyID) bool { return len(band) != most }) {
		d.fail("each list in enemies needs %d for a %s", most, k.Kind)
	}
}

func (in *interpreter) readStop(d *definition) StopKind {
	k := StopKind{ID: StopID(d.id), Name: d.text("name"), Says: d.text("text"), Guard: DelveCardID(d.text("guard")), Quiet: d.flag("quiet"), own: d.signsIn("signs"),
		onArrive: in.readFinds(d, "on_arrive", true), onOpen: in.readFinds(d, "on_open", false),
		Offers: in.readOffers(d), Picks: d.number("picks", 1), OneOf: ids[StopID](d.list("one_of"))}
	k.Room = Room{onMet: in.readHappenings(d, "on_met"), onUnmet: in.readUnmet(d)}
	d.oneForEachFloor("on_met", k.onMet)
	if k.onMet != nil && k.onUnmet != nil {
		d.fail("it can have on_met or on_unmet, but not both")
	}
	k.Down = doing(k.onArrive, goesDown)
	k.checkStop(d)
	return k
}

func (k StopKind) checkStop(d *definition) {
	switch {
	case k.opens() && k.finds(k.onOpen, 1) == "":
		d.fail("on_open needs something to find")
	case k.Quiet && (k.Guard != "" || k.asks()):
		d.fail("nobody guards a quiet stop, and there's no stair before it to ask for anything")
	case k.Picks > 0 && len(k.Offers) == 0:
		d.fail("picks is how many offers you can take, so it needs offers")
	case len(k.OneOf) > 0 && len(k.Offers) > 0:
		d.fail("it can have offers or one_of, but not both")
	}
}

// readUnmet reads what everyone on the last floor starts with, for each floor that doesn't
// have what it asks for.
func (in *interpreter) readUnmet(d *definition) []rowDeed {
	all := in.readRowList(d, "on_unmet", func(r rowDeed) bool { return r.starts == nil || r.yours })
	d.oneForEachFloor("on_unmet", all)
	return all
}

func (d *definition) oneForEachFloor(field string, all []rowDeed) {
	if all != nil && len(all) != board.Floors {
		d.fail("%s needs one for each of %d floors", field, board.Floors)
	}
}

func (in *interpreter) readAsk(d *definition) AskKind {
	d.need("met")
	return AskKind{ID: AskID(d.id), Name: d.text("name"), met: in.callback(d, "met")}
}

func (in *interpreter) readPair(d *definition) Pair {
	d.need("cards", "on", "gives")
	p := Pair{id: d.id, Name: d.text("name"), Cards: ids[DelveCardID](d.list("cards")), On: DelveCardID(d.text("on"))}
	for _, r := range in.readRowList(d, "gives", func(r rowDeed) bool { return r.can == nil || r.leader }) {
		p.Gives = r.gives(r.n.At(1), p.Name)
	}
	if len(p.Cards) != 2 || !slices.Contains(p.Cards, p.On) {
		d.fail("cards should be two, and on should be one of them")
	}
	return p
}

func (in *interpreter) readDelve(d *definition) DelvePlan {
	d.need("text", "keeper", "finds", "levels", "on_round", "on_win", "on_notice")
	p := DelvePlan{ID: d.id, Name: d.text("name"), Text: d.text("text"), Keeper: DelveCardID(d.text("keeper")),
		Finds: ids[CardID](d.list("finds")),
		debug: d.debug, onRound: in.callback(d, "on_round"), onWin: in.callback(d, "on_win"), onNotice: in.callback(d, "on_notice")}
	for _, level := range d.tables("levels", "level") {
		level.need("deck", "map")
		read := DelveLevel{Deck: ids[DelveCardID](level.list("deck"))}
		for _, m := range level.tables("map", "map") {
			read.Map = readMapPlan(m)
			m.finish()
		}
		p.Levels = append(p.Levels, read)
		level.finish()
	}
	return p
}

// checkDelveCards makes sure that everything the board's cards mention exists.
func (in *interpreter) checkDelveCards() error {
	for _, id := range slices.Sorted(maps.Keys(in.delveCards)) {
		if err := in.checkDelveCard(in.delveCards[id]); err != nil {
			return in.wrong("delve_card", string(id), ": %v", err)
		}
	}
	for _, p := range in.pairs {
		if err := in.haveDelveCards(p.Cards...); err != nil {
			return in.wrong("delve_pair", p.id, ": %v", err)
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
	if err := in.checkStops(); err != nil || len(in.delves) == 0 {
		return err
	}
	if len(in.asks) < board.Floors {
		return fmt.Errorf("every floor asks for something different, so there have to be at least %d delve_asks", board.Floors)
	}
	return nil
}

// checkStops makes sure that everything a stop mentions exists.
func (in *interpreter) checkStops() error {
	for id, k := range in.stops {
		if err := in.haveDelveCards(k.Guard); err != nil {
			return in.wrong("delve_stop", string(id), ": %v", err)
		}
		if other, stray := find(k.OneOf, func(other StopID) bool { return in.stops[other].ID == "" || len(in.stops[other].OneOf) > 0 }); stray {
			return in.wrong("delve_stop", string(id), ": %q can't be one_of these, because it has to be a stop that isn't", other)
		}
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
	if err := c.haveDelveCards(k.Becomes); err != nil {
		return err
	}
	if id, stray := find(k.Classes, func(id ClassID) bool { _, ok := c.class(id); return !ok }); stray {
		return fmt.Errorf("there's no class called %q", id)
	}
	fighters := slices.Concat(slices.Concat(k.Bands...), slices.Concat(k.Teams...))
	if e, stray := find(fighters, func(e EnemyID) bool { _, ok := c.enemies[e]; return !ok }); stray {
		return fmt.Errorf("there's no enemy called %q", e)
	}
	if err := c.checkNeighbours(k); err != nil {
		return err
	}
	if k.StandsFor != "" && c.cards[k.StandsFor].stands == nil {
		return fmt.Errorf("%q isn't a card that stands in the line", k.StandsFor)
	}
	return nil
}

// checkNeighbours makes sure that whatever it wants beside it exists.
func (c content) checkNeighbours(k DelveCardKind) error {
	if g := k.Gamble; g != nil && g.likes != emptyPlace && !c.inTheRow(g.likes) {
		return fmt.Errorf("there's nothing called %q for it to like", g.likes)
	}
	if near, ok := find(slices.Concat(k.beside, k.forEach), func(n nearby) bool { return !c.inTheRow(n.who) }); ok {
		return fmt.Errorf("there's nothing called %q to be beside", near.who)
	}
	return nil
}

// inTheRow is whether any card could match a kind, a tag, or an ID.
func (c content) inTheRow(who string) bool {
	if slices.Contains(kindNames(), who) {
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
	if err := c.haveDelveCards(p.Keeper); err != nil {
		return err
	}
	if c.delveCards[p.Keeper].Kind != KeeperCard {
		return fmt.Errorf("%q isn't a keeper", p.Keeper)
	}
	if len(c.delveCards[p.Keeper].Bands[0])+StairHand > mostRanked {
		return fmt.Errorf("keeper %q leaves no space for forced enemies", p.Keeper)
	}
	return c.checkLevels(p)
}

func (c content) checkLevels(p DelvePlan) error {
	if len(p.Finds) == 0 {
		return fmt.Errorf("no equipment to find")
	}
	if err := c.haveItems(p.Finds); err != nil {
		return err
	}
	for i, level := range p.Levels {
		if err := c.haveDelveCards(level.Deck...); err != nil {
			return fmt.Errorf("level %d: %w", i+1, err)
		}
		if err := c.checkMap(level.Map); err != nil {
			return fmt.Errorf("level %d's map: %w", i+1, err)
		}
	}
	return nil
}

// An appearance hook borrows a ready interpreter. Running this during
// interpreter construction would recursively build another interpreter.
func (c content) checkStairs() error {
	for _, p := range c.delves {
		for level, pack := range p.Levels {
			if err := c.checkStairDeck(pack.Deck); err != nil {
				return fmt.Errorf("%s, level %d: %w", p.ID, level+1, err)
			}
		}
	}
	return nil
}

// checkStairDeck proves refills can supply each hand kind and every
// required outlet at every alert tier. No deal relies on a lucky reroll.
func (c content) checkStairDeck(deck []DelveCardID) error {
	for alert := 0; alert <= mostSeen; alert++ {
		if err := c.checkOutlets(deck, alert); err != nil {
			return err
		}
	}
	return nil
}

func (c content) checkOutlets(deck []DelveCardID, alert int) error {
	available := map[DelveKind]bool{}
	needed := map[DelveKind]bool{Monsters: true}
	for _, id := range deck {
		k := c.delveCards[id]
		if !k.UsableOnStair() || !k.Appears(alert) {
			continue
		}
		if k.Opens == "" {
			available[k.Kind] = true
		} else {
			needed[k.Opens] = true
		}
	}
	return verifyKinds(available, needed, alert)
}

func verifyKinds(available, needed map[DelveKind]bool, alert int) error {
	for _, kind := range delveKinds {
		if needed[kind] && !available[kind] {
			return fmt.Errorf("missing unrestricted %s at alert %d", kind, alert)
		}
	}
	if len(available) < 2 {
		return fmt.Errorf("missing a non-monster at alert %d", alert)
	}
	return nil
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
